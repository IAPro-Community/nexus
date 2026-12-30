package desktop

import (
	"errors"
	"testing"
)

func TestNexV2DesktopFlagDefaultsOnWithOptOutAndMutualExclusion(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "")
	if !NexV2DesktopEnabled() {
		t.Fatal("Nex 2.0 desktop flag must default on")
	}
	if got := ActiveHUDPresenter(); got != HUDPresenterNexV2 {
		t.Fatalf("default presenter=%q, want %q", got, HUDPresenterNexV2)
	}

	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "true")
	if NexV2DesktopEnabled() {
		t.Fatal("NEX_V2 opt-in must not override the global feature switch")
	}

	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	if !NexV2DesktopEnabled() {
		t.Fatal("the global switch on must keep the Nex 2.0 presenter")
	}
	if got := ActiveHUDPresenter(); got != HUDPresenterNexV2 {
		t.Fatalf("opt-in presenter=%q, want %q", got, HUDPresenterNexV2)
	}

	t.Setenv("NEXUS_FEATURE_NEX_V2", "false")
	if NexV2DesktopEnabled() {
		t.Fatal("explicit NEX_V2 opt-out must return to the legacy HUD")
	}
	if got := ActiveHUDPresenter(); got != HUDPresenterLegacy {
		t.Fatalf("opt-out presenter=%q, want %q", got, HUDPresenterLegacy)
	}

	if err := ValidateHUDPresenterMutualExclusion(true, true); !errors.Is(err, ErrHUDPresenterConflict) {
		t.Fatalf("expected mutual exclusion conflict, got %v", err)
	}
	if err := ValidateHUDPresenterMutualExclusion(true, false); err != nil {
		t.Fatalf("unexpected error for legacy-only: %v", err)
	}
	if err := ValidateHUDPresenterMutualExclusion(false, true); err != nil {
		t.Fatalf("unexpected error for nex_v2-only: %v", err)
	}
}
