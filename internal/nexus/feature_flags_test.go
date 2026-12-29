package nexus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

func TestAdvancedFeatureRegistryRejectsUnknownFlags(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_UNKNOWN", "true")
	if AdvancedFeatureEnabled("UNKNOWN") {
		t.Fatal("unregistered features must remain disabled")
	}
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	if !AdvancedFeatureEnabled(FeatureMissions) || !AdvancedFeatureSnapshot().Features[FeatureMissions] {
		t.Fatal("explicit opt-in must agree with effective snapshot")
	}
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	for feature, enabled := range AdvancedFeatureSnapshot().Features {
		if enabled {
			t.Fatalf("global gate failed for %s", feature)
		}
	}
}

func TestFeatureSettingsFileLockSerializesIndependentWriters(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	firstUnlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	secondStarted := make(chan struct{})
	secondAcquired := make(chan error, 1)
	go func() {
		close(secondStarted)
		unlock, lockErr := lockFeatureSettingsFile()
		if lockErr == nil {
			unlock()
		}
		secondAcquired <- lockErr
	}()
	<-secondStarted
	select {
	case err := <-secondAcquired:
		firstUnlock()
		if err != nil {
			t.Fatal(err)
		}
		t.Fatal("second writer acquired the feature settings lock before the first released it")
	case <-time.After(50 * time.Millisecond):
	}
	firstUnlock()
	select {
	case err := <-secondAcquired:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("second writer did not acquire the feature settings lock after release")
	}
}

func TestFeatureSettingsFileLockCreatesDataDirectory(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "nested", "nexus-state")
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	unlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	if info, err := os.Stat(filepath.Join(dataDir, "features.lock")); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("feature lock file was not created in the missing data directory: info=%v err=%v", info, err)
	}
}

func TestFeatureSettingsFileLockHonorsContextCancellation(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	unlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	lockDone := make(chan error, 1)
	go func() {
		close(started)
		acquired, lockErr := lockFeatureSettingsFileContext(ctx)
		if lockErr == nil {
			acquired()
		}
		lockDone <- lockErr
	}()
	<-started
	time.Sleep(25 * time.Millisecond)
	cancel()
	select {
	case err := <-lockDone:
		unlock()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled lock wait returned %v", err)
		}
	case <-time.After(time.Second):
		unlock()
		t.Fatal("file lock wait did not honor context cancellation")
	}
}

func TestNexV2EnabledDefaultsOffAndRequiresExplicitOptIn(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "true")
	if NexV2Enabled() || AdvancedFeatureSnapshot().Features[FeatureNexV2] {
		t.Fatal("NEX_V2 must remain disabled without the explicit global opt-in")
	}
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "true")
	if NexV2Enabled() {
		t.Fatal("global feature gate must override the NEX_V2 opt-in")
	}
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	if !NexV2Enabled() || !AdvancedFeatureSnapshot().Features[FeatureNexV2] {
		t.Fatal("global and NEX_V2 opt-ins must agree with the effective snapshot")
	}
	t.Setenv("NEXUS_FEATURE_NEX_V2", "false")
	if NexV2Enabled() {
		t.Fatal("explicit NEX_V2 opt-out must roll back to the legacy HUD")
	}
}

func TestNexV2StaysOffWhenOnlyGlobalFeatureGateIsEnabled(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "")

	snapshot := AdvancedFeatureSnapshot()
	if NexV2Enabled() || snapshot.Features[FeatureNexV2] {
		t.Fatal("global feature gate alone must not enable NEX_V2")
	}
	if snapshot.Sources[FeatureNexV2] != FeatureFromDefault {
		t.Fatalf("NEX_V2 source=%q, want default", snapshot.Sources[FeatureNexV2])
	}
}

func TestNexV2SettingsCannotBypassGlobalOptIn(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "")
	if err := SetAdvancedFeature(FeatureNexV2, true); !errors.Is(err, ErrFeatureLocked) {
		t.Fatalf("NEX_V2 settings bypassed global opt-in: %v", err)
	}
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	if err := SetAdvancedFeature(FeatureNexV2, true); err != nil {
		t.Fatalf("could not persist NEX_V2 after global opt-in: %v", err)
	}
	if !NexV2Enabled() {
		t.Fatal("saved NEX_V2 opt-in did not enable the presenter")
	}
}

func TestDisabledMissionsCannotReachDomainSideEffects(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	// No store or executor: all guarded paths must fail before touching either.
	n := &Nexus{}
	ctx := context.Background()
	contract := runner.DefaultAutonomyContract()
	_, err := n.StartMissionRun(ctx, "plan", "", contract, true)
	if !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("start mission: %v", err)
	}
	_, err = n.StartMissionRunApprovedWithOptions(ctx, "plan", 1, "", contract, true, MissionAdmissionOptions{})
	if !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("approved start: %v", err)
	}
	_, err = n.StartDispatch(ctx, DispatchRequest{})
	if !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("dispatch: %v", err)
	}
	_, err = n.ResumeMissionRun(ctx, "legacy")
	if !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("resume: %v", err)
	}
	_, _, err = n.ResolveMissionInterventionWithOutcome(ctx, "legacy", "decision", 1, "approve", "user")
	if !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("intervention: %v", err)
	}
	_, err = n.ScheduleMissionWithOptions(ctx, "plan", 1, ScheduleWhenResources, nil, "", "", contract, MissionAdmissionOptions{})
	if !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("schedule: %v", err)
	}
	if w := n.startMissionWorker("legacy"); w != nil {
		t.Fatal("disabled mission must not start a worker")
	}
	if err := n.RecoverMissionRuns(ctx); err != nil {
		t.Fatalf("disabled recovery should be a no-op: %v", err)
	}
	n.StartScheduleLoop()
	if n.scheduleCancel != nil {
		t.Fatal("disabled scheduler started")
	}
}
