package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/voice"
)

const (
	chatAttachmentMaxAudioBytes = 25 << 20
	// The file, plus the WAV a screen may send only to be transcribed.
	chatAttachmentMaxRequestBytes = 2*chatAttachmentMaxAudioBytes + (1 << 20)
	chatAttachmentMaxPerMessage   = 10
	chatAttachmentMaxPerSession   = 50
	chatAttachmentMaxSessionBytes = 128 << 20
	// A file on disk without a row belongs to an upload still in progress
	// until it is this old.
	chatAttachmentOrphanAge = time.Hour
)

var errChatAttachmentType = errors.New("only PNG, JPEG or WEBP images, PDF, audio and UTF-8 text or code files are allowed")
var errChatAttachmentSize = errors.New("file too large")

// chatAttachmentUpload is what the person gets back for one stored file. The
// error explains an audio that was kept but could not be turned into text.
type chatAttachmentUpload struct {
	store.WorkspaceChatAttachment
	TranscriptError string `json:"transcript_error,omitempty"`
}

func chatAttachmentsDir(sessionID string) (string, error) {
	dataDir, err := coreconfig.DataDir()
	if err != nil {
		return "", err
	}
	base, err := filepath.Abs(filepath.Join(dataDir, "chat-attachments"))
	if err != nil {
		return "", err
	}
	if sessionID == "" {
		return base, nil
	}
	if !validAttachmentScope(sessionID) {
		return "", errors.New("invalid conversation id")
	}
	return filepath.Join(base, sessionID), nil
}

// sniffAudio recognizes audio from its first bytes; the name proves nothing.
func sniffAudio(raw []byte) (mimeType, ext string) {
	has := func(offset int, magic string) bool {
		return len(raw) >= offset+len(magic) && string(raw[offset:offset+len(magic)]) == magic
	}
	switch {
	case has(0, "RIFF") && has(8, "WAVE"):
		return "audio/wav", ".wav"
	case has(0, "OggS"):
		return "audio/ogg", ".ogg"
	case has(0, "fLaC"):
		return "audio/flac", ".flac"
	case has(0, "ID3"), len(raw) > 2 && raw[0] == 0xFF && raw[1]&0xE6 == 0xE2:
		return "audio/mpeg", ".mp3"
	case has(4, "ftyp"):
		return "audio/mp4", ".m4a"
	case has(0, "\x1aE\xdf\xa3"):
		return "audio/webm", ".webm"
	}
	return "", ""
}

// classifyChatAttachment decides from the content what a file is and returns
// the bytes to store.
func classifyChatAttachment(name string, raw []byte) (payload []byte, kind, mimeType, ext string, err error) {
	if mimeType, ext = sniffAudio(raw); mimeType != "" {
		if len(raw) > chatAttachmentMaxAudioBytes {
			return nil, "", "", "", errChatAttachmentSize
		}
		return raw, store.WorkspaceChatAttachmentAudio, mimeType, ext, nil
	}
	if len(raw) > attachmentMaxFileBytes {
		return nil, "", "", "", errChatAttachmentSize
	}
	if normalized, imageMIME, imageErr := normalizeAttachmentImage(raw); imageErr == nil {
		if len(normalized) > attachmentMaxFileBytes {
			return nil, "", "", "", errChatAttachmentSize
		}
		ext = ".png"
		if imageMIME == "image/jpeg" {
			ext = ".jpg"
		}
		return normalized, store.WorkspaceChatAttachmentImage, imageMIME, ext, nil
	}
	if bytes.HasPrefix(raw, []byte("%PDF-")) {
		return raw, store.WorkspaceChatAttachmentDocument, "application/pdf", ".pdf", nil
	}
	ext = strings.ToLower(filepath.Ext(name))
	if !allowedRuntimeTextExt[ext] || !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) {
		return nil, "", "", "", errChatAttachmentType
	}
	if len(raw) > runtimeAttachmentMaxTextBytes {
		return nil, "", "", "", errChatAttachmentSize
	}
	return raw, store.WorkspaceChatAttachmentText, "text/plain; charset=utf-8", ext, nil
}

