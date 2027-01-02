package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func workspaceChatRunURL(base, projectID, sessionID string) string {
	return base + "/api/v1/projects/" + projectID + "/workspace-chat/sessions/" + sessionID + "/run"
}

// runTurn posts to /run and decodes the accepted/completed envelope.
func runTurn(t *testing.T, client *http.Client, url, csrf, content, idempotencyKey string) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"content": content, "idempotency_key": idempotencyKey})
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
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
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode /run response (status=%d): %v", response.StatusCode, err)
	}
	return response.StatusCode, payload
}

func fetchTurns(t *testing.T, client *http.Client, url string) []store.WorkspaceChatTurn {
	t.Helper()
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var turns []store.WorkspaceChatTurn
	if err := json.NewDecoder(response.Body).Decode(&turns); err != nil {
		t.Fatalf("decode turns: %v", err)
	}
	return turns
}

// The run endpoint is asynchronous: POST returns 202 + the run row and the
// delegated turn executes in the background to a terminal state. In this test
// environment no registered resource is eligible, so the background turn
// fails honestly (SYSTEM error turn + FAILED run). The thread never shows
// fabricated assistant content.
func TestWorkspaceChatRunPersistsUserTurnAndHonestFailure(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()

	// Create a thread.
	body, _ := json.Marshal(map[string]string{"title": "Run probe"})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var session store.WorkspaceChatSession
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	// The test environment has no eligible registered resource, so the
	// delegated turn fails before any provider dispatch and the endpoint
	// reports 202 with an honest error (and a SYSTEM turn in the thread).
	status, payload := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "Explique por que o build falhou", "")
	if status != http.StatusAccepted {
		t.Fatalf("run status=%d payload=%v, want 202", status, payload)
	}
	runID, _ := payload["id"].(string)
	if runID == "" {
		t.Fatalf("202 must carry the run id: %v", payload)
	}
	if payload["status"] != store.WorkspaceChatRunQueued && payload["status"] != store.WorkspaceChatRunRunning {
		t.Fatalf("fresh run status=%v, want QUEUED or RUNNING", payload["status"])
	}

	// Poll the status endpoint until the run reaches a terminal state.
	deadline := time.Now().Add(30 * time.Second)
	finalStatus := ""
	for time.Now().Before(deadline) {
		response, err := client.Get(base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/runs/" + runID)
		if err != nil {
			t.Fatal(err)
		}
		var run map[string]any
		if err := json.NewDecoder(response.Body).Decode(&run); err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		finalStatus, _ = run["status"].(string)
		if finalStatus == store.WorkspaceChatRunCompleted || finalStatus == store.WorkspaceChatRunFailed {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if finalStatus != store.WorkspaceChatRunCompleted && finalStatus != store.WorkspaceChatRunFailed {
		t.Fatalf("run did not reach a terminal state in time: %q", finalStatus)
	}
	if finalStatus == store.WorkspaceChatRunFailed {
		if response, err := client.Get(base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/runs/" + runID); err == nil {
			var run map[string]any
			_ = json.NewDecoder(response.Body).Decode(&run)
			response.Body.Close()
			if msg, _ := run["error"].(string); msg == "" {
				t.Fatalf("FAILED run must carry the error reason")
			}
		}
	}

	// The user turn always exists, whatever happened to the execution.
	turns := fetchTurns(t, client, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session.ID+"/turns")
	if len(turns) == 0 {
		t.Fatal("user turn missing from thread")
	}
	if turns[0].Role != store.WorkspaceChatUser {
		t.Fatalf("first turn role=%s, want USER", turns[0].Role)
	}
	if turns[0].Content != "Explique por que o build falhou" {
		t.Fatalf("user turn content mismatch: %q", turns[0].Content)
	}
	// Every persisted turn beyond the user request must be SYSTEM (error note)
	// or a real ASSISTANT answer; nothing else may appear.
	for _, turn := range turns[1:] {
		if turn.Role != store.WorkspaceChatSystem && turn.Role != store.WorkspaceChatAssistant {
			t.Fatalf("unexpected turn role %s: %+v", turn.Role, turn)
		}
	}
}

// A repeated idempotency key on the same thread returns the original run
// instead of dispatching a duplicate delegation.
func TestWorkspaceChatRunIdempotencyKeyReplay(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)

	key := "client-msg-abc-1"
	firstStatus, first := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "primeira mensagem", key)
	if firstStatus != http.StatusAccepted {
		t.Fatalf("first run status=%d, want 202", firstStatus)
	}
	firstID, _ := first["id"].(string)

	secondStatus, second := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "primeira mensagem", key)
	if secondStatus != http.StatusOK {
		t.Fatalf("replayed run status=%d, want 200", secondStatus)
	}
	if second["id"] != firstID {
		t.Fatalf("idempotent replay returned different run: %v vs %v", second["id"], firstID)
	}
}

