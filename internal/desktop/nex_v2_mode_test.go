package desktop

import "testing"

func TestNexV2DesktopFlagDefaultsOnWithOptOut(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_NEX_V2", "")
	if !NexV2DesktopEnabled() {
		t.Fatal("the native HUD must be on by default")
	}
	t.Setenv("NEXUS_FEATURE_NEX_V2", "false")
	if NexV2DesktopEnabled() {
		t.Fatal("NEXUS_FEATURE_NEX_V2=false must turn the native HUD off")
	}
	t.Setenv("NEXUS_FEATURE_NEX_V2", "true")
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	if NexV2DesktopEnabled() {
		t.Fatal("the global feature switch must win over NEXUS_FEATURE_NEX_V2")
	}
}
