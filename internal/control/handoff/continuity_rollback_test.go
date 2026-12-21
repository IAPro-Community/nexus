package handoff

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

type rollbackJournalCheckingLauncher struct {
	reg       *registry.Registry
	sourceID  string
	calls     int
	operation registry.ContinuityOperation
}

func TestContinuityReservationLabelsDropsOriginJournal(t *testing.T) {
	origin := map[string]string{
		"role":                       "reviewer",
		"nexus.continuity_pending":   "true",
		"nexus.continuity_claim":     "origin-token",
		"nexus.continuity_reason":    "TEST",
		"nexus.continuity_operation": `{"id":"origin-operation"}`,
	}
	successor := continuityReservationLabels(origin)
	if successor["role"] != "reviewer" {
		t.Fatalf("ordinary origin labels were not preserved: %+v", successor)
	}
	for _, key := range []string{
		"nexus.continuity_pending", "nexus.continuity_claim",
		"nexus.continuity_reason", "nexus.continuity_operation",
	} {
		if _, inherited := successor[key]; inherited {
			t.Fatalf("successor inherited origin continuity state %q: %+v", key, successor)
		}
	}
	if origin["nexus.continuity_operation"] == "" {
		t.Fatal("building successor labels mutated the origin journal")
	}
}

func (l *rollbackJournalCheckingLauncher) Launch(_ context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	l.calls++
	operation, found, err := l.reg.ContinuityOperation(l.sourceID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("recovery journal disappeared before rollback launch")
	}
	l.operation = operation
	if operation.Stage != registry.ContinuityTargetStarting || operation.Kind != "rollback" ||
		operation.PlannedSuccessorID != opts.RuntimeID || operation.TargetProvider != opts.ProviderID ||
		operation.TargetProfile != opts.ProfileID {
		return nil, fmt.Errorf("rollback launch was not durably planned: operation=%+v launch=%+v", operation, opts)
	}
	return &registry.RuntimeSession{
		RuntimeID:         opts.RuntimeID,
		AgentID:           opts.AgentID,
		ProjectID:         opts.ProjectID,
		ProviderID:        opts.ProviderID,
		ProfileID:         opts.ProfileID,
		ProviderSessionID: opts.ProviderSessionID,
		Workspace:         opts.Workspace,
		State:             registry.StateRunning,
		PID:               os.Getpid(),
		Labels:            opts.Labels,
	}, nil
}

func TestAccountRollbackPersistsRecoveryTargetBeforeLaunch(t *testing.T) {
	const sourceID = "rollback-journal-source"
	reg := registry.NewRegistry("")
	source := registry.RuntimeSession{
		RuntimeID:         sourceID,
		ProviderID:        "codex",
		ProfileID:         "synthetic",
		ProviderSessionID: "synthetic-session",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               1 << 30,
		Labels:            map[string]string{"nexus.continuity_hops": "1"},
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	claimed, err := reg.ClaimContinuity(sourceID, "rollback-token", "TEST")
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginContinuity(registry.ContinuityOperation{
		ID:                   "rollback-operation",
		Token:                "rollback-token",
		Stage:                registry.ContinuityPrepared,
		Kind:                 "account",
		SourceRuntimeID:      sourceID,
		SourceProvider:       claimed.ProviderID,
		SourceProfile:        claimed.ProfileID,
		SourceAccountScope:   claimed.AccountScope,
		SourcePID:            claimed.PID,
		SourceGeneration:     claimed.ProviderGeneration,
		SourceHostPID:        claimed.HostPID,
		SourceHostGeneration: claimed.HostGeneration,
		TargetProvider:       "claude",
		TargetProfile:        "failed-target",
		PlannedSuccessorID:   "failed-target-runtime",
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(sourceID, "rollback-token", registry.ContinuityOperation{
		Stage: registry.ContinuityTargetStarting,
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(sourceID, registry.StateHandoff); err != nil {
		t.Fatal(err)
	}
	claimed, err = reg.GetAuthoritative(sourceID)
	if err != nil {
		t.Fatal(err)
	}
	launch := &rollbackJournalCheckingLauncher{reg: reg, sourceID: sourceID}
	service := NewService(Dependencies{Registry: reg, Launcher: launch})
	tx := &Transaction{}
	err = tx.rollback(context.Background(), driver.NewCodexDriver(), claimed, service, fmt.Errorf("synthetic target failure"))
	if err == nil || !strings.Contains(err.Error(), "ROLLED_BACK") {
		t.Fatalf("expected safe rollback result, got %v", err)
	}
	if launch.calls != 1 {
		t.Fatalf("rollback launcher called %d times", launch.calls)
	}
	operation, found, err := reg.ContinuityOperation(sourceID)
	if err != nil || !found {
		t.Fatalf("recovery operation was lost: found=%t err=%v", found, err)
	}
	if operation.Stage != registry.ContinuityCompleted || operation.Kind != "rollback" ||
		operation.Outcome != "ROLLED_BACK" || operation.SuccessorRuntimeID == "" ||
		operation.SuccessorRuntimeID != launch.operation.PlannedSuccessorID {
		t.Fatalf("rollback journal did not complete against its planned successor: %+v", operation)
	}
}
