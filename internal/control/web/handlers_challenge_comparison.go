package web

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// costRecordLimit is the most cost records one read of the ledger returns.
const costRecordLimit = 1000

// challengeParticipant is what one agent did with the shared specification.
// Numbers are absent when they were not observed: absent is never zero.
type challengeParticipant struct {
	AgentID string `json:"agent_id"`
	Name    string `json:"name"`
	// Account is the provider and profile it runs on. It is not part of the
	// name, which also reaches people the project is shared with.
	Account      string `json:"account,omitempty"`
	State        string `json:"state"`
	Folder       string `json:"folder,omitempty"`
	Isolated     bool   `json:"isolated"`
	Files        *int   `json:"files,omitempty"`
	Additions    *int   `json:"additions,omitempty"`
	Deletions    *int   `json:"deletions,omitempty"`
	CostKnown    bool   `json:"cost_known"`
	CostMicroUSD *int64 `json:"cost_microusd,omitempty"`
	Unpriced     int    `json:"unpriced_records,omitempty"`
}

// handleChallengeComparison GET /api/v1/projects/{id}/agent-groups/{groupID}/comparison
//
// It reads and compares. It never merges, ranks or picks a winner.
func (h *NexusHandler) handleChallengeComparison(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/projects/"), "/"), "/")
	if len(parts) != 4 {
		writeError(w, http.StatusNotFound, "invalid comparison path")
		return
	}
	st := h.projectStore(w)
	if st == nil {
		return
	}
	project, err := st.GetProject(parts[0])
	if err != nil {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	groups, err := st.ListAgentGroups(project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "groups unavailable")
		return
	}
	at := slices.IndexFunc(groups, func(group store.AgentGroup) bool { return group.ID == parts[2] })
	if at < 0 {
		writeError(w, http.StatusNotFound, "group not found")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	participants := []challengeParticipant{}
	seen := map[string]int{}
	for _, agentID := range groups[at].AgentIDs {
		agent, err := st.GetAgent(agentID, project.ID)
		if err != nil {
			continue
		}
		item := challengeParticipant{AgentID: agent.ID, Name: agent.Name, State: "unknown"}
		if provider, profile := agentAccount(st, agent); provider != "" {
			item.Account = strings.Trim(provider+" · "+profile, " ·")
		}
		if observed, _, err := h.observeAgent(agent.ID, project.ID); err == nil && observed.ProcessState == "LIVE" {
			item.State = observed.AgentState
		}
		item.Folder = h.participantFolder(ctx, st, project, agent)
		h.addChallengeCost(ctx, &item, project.ID)
		seen[item.Folder]++
		participants = append(participants, item)
	}
	for i := range participants {
		item := &participants[i]
		// A folder two of them use, or the project itself, says nothing about one.
		item.Isolated = item.Folder != "" && item.Folder != project.CanonicalPath && seen[item.Folder] == 1
		if item.Isolated {
			item.Files, item.Additions, item.Deletions = folderWork(ctx, project.CanonicalPath, item.Folder)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"specification":   groups[at].Task,
		"participants":    participants,
		"automatic_merge": false,
	})
}

// participantFolder is where the agent works, also after its process ended.
func (h *NexusHandler) participantFolder(ctx context.Context, st *store.Store, project store.Project, agent store.Agent) string {
	if gen, err := st.CurrentGeneration(agent.ID); err == nil {
		if session, ok := h.nexus.RuntimeRegistry().Get(gen.RuntimeID); ok && session.Workspace != "" {
			if folder, err := store.CanonicalPath(session.Workspace); err == nil {
				return folder
			}
		}
	}
	return h.agentGitWorkspace(ctx, st, project, agent)
}

func (h *NexusHandler) addChallengeCost(ctx context.Context, item *challengeParticipant, projectID string) {
	svc, ok := h.costService()
	if !ok {
		return
	}
	records, err := svc.Observations(ctx, store.CostObservationFilter{ProjectID: projectID, AgentID: item.AgentID, Limit: costRecordLimit})
	if err != nil {
		return
	}
	sumChallengeCost(item, records, costRecordLimit)
}

// sumChallengeCost adds what has a price. A sum that misses records, because
// they have none or because the ledger had more than it returned, is partial.
func sumChallengeCost(item *challengeParticipant, records []store.CostObservation, limit int) {
	var total int64
	priced := 0
	for _, record := range records {
		if record.CostMicroUSD == nil {
			item.Unpriced++
			continue
		}
		total += *record.CostMicroUSD
		priced++
	}
	if priced == 0 {
		return
	}
	item.CostMicroUSD = &total
	// A partial sum is shown as such: the total is not known.
	item.CostKnown = item.Unpriced == 0 && len(records) < limit
}

// folderWork counts what the folder holds beyond the point it left the project:
// commits, pending changes and new files.
func folderWork(ctx context.Context, project, folder string) (files, additions, deletions *int) {
	git := func(dir string, args ...string) (string, error) {
		out, err := executil.GitCommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).Output()
		return strings.TrimSpace(string(out)), err
	}
	head, err := git(project, "rev-parse", "HEAD")
	if err != nil {
		return nil, nil, nil
	}
	base, err := git(folder, "merge-base", "HEAD", head)
	if err != nil {
		return nil, nil, nil
	}
	numstat, err := git(folder, "diff", "--no-ext-diff", "--no-textconv", "--numstat", base, "--")
	if err != nil {
		return nil, nil, nil
	}
	untracked, err := git(folder, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, nil, nil
	}
	count, added, removed := 0, 0, 0
	for _, stat := range parseGitNumstat(numstat) {
		count++
		added += stat[0]
		removed += stat[1]
	}
	if untracked != "" {
		count += len(strings.Split(untracked, "\n"))
	}
	return &count, &added, &removed
}
