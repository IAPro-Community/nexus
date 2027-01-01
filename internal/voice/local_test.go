package voice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// The test binary plays the part of the transcription engine.
func TestMain(m *testing.M) {
	if os.Getenv("NEXUS_FAKE_WHISPER") != "" {
		fakeWhisper()
		return
	}
	os.Exit(m.Run())
}

func fakeWhisper() {
	flags := flag.NewFlagSet("whisper", flag.ExitOnError)
	model := flags.String("m", "", "")
	host := flags.String("host", "", "")
	port := flags.Int("port", 0, "")
	flags.Int("t", 1, "")
	_ = flags.Parse(os.Args[1:])
	if _, err := os.Stat(*model); err != nil || *host != "127.0.0.1" {
		os.Exit(3)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {})
	mux.HandleFunc("/inference", func(w http.ResponseWriter, r *http.Request) {
		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "no file", http.StatusBadRequest)
			return
		}
		data, _ := io.ReadAll(file)
		fmt.Fprintf(w, `{"text":" %s heard %d bytes in %s "}`, "local", len(data), r.FormValue("language"))
	})
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", *host, *port))
	if err != nil {
		os.Exit(4)
	}
	_ = http.Serve(listener, mux) // #nosec G114 -- test helper.
}

const fakeModel = "model bytes"

func testEngine(t *testing.T, served string) *LocalEngine {
	t.Helper()
	t.Setenv("NEXUS_FAKE_WHISPER", "1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, served)
	}))
	t.Cleanup(server.Close)
	sum := sha256.Sum256([]byte(fakeModel))
	dir := t.TempDir()
	engine := &LocalEngine{
		Binary: func() string { return os.Args[0] },
		Dir:    func() (string, error) { return dir, nil },
		Model: LocalModel{
			Name:   "model.bin",
			URL:    server.URL,
			SHA256: hex.EncodeToString(sum[:]),
			Bytes:  int64(len(fakeModel)),
		},
	}
	t.Cleanup(engine.Close)
	return engine
}

func install(t *testing.T, engine *LocalEngine) LocalView {
	t.Helper()
	if err := engine.Install(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for engine.View().State == LocalDownloading {
		if time.Now().After(deadline) {
			t.Fatal("download did not finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
	return engine.View()
}

func wav(body string) []byte {
	return []byte("RIFF\x00\x00\x00\x00WAVE" + body)
}

func TestLocalEngineInstallsOnlyTheHashedModel(t *testing.T) {
	good := testEngine(t, fakeModel)
	if view := good.View(); view.State != LocalAbsent || !view.Available {
		t.Fatalf("view before install: %+v", view)
	}
	if view := install(t, good); view.State != LocalReady || view.Error != "" {
		t.Fatalf("view after install: %+v", view)
	}

	tampered := testEngine(t, "other bytes")
	view := install(t, tampered)
	if view.State != LocalFailed || view.Error == "" || tampered.Ready() {
		t.Fatalf("a model with another hash was accepted: %+v", view)
	}
	dir, _ := tampered.Dir()
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("rejected download left files behind: %v", left)
	}
}

func TestLocalEngineNeedsItsProgram(t *testing.T) {
	engine := testEngine(t, fakeModel)
	engine.Binary = func() string { return "" }
	if view := engine.View(); view.Available {
		t.Fatal("available without a program")
	}
	if err := engine.Install(); err == nil {
		t.Fatal("downloaded a model nothing can use")
	}
}

func TestTranscriptionStaysOnTheComputer(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("GROQ_API_KEY", "cloud-key")
	sent := 0
	cloud := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		sent++
		return nil, errors.New("offline")
	})}
	service := NewServiceWith(NewStore(), cloud)
	engine := testEngine(t, fakeModel)
	service.UseLocal(engine)
	if _, err := service.UpdateSettings(SettingsUpdate{Enabled: true, Language: "pt", MaxCaptureSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	install(t, engine)

	result, err := service.Transcribe(context.Background(), TranscribeRequest{Audio: wav("abc")})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderID != LocalProviderID || result.Text != "local heard 15 bytes in pt" {
		t.Fatalf("result: %+v", result)
	}

	// What the local engine cannot read is refused, never handed to a service.
	if _, err := service.Transcribe(context.Background(), TranscribeRequest{Audio: []byte("webm")}); err == nil {
		t.Fatal("unreadable audio was accepted")
	}
	engine.Close()
	engine.Binary = func() string { return os.Args[0] + "-missing" }
	if _, err := service.Transcribe(context.Background(), TranscribeRequest{Audio: wav("abc")}); err == nil {
		t.Fatal("a broken engine reported success")
	}
	if sent != 0 {
		t.Fatalf("audio left the computer %d times", sent)
	}

	// Removing the model is how the cloud comes back.
	engine.Binary = func() string { return os.Args[0] }
	if err := engine.Remove(); err != nil {
		t.Fatal(err)
	}
	_, err = service.Transcribe(context.Background(), TranscribeRequest{Audio: wav("abc")})
	if err == nil || sent == 0 || !strings.Contains(err.Error(), "providers") {
		t.Fatalf("cloud was not used again: sent=%d err=%v", sent, err)
	}
}