// handleWorkspaceChatAttachments stores a file for a conversation (POST) and
// gives one back or takes one out (GET, DELETE .../attachments/{id}).
func (h *NexusHandler) handleWorkspaceChatAttachments(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat/sessions/{sid}/attachments[/{aid}]
	if len(parts) < 5 || len(parts) > 6 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[4] != "attachments" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	st := h.projectStore(w)
	if st == nil {
		return
	}
	session, err := st.GetWorkspaceChatSession(parts[3])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if session == nil || session.ProjectID != parts[0] {
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}
	switch {
	case len(parts) == 6 && r.Method == http.MethodGet:
		serveChatAttachment(w, r, st, session.ID, parts[5])
	case len(parts) == 6 && r.Method == http.MethodDelete:
		deleteChatAttachment(w, st, session.ID, parts[5])
	case len(parts) == 5 && r.Method == http.MethodPost:
		h.uploadChatAttachment(w, r, st, session.ID)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *NexusHandler) uploadChatAttachment(w http.ResponseWriter, r *http.Request, st *store.Store, sessionID string) {
	r.Body = http.MaxBytesReader(w, r.Body, chatAttachmentMaxRequestBytes)
	// The server's general read timeout is meant for small requests; a phone on
	// a slow network needs longer for an audio file.
	control, deadline := http.NewResponseController(w), time.Now().Add(5*time.Minute)
	_ = control.SetReadDeadline(deadline)
	_ = control.SetWriteDeadline(deadline)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, errChatAttachmentSize.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "invalid multipart upload")
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, chatAttachmentMaxAudioBytes+1))
	if err != nil || len(raw) == 0 {
		writeError(w, http.StatusBadRequest, "file is empty or unreadable")
		return
	}
	payload, kind, mimeType, ext, err := classifyChatAttachment(header.Filename, raw)
	if errors.Is(err, errChatAttachmentSize) {
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id := "att_" + ids.NewULID()
	in := store.WorkspaceChatAttachment{
		ID: id, SessionID: sessionID, Name: strings.ToValidUTF8(sanitizeAttachmentName(header.Filename), ""),
		Kind: kind, MimeType: mimeType, Size: int64(len(payload)), StorageName: id + ext,
	}
	path, err := writeChatAttachment(in, payload)
	if err != nil {
		slog.Error("workspace chat: attachment not stored", "error", err)
		writeError(w, http.StatusInternalServerError, "could not store the file")
		return
	}
	out := chatAttachmentUpload{}
	if kind == store.WorkspaceChatAttachmentAudio {
		heard, name, heardType := payload, in.StorageName, in.MimeType
		if wav := transcriptionAudio(r); wav != nil {
			heard, name, heardType = wav, in.ID+".wav", "audio/wav"
		}
		in.Transcript, in.Transcriber, out.TranscriptError = h.transcribeChatAudio(r.Context(), name, heardType, heard)
	}
	if r.Context().Err() != nil {
		// The person stopped the upload: nothing of it stays behind.
		_ = os.Remove(path)
		return
	}
	saved, err := st.AddWorkspaceChatAttachment(in, chatAttachmentMaxPerSession, chatAttachmentMaxSessionBytes)
	if err != nil {
		_ = os.Remove(path)
		if errors.Is(err, store.ErrWorkspaceChatAttachmentQuota) {
			writeError(w, http.StatusTooManyRequests, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "could not store the file")
		return
	}
	out.WorkspaceChatAttachment = *saved
	writeJSON(w, http.StatusCreated, out)
}

func writeChatAttachment(in store.WorkspaceChatAttachment, payload []byte) (string, error) {
	dir, err := chatAttachmentsDir(in.SessionID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, in.StorageName)
	temporary := path + ".part"
	if err := os.WriteFile(temporary, payload, 0o600); err != nil {
		_ = os.Remove(temporary)
		return "", err
	}
	if err := os.Rename(temporary, path); err != nil {
		_ = os.Remove(temporary)
		return "", err
	}
	return path, nil
}

// transcriptionAudio is the WAV a screen made of the attached audio for the
// engine of this computer, which reads nothing else. It is never stored.
func transcriptionAudio(r *http.Request) []byte {
	file, _, err := r.FormFile("transcription_audio")
	if err != nil {
		return nil
	}
	defer file.Close()
	audio, err := io.ReadAll(io.LimitReader(file, chatAttachmentMaxAudioBytes+1))
	if err != nil || len(audio) == 0 || len(audio) > chatAttachmentMaxAudioBytes {
		return nil
	}
	return audio
}

// transcribeChatAudio uses the voice service the person set up, if any. The
// audio is kept either way.
func (h *NexusHandler) transcribeChatAudio(ctx context.Context, name, mimeType string, audio []byte) (text, transcriber, problem string) {
	if h.voice == nil || !optionalFeatureEnabled(featureVoiceActions) {
		return "", "", ""
	}
	settings, err := h.voice.Settings()
	if err != nil || !settings.Enabled {
		return "", "", ""
	}
	result, err := h.voice.Transcribe(ctx, voice.TranscribeRequest{
		Audio: audio, Filename: name, MIMEType: mimeType, Language: settings.Language,
	})
	if err != nil {
		return "", "", "the audio could not be transcribed"
	}
	return strings.TrimSpace(result.Text), result.Provider, ""
}

func serveChatAttachment(w http.ResponseWriter, r *http.Request, st *store.Store, sessionID, id string) {
	files, err := st.ListWorkspaceChatAttachments(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range files {
		if item.ID != id {
			continue
		}
		dir, err := chatAttachmentsDir(sessionID)
		if err != nil {
			writeError(w, http.StatusNotFound, "attachment not found")
			return
		}
		file, err := os.Open(filepath.Join(dir, item.StorageName)) // #nosec G304 -- server-minted name inside a validated directory.
		if err != nil {
			writeError(w, http.StatusNotFound, "attachment not found")
			return
		}
		defer file.Close()
		w.Header().Set("Content-Type", item.MimeType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("Cache-Control", "private, no-store")
		http.ServeContent(w, r, "", item.CreatedAt, file)
		return
	}
	writeError(w, http.StatusNotFound, "attachment not found")
}

// deleteChatAttachment takes out a file that no message carries.
func deleteChatAttachment(w http.ResponseWriter, st *store.Store, sessionID, id string) {
	removed, err := st.DeleteUnsentWorkspaceChatAttachment(sessionID, id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "attachment not found")
		return
	case errors.Is(err, store.ErrWorkspaceChatAttachmentSent):
		writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not remove the file")
		return
	}
	if dir, err := chatAttachmentsDir(sessionID); err == nil {
		if err := os.Remove(filepath.Join(dir, removed.StorageName)); err != nil && !errors.Is(err, os.ErrNotExist) {
			// Without a row the periodic sweep removes the file later.
			slog.Warn("workspace chat: attachment file not removed", "error", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// chatTurnFiles are the files of one message, ready to be recorded with it and
// handed to the agent.
type chatTurnFiles struct {
	payloadJSON string
	files       []nexus.SingleTurnAttachment
	dir         string
	// folder is what a consultation reads; empty means the project.
	folder string
}

// resolveChatTurnFiles checks that every id belongs to this conversation and
// that its bytes are still there. A message never goes out with fewer files
// than the person sees attached to it.
func resolveChatTurnFiles(st *store.Store, sessionID string, wanted []string) (chatTurnFiles, error) {
	if len(wanted) > chatAttachmentMaxPerMessage {
		return chatTurnFiles{}, fmt.Errorf("at most %d files per message", chatAttachmentMaxPerMessage)
	}
	stored, err := st.ListWorkspaceChatAttachments(sessionID)
	if err != nil {
		return chatTurnFiles{}, err
	}
	dir, err := chatAttachmentsDir(sessionID)
	if err != nil {
		return chatTurnFiles{}, err
	}
	out := chatTurnFiles{}
	if len(stored) > 0 {
		out.dir = dir
	}
	byID := make(map[string]store.WorkspaceChatAttachment, len(stored))
	for _, item := range stored {
		byID[item.ID] = item
	}
	listed := make([]store.WorkspaceChatAttachment, 0, len(wanted))
	seen := map[string]bool{}
	for _, id := range wanted {
		if seen[id] {
			continue
		}
		seen[id] = true
		item, ok := byID[id]
		if !ok {
			return chatTurnFiles{}, errors.New("an attached file is not part of this conversation")
		}
		file := chatTurnFile(dir, item)
		if _, err := os.Stat(file.Path); err != nil {
			return chatTurnFiles{}, fmt.Errorf("the attached file %q is no longer available", item.Name)
		}
		out.files = append(out.files, file)
		listed = append(listed, item)
	}
	if len(listed) > 0 {
		out.payloadJSON = mustJSON(map[string]any{"attachments": listed})
	}
	return out, nil
}

func chatTurnFile(dir string, item store.WorkspaceChatAttachment) nexus.SingleTurnAttachment {
	return nexus.SingleTurnAttachment{
		Name: item.Name, Kind: item.Kind, Path: filepath.Join(dir, item.StorageName),
		Transcript: item.Transcript, Transcriber: item.Transcriber,
	}
}

// chatTurnHistoryText is what a later message knows about an earlier one: its
// words and the files that came with it.
func chatTurnHistoryText(turn store.WorkspaceChatTurn, byID map[string]store.WorkspaceChatAttachment) string {
	if turn.PayloadJSON == "" || len(byID) == 0 {
		return turn.Content
	}
	var payload struct {
		Attachments []struct {
			ID string `json:"id"`
		} `json:"attachments"`
	}
	if json.Unmarshal([]byte(turn.PayloadJSON), &payload) != nil {
		return turn.Content
	}
	dir, err := chatAttachmentsDir(turn.SessionID)
	if err != nil {
		return turn.Content
	}
	var files []nexus.SingleTurnAttachment
	for _, item := range payload.Attachments {
		if stored, ok := byID[item.ID]; ok {
			files = append(files, chatTurnFile(dir, stored))
		}
	}
	return nexus.RenderHistoryMessage(turn.Content, files)
}

// sweepChatAttachments removes the files of conversations that no longer
// exist, however they were removed. A failed read never deletes anything.
func sweepChatAttachments(st *store.Store) {
	base, err := chatAttachmentsDir("")
	if err != nil {
		return
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() || !validAttachmentScope(entry.Name()) {
			continue
		}
		exists, err := st.WorkspaceChatSessionExists(entry.Name())
		if err != nil {
			return
		}
		dir := filepath.Join(base, entry.Name())
		if !exists {
			_ = os.RemoveAll(dir)
			continue
		}
		removeUnrecordedChatFiles(st, entry.Name(), dir)
	}
}

func removeUnrecordedChatFiles(st *store.Store, sessionID, dir string) {
	stored, err := st.ListWorkspaceChatAttachments(sessionID)
	if err != nil {
		return
	}
	known := make(map[string]bool, len(stored))
	for _, item := range stored {
		known[item.StorageName] = true
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, file := range files {
		info, err := file.Info()
		if err != nil || known[file.Name()] || time.Since(info.ModTime()) < chatAttachmentOrphanAge {
			continue
		}
		_ = os.Remove(filepath.Join(dir, file.Name()))
	}
}
