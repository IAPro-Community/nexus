package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/IAPro-Community/nexus/internal/testutil"
)

func TestNexCostFallbackRequiresConfirmationBeforeCLI(t *testing.T) {
	bin := t.TempDir()
	testutil.WriteSpecBinary(t, bin, "codex")
	h, state := nexAgentPageFixture(t)
	args := filepath.Join(t.TempDir(), "args")
	t.Setenv("PATH", bin)
	t.Setenv("FIXTURE_CLI_SPEC", fmt.Sprintf(`{"version":"codex-cli 0.99.0","args_file":%q,"stdout":["local answer"]}`, args))
	seedWebMonitoringProfile(t, "codex", "backup")
	if err := profilepolicy.SetMonitoringOnly("codex", "backup", false); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "backup", "usage.json")
	raw, err := os.ReadFile(file)
	var snap model.UsageSnapshot
	if err != nil || json.Unmarshal(raw, &snap) != nil {
		t.Fatal("missing fixture usage")
	}
	snap.AccountScope, err = profile.AccountScope("codex", "backup", snap.Account)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := h.nexus.SetIntelligenceConfig(coreconfig.IntelligenceConfig{
		Mode: coreconfig.IntelligenceCLI, Provider: "codex", Profile: "missing", NexFallbackProfiles: []string{"backup"}, NexAllowPaidFallback: true,
	}); err != nil {
		t.Fatal(err)
	}
	h.auth, _, err = NewAuthManagerWithStore("127.0.0.1", "0", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	session, err := h.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	request := func(token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(fmt.Sprintf(`{"message":"Explain the design","project_id":%q,"cost_confirmation_token":%q}`, state.ProjectID, token)))
		r.Header.Set("Authorization", "Bearer "+session.ID)
		r.Header.Set(csrfHeaderName, session.CSRFToken)
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, r)
		return w
	}
	w := request("")
	var result struct {
		Confirmation nexCostConfirmation `json:"cost_confirmation"`
	}
	if w.Code != 402 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Confirmation.Token == "" {
		t.Fatalf("missing cost review: HTTP %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(args); !os.IsNotExist(err) {
		t.Fatal("prompt sent before confirmation")
	}
	w = request(result.Confirmation.Token)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "local answer") {
		t.Fatalf("confirmation failed: HTTP %d %s", w.Code, w.Body.String())
	}
	if err := os.Remove(args); err != nil {
		t.Fatal("fixture CLI was never called", err)
	}
	if w = request(result.Confirmation.Token); w.Code != 402 {
		t.Fatalf("approval was reused: HTTP %d", w.Code)
	}
	if _, err := os.Stat(args); !os.IsNotExist(err) {
		t.Fatal("replayed a confirmed prompt")
	}
}
