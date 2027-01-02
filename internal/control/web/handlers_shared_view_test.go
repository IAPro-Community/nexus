package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// A person with the link sees who is working and what it cost, and nothing that
// identifies an account, a task or a folder.
func TestSharedObservationShowsTheAgentsOfTheGrantAndNothingElse(t *testing.T) {
	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	projectID := createCollisionProject(t, client, base, t.TempDir(), csrf)
	st := nexus.Default().Store()
	backend, err := st.CreateAgent(store.Agent{ProjectID: projectID, Name: "Backend", Role: "developer"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateAgent(store.Agent{ProjectID: projectID, Name: "Revisor", Role: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	grant := createShareGrant(t, client, base, projectID, csrf)

	read := func(query string) (int, string, sharedView) {
		t.Helper()
		res, err := http.Get(base + "/api/v1/shared/observations?" + query)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		var view sharedView
		_ = json.Unmarshal(raw, &view)
		return res.StatusCode, string(raw), view
	}
	status, raw, view := read("grant=" + grant.ID)
	if status != http.StatusOK || view.ProjectName == "" || len(view.Agents) != 2 {
		t.Fatalf("status=%d view=%s", status, raw)
	}
	if view.Agents[0].Name == "" || view.Agents[0].State == "" {
		t.Fatalf("an agent needs a name and a state: %s", raw)
	}
	for _, private := range []string{"canonical_path", "workspace", "profile", "provider", "account", "runtime_id"} {
		if strings.Contains(raw, `"`+private) {
			t.Fatalf("the shared view must not carry %q: %s", private, raw)
		}
	}

	scoped, err := workspaceShares.GrantWithTTL(projectID, backend.ID, grant.CreatedAt, nexus.ShareGrantMaxTTL)
	if err != nil {
		t.Fatal(err)
	}
	status, raw, view = read("grant=" + scoped.ID + "&agent_id=" + backend.ID)
	if status != http.StatusOK || len(view.Agents) != 1 || view.Agents[0].Name != "Backend" {
		t.Fatalf("a grant for one agent shows only that agent: status=%d %s", status, raw)
	}
}
