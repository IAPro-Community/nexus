package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func seedManagerUsage(t *testing.T) {
	t.Helper()
	nexus.ResetDefaultForTest()
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	t.Cleanup(nexus.ResetDefaultForTest)
	event := store.LocalUsageEvent{EventHash: "e", Model: "m", Project: "secret-project", InputTokens: 5, ObservedAt: time.Now().Add(-time.Hour)}
	if err := nexus.Default().Store().SaveLocalUsage(t.Context(), "claude", "f", store.LocalUsageCursor{}, []store.LocalUsageEvent{event}); err != nil {
		t.Fatal(err)
	}
}

func TestManagerUsageForTheLocalController(t *testing.T) {
	seedManagerUsage(t)
	client, srv, _ := csrfClient(t)
	get := func(query string, want int) managerUsageResponse {
		t.Helper()
		resp, err := client.Get(srv.URL() + "/api/v1/manager/usage" + query)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%q: status %d, want %d", query, resp.StatusCode, want)
		}
		var out managerUsageResponse
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	out := get("?days=7", http.StatusOK)
	if out.Days != 7 || len(out.Tokens) != 1 || out.Tokens[0].Project != "secret-project" || !out.Collection.CanChange || out.Collection.Enabled {
		t.Fatalf("%+v", out)
	}
	get("?days=8", http.StatusBadRequest)
}

func TestManagerUsageOnTheInternalNetworkHidesProjects(t *testing.T) {
	seedManagerUsage(t)
	srv, port := newManagerLANBoundaryServer(t)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, "127.0.0.1:"+port, "/api/v1/manager/usage", "127.0.0.1:5000", ""))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Contains(body, "secret-project") ||
		!strings.Contains(body, `"projects_hidden":true`) || !strings.Contains(body, `"can_change":false`) {
		t.Fatalf("status=%d body=%s", rec.Code, body)
	}
}
