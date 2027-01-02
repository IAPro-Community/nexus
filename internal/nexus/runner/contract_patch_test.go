package runner

import (
	"reflect"
	"testing"
)

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }

func TestApplyAutonomyContractPatchPreservesSafeDefaultsAndExplicitValues(t *testing.T) {
	patch := &AutonomyContractPatch{
		MaxRetries:          intPtr(5),
		RequireVerification: boolPtr(false),
		AllowGitPush:        boolPtr(true),
	}

	got := ApplyAutonomyContractPatch(patch)
	defaults := DefaultAutonomyContract()

	if got.MaxRetries != 5 {
		t.Fatalf("expected explicit max retries 5, got %d", got.MaxRetries)
	}
	if got.MaxTotalIterations != defaults.MaxTotalIterations {
		t.Fatalf("expected omitted max total iterations to inherit %d, got %d", defaults.MaxTotalIterations, got.MaxTotalIterations)
	}
	if got.RequireVerification {
		t.Fatal("explicit false require_verification must be preserved")
	}
	if !got.DisallowDestructiveGit {
		t.Fatal("omitted disallow_destructive_git must inherit safe true default")
	}
	if !got.AllowGitPush {
		t.Fatal("explicit allow_git_push=true must be preserved")
	}
	if got.AllowDeploy || got.AllowExternalNetwork || got.AllowSecretAccess || got.AllowPaidServices {
		t.Fatal("dangerous permissions omitted from patch must remain denied")
	}
}

func TestApplyAutonomyContractPatchNilReturnsDefaults(t *testing.T) {
	got := ApplyAutonomyContractPatch(nil)
	want := DefaultAutonomyContract()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nil patch should return defaults: got %#v want %#v", got, want)
	}
}

func TestLegacyDefaultMissionContractAllowsRetryReview(t *testing.T) {
	contract := DefaultAutonomyContract()
	contract.AllowedHumanOperations = []InterventionOperation{
		InterventionRetrySafePackage,
		InterventionReplanPackage,
		InterventionConfirmExternalOutcome,
		InterventionVerifyCompletedWithoutReplay,
	}
	if !contract.AllowsHumanOperation(InterventionRetryReview) {
		t.Fatal("legacy default Mission contract must allow safe retry of an uncertain review")
	}
}

func TestSeptemberLegacyMissionContractAllowsRetryReview(t *testing.T) {
	contract := AutonomyContract{AllowedHumanOperations: []InterventionOperation{
		InterventionRetrySafePackage,
		InterventionReplanPackage,
		InterventionConfirmExternalOutcome,
	}}
	if !contract.AllowsHumanOperation(InterventionRetryReview) {
		t.Fatal("the three-operation legacy default must allow safe retry of an uncertain review")
	}
}

func TestRestrictedMissionContractDoesNotInheritRetryReview(t *testing.T) {
	contract := AutonomyContract{AllowedHumanOperations: []InterventionOperation{InterventionRetrySafePackage}}
	if contract.AllowsHumanOperation(InterventionRetryReview) {
		t.Fatal("restricted Mission contract must not gain review retry permission")
	}
}
