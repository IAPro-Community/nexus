package web

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
)

const (
	runtimeAttachmentMaxRequestBytes = 12 << 20
	runtimeAttachmentMaxTextBytes    = 2 << 20
	runtimeAttachmentMaxPerRuntime   = 20
	runtimeAttachmentMaxTotalBytes   = 25 << 20
)

var (
	runtimeAttachmentLocksMu sync.Mutex
	runtimeAttachmentLocks   = map[string]*sync.Mutex{}
)

func lockRuntimeAttachments(runtimeID string) func() {
	runtimeAttachmentLocksMu.Lock()
	mu, ok := runtimeAttachmentLocks[runtimeID]
	if !ok {
		mu = &sync.Mutex{}
		runtimeAttachmentLocks[runtimeID] = mu
	}
	runtimeAttachmentLocksMu.Unlock()
	mu.Lock()
	return mu.Unlock
}

var allowedRuntimeTextExt = map[string]bool{
	".txt":   true,
	".md":    true,
	".log":   true,
	".json":  true,
	".csv":   true,
	".yaml":  true,
	".yml":   true,
	".diff":  true,
	".patch": true,
	".ts":    true,
	".tsx":   true,
	".js":    true,
	".go":    true,
	".py":    true,
	".sh":    true,
	".css":   true,
	".scss":  true,
	".html":  true,
	".xml":   true,
	".toml":  true,
	".sql":   true,
}

// RuntimeAttachmentView describes a validated file saved on the host so a
// mobile user can reference it inside a CLI prompt (for example @<path>).
type RuntimeAttachmentView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size_bytes"`
	Kind     string `json:"kind"` // "image" | "text"
}

func (h *APIHandler) handleRuntimeAttachment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/runtimes/"), "/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "attachments" {
		writeError(w, http.StatusNotFound, "invalid runtime attachment path")
		return
	}
	runtimeID := parts[0]
	if !validAttachmentScope(runtimeID) {
		writeError(w, http.StatusNotFound, "runtime not found")
		return
	}
	if _, err := h.runtimes.Get(r.Context(), runtimeID); err != nil {
		writeError(w, http.StatusNotFound, "runtime not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, runtimeAttachmentMaxRequestBytes)
	if err := r.ParseMultipartForm(runtimeAttachmentMaxRequestBytes); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid multipart upload")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, attachmentMaxFileBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "unreadable upload")
		return
	}
	if len(raw) == 0 {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	if len(raw) > attachmentMaxFileBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "file too large")
		return
	}

	var (
		payload  []byte
		mimeType string
		ext      string
		kind     string
	)
	if normalized, imgMIME, imgErr := normalizeAttachmentImage(raw); imgErr == nil {
		if len(normalized) > attachmentMaxFileBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "file too large")
			return
		}
		payload = normalized
		mimeType = imgMIME
		kind = "image"
		ext = ".png"
		if imgMIME == "image/jpeg" {
			ext = ".jpg"
		}
	} else {
		candidateExt := strings.ToLower(filepath.Ext(header.Filename))
		if !allowedRuntimeTextExt[candidateExt] {
			writeError(w, http.StatusBadRequest, "only PNG, JPEG, WEBP images or UTF-8 text/code files are allowed")
			return
		}
		if len(raw) > runtimeAttachmentMaxTextBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "text file too large")
			return
		}
		if !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) {
			writeError(w, http.StatusBadRequest, "only PNG, JPEG, WEBP images or UTF-8 text/code files are allowed")
			return
		}
		payload = raw
		mimeType = "text/plain; charset=utf-8"
		ext = candidateExt
		kind = "text"
	}

	dataDir, err := coreconfig.DataDir()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	dir := filepath.Join(dataDir, "terminal-attachments", runtimeID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	unlock := lockRuntimeAttachments(runtimeID)
	defer unlock()

	entries, err := os.ReadDir(dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var (
		count int
		total int64
	)
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".part") {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		count++
		total += info.Size()
	}
	if count >= runtimeAttachmentMaxPerRuntime || total+int64(len(payload)) > runtimeAttachmentMaxTotalBytes {
		writeError(w, http.StatusTooManyRequests, "attachment quota for this runtime is exhausted")
		return
	}

	id := "att_" + ids.NewULID()
	finalPath, err := filepath.Abs(filepath.Join(dir, id+ext))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	tmpPath := finalPath + ".part"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := out.Write(payload); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpPath)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, RuntimeAttachmentView{
		ID:       id,
		Name:     sanitizeAttachmentName(header.Filename),
		Path:     finalPath,
		MimeType: mimeType,
		Size:     int64(len(payload)),
		Kind:     kind,
	})
}
