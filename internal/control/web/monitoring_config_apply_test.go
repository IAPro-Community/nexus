package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// seedWebMonitoringProfile writes a real, authenticated codex profile with a
// fresh measured quota snapshot so the config/apply handler reaches resource
// validation with a discoverable, eligible account — and must still refuse it
// because the persisted monitoring policy reserves it.
func seedWebMonitoringProfile(t *testing.T, provider, name string) {
	t.Helper()
	root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatalf("create profile root %s: %v", root, err)
	}
	now := time.Now().UTC()
	record, err := json.Marshal(model.Profile{Provider: provider, Name: name, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), record, 0o600); err != nil {
		t.Fatal(err)
	}
	auth, err := json.Marshal(map[string]any{"tokens": map[string]any{"account_id": "acc-web-" + name}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "auth.json"), auth, 0o600); err != nil {
		t.Fatal(err)
	}
	remaining := 90.0
	snapshot, err := json.Marshal(model.UsageSnapshot{
		ProviderID: provider,
		ProfileID:  name,
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		FetchedAt:  now,
		Account:    "acc-web-" + name,
		Windows: []model.UsageWindow{
			{Kind: "5h", Group: "claude_gpt", RemainingPercent: &remaining},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "usage.json"), snapshot, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.SetMonitoringOnly(provider, name, true); err != nil {
		t.Fatalf("mark %s:%s: %v", provider, name, err)
	}
}

func webCSRFPost(t *testing.T, client *http.Client, srv *Server, csrf, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srv.URL()+path, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-CSRF-Token", csrf)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(data)
}

// TestAgentConfigApplyRefusesMonitoringOnlyProfile is the regression for the
// POST /api/v1/agents/{id}/config/apply path persisting a profile that is
// reserved for quota monitoring: the handler must refuse before the candidate
// revision is persisted or the origin runtime is stopped.
func TestAgentConfigApplyRefusesMonitoringOnlyProfile(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_REAL_HOME", dataDir)
	t.Setenv("AI_REAL_HOME", dataDir)
	t.Setenv("HOME", dataDir)
	nexus.ResetDefaultForTest()
	t.Cleanup(nexus.ReleaseDefault)

	seedWebMonitoringProfile(t, "codex", "monitor-web")

	client, srv, csrf := csrfClient(t)
	n := nexus.Default()
	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateProject(store.Project{Name: "Monitoring apply", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	agentReq, _ := http.NewRequest(http.MethodPost, srv.URL()+"/api/v1/projects/"+project.ID+"/agents", bytes.NewBufferString(`{"name":"Monitoring"}`))
	agentReq.Header.Set("X-CSRF-Token", csrf)
	agentResp, err := client.Do(agentReq)
	if err != nil {
		t.Fatal(err)
	}
	var agent struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(agentResp.Body).Decode(&agent); err != nil {
		t.Fatal(err)
	}
	agentResp.Body.Close()
	if agent.ID == "" {
		t.Fatal("agent creation returned no id")
	}

	status, body := webCSRFPost(t, client, srv, csrf, "/api/v1/agents/"+agent.ID+"/config/apply", `{"provider":"codex","profile":"monitor-web"}`)
	if status != http.StatusConflict {
		t.Fatalf("config apply must refuse the reserved profile with 409, got %d: %s", status, body)
	}
	if !bytes.Contains([]byte(body), []byte("reserved for monitoring")) {
		t.Fatalf("refusal must name the monitoring policy, got %s", body)
	}

	current, err := st.GetAgent(agent.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if current.CurrentRevisionID != "" {
		t.Fatalf("refused apply must not persist a revision, got %q", current.CurrentRevisionID)
	}
}
