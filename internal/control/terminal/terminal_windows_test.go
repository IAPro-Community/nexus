//go:build windows

package terminal

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// unsetenv unsets an environment variable and registers a cleanup to restore
// its original value after the test. t.Setenv("VAR", "") sets the variable to
// an empty string, which is semantically different from unsetting it.
func unsetenv(t *testing.T, key string) {
	t.Helper()
	original, hadValue := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("failed to unset %s: %v", key, err)
	}
	t.Cleanup(func() {
		if hadValue {
			_ = os.Setenv(key, original)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

// TestWindowsBackendInterruptWritesETXToProviderInput verifies Ctrl+C over pipes.
func TestWindowsBackendInterruptWritesETXToProviderInput(t *testing.T) {
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer readPipe.Close()
	defer writePipe.Close()

	backend := &windowsBackend{inPipe: writePipe}
	if err := backend.Signal(os.Interrupt); err != nil {
		t.Fatalf("Signal(os.Interrupt) failed: %v", err)
	}

	buf := make([]byte, 1)
	if _, err := io.ReadFull(readPipe, buf); err != nil {
		t.Fatalf("reading interrupt byte failed: %v", err)
	}
	if buf[0] != 0x03 {
		t.Fatalf("interrupt byte = %#x, want ETX 0x03", buf[0])
	}
}

func TestWindowsBackendUnknownProviderDefaultsToStandardPipes(t *testing.T) {
	unsetenv(t, "AI_CLI_ENABLE_CONPTY")
	unsetenv(t, "AI_CLI_DISABLE_CONPTY")
	backend := NewBackendForProvider("unknown-generic")
	cmd := exec.Command("cmd.exe")
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start Windows backend: %v", err)
	}
	defer backend.Close()
	if _, err := backend.Write([]byte("echo hello-conpty\r\nexit\r\n")); err != nil {
		t.Fatalf("failed to write command: %v", err)
	}

	if strings.HasPrefix(backend.Mechanism(), "ConPTY") {
		t.Fatalf("ConPTY must remain opt-in, got mechanism %q", backend.Mechanism())
	}
	if backend.SupportsResize() || backend.SupportsRawMode() {
		t.Fatalf("standard-pipe backend must report unsupported resize/raw mode")
	}

	buf := make([]byte, 4096)
	deadline := time.Now().Add(10 * time.Second)
	var out strings.Builder
	for time.Now().Before(deadline) {
		n, err := backend.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
		}
		if strings.Contains(out.String(), "hello-conpty") {
			break
		}
		if err == io.EOF {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	if !strings.Contains(out.String(), "hello-conpty") {
		t.Fatalf("expected Windows terminal output to contain hello-conpty, got %q", out.String())
	}

	// Resize round-trip must not error.
	if err := backend.Resize(30, 100); err != nil {
		t.Fatalf("Resize failed: %v", err)
	}

	if err := backend.Wait(); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
}

// Gemini CLI was removed from the supervised registry in 6b778fb.
// Keep the retired ID on the generic policy, without re-enabling the driver.
func TestWindowsRetiredGeminiUsesGenericTerminalPolicy(t *testing.T) {
	unsetenv(t, "AI_CLI_ENABLE_CONPTY")
	unsetenv(t, "AI_CLI_DISABLE_CONPTY")
	if shouldUseConPTY("gemini") {
		t.Fatal("retired Gemini CLI must not have automatic ConPTY")
	}
	if got := BackendMechanismForProvider("gemini"); got != BackendMechanism() {
		t.Fatalf("retired Gemini mechanism = %q, want generic policy", got)
	}
}

// A cold PowerShell on a loaded runner has taken over ten seconds to print its
// first line. The tests assert what arrives, not how fast.
const powershellStartLimit = 60 * time.Second

func TestWindowsBackendUsesConPTYForInteractiveProvidersAndForwardsArrowInputByDefault(t *testing.T) {
	providers := []struct {
		id                 string
		automaticMechanism string
	}{
		{id: "codex", automaticMechanism: "automatic for supervised Codex"},
		{id: "agy", automaticMechanism: "automatic for supervised AGY"},
		{id: "opencode", automaticMechanism: "automatic for supervised OpenCode"},
		{id: "claude", automaticMechanism: "automatic for supervised Claude"},
		{id: "cursor", automaticMechanism: "automatic for supervised Cursor"},
		{id: "zcode", automaticMechanism: "automatic for supervised ZCode"},
		{id: "shell", automaticMechanism: "automatic for interactive Shell"},
	}
	for _, provider := range providers {
		t.Run(provider.id, func(t *testing.T) {
			unsetenv(t, "AI_CLI_ENABLE_CONPTY")
			unsetenv(t, "AI_CLI_DISABLE_CONPTY")
			backend := NewBackendForProvider(provider.id)
			cmd := exec.Command(
				"powershell.exe",
				"-NoLogo",
				"-NoProfile",
				"-Command",
				"[Console]::WriteLine('NEXUS_STDIN_REDIRECTED=' + [Console]::IsInputRedirected); $key = [Console]::ReadKey($true); [Console]::WriteLine('NEXUS_KEY=' + $key.Key)",
			)
			if err := backend.Start(cmd, 24, 80); err != nil {
				t.Fatalf("failed to start %s-policy terminal backend: %v", provider.id, err)
			}
			defer backend.Close()
			if !strings.HasPrefix(backend.Mechanism(), "ConPTY") {
				t.Fatalf("%s backend mechanism = %q, want ConPTY by default", provider.id, backend.Mechanism())
			}
			if got := BackendMechanismForProvider(provider.id); !strings.Contains(got, provider.automaticMechanism) {
				t.Fatalf("%s capability mechanism = %q, want provider-specific ConPTY policy", provider.id, got)
			}

			if _, err := backend.Write([]byte("\x1b[B")); err != nil {
				t.Fatalf("failed to send Down Arrow through %s ConPTY: %v", provider.id, err)
			}

			type readResult struct {
				data []byte
				err  error
			}
			reads := make(chan readResult, 8)
			stopReader := make(chan struct{})
			defer close(stopReader)
			go func() {
				buf := make([]byte, 4096)
				for {
					n, err := backend.Read(buf)
					if n > 0 {
						chunk := append([]byte(nil), buf[:n]...)
						select {
						case reads <- readResult{data: chunk}:
						case <-stopReader:
							return
						}
					}
					if err != nil {
						select {
						case reads <- readResult{err: err}:
						case <-stopReader:
						}
						return
					}
				}
			}()

			timeout := time.NewTimer(powershellStartLimit)
			defer timeout.Stop()
			var out strings.Builder
		readLoop:
			for !strings.Contains(out.String(), "NEXUS_STDIN_REDIRECTED=False") || !strings.Contains(out.String(), "NEXUS_KEY=DownArrow") {
				select {
				case result := <-reads:
					out.Write(result.data)
					if result.err != nil {
						break readLoop
					}
				case <-timeout.C:
					break readLoop
				}
			}
			if !strings.Contains(out.String(), "NEXUS_STDIN_REDIRECTED=False") {
				t.Fatalf("%s ConPTY child did not receive a console stdin: %q", provider.id, out.String())
			}
			if !strings.Contains(out.String(), "NEXUS_KEY=DownArrow") {
				t.Fatalf("%s ConPTY did not translate Down Arrow input, output=%q", provider.id, out.String())
			}
			if err := backend.Wait(); err != nil {
				t.Fatalf("interactive PowerShell child for %s failed: %v", provider.id, err)
			}
		})
	}
}

func TestWindowsBackendDisableConPTYOverridesCodexDefault(t *testing.T) {
	unsetenv(t, "AI_CLI_ENABLE_CONPTY")
	t.Setenv("AI_CLI_DISABLE_CONPTY", "1")
	backend := NewBackendForProvider("codex")
	cmd := exec.Command("cmd.exe", "/D", "/Q", "/C", "echo codex-pipe-override")
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start compatibility pipe backend: %v", err)
	}
	defer backend.Close()
	if got := backend.Mechanism(); got != "standard pipes (ConPTY explicitly disabled)" {
		t.Fatalf("Codex override mechanism = %q, want explicit standard-pipe fallback", got)
	}
}

// TestWindowsBackendInteractive verifies input is delivered to the child.
func TestWindowsBackendInteractiveConPTYOptIn(t *testing.T) {
	t.Setenv("AI_CLI_ENABLE_CONPTY", "1")
	unsetenv(t, "AI_CLI_DISABLE_CONPTY")
	backend := NewBackend()
	cmd := exec.Command("cmd.exe", "/D", "/Q", "/V:ON", "/C", "set /p X=prompt: && echo GOT-!X!")
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start Windows backend: %v", err)
	}
	defer backend.Close()
	if !strings.HasPrefix(backend.Mechanism(), "ConPTY") {
		t.Skip("interactive line discipline requires ConPTY; standard pipes are validated by the echo test")
	}
	if _, err := backend.Write([]byte("ABC\r\n")); err != nil {
		t.Fatalf("failed to write interactive input: %v", err)
	}

	type readResult struct {
		data []byte
		err  error
	}
	reads := make(chan readResult, 1)
	stopReader := make(chan struct{})
	defer close(stopReader)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := backend.Read(buf)
			if n > 0 {
				chunk := append([]byte(nil), buf[:n]...)
				select {
				case reads <- readResult{data: chunk}:
				case <-stopReader:
					return
				}
			}
			if err != nil {
				select {
				case reads <- readResult{err: err}:
				case <-stopReader:
				}
				return
			}
		}
	}()
	timeout := time.NewTimer(powershellStartLimit)
	defer timeout.Stop()
	var out strings.Builder
