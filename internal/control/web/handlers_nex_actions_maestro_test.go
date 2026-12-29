package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type nexMaestroFixture struct {
	h               *NexusHandler
	session         *Session
	project         store.Project
	row             handoff.MaestroSubmissionStatus
	snapshotProject string
	bridge          nexMaestroActions
	ledger          string
	polls           int
	cancels         int
}

func newNexMaestroFixture(t *testing.T) *nexMaestroFixture {
	t.Helper()
	t.Setenv("NEXUS_REMOTE_ORIGIN", "")
	h, state := nexAgentPageFixture(t)
	st := h.nexus.Store()
	project, err := st.GetProject(state.ProjectID)
	if err != nil {
		t.Fatal(err)
	}
	project.MaestroMode = store.MaestroOrchestrate
	if err := st.UpdateProject(project); err != nil {
		t.Fatal(err)
	}
	h.auth, _, err = NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	session, err := h.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	f := &nexMaestroFixture{h: h, session: session, project: project,
		ledger: filepath.Join(t.TempDir(), "receipts.json"), snapshotProject: "project-maestro",
		row: handoff.MaestroSubmissionStatus{SchemaVersion: 1, Authority: "MAESTRO", Owner: "MAESTRO", SubmissionID: "submission-01",
			Status: "DISPATCHED", RunID: "run-1", TaskCount: 1, Providers: []string{"private-provider"}, ResultEvidence: "RUN_STORE_OBSERVED"},
	}
	h.nexActions = nexus.NewNexActionService(f.ledger)
	f.bridge.poll = func(_ context.Context, workspace, cursor string, limit, offset int) (handoff.MaestroSubmissionSnapshot, error) {
		f.polls++
		if workspace != project.CanonicalPath || cursor != "" || limit != 100 || offset != 0 {
			t.Fatalf("unexpected workspace or page: %q", workspace)
		}
		return handoff.MaestroSubmissionSnapshot{ProjectID: f.snapshotProject, Submissions: []handoff.MaestroSubmissionStatus{f.row}}, nil
	}
	f.bridge.cancel = func(_ context.Context, workspace, id string) (handoff.MaestroSubmissionStatus, error) {
		f.cancels++
		if workspace != project.CanonicalPath || id != f.row.SubmissionID {
			t.Fatalf("unexpected cancellation target: %q, %q", workspace, id)
		}
		row := f.row
		row.Status = "CANCEL_REQUESTED"
		return row, nil
	}
	return f
}

func (f *nexMaestroFixture) post(t *testing.T, action, body string, want int) nexus.NexActionReceipt {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/v1/nex/actions/"+action, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:4321"
	req.Header.Set("Authorization", "Bearer "+f.session.ID)
	req.Header.Set(csrfHeaderName, f.session.CSRFToken)
	w := httptest.NewRecorder()
	if action == "propose" {
		f.h.proposeNexAction(w, req, f.bridge)
	} else {
		f.h.confirmNexAction(w, req, f.bridge)
	}
	if w.Code != want {
		t.Fatalf("HTTP %d, want %d, response %s", w.Code, want, w.Body.String())
	}
	for _, forbidden := range []string{f.session.ID, f.project.CanonicalPath, "private-provider", "bound_session"} {
		if strings.Contains(w.Body.String(), forbidden) {
			t.Fatalf("private data in response: %s", w.Body.String())
		}
	}
	var data struct {
		Receipt nexus.NexActionReceipt `json:"receipt"`
	}
	if want < 300 {
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
	}
	return data.Receipt
}

func (f *nexMaestroFixture) propose(t *testing.T, action string, want int) nexus.NexActionReceipt {
	t.Helper()
	return f.post(t, "propose", fmt.Sprintf(`{"action_id":%q,"params":{"project_id":%q,"submission_id":"submission-01"}}`, action, f.project.ID), want)
}

func (f *nexMaestroFixture) confirm(t *testing.T, receiptID string) nexus.NexActionReceipt {
	t.Helper()
	return f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true,"confirm_submission_id":"submission-01"}`, receiptID), http.StatusOK)
}

func TestNexActionMaestroCancellationBoundToReviewAndController(t *testing.T) {
	f := newNexMaestroFixture(t)
	p := f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusCreated)
	if p.Status != nexus.NexActionStatusProposed || p.Params["status"] != f.row.Status || p.Params["revision"] == "" || f.cancels != 0 {
		t.Fatal(p)
	}
	raw, err := os.ReadFile(f.ledger)
	if err != nil || strings.Contains(string(raw), f.session.ID) || strings.Contains(string(raw), "private-provider") {
		t.Fatal("private data in ledger", err)
	}
	f.h.nexActions = nexus.NewNexActionService(f.ledger)
	owner := f.session
	f.session, err = f.h.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if len(f.h.nexActions.ReceiptsForSession(f.session.ID)) != 0 {
		t.Fatal("another session saw the receipt")
	}
	f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":false}`, p.ReceiptID), http.StatusNotFound)
	f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true,"confirm_submission_id":"submission-01"}`, p.ReceiptID), http.StatusNotFound)
	f.session = owner
	f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true}`, p.ReceiptID), http.StatusForbidden)
	f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true,"confirm_submission_id":"submission-02"}`, p.ReceiptID), http.StatusForbidden)
	if f.cancels != 0 || f.polls != 1 {
		t.Fatal("unexpected dispatch before confirmation")
	}
	if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusApproved {
		t.Fatal(got)
	}
	f.h.nexActions = nexus.NewNexActionService(f.ledger)
	if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusApproved || f.cancels != 1 || f.polls != 2 {
		t.Fatal(got, f.cancels, f.polls)
	}
}

func TestNexActionMaestroReadAndPermission(t *testing.T) {
	f := newNexMaestroFixture(t)
	f.project.MaestroMode = store.MaestroAssist
	if err := f.h.nexus.Store().UpdateProject(f.project); err != nil {
		t.Fatal(err)
	}
	f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusForbidden)
	f.post(t, "propose", `{"action_id":"read_maestro_submission","params":{"project_id":"missing","submission_id":"submission-01"}}`, http.StatusForbidden)
	f.post(t, "propose", `{"action_id":"cancel_maestro_submission","params":{"project_id":"fake","submission_id":"submission-01","workspace":"another"}}`, http.StatusBadRequest)
	if f.polls != 0 || f.cancels != 0 {
		t.Fatal("unauthorized bridge call")
	}
	p := f.propose(t, nexus.NexReadMaestroSubmission, http.StatusCreated)
	got := f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true}`, p.ReceiptID), http.StatusOK)
	if got.Status != nexus.NexActionStatusExecuted || !strings.Contains(got.Summary, "DISPATCHED") || f.cancels != 0 {
		t.Fatal(got)
	}
	f.project.MaestroMode = store.MaestroOff
	if err := f.h.nexus.Store().UpdateProject(f.project); err != nil {
		t.Fatal(err)
	}
	f.propose(t, nexus.NexReadMaestroSubmission, http.StatusForbidden)
}

