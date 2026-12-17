package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func promoteRequest(t *testing.T, client *http.Client, csrf, method, url string, body any) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader([]byte(`{}`))
	} else {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	request, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var payload map[string]any
	_ = json.NewDecoder(response.Body).Decode(&payload)
	return response.StatusCode, payload
}

// Review step 4: the chat is the team's control point. A team request produces
// an editable proposal (roles, dependencies, limits, consent boundary) and
// nothing is dispatched until the user approves it. Refusing (cancel) never
// starts a Mission, and the approval is idempotent.
func TestWorkspaceChatPromotionRequiresConsentAndIsIdempotent(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_COMPOSER", "true")
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)
	promoteURL := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/promote"

	// Propose: side-effect-free decomposition, no Mission created.
	status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL, map[string]string{
		"goal":            "Peça a alguém para analisar os testes e a outro para revisar a análise.",
		"idempotency_key": "team-proposal-1",
	})
	if status != http.StatusCreated {
		t.Fatalf("propose status=%d payload=%v, want 201", status, payload)
	}
	promotion, _ := payload["promotion"].(map[string]any)
	if promotion == nil || promotion["status"] != "PREPARED" {
		t.Fatalf("proposal must start PREPARED: %v", payload["promotion"])
	}
	proposal, _ := payload["proposal"].(map[string]any)
	if proposal == nil {
		t.Fatal("proposal payload missing")
	}
	steps, _ := proposal["steps"].([]any)
	if len(steps) == 0 {
		t.Fatal("proposal must list the team steps")
	}
	if _, ok := proposal["limits"]; !ok {
		t.Fatal("proposal must state limits")
	}
	if _, ok := proposal["cost"]; !ok {
		t.Fatal("proposal must state known/unknown cost")
	}
	promotionID, _ := promotion["id"].(string)
	if promotionID == "" {
		t.Fatal("promotion id missing")
	}

	// Idempotent propose: same key returns the same record.
	replayStatus, replay := promoteRequest(t, client, csrf, http.MethodPost, promoteURL, map[string]string{
		"goal":            "Peça a alguém para analisar os testes e a outro para revisar a análise.",
		"idempotency_key": "team-proposal-1",
	})
	if replayStatus != http.StatusOK {
		t.Fatalf("replayed propose status=%d, want 200", replayStatus)
	}
	replayedPromotion, _ := replay["promotion"].(map[string]any)
	if replayedPromotion["id"] != promotionID || replay["replayed"] != true {
		t.Fatalf("replay must return the same promotion: %v", replay)
	}

	// Refusing the proposal never starts a Mission.
	cancelStatus, canceled := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+promotionID+"/cancel", nil)
	if cancelStatus != http.StatusOK || canceled["status"] != "CANCELED" {
		t.Fatalf("cancel status=%d payload=%v, want CANCELED", cancelStatus, canceled)
	}
	approveCancelled, _ := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+promotionID+"/approve", map[string]string{"goal": "x"})
	if approveCancelled != http.StatusConflict {
		t.Fatalf("canceled promotion approval must refuse with 409, got %d", approveCancelled)
	}

	// A fresh proposal: approval starts the sequential team chain once. Its
	// steps run through DelegateSingleTurn; in this environment no provider is
	// registered, so every step fails honestly and the record ends FAILED
	// with the typed error per step (never DONE, never fabricated).
	_, second := promoteRequest(t, client, csrf, http.MethodPost, promoteURL, map[string]string{
		"goal":            "Peça a alguém para analisar os testes e a outro para revisar a análise.",
		"idempotency_key": "team-proposal-2",
	})
	secondPromotion, _ := second["promotion"].(map[string]any)
	secondID, _ := secondPromotion["id"].(string)
	if secondID == "" {
		t.Fatal("second promotion id missing")
	}
	approveStatus, approved := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+secondID+"/approve", map[string]string{"goal": secondPromotion["goal"].(string)})
	if approveStatus != http.StatusOK {
		t.Fatalf("approve status=%d payload=%v", approveStatus, approved)
	}
	if approved["status"] != "RUNNING" && approved["status"] != "FAILED" && approved["status"] != "PARTIAL" && approved["status"] != "COMPLETED" {
		t.Fatalf("approval must start the team chain, got status=%v", approved["status"])
	}
	// Re-approval with a CHANGED goal is a scope change: refused, never
	// silently started under the old proposal.
	changedStatus, _ := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+secondID+"/approve", map[string]string{"goal": "another scope"})
	if changedStatus != http.StatusConflict {
		t.Fatalf("changed-goal approval status=%d, want 409", changedStatus)
	}
	// Idempotent approval: repeated approve returns the same record.
	againStatus, again := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+secondID+"/approve", map[string]string{"goal": secondPromotion["goal"].(string)})
	if againStatus != http.StatusOK {
		t.Fatalf("replayed approval status=%d, want 200", againStatus)
	}
	if again["id"] != secondID {
		t.Fatalf("replayed approval changed the record: %v", again)
	}
	// The background chain reaches a terminal status with an honest synthesis
	// turn; the failed steps keep their typed error.
	deadline := time.Now().Add(10 * time.Second)
	var final map[string]any
	for time.Now().Before(deadline) {
		_, detail := promoteRequest(t, client, csrf, http.MethodGet, promoteURL+"/"+secondID, nil)
		final = detail
		status, _ := final["status"].(string)
		if status != "RUNNING" && status != "PREPARED" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if final == nil {
		t.Fatal("final promotion record missing")
	}
	switch final["status"] {
	case "FAILED", "PARTIAL", "COMPLETED":
	default:
		t.Fatalf("team chain must reach a terminal status, got %v", final["status"])
	}
	if final["status"] == "FAILED" {
		steps, _ := final["steps"].([]any)
		if len(steps) == 0 {
			t.Fatal("steps missing from final record")
		}
		first, _ := steps[0].(map[string]any)
		if first["status"] == "DONE" {
			t.Fatal("a failed chain must not report DONE without execution")
		}
	}
	turns := fetchTurns(t, client, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session.ID+"/turns")
	foundSynthesis := false
	for _, turn := range turns {
		if turn.Kind == "team_synthesis" {
			foundSynthesis = true
			break
		}
	}
	if !foundSynthesis {
		t.Fatal("finished team chain must record a team_synthesis turn in the thread")
	}

}

