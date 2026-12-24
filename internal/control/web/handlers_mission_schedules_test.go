package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestMissionSchedulesHTTP(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedules.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "Fixture", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Review", Status: "READY"})
	if err != nil {
		t.Fatal(err)
	}
	h := NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	request := func(t *testing.T, body map[string]any, want int) []byte {
		t.Helper()
		method := http.MethodPost
		if body == nil {
			method = http.MethodGet
		}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.handleMissionSchedules(w, httptest.NewRequest(method, "/api/v1/schedules", bytes.NewReader(raw)))
		if w.Code != want {
			t.Fatalf("%s status %d, want %d", method, w.Code, want)
		}
		return w.Body.Bytes()
	}
	create := func(t *testing.T, extra map[string]any) store.MissionSchedule {
		t.Helper()
		body := map[string]any{"mode": "WHEN_RESOURCES", "plan_id": plan.ID, "plan_revision": plan.CurrentRevision}
		for key, val := range extra {
			body[key] = val
		}
		var item store.MissionSchedule
		data := request(t, body, http.StatusCreated)
		if err := json.Unmarshal(data, &item); err != nil {
			t.Fatal(err)
		}
		if item.ID == "" || item.Status != store.SchedulePending {
			t.Fatal("expected pending schedule")
		}
		return item
	}
	if got := request(t, nil, http.StatusOK); !bytes.Equal(bytes.TrimSpace(got), []byte("[]")) {
		t.Fatalf("empty agenda should be an array, got %s", got)
	}
	t.Run("partial contract", func(t *testing.T) {
		for _, overrides := range []map[string]any{
			{"allow_tool_auto_approval": false, "auto_remediate": false, "package_timeout_seconds": 17},
			{"max_retries": 0, "allow_tool_auto_approval": false, "auto_remediate": false, "package_timeout_seconds": 17},
		} {
			item := create(t, map[string]any{"contract": overrides})
			saved, err := st.GetMissionSchedule(item.ID)
			if err != nil {
				t.Fatal(err)
			}
			var payload struct {
				Contract runner.AutonomyContract `json:"contract"`
			}
			if err := json.Unmarshal([]byte(saved.ContractJSON), &payload); err != nil {
				t.Fatal(err)
			}
			c := payload.Contract
			if c.AllowToolAutoApproval || c.AutoRemediate || c.PackageTimeoutSeconds != 17 || !c.RequireVerification || c.MaxRetries != runner.DefaultAutonomyContract().MaxRetries {
				t.Fatalf("unexpected persisted policy: %+v", c)
			}
		}
	})
	t.Run("legacy policy with explicit retries", func(t *testing.T) {
		item := create(t, map[string]any{"contract": map[string]any{"max_retries": 1}})
		var payload struct {
			Contract runner.AutonomyContract `json:"contract"`
		}
		if err := json.Unmarshal([]byte(item.ContractJSON), &payload); err != nil {
			t.Fatal(err)
		}
		c := payload.Contract
		if c.AllowToolAutoApproval || c.AutoRemediate || c.MaxRetries != 1 {
			t.Fatal("legacy permissions or retry limit changed")
		}
		request(t, map[string]any{"contract": "invalid"}, http.StatusBadRequest)
	})
	t.Run("private admission token", func(t *testing.T) {
		const token = "synthetic-budget-confirmation"
		item := create(t, map[string]any{"cost_confirmation_token": token})
		saved, err := st.GetMissionSchedule(item.ID)
		if err != nil || !strings.Contains(saved.ContractJSON, token) {
			t.Fatal("admission token not retained for the scheduler")
		}
		visible := request(t, nil, http.StatusOK)
		if strings.Contains(item.ContractJSON, token) || bytes.Contains(visible, []byte(token)) {
			t.Fatal("private token returned over HTTP")
		}
		var public struct {
			Revision int                     `json:"plan_revision"`
			Contract runner.AutonomyContract `json:"contract"`
		}
		if err := json.Unmarshal([]byte(item.ContractJSON), &public); err != nil || public.Revision != plan.CurrentRevision || !public.Contract.RequireVerification {
			t.Fatal("public schedule lost the revision or default policy")
		}
	})
	t.Run("claim wins", func(t *testing.T) {
		item := create(t, nil)
		if ok, err := st.ClaimMissionSchedule(item.ID); err != nil || !ok {
			t.Fatal("claim failed")
		}
		cancel := map[string]any{"cancel_id": item.ID}
		request(t, cancel, http.StatusConflict)
		if err := st.BindMissionScheduleRun(item.ID, "scheduled-run"); err != nil {
			t.Fatal(err)
		}
		request(t, cancel, http.StatusConflict)
		if err := st.UpdateMissionScheduleStatus(item.ID, store.ScheduleCompleted); err != nil {
			t.Fatal(err)
		}
		request(t, cancel, http.StatusConflict)
		saved, err := st.GetMissionSchedule(item.ID)
		if err != nil || saved.RunID != "scheduled-run" || saved.Status != store.ScheduleCompleted {
			t.Fatal("lost schedule state")
		}
	})
	t.Run("cancel wins while feature disabled", func(t *testing.T) {
		item := create(t, nil)
		t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
		cancel := map[string]any{"cancel_id": item.ID}
		request(t, cancel, http.StatusOK)
		request(t, cancel, http.StatusOK)
		if ok, err := st.ClaimMissionSchedule(item.ID); err != nil || ok {
			t.Fatal("canceled schedule claimed")
		}
		if err := st.FailMissionSchedule(item.ID, "stale dependency failure"); err == nil {
			t.Fatal("stale failure replaced cancellation")
		}
		saved, err := st.GetMissionSchedule(item.ID)
		if err != nil || saved.Status != store.ScheduleCanceled || saved.AttemptCount != 0 {
			t.Fatal("unexpected cancellation state")
		}
	})
}