readLoop:
	for !strings.Contains(out.String(), "GOT-ABC") {
		select {
		case result := <-reads:
			out.Write(result.data)
			if result.err != nil {
				break readLoop
			}
		case <-timeout.C:
			break readLoop
		}
	}

	if !strings.Contains(out.String(), "GOT-ABC") {
		t.Fatalf("expected interactive echo GOT-ABC, got %q", out.String())
	}

	_ = backend.Signal(os.Interrupt)
	_ = backend.Kill()
}

func TestWindowsBackendKillUsesSupervisedJobObject(t *testing.T) {
	unsetenv(t, "AI_CLI_ENABLE_CONPTY")
	unsetenv(t, "AI_CLI_DISABLE_CONPTY")
	backend := NewBackend()
	cmd := exec.Command("cmd.exe", "/D", "/Q", "/C", "ping -n 30 127.0.0.1 >nul")
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start Windows backend: %v", err)
	}
	defer backend.Close()
	if err := backend.Supervise(); err != nil {
		t.Fatalf("failed to supervise Windows backend: %v", err)
	}

	windows, ok := backend.(*windowsBackend)
	if !ok {
		t.Fatalf("backend type = %T, want *windowsBackend", backend)
	}
	windows.mu.Lock()
	job := windows.hJob
	windows.mu.Unlock()
	if job == 0 {
		t.Fatal("Supervise must attach the provider to a Job Object")
	}

	if err := backend.Kill(); err != nil {
		t.Fatalf("Kill must terminate the supervised Job Object: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := backend.WaitContext(ctx); errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("provider did not terminate after Job Object kill: %v", err)
	}
}

