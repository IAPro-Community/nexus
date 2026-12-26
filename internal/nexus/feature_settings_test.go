package nexus

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFeaturesAreOnUntilTurnedOff(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	if !AdvancedFeatureEnabled(FeatureFlow) || AdvancedFeatureSnapshot().Sources[FeatureFlow] != FeatureFromDefault {
		t.Fatal("features start on")
	}
	if err := SetAdvancedFeature(FeatureFlow, false); err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureFlow) || AdvancedFeatureSnapshot().Sources[FeatureFlow] != FeatureFromSettings {
		t.Fatal("the saved choice must win over the default")
	}
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	if !AdvancedFeatureEnabled(FeatureFlow) {
		t.Fatal("the environment wins over the saved choice")
	}
	if err := SetAdvancedFeature(FeatureFlow, false); !errors.Is(err, ErrFeatureLocked) {
		t.Fatalf("a choice without effect must be refused: %v", err)
	}
	if err := SetAdvancedFeature("UNKNOWN", true); !errors.Is(err, ErrUnknownFeature) {
		t.Fatalf("unknown feature accepted: %v", err)
	}
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	if err := os.WriteFile(filepath.Join(dir, featureSettingsFile), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureFlow) || AdvancedFeatureEnabled(FeatureMissions) {
		t.Fatal("unreadable choices must not turn anything on")
	}
}
