package runtime

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestCommandStdoutExcludesDiagnostics(t *testing.T) {
	if os.Getenv("NEX_TEST_STDOUT_HELPER") == "1" {
		fmt.Fprint(os.Stderr, "diagnostic prompt")
		fmt.Print("response")
		os.Exit(0)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-test.run=^TestCommandStdoutExcludesDiagnostics$"}
	env := append(os.Environ(), "NEX_TEST_STDOUT_HELPER=1")
	dir := t.TempDir()
	reply, err := RunCommandStdout(context.Background(), exe, args, env, dir)
	if err != nil || reply != "response" {
		t.Fatalf("reply %q, err %v", reply, err)
	}
	combined, err := RunCommandCapture(context.Background(), exe, args, env, dir)
	if err != nil || !strings.Contains(combined, "diagnostic prompt") || !strings.Contains(combined, "response") {
		t.Fatalf("combined %q, err %v", combined, err)
	}
}
