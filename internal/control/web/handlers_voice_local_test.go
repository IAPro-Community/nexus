package web

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/voice"
)

// Reading never installs or removes anything.
func TestVoiceLocalChangesOnlyOnWrites(t *testing.T) {
	engine := &voice.LocalEngine{
		Binary: func() string { return "" },
		Dir:    func() (string, error) { return t.TempDir(), nil },
		Model:  voice.LocalModel{Name: "m.bin", Bytes: 1},
	}
	service := voice.NewServiceWith(voice.NewStore(), nil)
	service.UseLocal(engine)
	h := &NexusHandler{voice: service}
	for method, want := range map[string]int{
		http.MethodGet:    http.StatusMethodNotAllowed,
		http.MethodPost:   http.StatusConflict, // no program in this installation
		http.MethodDelete: http.StatusOK,
	} {
		response := httptest.NewRecorder()
		h.handleVoiceLocal(response, httptest.NewRequest(method, "/api/v1/voice/local", nil))
		if response.Code != want {
			t.Errorf("%s: status=%d want=%d body=%s", method, response.Code, want, response.Body)
		}
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The conversation keeps the file the person attached. The WAV that a screen
// made for the engine of this computer is only read, never kept.
func TestAttachedAudioIsKeptAsSentAndReadFromTheWAV(t *testing.T) {
	t.Setenv("NEXUS_FEATURE_VOICE_ACTIONS", "true")
	t.Setenv("GROQ_API_KEY", "test-key")
	client, srv, csrf, project := workspaceChatTestEnv(t)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	var read []byte
	*srv.voice = *voice.NewServiceWith(voice.NewStore(), &http.Client{Transport: transportFunc(
		func(r *http.Request) (*http.Response, error) {
			file, _, err := r.FormFile("file")
			if err != nil {
				return nil, err
			}
			read, _ = io.ReadAll(file)
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
				Body: io.NopCloser(strings.NewReader(`{"text":"bom dia"}`))}, nil
		})})
	if _, err := srv.voice.UpdateSettings(voice.SettingsUpdate{Enabled: true, Language: "pt", MaxCaptureSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	base := srv.URL()
	session := newChatThread(t, client, base, csrf, project.ID, "Áudio")
	url := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/attachments"

	original := append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"), make([]byte, 64)...)
	wav := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 48)...)
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", "reuniao.mp3")
	_, _ = part.Write(original)
	part, _ = form.CreateFormFile("transcription_audio", "reuniao.wav")
	_, _ = part.Write(wav)
	_ = form.Close()
	request, _ := http.NewRequest(http.MethodPost, url, &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var saved chatAttachmentUpload
	if err := json.NewDecoder(response.Body).Decode(&saved); err != nil || response.StatusCode != http.StatusCreated {
		t.Fatalf("upload: %d %v", response.StatusCode, err)
	}
	if !bytes.Equal(read, wav) {
		t.Fatalf("the transcriber read %d bytes, not the WAV (%+v)", len(read), saved)
	}
	if saved.Name != "reuniao.mp3" || saved.Size != int64(len(original)) || saved.Transcript != "bom dia" {
		t.Fatalf("saved: %+v", saved)
	}
}

// A long recording from a phone on a slow network takes longer than the time
// the server gives an ordinary request.
func TestVoiceUploadOutlivesTheGeneralReadTimeout(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	h := &NexusHandler{voice: voice.NewServiceWith(voice.NewStore(), nil)}
	server := httptest.NewUnstartedServer(http.HandlerFunc(h.handleVoiceTranscribe))
	server.Config.ReadTimeout = 200 * time.Millisecond
	server.Start()
	defer server.Close()

	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	go func() {
		part, _ := form.CreateFormFile("audio", "a.wav")
		_, _ = part.Write([]byte("RIFF\x00\x00\x00\x00WAVE"))
		time.Sleep(600 * time.Millisecond)
		_, _ = part.Write(make([]byte, 64))
		_ = writer.CloseWithError(form.Close())
	}()
	response, err := http.Post(server.URL, form.FormDataContentType(), reader)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	text, _ := io.ReadAll(response.Body)
	// Voice is off in this test: reaching that answer means the audio arrived.
	if !strings.Contains(string(text), "disabled") {
		t.Fatalf("status %d: %s", response.StatusCode, text)
	}
}
