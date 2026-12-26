package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestMaestroBrowserSubmissionContract(t *testing.T) {
	raw, err := os.ReadFile("../../../web/src/nexus/testdata/maestro-submit.json")
	if err != nil {
		t.Fatal(err)
	}
	var body maestroRunSubmitBody
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.PlanID != "plan-test" || body.Revision != 1 || body.MaxCostUSD == nil || *body.MaxCostUSD != 0 || !body.ApprovedModelUse || body.ConfirmationToken != "preview-test" || len(body.Assignments) != 1 || body.Assignments[0] != (maestroRunAssignmentBody{"task-1", "codex", "chosen", "read-only", "fixture"}) {
		t.Fatal("unexpected browser submission contract")
	}
}

func TestMaestroAdmission(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix shell bridge fixture")
	}
	for _, n := range []int{1, 2, 8} {
		t.Run(fmt.Sprint(n), func(t *testing.T) { exerciseMaestroAdmission(t, n) })
	}
}

func exerciseMaestroAdmission(t *testing.T, n int) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	composer, err := st.CreateComposerSession(store.ComposerSession{ProjectID: project.ID, Title: "test", State: "FINALIZED"})
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := st.CreatePromptArtifact(store.PromptArtifact{SessionID: composer.ID, Content: "reviewed artifact"})
	if err != nil {
		t.Fatal(err)
	}
	phase := store.PlanPhase{}
	previewRows := []handoff.MaestroRouteAssignment{}
	choices := []handoff.MaestroWorkAssignment{}
	assignments := []maestroRunAssignmentBody{}
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("task-%d", i)
		phase.Packages = append(phase.Packages, store.WorkPackage{ID: id, Title: "Reviewed work", Goal: "Apply revisions", AcceptanceCriteria: []string{"tests pass"}})
		previewRows = append(previewRows, handoff.MaestroRouteAssignment{TaskID: id, ProviderID: "codex", Model: "default", Status: "READY_FOR_REVIEW", WorkspaceID: "ws-test", Branch: "main", HeadCommit: strings.Repeat("b", 40)})
		row := handoff.MaestroWorkAssignment{TaskID: id, ProviderID: "codex", Sandbox: "read-only", WorktreePath: "fixture"}
		choices = append(choices, row)
		assignments = append(assignments, maestroRunAssignmentBody(row))
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "reviewed", Status: "READY", ExecutionOwner: "MAESTRO", Phases: []store.PlanPhase{phase}, StructuredFacts: map[string]string{"nexus.source_artifact_id": artifact.ID, "nexus.source_artifact_revision": "1", "nexus.source_artifact_hash": artifact.Hash, "nexus.source_composer_session_id": composer.ID}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	digest := strings.Repeat("a", 64)
	result, err := json.Marshal(map[string]any{"schemaVersion": 1, "authority": "MAESTRO", "previewOnly": true, "executable": false, "approvalRequired": true, "ready": true, "assignments": previewRows, "plan": map[string]any{"authority": "MAESTRO", "artifact": map[string]any{"id": artifact.ID, "version": artifact.Version, "sha256": artifact.Hash}}})
	if err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
