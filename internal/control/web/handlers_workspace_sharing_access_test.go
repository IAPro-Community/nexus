package web

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// The grant ID is the credential of the shared route, so a read-only device must
// not be able to read it: it would keep that access after being revoked.
func TestShareGrantIDsAreOnlyForControllers(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	project := createCollisionProject(t, owner, srv.URL(), t.TempDir(), csrf)
	createShareGrant(t, owner, srv.URL(), project, csrf)

	status, body := viewerClient(t, srv)(http.MethodGet, "/api/v1/projects/"+project+"/shares", "")
	if status != http.StatusForbidden {
		t.Fatalf("read-only list = %d %s, want 403", status, body)
	}
}

func TestShareGrantsExpireByDefault(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	project := createCollisionProject(t, owner, srv.URL(), t.TempDir(), csrf)
	grant := createShareGrant(t, owner, srv.URL(), project, csrf)

	if grant.ExpiresAt == nil {
		t.Fatal("a grant created without a lifetime never expires")
	}
	if got := grant.ExpiresAt.Sub(grant.CreatedAt); got <= 0 || got > nexus.ShareGrantMaxTTL+time.Second {
		t.Fatalf("lifetime = %s, want at most %s", got, nexus.ShareGrantMaxTTL)
	}
}

func TestAgentScopedGrantCannotReadTheWholeProject(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	project := createCollisionProject(t, owner, srv.URL(), t.TempDir(), csrf)
	grant := workspaceShares.Grant(project, "agt_only", time.Now())
	if _, err := hydrateWorkspaceSharesFor(t, owner, srv.URL(), project); err != nil {
		t.Fatal(err)
	}

	for query, want := range map[string]int{
		"":                    http.StatusForbidden,
		"&agent_id=agt_other": http.StatusForbidden,
		"&agent_id=agt_only":  http.StatusOK,
	} {
		res, err := http.Get(srv.URL() + "/api/v1/shared/observations?grant=" + grant.ID + query)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("query %q = %d, want %d", query, res.StatusCode, want)
		}
	}
}

// hydrateWorkspaceSharesFor makes the server load its registry, as the first
// request after a restart would.
func hydrateWorkspaceSharesFor(t *testing.T, client *http.Client, base, project string) ([]byte, error) {
	t.Helper()
	res, err := client.Get(base + "/api/v1/projects/" + project + "/shares")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var payload json.RawMessage
	return payload, json.NewDecoder(res.Body).Decode(&payload)
}