// A second concurrent POST while a run is in flight gets 409, not a second
// delegation.
func TestWorkspaceChatRunRejectsConcurrentRun(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)

	status, _ := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "primeira", "")
	if status != http.StatusAccepted {
		t.Fatalf("first run status=%d, want 202", status)
	}

	// The environment has no eligible resource, so the background turn fails
	// quickly; either we catch the run in-flight (409) or it already reached a
	// terminal state and a new run is accepted. Both are honest outcomes; the
	// forbidden outcome is two QUEUED/RUNNING rows at once.
	secondStatus, secondPayload := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "segunda", "")
	if secondStatus == http.StatusConflict {
		if _, ok := secondPayload["active_run"]; !ok {
			t.Fatalf("409 must carry the active run")
		}
		return
	}
	if secondStatus == http.StatusAccepted {
		return // first run already terminal; second accepted is fine
	}
	t.Fatalf("second run status=%d payload=%v, want 202 or 409", secondStatus, secondPayload)
}

func createChatSession(t *testing.T, client *http.Client, base, csrf string, projectID string) store.WorkspaceChatSession {
	t.Helper()
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+projectID+"/workspace-chat/sessions", bytes.NewReader([]byte(`{}`)))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var session store.WorkspaceChatSession
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	return session
}

// Viewer sessions must never trigger a delegated CLI turn.
func TestWorkspaceChatRunForbiddenForViewer(t *testing.T) {
	_, srv, _, project := workspaceChatTestEnv(t)
	base := srv.URL()
	// A fresh client without authentication gets 401; the route-level viewer
	// denial is covered by the shared route tests (enforceControl). Here we
	// verify unauthenticated access is refused at all.
	request, _ := http.NewRequest(http.MethodPost, workspaceChatRunURL(base, project.ID, "wchat_any"), bytes.NewReader([]byte(`{"content":"hi"}`)))
	response, err := (&http.Client{}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized && response.StatusCode != http.StatusForbidden {
		t.Fatalf("unauthenticated run status=%d, want 401/403", response.StatusCode)
	}
}

func workspaceChatRunCancelURL(base, projectID, sessionID, runID string) string {
	return base + "/api/v1/projects/" + projectID + "/workspace-chat/sessions/" + sessionID + "/runs/" + runID + "/cancel"
}

func postCancel(t *testing.T, client *http.Client, csrf, url string) (int, map[string]any) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader([]byte(`{}`)))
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

// Canceling a run that already reached a terminal state is idempotent: the
// endpoint returns the final state instead of failing or re-running anything.
func TestWorkspaceChatRunCancelIsIdempotentOnTerminalRun(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)

	status, accepted := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "cancele depois", "")
	if status != http.StatusAccepted {
		t.Fatalf("run status=%d, want 202", status)
	}
	runID, _ := accepted["id"].(string)
	if runID == "" {
		t.Fatalf("202 without run id: %v", accepted)
	}

	// Wait for the terminal state (this environment has no eligible resource,
	// so the delegated turn fails honestly).
	deadline := time.Now().Add(30 * time.Second)
	var terminal map[string]any
	for time.Now().Before(deadline) {
		response, err := client.Get(base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/runs/" + runID)
		if err != nil {
			t.Fatal(err)
		}
		var run map[string]any
		_ = json.NewDecoder(response.Body).Decode(&run)
		response.Body.Close()
		state, _ := run["status"].(string)
		if state == store.WorkspaceChatRunCompleted || state == store.WorkspaceChatRunFailed || state == store.WorkspaceChatRunCancelled {
			terminal = run
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if terminal == nil {
		t.Fatal("run never reached a terminal state")
	}

	cancelStatus, payload := postCancel(t, client, csrf, workspaceChatRunCancelURL(base, project.ID, session.ID, runID))
	if cancelStatus != http.StatusOK {
		t.Fatalf("cancel status=%d payload=%v, want 200", cancelStatus, payload)
	}
	if payload["status"] != terminal["status"] {
		t.Fatalf("idempotent cancel changed the terminal state: %v -> %v", terminal["status"], payload["status"])
	}
}

// Canceling an unknown run (or a run from another thread) is a 404, never a
// silent success.
func TestWorkspaceChatRunCancelUnknownRun(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)

	status, _ := postCancel(t, client, csrf, workspaceChatRunCancelURL(base, project.ID, session.ID, "wrun_missing"))
	if status != http.StatusNotFound {
		t.Fatalf("cancel of unknown run status=%d, want 404", status)
	}
}

// A GET on the cancel route is refused: cancellation is a state change.
func TestWorkspaceChatRunCancelRequiresPost(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)

	response, err := client.Get(workspaceChatRunCancelURL(base, project.ID, session.ID, "wrun_missing"))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusMethodNotAllowed && response.StatusCode != http.StatusNotFound {
		t.Fatalf("GET cancel status=%d, want 405/404", response.StatusCode)
	}
}