func TestWindowsBackendConPTYRunsCmdShim(t *testing.T) {
	unsetenv(t, "AI_CLI_ENABLE_CONPTY")
	unsetenv(t, "AI_CLI_DISABLE_CONPTY")
	shim := filepath.Join(t.TempDir(), "hello-shim.cmd")
	if err := os.WriteFile(shim, []byte("@echo off\r\necho NEXUS_SHIM_OK\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	backend := NewBackendForProvider("codex")
	cmd := exec.Command(shim)
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start .cmd shim via ConPTY: %v", err)
	}
	defer backend.Close()
	if !strings.HasPrefix(backend.Mechanism(), "ConPTY") {
		t.Fatalf("mechanism = %q, want ConPTY", backend.Mechanism())
	}
	buf := make([]byte, 4096)
	var out strings.Builder
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && !strings.Contains(out.String(), "NEXUS_SHIM_OK") {
		n, err := backend.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
		}
		if err != nil {
			break
		}
	}
	if !strings.Contains(out.String(), "NEXUS_SHIM_OK") {
		t.Fatalf("expected NEXUS_SHIM_OK from .cmd shim, got %q", out.String())
	}
	if err := backend.Wait(); err != nil {
		t.Fatalf("Wait failed for .cmd shim: %v", err)
	}
}
