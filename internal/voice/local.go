package voice

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/cpu"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
)

// LocalProviderID marks a transcription made on this computer.
const LocalProviderID = "local"

const (
	LocalAbsent      = "absent"
	LocalDownloading = "downloading"
	LocalReady       = "ready"
	LocalFailed      = "failed"
	// LocalDamaged is a model file that is there and is not the expected one.
	LocalDamaged = "damaged"
)

// LocalModel is a model file fixed by version, size and hash.
type LocalModel struct {
	Name   string
	URL    string
	SHA256 string
	Bytes  int64
}

// Measured before being offered: 6.9% of words wrong in Brazilian Portuguese,
// about 750 MB of memory while in use.
var smallModel = LocalModel{
	Name:   "ggml-small.bin",
	URL:    "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-small.bin",
	SHA256: "1be3a9b2063867b937e64e2ec7483364a79917e157fa98c5d94b5c1fffea987b",
	Bytes:  487601967,
}

// LocalView is what the screen knows about transcription on this computer.
type LocalView struct {
	// Available says that this installation carries the transcription program.
	Available       bool   `json:"available"`
	State           string `json:"state"`
	ModelBytes      int64  `json:"model_bytes"`
	DownloadedBytes int64  `json:"downloaded_bytes"`
	Error           string `json:"error,omitempty"`
}

// LocalEngine downloads the model on request and runs whisper-server on the
// loopback interface only while it is being used.
type LocalEngine struct {
	Binary    func() string
	Dir       func() (string, error)
	Model     LocalModel
	Client    *http.Client
	IdleAfter time.Duration

	downloaded atomic.Int64
	busy       sync.Mutex // one transcription at a time

	mu      sync.Mutex
	cancel  context.CancelFunc // of the download in progress
	done    chan struct{}      // closed when that download is over
	failure string
	process *exec.Cmd
	exited  chan struct{}
	folder  string // private folder of the socket
	client  *http.Client
	idle    *time.Timer
	closed  bool
}

// NewLocalEngine uses the program shipped beside Nexus and the fixed model.
func NewLocalEngine() *LocalEngine {
	return &LocalEngine{Binary: shippedEngine, Dir: localDir, Model: smallModel}
}

func shippedEngine() string {
	path := os.Getenv("NEXUS_WHISPER_BIN")
	if path == "" {
		self, err := os.Executable()
		if err != nil {
			return ""
		}
		name := "nexus-whisper"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		path = filepath.Join(filepath.Dir(self), name)
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || !processorCanRunIt() {
		return ""
	}
	return path
}

// The shipped program is built for AVX2 (scripts/build-whisper.sh).
var processorCanRunIt = func() bool {
	return runtime.GOARCH != "amd64" || (cpu.X86.HasAVX2 && cpu.X86.HasFMA && cpu.X86.HasBMI2)
}

func localDir() (string, error) {
	dir, err := coreconfig.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "voice"), nil
}

func (e *LocalEngine) modelPath() (string, error) {
	dir, err := e.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, e.Model.Name), nil
}