// OnResourceSelected must be reflected in the run row while the turn is
// still RUNNING: the UI polls this row, and "provider not chosen yet" for
// minutes was the review's finding. This environment has no eligible
// resource, so DelegateSingleTurn fails before dispatch — but with a
// registered resource the callback fires before the launch. The unit-level
// guarantee lives in nexus (callback before execution); here we assert the
// failed run still records terminal state and never a fabricated provider.
func TestWorkspaceChatRunFailedRunDoesNotFabricateProvider(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()

	body, _ := json.Marshal(map[string]string{"title": "Attribution"})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var session store.WorkspaceChatSession
	_ = json.NewDecoder(response.Body).Decode(&session)
	response.Body.Close()

	status, payload := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "teste", "")
	if status != http.StatusAccepted {
		t.Fatalf("run status=%d, want 202", status)
	}
	runID, _ := payload["id"].(string)
	deadline := time.Now().Add(30 * time.Second)
	var run map[string]any
	for time.Now().Before(deadline) {
		resp, err := client.Get(base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/runs/" + runID)
		if err != nil {
			t.Fatal(err)
		}
		run = map[string]any{}
		_ = json.NewDecoder(resp.Body).Decode(&run)
		resp.Body.Close()
		if s, _ := run["status"].(string); s == store.WorkspaceChatRunCompleted || s == store.WorkspaceChatRunFailed {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if s, _ := run["status"].(string); s != store.WorkspaceChatRunFailed {
		t.Fatalf("run status=%v, want FAILED (no resource in test env)", run["status"])
	}
	// A run that never dispatched must not claim a provider answered.
	if p, _ := run["provider"].(string); p != "" {
		t.Fatalf("failed run claims provider %q; attribution must be recorded, not fabricated", p)
	}
}

// Review item 1: the execution mode is the user's explicit consent gate.
// Unknown values are refused at the API boundary (fail closed), and SAFE
// (the default) stays legal — the refusal of a write task happens deeper,
// in the delegated turn, where it renders as an honest SYSTEM note.
func TestWorkspaceChatRunValidatesExecutionMode(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()

	body, _ := json.Marshal(map[string]string{"title": "Modes"})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var session store.WorkspaceChatSession
	_ = json.NewDecoder(response.Body).Decode(&session)
	response.Body.Close()

	post := func(content, executionMode string) int {
		payload := map[string]string{"content": content}
		if executionMode != "" {
			payload["execution_mode"] = executionMode
		}
		raw, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost,
			base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session.ID+"/run",
			bytes.NewReader(raw))
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	if status := post("run tests", "AUTOPILOT"); status != http.StatusBadRequest {
		t.Fatalf("unknown execution mode status=%d, want 400", status)
	}
	if status := post("run tests", "yolo"); status != http.StatusAccepted {
		t.Fatalf("explicit lowercase yolo must be accepted, status=%d", status)
	}
	// Fresh thread: the previous run may still be draining in the background
	// (one in-flight execution per thread is the admission rule).
	secondBody, _ := json.Marshal(map[string]string{"title": "Modes SAFE"})
	request, _ = http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions", bytes.NewReader(secondBody))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var session2 store.WorkspaceChatSession
	_ = json.NewDecoder(response.Body).Decode(&session2)
	response.Body.Close()
	safePost := func(content string) int {
		raw, _ := json.Marshal(map[string]string{"content": content})
		req, _ := http.NewRequest(http.MethodPost,
			base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session2.ID+"/run",
			bytes.NewReader(raw))
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if status := safePost("summarize the diff"); status != http.StatusAccepted {
		t.Fatalf("empty mode (SAFE default) must be accepted, status=%d", status)
	}
}

// First-use recovery: a reload (or a new tab) during an accepted run must be
// able to reattach to the live execution from the thread list instead of
// seeing an idle conversation; the listing carries the active run by id and
// the status endpoint reports it. An orphaned run (previous process gone) is
// reconciled to the canceled state on startup so reattach always terminates honestly.
func TestWorkspaceChatSessionListExposesActiveRunForReattach(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)

	// No provider is registered in this environment, so the run reaches a
	// terminal state quickly. Accept either an in-flight run visible in the
	// listing or no active run at all; the forbidden case is a listing that
	// hides an in-flight run (a reload would show an idle thread).
	status, payload := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "primeira mensagem", "")
	if status != http.StatusAccepted {
		t.Fatalf("run status=%d, want 202", status)
	}
	runID, _ := payload["id"].(string)

	response, err := client.Get(base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions")
	if err != nil {
		t.Fatal(err)
	}
	var sessions []map[string]any
	if err := json.NewDecoder(response.Body).Decode(&sessions); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if len(sessions) == 0 {
		t.Fatal("session list is empty")
	}
	found := false
	for _, item := range sessions {
		if item["id"] != session.ID {
			continue
		}
		found = true
		if active, ok := item["active_run"].(map[string]any); ok {
			if active["id"] != runID {
				t.Fatalf("active_run id=%v, want %s", active["id"], runID)
			}
		}
	}
	if !found {
		t.Fatal("session missing from the list")
	}
}

func TestWorkspaceChatAnswerRequiresDurableReply(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "Chat", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, expected string }{
		{"complete", store.WorkspaceChatRunCompleted},
		{"cancel first", store.WorkspaceChatRunCancelled},
		{"empty output", store.WorkspaceChatRunFailed},
		{"race", ""},
		{"insert fails", store.WorkspaceChatRunFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session, err := st.CreateWorkspaceChatSession(store.WorkspaceChatSession{ProjectID: project.ID, Title: tc.name})
			if err != nil {
				t.Fatal(err)
			}
			user, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{SessionID: session.ID, Role: store.WorkspaceChatUser, Content: "test"})
			if err != nil {
				t.Fatal(err)
			}
			run, _, err := st.CreateWorkspaceChatRun(store.WorkspaceChatRun{SessionID: session.ID, UserTurnID: user.ID, Status: store.WorkspaceChatRunRunning})
			if err != nil {
				t.Fatal(err)
			}
			result := &nexus.SingleTurnDelegateResult{Output: "answer", AgentID: "agent", Provider: "fixture", RuntimeID: "rt-1"}
			cancel := func() error {
				_, err := st.FinishWorkspaceChatRun(run.ID, store.WorkspaceChatRunCancelled, "", "", "", "", "user canceled")
				return err
			}
			var race chan error
			switch tc.name {
			case "race":
				race = make(chan error, 1)
				go func() { race <- cancel() }()
			case "cancel first":
				if err := cancel(); err != nil {
					t.Fatal(err)
				}
			case "empty output":
				result.Output = " "
			case "insert fails":
				if _, err := st.DB().Exec(`CREATE TRIGGER reject_answer BEFORE INSERT ON workspace_chat_turns
					WHEN NEW.role='ASSISTANT' BEGIN SELECT RAISE(ABORT,'private database error'); END;`); err != nil {
					t.Fatal(err)
				}
			}
			var notifications []string
			notifyOutcome := func(status, detail string) {
				if strings.Contains(detail, "private database error") {
					t.Fatal("notification leaked storage error")
				}
				replies, err := st.ListWorkspaceChatTurns(session.ID, 10)
				if err != nil {
					t.Fatal(err)
				}
				if status == store.WorkspaceChatRunCompleted && (len(replies) != 2 || replies[1].Role != store.WorkspaceChatAssistant) {
					t.Fatal("success announced before reply persisted")
				}
				notifications = append(notifications, status)
			}
			completeWorkspaceChatAnswer(st, run, result, nil, notifyOutcome)
			if race != nil {
				if err := <-race; err != nil {
					t.Fatal(err)
				}
			}
			completeWorkspaceChatAnswer(st, run, result, nil, notifyOutcome)
			final, err := st.GetWorkspaceChatRun(run.ID)
			if err != nil || final == nil {
				t.Fatalf("read final run: %v", err)
			}
			if tc.expected != "" && final.Status != tc.expected {
				t.Fatalf("status=%s, want %s", final.Status, tc.expected)
			}
			if tc.name == "race" && final.Status == store.WorkspaceChatRunFailed {
				t.Fatal("race did not elect a winner")
			}
			turns, err := st.ListWorkspaceChatTurns(session.ID, 10)
			if err != nil {
				t.Fatal(err)
			}
			if final.Status == store.WorkspaceChatRunCancelled {
				if len(turns) != 1 || len(notifications) != 0 {
					t.Fatal("late reply after cancellation")
				}
				return
			}
			if len(notifications) != 1 || notifications[0] != final.Status || len(turns) != 2 {
				t.Fatal("expected one notification and one terminal turn")
			}
			switch final.Status {
			case store.WorkspaceChatRunCompleted:
				if turns[1].Role != store.WorkspaceChatAssistant || turns[1].Content != "answer" || final.RuntimeID != "rt-1" || !strings.Contains(turns[1].PayloadJSON, run.ID) {
					t.Fatal("lost reply or attribution")
				}
			case store.WorkspaceChatRunFailed:
				if turns[1].Role != store.WorkspaceChatSystem || final.Error == "" || strings.Contains(final.Error+turns[1].Content, "private database error") {
					t.Fatal("missing or unsafe failure state")
				}
			default:
				t.Fatal("expected terminal run")
			}
		})
	}
}

