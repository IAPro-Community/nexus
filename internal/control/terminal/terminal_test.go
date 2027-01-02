//go:build !windows

package terminal

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestTerminalBackendExecution(t *testing.T) {
	backend := NewBackend()
	cmd := testEchoCommand("hello world")

	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start terminal backend: %v", err)
	}
	defer backend.Close()

	if backend.PID() <= 0 {
		t.Errorf("expected positive PID, got %d", backend.PID())
	}

	output := readBackendUntil(t, backend, "hello", 2*time.Second)

	if !strings.Contains(output, "hello") {
		t.Errorf("expected 'hello' in output, got %q", output)
	}

	_ = backend.Resize(30, 100)
}

func readBackendUntil(t *testing.T, backend Backend, match string, timeout time.Duration) string {
	t.Helper()
	chunks := make(chan string, 8)
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := backend.Read(buf)
			if n > 0 {
				chunks <- string(buf[:n])
			}
			if err != nil {
				return
			}
		}
	}()

	var output strings.Builder
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		select {
		case chunk := <-chunks:
			output.WriteString(chunk)
			if strings.Contains(output.String(), match) {
				return output.String()
			}
		case <-deadline.C:
			t.Fatalf("timed out waiting for %q; output=%q", match, output.String())
		}
	}
}

func TestPrepareInteractiveCommandNormalizesDumbTerminal(t *testing.T) {
	cmd := testEchoCommand("ok")
	cmd.Env = []string{"TERM=dumb", "PATH=/bin"}

	prepareInteractiveCommand(cmd)

	if cmd.Env[0] != "TERM=xterm-256color" {
		t.Fatalf("expected TERM to be normalized, got %q", cmd.Env[0])
	}
}

func TestPrepareInteractiveCommandDoesNotMutateNormalTerminal(t *testing.T) {
	cmd := testEchoCommand("ok")
	cmd.Env = []string{"TERM=screen-256color"}

	prepareInteractiveCommand(cmd)

	if len(cmd.Env) != 1 || cmd.Env[0] != "TERM=screen-256color" {
		t.Fatalf("normal TERM changed: %+v", cmd.Env)
	}
}

// A Nexus started by the system service has no TERM. Without it zsh cannot
// move the cursor, so typed text shows up duplicated, shifted or cut.
func TestPrepareInteractiveCommandSetsTerminalWhenMissing(t *testing.T) {
	for name, env := range map[string][]string{
		"absent": {"PATH=/bin"},
		"empty":  {"TERM=", "PATH=/bin"},
	} {
		t.Run(name, func(t *testing.T) {
			cmd := testEchoCommand("ok")
			cmd.Env = env

			prepareInteractiveCommand(cmd)

			var terms []string
			for _, entry := range cmd.Env {
				if strings.HasPrefix(entry, "TERM=") {
					terms = append(terms, entry)
				}
			}
			if len(terms) != 1 || terms[0] != "TERM=xterm-256color" {
				t.Fatalf("TERM entries = %q, want one xterm-256color", terms)
			}
		})
	}
}

func TestTerminalBackendStdin(t *testing.T) {
	backend := NewBackend()
	cmd := testCatCommand()

	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("failed to start terminal backend: %v", err)
	}
	defer backend.Close()

	testInput := "streaming test line\n"
	_, err := backend.Write([]byte(testInput))
	if err != nil {
		t.Fatalf("failed to write to backend: %v", err)
	}

	// A terminal may deliver the echo in pieces, so one read is not enough.
	readBackendUntil(t, backend, "streaming test line", 5*time.Second)
}

func TestTerminalBackendReportsOSPTYMechanism(t *testing.T) {
	if got := BackendMechanism(); !strings.Contains(got, "ospty") {
		t.Fatalf("BackendMechanism() = %q, want ospty", got)
	}
	backend := NewBackend()
	if got := backend.Mechanism(); !strings.Contains(got, "ospty") {
		t.Fatalf("backend.Mechanism() = %q, want ospty", got)
	}
}

func TestTerminalBackendMissingExecutableFailsWithoutPipeFallback(t *testing.T) {
	backend := NewBackend()
	cmd := exec.Command("/nonexistent-nexus-ospty-binary-check")
	if err := backend.Start(cmd, 24, 80); err == nil {
		_ = backend.Close()
		t.Fatal("expected Start to fail for missing executable")
	}
	if backend.PID() != 0 {
		t.Fatalf("expected PID 0 after failed Start, got %d", backend.PID())
	}
}

func TestTerminalBackendWaitPropagatesNonZeroExitAndSupportsCancel(t *testing.T) {
	backend := NewBackend()
	cmd := exec.Command("/bin/sh", "-c", "exit 7")
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer backend.Close()
	if err := backend.Wait(); err == nil {
		t.Fatal("expected non-zero exit code error from Wait")
	}

	sleepBackend := NewBackend()
	sleepCmd := exec.Command("/bin/sh", "-c", "sleep 30")
	if err := sleepBackend.Start(sleepCmd, 24, 80); err != nil {
		t.Fatalf("Start sleep failed: %v", err)
	}
	defer sleepBackend.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := sleepBackend.WaitContext(ctx); err != context.DeadlineExceeded {
		t.Fatalf("WaitContext = %v, want DeadlineExceeded", err)
	}
}