IFS= read -r line || exit 1
echo '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":1,"capabilities":{"plansRoutePreview":true,"runsSubmit":true,"runsSubmissionsPoll":true}}}'
IFS= read -r line || exit 2
case "$line" in
 *plans.routePreview*) if [ -f "` + calls + `.changed" ]; then echo '{"jsonrpc":"2.0","id":2,"result":` + strings.ReplaceAll(string(result), `"branch":"main"`, `"branch":"other"`) + `}' ; exit 0; fi; echo '{"jsonrpc":"2.0","id":2,"result":` + string(result) + `}' ;;
 *runs.submit*)
 printf '%s\n' "$line" >> "` + calls + `"
 [ -f "` + calls + `.drop" ] && exit 3
 if [ -f "` + calls + `.reject" ]; then echo '{"jsonrpc":"2.0","id":2,"error":{"code":-32000,"data":{"code":"WORKSPACE_RESERVED"}}}'; exit 0; fi
 echo '{"jsonrpc":"2.0","id":2,"result":{"schemaVersion":1,"submissionId":"submission-test","requestDigest":"` + digest + `","manifestId":"manifest-test","manifestDigest":"` + digest + `","approvalDigest":"` + digest + `","status":"PENDING_WORKER","workspaceFingerprint":"` + digest + `","branch":"main"}}' ;;
 *) exit 4 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "orquestrador-maestro"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("NEXUS_MAESTRO_BIN", filepath.Join(dir, "orquestrador-maestro"))
	for _, key := range []string{"NEXUS_FEATURES_ENABLED", "NEXUS_FEATURE_FLOW", "NEXUS_FEATURE_MISSIONS"} {
		t.Setenv(key, "true")
	}
	auth, _, err := NewAuthManagerWithStore("127.0.0.1", "0", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	operator, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	h := NexusHandler{auth: auth, nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	server := Server{auth: auth}
	post := func(session *Session, csrf, projectID, endpoint string, body any, code int) []byte {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/api/v1/projects/"+projectID+"/maestro/"+endpoint, bytes.NewReader(raw))
		req.Header.Set("X-Nexus-Session", session.ID)
		req.Header.Set(csrfHeaderName, csrf)
		rec := httptest.NewRecorder()
		server.routeProject(&h)(rec, req)
		if rec.Code != code {
			t.Fatalf("%s expected %d got %d: %s", endpoint, code, rec.Code, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	preview := func() string {
		t.Helper()
		data := post(operator, operator.CSRFToken, project.ID, "route-preview", map[string]any{"artifact_id": artifact.ID, "plan_id": plan.ID, "revision": 1, "max_cost_usd": 0, "assignments": choices, "proposal": map[string]any{"tasks": []any{}}}, 200)
		var res struct {
			Token string `json:"confirmation_token"`
		}
		if err := json.Unmarshal(data, &res); err != nil || res.Token == "" {
			t.Fatal("missing confirmation")
		}
		return res.Token
	}
	body := maestroRunSubmitBody{ArtifactID: artifact.ID, maestroTerms: maestroTerms{PlanID: plan.ID, Revision: 1, MaxCostUSD: new(float64)}, Assignments: assignments, ApprovedModelUse: true, ConfirmationToken: preview()}
	submit := func(b maestroRunSubmitBody, status int) {
		t.Helper()
		post(operator, operator.CSRFToken, project.ID, "runs", b, status)
	}
	post(operator, "", project.ID, "runs", body, 403)
	post(other, other.CSRFToken, project.ID, "runs", body, 409)
	other.Remote = true
	other.Role = RoleViewer
	post(other, other.CSRFToken, project.ID, "runs", body, 403)
	post(operator, operator.CSRFToken, "another-project", "runs", body, 404)
	bad := body
	bad.ApprovedModelUse = false
	submit(bad, 403)
	bad = body
	bad.Revision++
	submit(bad, 409)
	bad = body
	bad.MaxCostUSD = nil
	submit(bad, 409)
	for _, budget := range []float64{-1, 1, 101} {
		bad.MaxCostUSD = &budget
		submit(bad, 409)
	}
	bad = body
	bad.Assignments = append([]maestroRunAssignmentBody{}, assignments...)
	bad.Assignments[0].TaskID = "missing"
	submit(bad, 409)
	bad.Assignments[0] = assignments[0]
	bad.Assignments[0].ProviderID = "other"
	submit(bad, 409)
	if n > 1 {
		bad.Assignments[0] = assignments[1]
		submit(bad, 409)
		bad.Assignments = assignments[1:]
		submit(bad, 409)
	}
	bad.Assignments = append(append([]maestroRunAssignmentBody{}, assignments...), assignments[0])
	submit(bad, 409)
	if _, err := os.Stat(calls); !os.IsNotExist(err) {
		t.Fatal("invalid requests reached the Bridge")
	}
	if err := os.WriteFile(calls+".changed", nil, 0600); err != nil {
		t.Fatal(err)
	}
	submit(body, 409)
	if _, err := os.Stat(calls); !os.IsNotExist(err) {
		t.Fatal("changed branch reached runs.submit")
	}
	if err := os.Remove(calls + ".changed"); err != nil {
		t.Fatal(err)
	}
	body.ConfirmationToken = preview()
	submit(body, 200)
	submit(body, 409)
	if err := st.DeleteWorkPlanExpected(plan.ID, 1); err != store.ErrPlanDeleteProtected {
		t.Fatalf("review deletion = %v", err)
	}
	if report, err := st.VerifyAuditChain(); err != nil || report.Entries < 2 {
		t.Fatalf("missing approval or receipt: %+v %v", report, err)
	}
	readCalls := func(num int) {
		t.Helper()
		data, err := os.ReadFile(calls)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Count(data, []byte("\n")) != num || bytes.Count(data, []byte("nexus-"+artifact.ID+"-"+artifact.Hash[:16])) != num || bytes.Count(data, []byte(`"maxCostUSD":0`)) != num || bytes.Count(data, []byte(`"objective":"Apply revisions"`)) != num*n {
			t.Fatal("unexpected number, budget, projection or identity of submissions")
		}
	}
	readCalls(1)
	if n == 1 {
		body.ConfirmationToken = preview()
		if err := os.WriteFile(calls+".drop", nil, 0600); err != nil {
			t.Fatal(err)
		}
		submit(body, 503)
		submit(body, 409)
		readCalls(2)
		if err := os.Remove(calls + ".drop"); err != nil {
			t.Fatal(err)
		}
		// A fresh review, even under a new controller, cannot settle a
		// missing acknowledgement. No second outbound call is allowed.
		operator, err = auth.CreateSession()
		if err != nil {
			t.Fatal(err)
		}
		body.ConfirmationToken = preview()
		conflict := post(operator, operator.CSRFToken, project.ID, "runs", body, 409)
		if !bytes.Contains(conflict, []byte("ADMISSION_UNCONFIRMED")) {
			t.Fatal("missing reconciliation notice")
		}
		readCalls(2)
	}
	if n == 2 {
		// An explicit rejection is different from a missing response.
		if err := os.WriteFile(calls+".reject", nil, 0600); err != nil {
			t.Fatal(err)
		}
		body.ConfirmationToken = preview()
		submit(body, 409)
		readCalls(2)
		if err := os.Remove(calls + ".reject"); err != nil {
			t.Fatal(err)
		}
		body.ConfirmationToken = preview()
		submit(body, 200)
		readCalls(3)
	}
	body.ConfirmationToken = preview()
	if _, _, err := st.UpdateWorkPlan(*plan, "revised"); err != nil {
		t.Fatal(err)
	}
	submit(body, 409)
	switch n {
	case 1:
		readCalls(2)
	case 2:
		readCalls(3)
	default:
		readCalls(1)
	}
}