func TestWorkspaceChatRunInsertFailureRollsBackUserTurn(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "admission.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "Chat", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	session, err := st.CreateWorkspaceChatSession(store.WorkspaceChatSession{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`CREATE TRIGGER reject_run BEFORE INSERT ON workspace_chat_runs BEGIN SELECT RAISE(ABORT,'admission error'); END;`); err != nil {
		t.Fatal(err)
	}
	h := NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	w := httptest.NewRecorder()
	h.handleWorkspaceChatRun(w, httptest.NewRequest(http.MethodPost, workspaceChatRunURL("", project.ID, session.ID), strings.NewReader(`{"content":"test","idempotency_key":"retry"}`)))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, want 500", w.Code)
	}
	turns, err := st.ListWorkspaceChatTurns(session.ID, 10)
	if err != nil || len(turns) != 0 {
		t.Fatalf("failed admission left %d turns: %v", len(turns), err)
	}
	if _, err := st.DB().Exec("DROP TRIGGER reject_run"); err != nil {
		t.Fatal(err)
	}
	accepted, replay, err := st.AdmitWorkspaceChatRun(session.ID, "retry", "test")
	if err != nil || replay || accepted == nil {
		t.Fatalf("retry after rollback failed: %v", err)
	}
	w = httptest.NewRecorder()
	h.handleWorkspaceChatRun(w, httptest.NewRequest(http.MethodPost, workspaceChatRunURL("", project.ID, session.ID),
		strings.NewReader(`{"content":"other","idempotency_key":"different"}`)))
	var conflict struct {
		Active store.WorkspaceChatRun `json:"active_run"`
	}
	if w.Code != http.StatusConflict || json.Unmarshal(w.Body.Bytes(), &conflict) != nil || conflict.Active.ID != accepted.ID {
		t.Fatal("a competing key must return 409 with the active run")
	}
	turns, err = st.ListWorkspaceChatTurns(session.ID, 10)
	if err != nil || len(turns) != 1 || turns[0].ID != accepted.UserTurnID {
		t.Fatal("competing request changed the thread")
	}
}