func TestNexActionMaestroChangedTargetsAndDenial(t *testing.T) {
	f := newNexMaestroFixture(t)
	p := f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusCreated)
	f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":false}`, p.ReceiptID), http.StatusOK)
	if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusDenied {
		t.Fatal(got)
	}
	for _, change := range []func(){
		func() { f.row.UpdatedAt = "2026-12-28T10:00:00Z" },
		func() { f.snapshotProject = "another-proj" },
		func() { f.row.Status = "COMPLETED" },
	} {
		p := f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusCreated)
		change()
		if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusUnavailable || f.cancels != 0 {
			t.Fatal(got)
		}
	}
	f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusConflict)
}

func TestNexActionMaestroLostCancellationAckOnlyPolls(t *testing.T) {
	f := newNexMaestroFixture(t)
	f.bridge.cancel = func(context.Context, string, string) (handoff.MaestroSubmissionStatus, error) {
		f.cancels++
		f.row.Status = "CANCELLED" //nolint:misspell // Canonical Maestro Bridge status.
		return handoff.MaestroSubmissionStatus{}, errors.New("ack lost")
	}
	p := f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusCreated)
	if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusExecuted || f.cancels != 1 || f.polls != 3 {
		t.Fatal(got, f.cancels, f.polls)
	}
}

func TestNexActionMaestroRejectsUnverifiedSessionsAndUnavailableEvidence(t *testing.T) {
	f := newNexMaestroFixture(t)
	body := fmt.Sprintf(`{"action_id":%q,"params":{"project_id":%q,"submission_id":"submission-01"}}`, nexus.NexCancelMaestroSubmission, f.project.ID)
	for _, tc := range []struct{ remote, csrf string }{
		{"127.0.0.1:4321", ""},
		{"192.0.2.1:4321", f.session.CSRFToken},
	} {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/v1/nex/actions/propose", strings.NewReader(body))
		r.RemoteAddr = tc.remote
		r.Header.Set("Authorization", "Bearer "+f.session.ID)
		r.Header.Set(csrfHeaderName, tc.csrf)
		w := httptest.NewRecorder()
		f.h.proposeNexAction(w, r, f.bridge)
		if w.Code != http.StatusForbidden || f.polls != 0 || f.cancels != 0 {
			t.Fatal("unverified session reached Maestro", w.Code, f.polls, f.cancels)
		}
	}

	f.bridge.poll = func(context.Context, string, string, int, int) (handoff.MaestroSubmissionSnapshot, error) {
		return handoff.MaestroSubmissionSnapshot{}, errors.New("private-provider")
	}
	f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusServiceUnavailable)
	if len(f.h.nexActions.ReceiptsForSession(f.session.ID)) != 0 || f.cancels != 0 {
		t.Fatal("unavailable Maestro produced an actionable proposal")
	}
}

func TestNexActionMaestroRevokedProjectModeOrWrongAckCannotClaimSuccess(t *testing.T) {
	f := newNexMaestroFixture(t)
	p := f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusCreated)
	f.project.MaestroMode = store.MaestroAssist
	if err := f.h.nexus.Store().UpdateProject(f.project); err != nil {
		t.Fatal(err)
	}
	if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusUnavailable || f.cancels != 0 {
		t.Fatal(got, f.cancels)
	}
	f.project.MaestroMode = store.MaestroOrchestrate
	if err := f.h.nexus.Store().UpdateProject(f.project); err != nil {
		t.Fatal(err)
	}
	f.bridge.cancel = func(context.Context, string, string) (handoff.MaestroSubmissionStatus, error) {
		f.cancels++
		row := f.row
		row.SubmissionID = "submission-wrong"
		row.Status = "CANCELLED" //nolint:misspell // Canonical Maestro Bridge status.
		return row, nil
	}
	p = f.propose(t, nexus.NexCancelMaestroSubmission, http.StatusCreated)
	if got := f.confirm(t, p.ReceiptID); got.Status != nexus.NexActionStatusUnavailable || f.cancels != 1 {
		t.Fatal(got, f.cancels)
	}
}
