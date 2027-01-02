package web

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Participants of a challenge are compared by what each did in its own folder.
// A cost nobody reported stays unknown, and a shared folder proves nothing.
func TestChallengeComparisonReadsEachIsolatedFolder(t *testing.T) {
	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	repo := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	write := func(dir, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git(repo, "init", "-q")
	write(repo, "soma.txt", "um\n")
	git(repo, "add", "soma.txt")
	git(repo, "commit", "-qm", "inicio")
	committed := filepath.Join(t.TempDir(), "a")
	pending := filepath.Join(t.TempDir(), "b")
	git(repo, "worktree", "add", "-q", "-b", "a", committed)
	git(repo, "worktree", "add", "-q", "-b", "b", pending)
	write(committed, "soma.txt", "um\ndois\ntres\n")
	git(committed, "commit", "-qam", "soma")
	write(pending, "soma.txt", "um\ndois\n")
	write(pending, "novo.txt", "x\n")

	projectID := createCollisionProject(t, client, base, repo, csrf)
	st := nexus.Default().Store()
	group, err := st.CreateAgentGroup(projectID, "Desafio", "somar", "", "challenge")
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []struct{ name, workspace string }{
		{"Feito", committed}, {"Pendente", pending}, {"Solto", ""},
	} {
		agent, err := st.CreateAgent(store.Agent{ProjectID: projectID, Name: member.name})
		if err != nil {
			t.Fatal(err)
		}
		config, _ := json.Marshal(map[string]string{"workspace": member.workspace, "provider": "codex", "profile": "pessoal"})
		revision, err := st.AddRevision(agent.ID, string(config))
		if err != nil {
			t.Fatal(err)
		}
		agent.CurrentRevisionID = revision.ID
		if err := st.UpdateAgent(agent); err != nil {
			t.Fatal(err)
		}
		group.AgentIDs = append(group.AgentIDs, agent.ID)
	}
	if _, err := st.UpdateAgentGroup(projectID, group); err != nil {
		t.Fatal(err)
	}

	res, err := client.Get(base + "/api/v1/projects/" + projectID + "/agent-groups/" + group.ID + "/comparison")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var view struct {
		Specification string           `json:"specification"`
		Participants  []map[string]any `json:"participants"`
	}
	if err := json.NewDecoder(res.Body).Decode(&view); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("status=%d err=%v", res.StatusCode, err)
	}
	if view.Specification != "somar" || len(view.Participants) != 3 {
		t.Fatalf("view = %+v", view)
	}
	done, open, loose := view.Participants[0], view.Participants[1], view.Participants[2]
	if done["account"] != "codex · pessoal" || done["name"] != "Feito" {
		t.Fatalf("the account is told apart from the name: %v", done)
	}
	if done["isolated"] != true || done["files"] != float64(1) || done["additions"] != float64(2) {
		t.Fatalf("committed work counts: %v", done)
	}
	if open["files"] != float64(2) || open["additions"] != float64(1) {
		t.Fatalf("uncommitted and new files count: %v", open)
	}
	if loose["isolated"] != false || loose["files"] != nil {
		t.Fatalf("the project folder is not a participant's work: %v", loose)
	}
	for _, participant := range view.Participants {
		if _, reported := participant["cost_microusd"]; reported || participant["cost_known"] != false {
			t.Fatalf("an unreported cost stays unknown, never zero: %v", participant)
		}
	}
}

// A ledger that returned as many records as it was asked for may have more.
func TestACutLedgerIsNotATotal(t *testing.T) {
	price := int64(10)
	records := []store.CostObservation{{CostMicroUSD: &price}, {CostMicroUSD: &price}}
	var whole, cut challengeParticipant
	sumChallengeCost(&whole, records, 3)
	sumChallengeCost(&cut, records, 2)
	if !whole.CostKnown || cut.CostKnown || cut.CostMicroUSD == nil || *cut.CostMicroUSD != 20 {
		t.Fatalf("whole = %+v, cut = %+v", whole, cut)
	}
}
