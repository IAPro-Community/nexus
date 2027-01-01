package driver

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/testutil"
)

// OpenCode 2 opens its terminal against a background server on a fixed port,
// which keeps the environment of whoever started it. Another account's server
// would answer for this one, or the terminal would die because the port is taken.
func TestOpenCodeTerminalKeepsAPrivateServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI that reports a version is a shell script")
	}
	for _, tc := range []struct {
		name, version string
		args, want    []string
	}{
		{"new terminal", "opencode v2.4.6", nil, []string{"--standalone"}},
		{"resumed session", "opencode v2.4.6", []string{"-s", "ses_1"}, []string{"--standalone", "-s", "ses_1"}},
		{"first task", "2.4.6", []string{"--prompt", "oi"}, []string{"--standalone", "--prompt", "oi"}},
		{"asked once is enough", "2.4.6", []string{"--standalone"}, []string{"--standalone"}},
		{"a server the person chose", "2.4.6", []string{"--server", "http://127.0.0.1:1"}, []string{"--server", "http://127.0.0.1:1"}},
		{"account command", "2.4.6", []string{"auth", "login"}, []string{"auth", "login"}},
		{"version without a background server", "1.18.33", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := t.TempDir()
			t.Setenv("AI_CLI_DATA_DIR", data)
			t.Setenv("AI_MANAGER_DATA_DIR", data)
			t.Setenv("HOME", t.TempDir())
			binDir := filepath.Join(t.TempDir(), "bin")
			if err := os.MkdirAll(binDir, 0o755); err != nil {
				t.Fatal(err)
			}
			testutil.WriteFakeBinary(t, binDir, "opencode", "echo '"+tc.version+"'")
			t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

			_, args, _, err := NewOpenCodeDriver().BuildCommand(context.Background(), model.Profile{Name: "work", Provider: "opencode"}, tc.args)
			if err != nil {
				t.Fatalf("BuildCommand: %v", err)
			}
			if !slices.Equal(args, tc.want) {
				t.Fatalf("args = %q, want %q", args, tc.want)
			}
		})
	}
}
