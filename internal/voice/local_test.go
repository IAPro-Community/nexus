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
	"path/filepath"
	"runtime"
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
	flags.Int("port", 0, "")
	flags.Int("t", 1, "")
	_ = flags.Parse(os.Args[1:])
	// Only a socket of this computer's file system will do: never a network port.
	if _, err := os.Stat(*model); err != nil || !strings.HasSuffix(*host, ".sock") {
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
		if strings.Contains(string(data), "SEGMENTS") {
			_, _ = io.WriteString(w, `{"text":" first part.\n second part.\n third.\n"}`)
			return
		}
		fmt.Fprintf(w, `{"text":" %s heard %d bytes in %s "}`, "local", len(data), r.FormValue("language"))
	})
	listener, err := net.Listen("unix", *host)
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
	engine.stop()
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

func heard(t *testing.T, engine *LocalEngine) (*Service, func(string) (string, error)) {
	t.Helper()
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("GROQ_API_KEY", "cloud-key")
	service := NewServiceWith(NewStore(), &http.Client{Transport: roundTripFunc(
		func(*http.Request) (*http.Response, error) {
			t.Error("audio left the computer")
			return nil, errors.New("offline")
		})})
	service.UseLocal(engine)
	if _, err := service.UpdateSettings(SettingsUpdate{Enabled: true, Language: "pt", MaxCaptureSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	return service, func(body string) (string, error) {
		result, err := service.Transcribe(context.Background(), TranscribeRequest{Audio: wav(body)})
		return result.Text, err
	}
}

// The engine answers one line for each stretch of speech; a terminal takes one.
func TestTranscriptionIsOneLine(t *testing.T) {
	engine := testEngine(t, fakeModel)
	_, say := heard(t, engine)
	install(t, engine)
	text, err := say("SEGMENTS")
	if err != nil || text != "first part. second part. third." {
		t.Fatalf("text %q, err %v", text, err)
	}
}

func TestLocalEngineListensInAPrivateFolder(t *testing.T) {
	engine := testEngine(t, fakeModel)
	install(t, engine)
	if _, err := engine.Transcribe(context.Background(), wav("abc"), "pt"); err != nil {
		t.Fatal(err)
	}
	engine.mu.Lock()
	folder := engine.folder
	engine.mu.Unlock()
	info, err := os.Stat(folder)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("other accounts can reach the engine: %v", info.Mode())
	}
	engine.Close()
	if _, err := os.Stat(folder); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the socket folder stayed behind: %v", err)
	}
}

func TestClosedEngineStaysClosed(t *testing.T) {
	engine := testEngine(t, fakeModel)
	install(t, engine)
	engine.Close()
	if _, err := engine.Transcribe(context.Background(), wav("abc"), "pt"); err == nil {
		t.Fatal("started again after Nexus closed it")
	}
}

func TestDamagedModelNeverFallsBackToTheCloud(t *testing.T) {
	engine := testEngine(t, fakeModel)
	_, say := heard(t, engine)
	dir, _ := engine.Dir()
	if err := os.WriteFile(filepath.Join(dir, "model.bin"), []byte("cut"), 0o600); err != nil {
		t.Fatal(err)
	}
	if view := engine.View(); view.State != LocalDamaged {
		t.Fatalf("view: %+v", view)
	}
	if _, err := say("abc"); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Fatalf("err: %v", err)
	}
	if view := install(t, engine); view.State != LocalReady {
		t.Fatalf("downloading again did not repair it: %+v", view)
	}
}

func TestInstallClearsWhatAnInterruptedDownloadLeft(t *testing.T) {
	engine := testEngine(t, fakeModel)
	dir, _ := engine.Dir()
	left := filepath.Join(dir, "model-123.part")
	if err := os.WriteFile(left, []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	install(t, engine)
	if _, err := os.Stat(left); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial file kept: %v", err)
	}
}

// Removing while it downloads leaves nothing, not even a moment later.
func TestRemoveWaitsForTheDownload(t *testing.T) {
	engine := testEngine(t, fakeModel)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, fakeModel[:4])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer slow.Close()
	engine.Model.URL = slow.URL
	if err := engine.Install(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := engine.Remove(); err != nil {
		t.Fatal(err)
	}
	dir, _ := engine.Dir()
	if left, _ := os.ReadDir(dir); len(left) != 0 || engine.View().State != LocalAbsent {
		t.Fatalf("left: %v, view: %+v", left, engine.View())
	}
}

func TestNoEngineOnAProcessorThatCannotRunIt(t *testing.T) {
	t.Setenv("NEXUS_WHISPER_BIN", os.Args[0])
	defer func(keep func() bool) { processorCanRunIt = keep }(processorCanRunIt)
	processorCanRunIt = func() bool { return false }
	if path := shippedEngine(); path != "" {
		t.Fatalf("offered %q", path)
	}
	processorCanRunIt = func() bool { return true }
	if shippedEngine() == "" {
		t.Fatal("not offered where it runs")
	}
}