// A promotion of another project's session must be refused (cross-project IDOR).
func TestWorkspaceChatPromotionRefusesCrossProjectSession(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_COMPOSER", "true")
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)
	// Propose under a foreign project id.
	status, _ := promoteRequest(t, client, csrf, http.MethodPost, base+"/api/v1/projects/prj_other/workspace-chat/sessions/"+session.ID+"/promote", map[string]string{
		"goal": "Peça a alguém para analisar os testes",
	})
	if status != http.StatusNotFound {
		t.Fatalf("cross-project promotion must be 404, got %d", status)
	}
}

// Rollback safety: with Mission promotion disabled (flag off), approving a
// team proposal must refuse honestly and start nothing, while the existing
// direct-chat thread history and runs endpoint remain available.
func TestWorkspaceChatPromotionDisabledByFeatureFlag(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_COMPOSER", "false")
	t.Setenv("NEXUS_FEATURE_FLOW", "false")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)
	promoteURL := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/promote"

	// Proposing is side-effect free and does not need Mission execution.
	status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL, map[string]string{
		"goal":            "Peça a alguém para analisar os testes e a outro para revisar a análise.",
		"idempotency_key": "rollback-1",
	})
	if status != http.StatusCreated {
		t.Fatalf("propose status=%d payload=%v, want 201", status, payload)
	}
	promotion, _ := payload["promotion"].(map[string]any)
	promotionID, _ := promotion["id"].(string)

	// Approving with Missions off must not dispatch: StartDispatch returns the
	// typed disabled error and no run id is ever produced.
	approveStatus, approved := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+promotionID+"/approve", map[string]string{
		"goal": promotion["goal"].(string),
	})
	if approveStatus != http.StatusConflict {
		t.Fatalf("approve with missions disabled status=%d payload=%v, want 409", approveStatus, approved)
	}
	if runID, _ := approved["run_id"].(string); runID != "" {
		t.Fatalf("disabled promotion must not produce a run: %v", approved)
	}

	// Existing direct chat path still works and history remains readable.
	runStatus, _ := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "Explique o que é um teste unitário.", "")
	if runStatus != http.StatusAccepted {
		t.Fatalf("direct chat run status=%d, want 202 (chat must remain available)", runStatus)
	}
	turns := fetchTurns(t, client, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session.ID+"/turns")
	if len(turns) == 0 {
		t.Fatal("direct chat history must remain readable with missions disabled")
	}
}
