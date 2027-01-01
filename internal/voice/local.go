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

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
)

// LocalProviderID marks a transcription made on this computer.
const LocalProviderID = "local"

const (
	LocalAbsent      = "absent"
	LocalDownloading = "downloading"
	LocalReady       = "ready"
	LocalFailed      = "failed"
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
	failure string
	process *exec.Cmd
	exited  chan struct{}
	address string
	idle    *time.Timer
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
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return path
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

// Ready says that the model was installed. Its hash was checked when it arrived.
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
	if e.cancel != nil || e.Ready() {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel, e.failure = cancel, ""
	e.downloaded.Store(0)
	go func() {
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
	if e.cancel != nil {
		e.cancel()
	}
	e.failure = ""
	e.mu.Unlock()
	e.Close()
	path, err := e.modelPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Close stops the program, if it is running.
func (e *LocalEngine) Close() {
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
	address, err := e.start(ctx)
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
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address+"/inference", &body)
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	response, err := loopback.Do(request)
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

// The engine is on this computer: a proxy set for the web must not see the audio.
var loopback = &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{Proxy: nil}}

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
		e.Close()
	})
}

func (e *LocalEngine) start(ctx context.Context) (string, error) {
	e.mu.Lock()
	if e.idle != nil {
		e.idle.Stop()
	}
	if e.process != nil {
		select {
		case <-e.exited:
			e.process = nil
		default:
			address := e.address
			e.mu.Unlock()
			return address, nil
		}
	}
	e.mu.Unlock()

	binary := e.Binary()
	if binary == "" {
		return "", errors.New("the local transcription program is missing")
	}
	model, err := e.modelPath()
	if err != nil {
		return "", err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	command := exec.Command(binary, "-m", model, "--host", "127.0.0.1", "--port", strconv.Itoa(port), // #nosec G204 -- the program shipped with Nexus.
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
		close(exited)
	}()
	if err := <-started; err != nil {
		return "", fmt.Errorf("the local engine did not start: %w", err)
	}
	address := "http://127.0.0.1:" + strconv.Itoa(port)
	e.mu.Lock()
	e.process, e.exited, e.address = command, exited, address
	e.mu.Unlock()
	if err := waitListening(ctx, address, exited); err != nil {
		e.Close()
		return "", err
	}
	return address, nil
}

// waitListening returns once the model is loaded and the program answers.
func waitListening(ctx context.Context, address string, exited <-chan struct{}) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/", nil)
		if err != nil {
			return err
		}
		if response, err := loopback.Do(request); err == nil {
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
	if len(input.Audio) < 12 || string(input.Audio[:4]) != "RIFF" || string(input.Audio[8:12]) != "WAVE" {
		return refused(StatusInvalidRequest, "transcription on this computer reads WAV audio")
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
