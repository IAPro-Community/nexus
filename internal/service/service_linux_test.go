package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type stubRunner struct {
	responses map[string]string
	errs      map[string]error
}

func (s stubRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	return []byte(s.responses[key]), s.errs[key]
}

func TestGetStatusLinuxParsesSystemdAndLinger(t *testing.T) {
	home := t.TempDir()
	unitPath := systemdUnitPath(home)
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unitPath, []byte(RenderSystemdUserUnit(Config{
		BinaryPath: "/usr/local/bin/nexus",
		HomeDir:    home,
	})), 0o644); err != nil {
		t.Fatal(err)
	}
	st := getStatusLinux(context.Background(), stubRunner{
		responses: map[string]string{
			"systemctl --user is-enabled " + ServiceName + ".service": "enabled\n",
			"systemctl --user is-active " + ServiceName + ".service":  "active\n",
			"loginctl show-user dev -p Linger":                        "Linger=no\n",
		},
	}, home, "dev")
	if !st.Installed || !st.Enabled || !st.Running {
		t.Fatalf("unexpected status: %+v", st)
	}
	if st.LingerEnabled == nil || *st.LingerEnabled {
		t.Fatalf("expected linger=false, got %v", st.LingerEnabled)
	}
	if len(st.Warnings) == 0 {
		t.Fatal("expected warning when linger is disabled")
	}
	if st.BinaryPath != "/usr/local/bin/nexus" {
		t.Fatalf("binary path = %q", st.BinaryPath)
	}
}
