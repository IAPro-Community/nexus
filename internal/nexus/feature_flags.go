package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// The catalog is the only registry of optional product capabilities. Most are
// on by default; NEX_V2 stays off until explicitly enabled while its release
// gates remain open. The user may change supported choices in Settings, and an
// environment variable set by whoever starts Nexus wins over that choice.
// Unknown identifiers always fail closed.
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
	FeatureNexV2,
}

// NexV2Enabled reports whether the Nex 2.0 desktop HUD shell is enabled. The
// global environment gate must be true, plus an explicit per-feature opt-in
// from the environment or saved Settings. Environment values override saved
// choices while the joint HUD + Site release gate is not ready.
func NexV2Enabled() bool {
	return AdvancedFeatureEnabled(FeatureNexV2)
}

var ErrAdvancedFeatureDisabled = errors.New("advanced feature disabled")

const (
	FeatureFromDefault     = "default"
	FeatureFromSettings    = "settings"
	FeatureFromEnvironment = "environment"

	featureSettingsFile         = "features.json"
	featureMissionsHoldMetadata = "_MISSIONS_HELD_FOR_CONFIRMATION"
)

var (
	ErrUnknownFeature             = errors.New("unknown feature")
	ErrFeatureLocked              = errors.New("feature is set by the environment")
	ErrFeatureSettingsLock        = errors.New("feature settings lock unavailable")
	ErrFeatureSettingsUnavailable = errors.New("feature settings unavailable")

	featureSettingsMu = make(chan struct{}, 1)
	missionMemoryHold atomic.Bool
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
	global := os.Getenv("NEXUS_FEATURES_ENABLED")
	if global != "" && global != "true" {
		return false, FeatureFromEnvironment
	}
	if feature == FeatureNexV2 && global != "true" {
		if os.Getenv("NEXUS_FEATURE_NEX_V2") != "" {
			return false, FeatureFromEnvironment
		}
		return false, FeatureFromDefault
	}
	if value := os.Getenv("NEXUS_FEATURE_" + feature); value != "" {
		return value == "true", FeatureFromEnvironment
	}
	if feature == FeatureMissions && (saved[featureMissionsHoldMetadata] || missionMemoryHold.Load()) {
		return false, FeatureFromSettings
	}
	if savedErr != nil {
		return false, FeatureFromSettings
	}
	if choice, ok := saved[feature]; ok {
		return choice, FeatureFromSettings
	}
	return feature != FeatureNexV2, FeatureFromDefault
}

func AdvancedFeatureEnabled(feature string) bool {
	enabled, _ := advancedFeatureEnabledWithError(feature)
	return enabled
}

func advancedFeatureEnabledWithError(feature string) (bool, error) {
	if !knownFeature(feature) {
		return false, nil
	}
	global := os.Getenv("NEXUS_FEATURES_ENABLED")
	if global != "" && global != "true" {
		return false, nil
	}
	if feature == FeatureNexV2 && global != "true" {
		return false, nil
	}
	if value := os.Getenv("NEXUS_FEATURE_" + feature); value != "" {
		return value == "true", nil
	}
	saved, err := readFeatureSettings()
	if err != nil {
		return false, err
	}
	enabled, _ := resolveFeature(feature, saved, nil)
	return enabled, nil
}

// SetAdvancedFeature saves the user's choice for one capability.
func SetAdvancedFeature(feature string, enabled bool) error {
	if !knownFeature(feature) {
		return fmt.Errorf("%w: %s", ErrUnknownFeature, feature)
	}
	if feature == FeatureNexV2 && os.Getenv("NEXUS_FEATURES_ENABLED") != "true" {
		return fmt.Errorf("%w: NEX_V2 requires NEXUS_FEATURES_ENABLED=true", ErrFeatureLocked)
	}
	unlock, err := lockFeatureSettings(context.Background())
	if err != nil {
		return err
	}
	defer unlock()
	saved, err := readFeatureSettings()
	if err != nil {
		return err
	}
	if _, source := resolveFeature(feature, saved, nil); source == FeatureFromEnvironment {
		return fmt.Errorf("%w: %s", ErrFeatureLocked, feature)
	}
	saved[feature] = enabled
	if feature == FeatureMissions {
		delete(saved, featureMissionsHoldMetadata)
	}
	if err := writeFeatureSettings(saved); err != nil {
		return err
	}
	if feature == FeatureMissions {
		missionMemoryHold.Store(false)
	}
	return nil
}

// withMissionFeatureAdmission keeps the Mission feature setting stable across
// processes while a durable operation crosses its start boundary. Disabling a
// feature then either wins before admission or observes the created run and can
// pause it.
func withMissionFeatureAdmission(ctx context.Context, start func() error) error {
	return withMissionFeatureSetting(ctx, func(enabled bool) error {
		if !enabled {
			return ErrAdvancedFeatureDisabled
		}
		return start()
	})
}

