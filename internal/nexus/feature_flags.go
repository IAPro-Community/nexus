package nexus

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// The catalog is the only registry of optional product capabilities. They are
// on by default. The user turns each one off in Settings; an environment
// variable set by whoever starts Nexus wins over that choice. Unknown
// identifiers always fail closed.
const (
	FeatureComposer          = "COMPOSER"
	FeatureFlow              = "FLOW"
	FeatureMissions          = "MISSIONS"
	FeatureParallelChallenge = "PARALLEL_CHALLENGE"
	FeatureComparisonLab     = "COMPARISON_LAB"
	FeatureVoiceActions      = "VOICE_ACTIONS"
	FeatureNexProactivity    = "NEX_PROACTIVITY"
	FeatureDesignInspect     = "DESIGN_INSPECT"
	FeatureVisualDiff        = "VISUAL_DIFF"
	FeatureSmartLayouts      = "SMART_LAYOUTS"
	FeatureDevicePreview     = "DEVICE_PREVIEW"
	FeatureNexV2             = "NEX_V2"
)

var advancedFeatures = [...]string{
	FeatureComposer, FeatureFlow, FeatureMissions, FeatureParallelChallenge,
	FeatureComparisonLab, FeatureVoiceActions, FeatureNexProactivity,
	FeatureDesignInspect, FeatureVisualDiff, FeatureSmartLayouts, FeatureDevicePreview,
}

// NexV2Enabled reports whether the Nex 2.0 desktop HUD shell is enabled.
// Nex 2.0 is promoted to default-on; operators can revert instantly to the
// legacy desktop HUD by setting NEXUS_FEATURE_NEX_V2=false.
func NexV2Enabled() bool {
	return os.Getenv("NEXUS_FEATURE_NEX_V2") != "false"
}

var ErrAdvancedFeatureDisabled = errors.New("advanced feature disabled")

const (
	FeatureFromDefault     = "default"
	FeatureFromSettings    = "settings"
	FeatureFromEnvironment = "environment"

	featureSettingsFile = "features.json"
)

var (
	ErrUnknownFeature = errors.New("unknown feature")
	ErrFeatureLocked  = errors.New("feature is set by the environment")

	featureSettingsMu sync.Mutex
)

func knownFeature(feature string) bool {
	for _, known := range advancedFeatures {
		if feature == known {
			return true
		}
	}
	return false
}

// readFeatureSettings returns the saved choices. A file that exists and cannot
// be read turns everything off: guessing "on" could undo what the user turned off.
func readFeatureSettings() (map[string]bool, error) {
	dir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, featureSettingsFile))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	saved := map[string]bool{}
	if err := json.Unmarshal(raw, &saved); err != nil {
		return nil, fmt.Errorf("read %s: %w", featureSettingsFile, err)
	}
	if saved == nil {
		saved = map[string]bool{}
	}
	return saved, nil
}

func resolveFeature(feature string, saved map[string]bool, savedErr error) (enabled bool, source string) {
	if global := os.Getenv("NEXUS_FEATURES_ENABLED"); global != "" && global != "true" {
		return false, FeatureFromEnvironment
	}
	if value := os.Getenv("NEXUS_FEATURE_" + feature); value != "" {
		return value == "true", FeatureFromEnvironment
	}
	if savedErr != nil {
		return false, FeatureFromSettings
	}
	if choice, ok := saved[feature]; ok {
		return choice, FeatureFromSettings
	}
	return true, FeatureFromDefault
}

func AdvancedFeatureEnabled(feature string) bool {
	if !knownFeature(feature) {
		return false
	}
	saved, err := readFeatureSettings()
	enabled, _ := resolveFeature(feature, saved, err)
	return enabled
}

// SetAdvancedFeature saves the user's choice for one capability.
func SetAdvancedFeature(feature string, enabled bool) error {
	if !knownFeature(feature) {
		return fmt.Errorf("%w: %s", ErrUnknownFeature, feature)
	}
	featureSettingsMu.Lock()
	defer featureSettingsMu.Unlock()
	saved, err := readFeatureSettings()
	if err != nil {
		return err
	}
	if _, source := resolveFeature(feature, saved, nil); source == FeatureFromEnvironment {
		return fmt.Errorf("%w: %s", ErrFeatureLocked, feature)
	}
	saved[feature] = enabled
	raw, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return err
	}
	dir, err := config.DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, featureSettingsFile+".tmp.*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, featureSettingsFile))
}

func RequireAdvancedFeature(feature string) error {
	if AdvancedFeatureEnabled(feature) {
		return nil
	}
	return fmt.Errorf("%w: %s (turn it on in Settings > Features)", ErrAdvancedFeatureDisabled, feature)
}

// EffectiveAdvancedFeatures returns capability values only, never the process
// environment. A new map is returned for each caller.
type EffectiveAdvancedFeatures struct {
	Global   bool            `json:"global"`
	Features map[string]bool `json:"features"`
	// Sources tells who decided each value: default, settings or environment.
	Sources map[string]string `json:"sources"`
}

func AdvancedFeatureSnapshot() EffectiveAdvancedFeatures {
	global := os.Getenv("NEXUS_FEATURES_ENABLED")
	saved, err := readFeatureSettings()
	snapshot := EffectiveAdvancedFeatures{
		Global:   global == "" || global == "true",
		Features: make(map[string]bool, len(advancedFeatures)),
		Sources:  make(map[string]string, len(advancedFeatures)),
	}
	for _, feature := range advancedFeatures {
		snapshot.Features[feature], snapshot.Sources[feature] = resolveFeature(feature, saved, err)
	}
	return snapshot
}
