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

type recordingRunner struct{ calls []string }

func (r *recordingRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.calls = append(r.calls, name+" "+strings.Join(args, " "))
	return nil, nil
}

func TestUnitKeepsSessionsOnRestart(t *testing.T) {
	unit := RenderSystemdUserUnit(Config{BinaryPath: "/usr/local/bin/nexus"})
	service := unit[strings.Index(unit, "[Service]"):strings.Index(unit, "[Install]")]
	if !strings.Contains(service, "\nKillMode=process\n") {
		t.Fatalf("restarting the service would end open sessions:\n%s", unit)
	}
}

func TestProtectSessionsUpgradesOldUnitOnce(t *testing.T) {
	home := t.TempDir()
	unitPath := systemdUnitPath(home)
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		t.Fatal(err)
	}
	current := RenderSystemdUserUnit(Config{BinaryPath: "/usr/local/bin/nexus", HomeDir: home, Port: 14000})
	old := strings.Replace(current, "KillMode=process\n", "", 1)
	if err := os.WriteFile(unitPath, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := &recordingRunner{}
	for range 2 {
		if err := protectSessions(context.Background(), runner, home); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(unitPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(got), "KillMode=process") != 1 || !strings.Contains(string(got), "--port=14000") {
		t.Fatalf("unit = %s", got)
	}
	if len(runner.calls) != 1 || runner.calls[0] != "systemctl --user daemon-reload" {
		t.Fatalf("calls = %v", runner.calls)
	}
}

func TestProtectSessionsRespectsChosenKillModeAndMissingUnit(t *testing.T) {
	home := t.TempDir()
	runner := &recordingRunner{}
	if err := protectSessions(context.Background(), runner, home); err != nil {
		t.Fatal(err)
	}
	unitPath := systemdUnitPath(home)
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		t.Fatal(err)
	}
	chosen := "[Service]\nExecStart=/x web\nKillMode=mixed\n"
	if err := os.WriteFile(unitPath, []byte(chosen), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := protectSessions(context.Background(), runner, home); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(unitPath); string(got) != chosen || len(runner.calls) != 0 {
		t.Fatalf("unit = %s calls = %v", got, runner.calls)
	}
}