// Installed says that a model file is there. From then on audio stays here,
// even if the file turns out to be damaged.
func (e *LocalEngine) Installed() bool {
	path, err := e.modelPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// Ready says that the model is whole. Its hash was checked when it arrived.
func (e *LocalEngine) Ready() bool {
	path, err := e.modelPath()
	if err != nil {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Size() == e.Model.Bytes
}

func (e *LocalEngine) View() LocalView {
	view := LocalView{Available: e.Binary() != "", State: LocalAbsent, ModelBytes: e.Model.Bytes}
	e.mu.Lock()
	downloading, failure := e.cancel != nil, e.failure
	e.mu.Unlock()
	switch {
	case downloading:
		view.State, view.DownloadedBytes = LocalDownloading, e.downloaded.Load()
	case e.Ready():
		view.State, view.DownloadedBytes = LocalReady, e.Model.Bytes
	case e.Installed():
		view.State, view.Error = LocalDamaged, failure
	case failure != "":
		view.State, view.Error = LocalFailed, failure
	}
	return view
}

// Install starts the download and returns; View follows it.
func (e *LocalEngine) Install() error {
	if e.Binary() == "" {
		return errors.New("this installation does not carry the local transcription program")
	}
	path, err := e.modelPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.cancel != nil || e.Ready() {
		return nil
	}
	// What a download left when Nexus stopped in the middle of it.
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "model-*.part"))
	for _, part := range left {
		_ = os.Remove(part)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.cancel, e.done, e.failure = cancel, done, ""
	e.downloaded.Store(0)
	go func() {
		defer close(done)
		err := e.download(ctx, path)
		e.mu.Lock()
		defer e.mu.Unlock()
		defer cancel()
		e.cancel = nil
		if err != nil && ctx.Err() == nil {
			e.failure = err.Error()
		}
	}()
	return nil
}

type counter struct{ total *atomic.Int64 }

func (c counter) Write(p []byte) (int, error) {
	c.total.Add(int64(len(p)))
	return len(p), nil
}

func (e *LocalEngine) download(ctx context.Context, path string) (err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, e.Model.URL, nil)
	if err != nil {
		return err
	}
	client := e.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned HTTP %d", response.StatusCode)
	}
	file, err := os.CreateTemp(filepath.Dir(path), "model-*.part")
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name()) // gone already when it was renamed into place
	}()
	sum := sha256.New()
	body := io.LimitReader(response.Body, e.Model.Bytes+1)
	if _, err := io.Copy(io.MultiWriter(file, sum, counter{&e.downloaded}), body); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	if !strings.EqualFold(hex.EncodeToString(sum.Sum(nil)), e.Model.SHA256) {
		return errors.New("the downloaded model does not match the expected file")
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// Remove cancels a download, stops the program and deletes the model.
func (e *LocalEngine) Remove() error {
	e.mu.Lock()
	cancel, done := e.cancel, e.done
	e.failure = ""
	e.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	e.stop() // ends a transcription in progress
	e.busy.Lock()
	defer e.busy.Unlock()
	e.stop() // and one that started meanwhile
	path, err := e.modelPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Close stops the program for good: Nexus is shutting down.
func (e *LocalEngine) Close() {
	e.mu.Lock()
	e.closed = true
	if e.cancel != nil {
		e.cancel()
	}
	e.mu.Unlock()
	e.stop()
}

// stop ends the program, if it is running.
func (e *LocalEngine) stop() {
	e.mu.Lock()
	process, exited := e.process, e.exited
	e.process = nil
	if e.idle != nil {
		e.idle.Stop()
		e.idle = nil
	}
	e.mu.Unlock()
	if process == nil || process.Process == nil {
		return
	}
	_ = process.Process.Kill()
	<-exited
}

// Transcribe reads one WAV recording.
func (e *LocalEngine) Transcribe(ctx context.Context, audio []byte, language string) (string, error) {
	e.busy.Lock()
	defer e.busy.Unlock()
	client, err := e.start(ctx)
	if err != nil {
		return "", err
	}
	defer e.rest()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audio); err != nil {
		return "", err
	}
	if language == "" {
		language = "auto"
	}
	_ = form.WriteField("language", language)
	_ = form.WriteField("response_format", "json")
	if err := form.Close(); err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, engineURL+"/inference", &body)
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	var answer struct {
		Text  string `json:"text"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&answer); err != nil {
		return "", fmt.Errorf("the local engine gave no readable answer: %w", err)
	}
	if response.StatusCode != http.StatusOK || answer.Error != "" {
		return "", fmt.Errorf("the local engine refused the audio (HTTP %d)", response.StatusCode)
	}
	return strings.TrimSpace(answer.Text), nil
}

// The name in the address means nothing: every request goes to the socket.
const engineURL = "http://engine"

// socketClient talks to the engine through its socket, with no proxy in the way.
func socketClient(socket string) *http.Client {
	return &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}}
}

// socketFolder is created for this person alone, so that no other account of the
// computer can stand in for the engine or give it orders. A socket path has
// little room, hence the short places.
func socketFolder() (string, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" || len(base) > 60 {
		base = os.TempDir()
	}
	if len(base) > 60 {
		base = "/tmp"
	}
	return os.MkdirTemp(base, "nexus-voice-")
}

// rest stops the program after a while without use, to give the memory back.
func (e *LocalEngine) rest() {
	after := e.IdleAfter
	if after <= 0 {
		after = 5 * time.Minute
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.idle != nil {
		e.idle.Stop()
	}
	e.idle = time.AfterFunc(after, func() {
		if !e.busy.TryLock() {
			return
		}
		defer e.busy.Unlock()
		e.stop()
	})
}

var errEngineClosed = errors.New("the local engine was closed")

func (e *LocalEngine) start(ctx context.Context) (*http.Client, error) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil, errEngineClosed
	}
	if e.idle != nil {
		e.idle.Stop()
	}
	if e.process != nil {
		select {
		case <-e.exited:
			e.process = nil
		default:
			client := e.client
			e.mu.Unlock()
			return client, nil
		}
	}
	e.mu.Unlock()

	binary := e.Binary()
	if binary == "" {
		return nil, errors.New("the local transcription program is missing")
	}
	model, err := e.modelPath()
	if err != nil {
		return nil, err
	}
	folder, err := socketFolder()
	if err != nil {
		return nil, err
	}
	socket := filepath.Join(folder, "engine.sock")
	command := exec.Command(binary, "-m", model, "--host", socket, // #nosec G204 -- the program shipped with Nexus.
		"-t", strconv.Itoa(min(4, runtime.NumCPU())))
	dieWithNexus(command)
	started, exited := make(chan error, 1), make(chan struct{})
	go func() {
		// The kernel ties the program's life to the thread that started it.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		err := command.Start()
		started <- err
		if err == nil {
			_ = command.Wait()
		}
		_ = os.RemoveAll(folder)
		close(exited)
	}()
	if err := <-started; err != nil {
		<-exited
		return nil, fmt.Errorf("the local engine did not start: %w", err)
	}
	client := socketClient(socket)
	e.mu.Lock()
	e.process, e.exited, e.folder, e.client = command, exited, folder, client
	closed := e.closed
	e.mu.Unlock()
	if closed { // closed while the program was starting
		e.stop()
		return nil, errEngineClosed
	}
	if err := waitListening(ctx, client, exited); err != nil {
		e.stop()
		return nil, err
	}
	return client, nil
}

// waitListening returns once the model is loaded and the program answers.
func waitListening(ctx context.Context, client *http.Client, exited <-chan struct{}) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, engineURL+"/", nil)
		if err != nil {
			return err
		}
		if response, err := client.Do(request); err == nil {
			_ = response.Body.Close()
			return nil
		}
		select {
		case <-exited:
			return errors.New("the local engine stopped while starting")
		case <-ctx.Done():
			return errors.New("the local engine did not answer in time")
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (s *Service) transcribeLocal(ctx context.Context, input TranscribeRequest) (TranscribeResult, error) {
	refused := func(status, message string) (TranscribeResult, error) {
		return TranscribeResult{}, &TranscriptionError{Message: message, Attempts: []ProviderAttempt{
			{ProviderID: LocalProviderID, Provider: LocalProviderID, Status: status, Message: message},
		}}
	}
	if !s.local.Ready() {
		return refused(StatusInvalidRequest, "the installed model is damaged: remove it or download it again")
	}
	if len(input.Audio) < 12 || string(input.Audio[:4]) != "RIFF" || string(input.Audio[8:12]) != "WAVE" {
		return refused(StatusInvalidRequest, "transcription on this computer reads WAV audio of up to 13 minutes")
	}
	text, err := s.local.Transcribe(ctx, input.Audio, input.Language)
	if err != nil {
		return refused(StatusTemporarilyUnavailable, err.Error())
	}
	return TranscribeResult{
		Text:       text,
		ProviderID: LocalProviderID,
		Provider:   LocalProviderID,
		Model:      s.local.Model.Name,
		Attempts: []ProviderAttempt{
			{ProviderID: LocalProviderID, Provider: LocalProviderID, Status: StatusSuccess},
		},
		DurationMS: input.DurationMS,
	}, nil
}
