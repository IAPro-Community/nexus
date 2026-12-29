package desktop

import (
	"errors"
	"testing"
)

func TestNexV2DesktopFlagDefaultsOffWithOptInAndMutualExclusion(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "")
	if NexV2DesktopEnabled() {
		t.Fatal("Nex 2.0 desktop flag must default off")
	}
	if got := ActiveHUDPresenter(); got != HUDPresenterLegacy {
		t.Fatalf("default presenter=%q, want %q", got, HUDPresenterLegacy)
	}

	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "true")
	if NexV2DesktopEnabled() {
		t.Fatal("NEX_V2 opt-in must not override the global feature gate")
	}

	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	if !NexV2DesktopEnabled() {
		t.Fatal("global plus NEX_V2 opt-in must enable the Nex 2.0 presenter")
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