func withMissionFeatureSetting(ctx context.Context, use func(enabled bool) error) error {
	unlock, err := lockFeatureSettings(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	enabled, err := advancedFeatureEnabledWithError(FeatureMissions)
	if err != nil {
		return fmt.Errorf("%w: read Mission feature settings: %w", ErrFeatureSettingsUnavailable, err)
	}
	return use(enabled)
}

// SetMissionsHeldForConfirmation records durable Mission work that needs an
// explicit user decision before recovery or scheduling.
func SetMissionsHeldForConfirmation(held bool) error {
	unlock, err := lockFeatureSettings(context.Background())
	if err != nil {
		if held {
			missionMemoryHold.Store(true)
		}
		return err
	}
	defer unlock()
	saved, err := readFeatureSettings()
	if err != nil {
		if held {
			missionMemoryHold.Store(true)
		}
		return err
	}
	if held {
		saved[featureMissionsHoldMetadata] = true
	} else {
		delete(saved, featureMissionsHoldMetadata)
	}
	if err := writeFeatureSettings(saved); err != nil {
		if held {
			missionMemoryHold.Store(true)
		}
		return err
	}
	// The durable marker is authoritative. The in-memory fallback is only
	// needed when persistence fails and must not outlive another process clear.
	missionMemoryHold.Store(false)
	return nil
}

// holdMissionsForConfirmation closes the admission gate and persists the
// reason together, so a failed startup inspection cannot become invisible.
func holdMissionsForConfirmation() (bool, error) {
	unlock, err := lockFeatureSettings(context.Background())
	if err != nil {
		missionMemoryHold.Store(true)
		return false, err
	}
	defer unlock()
	saved, err := readFeatureSettings()
	if err != nil {
		missionMemoryHold.Store(true)
		return false, err
	}
	if _, source := resolveFeature(FeatureMissions, saved, nil); source != FeatureFromDefault {
		return false, nil
	}
	saved[FeatureMissions] = false
	saved[featureMissionsHoldMetadata] = true
	if err := writeFeatureSettings(saved); err != nil {
		missionMemoryHold.Store(true)
		return false, err
	}
	missionMemoryHold.Store(false)
	return true, nil
}

// releaseMissionsStartupHold clears only the startup hold it still owns. An
// explicit setting change from another process removes the marker first and
// therefore cannot be overwritten by this delayed release.
func releaseMissionsStartupHold() (bool, error) {
	unlock, err := lockFeatureSettings(context.Background())
	if err != nil {
		return false, err
	}
	defer unlock()
	saved, err := readFeatureSettings()
	if err != nil {
		return false, err
	}
	if !saved[featureMissionsHoldMetadata] {
		return false, nil
	}
	if _, source := resolveFeature(FeatureMissions, saved, nil); source == FeatureFromEnvironment {
		return false, nil
	}
	saved[FeatureMissions] = true
	delete(saved, featureMissionsHoldMetadata)
	if err := writeFeatureSettings(saved); err != nil {
		return false, err
	}
	missionMemoryHold.Store(false)
	return true, nil
}

// ResetAdvancedFeatureSettings replaces unreadable choices with a safe state.
// Every feature stays off until the user turns it on again.
func ResetAdvancedFeatureSettings() error {
	unlock, err := lockFeatureSettings(context.Background())
	if err != nil {
		return err
	}
	defer unlock()
	saved := make(map[string]bool, len(advancedFeatures))
	for _, feature := range advancedFeatures {
		saved[feature] = false
	}
	if err := writeFeatureSettings(saved); err != nil {
		return err
	}
	missionMemoryHold.Store(false)
	return nil
}

func lockFeatureSettings(ctx context.Context) (func(), error) {
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case featureSettingsMu <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	unlockFile, err := lockFeatureSettingsFileContext(ctx)
	if err != nil {
		<-featureSettingsMu
		return nil, err
	}
	return func() {
		unlockFile()
		<-featureSettingsMu
	}, nil
}

func writeFeatureSettings(saved map[string]bool) error {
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
	Sources       map[string]string `json:"sources"`
	SettingsError bool              `json:"settings_error,omitempty"`
	MissionsHeld  bool              `json:"missions_held_for_confirmation,omitempty"`
}

func AdvancedFeatureSnapshot() EffectiveAdvancedFeatures {
	global := os.Getenv("NEXUS_FEATURES_ENABLED")
	saved, err := readFeatureSettings()
	snapshot := EffectiveAdvancedFeatures{
		Global:        global == "" || global == "true",
		Features:      make(map[string]bool, len(advancedFeatures)),
		Sources:       make(map[string]string, len(advancedFeatures)),
		SettingsError: err != nil,
		MissionsHeld:  saved[featureMissionsHoldMetadata] || missionMemoryHold.Load(),
	}
	for _, feature := range advancedFeatures {
		snapshot.Features[feature], snapshot.Sources[feature] = resolveFeature(feature, saved, err)
	}
	return snapshot
}
