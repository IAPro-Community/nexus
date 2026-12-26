package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

func TestMonitoringProfileCanRefreshUsage(t *testing.T) {
	data, cfg := t.TempDir(), t.TempDir()
	for _, key := range []string{"NEXUS_DATA_DIR", "AI_MANAGER_DATA_DIR", "AI_CLI_DATA_DIR"} {
		t.Setenv(key, data)
	}
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_MANAGER_CONFIG_DIR", "AI_CLI_CONFIG_DIR"} {
		t.Setenv(key, cfg)
	}
	t.Setenv("NEXUS_CODEX_APP_SERVER", "0")
	if _, err := Create("codex", "monitor"); err != nil {
		t.Fatal(err)
	}
	home, err := Home("codex", "monitor")
	if err != nil {
		t.Fatal(err)
	}
	auth := `{"tokens":{"id_token":"eyJhbGciOiJIUzI1NiJ9.eyJlbWFpbCI6ImxlZ2FjeUBleGFtcGxlLmNvbSIsImh0dHBzOi8vYXBpLm9wZW5haS5jb20vYXV0aCI6eyJjaGF0Z3B0X3BsYW5fdHlwZSI6InBsdXMifX0.sig"}}`
	if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0600); err != nil {
		t.Fatal(err)
	}
	sessions := filepath.Join(home, "sessions")
	if err := os.MkdirAll(sessions, 0700); err != nil {
		t.Fatal(err)
	}
	rollout := fmt.Sprintf("{\"timestamp\":%q,\"type\":\"event_msg\",\"payload\":{\"type\":\"token_count\",\"rate_limits\":{\"secondary\":{\"used_percent\":20,\"window_minutes\":10080,\"resets_at\":%d}}}}\n", time.Now().UTC().Format(time.RFC3339Nano), time.Now().Add(time.Hour).Unix())
	if err := os.WriteFile(filepath.Join(sessions, "rollout-monitor.jsonl"), []byte(rollout), 0600); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "monitor", true); err != nil {
		t.Fatal(err)
	}
	snap := RefreshUsageSnapshot("codex", "monitor")
	if snap.Status != model.UsageLive || len(snap.Windows) != 1 || snap.Windows[0].RemainingPercent == nil || *snap.Windows[0].RemainingPercent != 80 {
		t.Fatalf("monitoring quota refresh: status=%s windows=%+v error=%s", snap.Status, snap.Windows, snap.Error)
	}
}