func TestWorkspaceChatRunBurst(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)
	url := workspaceChatRunURL(base, project.ID, session.ID)
	const clients = 8
	start := make(chan struct{})
	type outcome struct {
		status int
		id     string
		err    error
	}
	results := make(chan outcome, clients)
	for range clients {
		go func() {
			<-start
			req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(`{"content":"test","idempotency_key":"concurrent-key"}`))
			if err != nil {
				results <- outcome{err: err}
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-CSRF-Token", csrf)
			res, err := client.Do(req)
			if err != nil {
				results <- outcome{err: err}
				return
			}
			defer res.Body.Close()
			var run store.WorkspaceChatRun
			err = json.NewDecoder(res.Body).Decode(&run)
			results <- outcome{status: res.StatusCode, id: run.ID, err: err}
		}()
	}
	close(start)
	accepted := 0
	var id string
	for range clients {
		item := <-results
		if item.err != nil || item.id == "" || (item.status != http.StatusOK && item.status != http.StatusAccepted) {
			t.Errorf("expected a run or replay: %+v", item)
			continue
		}
		if id != "" && id != item.id {
			t.Error("same key returned different runs")
		}
		id = item.id
		if item.status == http.StatusAccepted {
			accepted++
		}
	}
	turns := fetchTurns(t, client, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session.ID+"/turns")
	users := 0
	for _, turn := range turns {
		if turn.Role == store.WorkspaceChatUser {
			users++
		}
	}
	if accepted != 1 || users != 1 {
		t.Fatalf("accepted=%d user turns=%d, want exactly one of each", accepted, users)
	}
}
