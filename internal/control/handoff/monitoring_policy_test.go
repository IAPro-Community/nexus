package handoff

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

type markingHandoffDriver struct{ driver.ControlDriver }

func (d markingHandoffDriver) CanResume(context.Context, model.Profile, string) (bool, string) {
	return true, ""
}

func (d markingHandoffDriver) BuildResumeArgs(_ context.Context, p model.Profile, _ string) ([]string, error) {
	return []string{"resume"}, profilepolicy.SetMonitoringOnly(p.Provider, p.Name, true)
}

func (d markingHandoffDriver) BuildKickoffArgs(_ context.Context, p model.Profile, _ string) ([]string, error) {
	return []string{"start"}, profilepolicy.SetMonitoringOnly(p.Provider, p.Name, true)
}

func TestHandoffRechecksMonitoringBeforeStoppingSource(t *testing.T) {
	for _, mode := range []string{"account", "context"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			for _, key := range []string{"HOME", "USERPROFILE", "NEXUS_REAL_HOME", "AI_REAL_HOME", "NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR"} {
				t.Setenv(key, root)
			}
			home := filepath.Join(root, "profiles", "codex", "target", "home")
			if err := os.MkdirAll(home, 0o700); err != nil {
				t.Fatal(err)
			}
			claims := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"synthetic@example.test"}`))
			auth := fmt.Sprintf(`{"tokens":{"id_token":"header.%s.signature","account_id":"synthetic"}}`, claims)
			if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0o600); err != nil {
				t.Fatal(err)
			}
			reg := registry.NewRegistry("")
			source := registry.RuntimeSession{RuntimeID: "synthetic-source", ProviderID: "codex", ProfileID: "source", ProviderSessionID: "session", PID: os.Getpid(), State: registry.StateRunning, Workspace: t.TempDir()}
			if mode == "context" {
				source.ProviderID = "fake"
			}
			if err := reg.Register(source); err != nil {
				t.Fatal(err)
			}
			drivers := driver.NewRegistry()
			drivers.Register(markingHandoffDriver{driver.NewCodexDriver()})
			svc := NewService(Dependencies{Registry: reg, Drivers: drivers})
			var err error
			if mode == "account" {
				_, err = svc.PerformAccountHandoff(context.Background(), source.RuntimeID, "codex:target")
			} else {
				_, err = svc.PerformContextHandoff(context.Background(), source.RuntimeID, "codex", "target")
			}
			if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
				t.Fatalf("policy activated during preflight must prevent source stop: %v", err)
			}
			if !registry.IsProcessAlive(source.PID) {
				t.Fatal("source process must remain alive")
			}
		})
	}
}
