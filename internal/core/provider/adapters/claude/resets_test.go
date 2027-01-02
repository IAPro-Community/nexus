package claude

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

func TestResetClaudeSurfaceNotZero(t *testing.T) {
	s, _ := claudeCredits(map[string]json.RawMessage{cedar: []byte(`{"eligible":false,"ineligible_reason":"surface","grants":[]}`)}, time.Now())
	if s.Status != "surface" || s.Count != 0 {
		t.Fatal(s)
	}
	s, _ = claudeCredits(map[string]json.RawMessage{cedar: []byte("null")}, time.Now())
	if s.Status != reset.Unknown {
		t.Fatal(s)
	}
}

func TestResetClaudeServerSelectionAndIsolation(t *testing.T) {
	home := setupClaudeProfile(t, "reset")
	writeClaudeOAuthFixture(t, home, "dummy")
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(`{"oauthAccount":{"accountUuid":"user","organizationUuid":"org"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	old := claudeUsageHTTPClient
	t.Cleanup(func() { claudeUsageHTTPClient = old })
	posts := 0
	mismatch := false
	claudeUsageHTTPClient = &http.Client{Transport: claudeRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case "/api/oauth/profile":
			body = `{"account":{"uuid":"user"},"organization":{"uuid":"org"}}`
			if mismatch {
				body = strings.Replace(body, "user", "other", 1)
			}
		case "/api/oauth/usage":
			if req.URL.Query().Get("skip_spend") != "1" || req.Method != "GET" {
				t.Fatal("unsafe read")
			}
			body = `{"five_hour":{"utilization":88,"resets_at":"2099-01-01T01:00:00Z"},"seven_day_fable":{"utilization":1,"resets_at":"2099-01-01T01:00:00Z"},"cedar_ember":{"eligible":true,"next_grant_id":"chosen","grants":[{"id":"first","resets_left":1,"usable_now":true,"clears":["five_hour"],"use_requires_limit":false},{"id":"chosen","resets_left":1,"usable_now":true,"clears":["seven_day_fable"],"use_requires_limit":false}]}}`
		case "/api/organizations/org/reset_rate_limits":
			posts++
			var data map[string]string
			if req.Method != "POST" || json.NewDecoder(req.Body).Decode(&data) != nil || data["grant_id"] != "chosen" || data["request_id"] != "attempt" || data["program"] != cedar {
				t.Fatal("wrong redemption")
			}
			body = `{"result":"reset"}`
		default:
			t.Fatal("unknown route")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	p := model.Profile{Provider: "claude", Name: "reset"}
	auth := func(s reset.Snapshot) (string, string) {
		g := s.Next(time.Now())
		if g == nil || g.Peak(time.Now()) != 1 {
			t.Fatal("used uncovered window")
		}
		return g.Key, "attempt"
	}
	if s, _ := ProbeResets(t.Context(), p, nil); s.Count != 2 || posts != 0 {
		t.Fatal(s)
	}
	if _, out := ProbeResets(t.Context(), p, auth); out != reset.Used || posts != 1 {
		t.Fatal(out)
	}
	p.MonitoringOnly = true
	ProbeResets(t.Context(), p, auth)
	mismatch = true
	p.MonitoringOnly = false
	if s, _ := ProbeResets(t.Context(), p, auth); s.Status != reset.Mismatch || posts != 1 {
		t.Fatal(s.Status, posts)
	}
}
