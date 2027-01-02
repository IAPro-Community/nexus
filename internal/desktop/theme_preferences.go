package desktop

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

const maxThemePreferencesBytes = 4096

var errInvalidThemePreferences = errors.New("invalid native theme preferences")

// ThemePreferences mirrors web/src/design-system/theme/theme.ts. Only theme
// choices cross the WebView boundary. The frontend resolves the actual CSS.
type ThemePreferences struct {
	Scheme        string  `json:"scheme"`
	Accent        string  `json:"accent"`
	Density       string  `json:"density"`
	VisualFinish  string  `json:"visualFinish"`
	ReducedMotion bool    `json:"reducedMotion"`
	Preset        string  `json:"preset"`
	IsCustomized  bool    `json:"isCustomized"`
	FontScale     float64 `json:"fontScale"`
	FontFamily    string  `json:"fontFamily"`
	IconStyle     string  `json:"iconStyle"`
}

// The web theme registry owns preset membership. Native storage accepts only
// short identifiers so new presets do not require a second registry in Go.
var themePresetID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func (p ThemePreferences) valid() bool {
	return themePresetID.MatchString(p.Preset) &&
		slices.Contains([]string{"system", "dark", "light", "high-contrast"}, p.Scheme) &&
		slices.Contains([]string{"purple", "blue", "cyan", "neutral"}, p.Accent) &&
		slices.Contains([]string{"compact", "comfortable"}, p.Density) &&
		slices.Contains([]string{"flat", "standard", "subtle-gradient"}, p.VisualFinish) &&
		slices.Contains([]string{"default", "system", "readable"}, p.FontFamily) &&
		slices.Contains([]string{"default", "light", "bold"}, p.IconStyle) &&
		p.FontScale >= 0.7 && p.FontScale <= 2
}

// UnmarshalJSON enforces the same schema for Wails arguments and disk reads.
func (p *ThemePreferences) UnmarshalJSON(data []byte) error {
	if len(data) > maxThemePreferencesBytes {
		return errInvalidThemePreferences
	}
	type preferences ThemePreferences
	// Explicit false is valid, but omitted or null accessibility settings are not.
	var input struct {
		preferences
		ReducedMotion *bool `json:"reducedMotion"`
		IsCustomized  *bool `json:"isCustomized"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.ReducedMotion == nil || input.IsCustomized == nil {
		return errInvalidThemePreferences
	}
	decoded := ThemePreferences(input.preferences)
	if !decoded.valid() {
		return errInvalidThemePreferences
	}
	decoded.ReducedMotion = *input.ReducedMotion
	decoded.IsCustomized = *input.IsCustomized
	*p = decoded
	return nil
}

func themePreferencesPath() (string, error) {
	dir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "theme-preferences.json"), nil
}

// LoadThemePreferences returns nil when the Desktop has not shared a theme yet.
func (a *App) LoadThemePreferences() (*ThemePreferences, error) {
	path, err := themePreferencesPath()
	if err != nil {
		return nil, err
	}
	return readThemePreferences(path)
}

func readThemePreferences(path string) (*ThemePreferences, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("native theme preferences must be a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxThemePreferencesBytes+1))
	if err != nil {
		return nil, err
	}
	var theme ThemePreferences
	if len(data) > maxThemePreferencesBytes || json.Unmarshal(data, &theme) != nil {
		return nil, errInvalidThemePreferences
	}
	return &theme, nil
}

// SaveThemePreferences publishes the Desktop theme atomically for the HUD.
func (a *App) SaveThemePreferences(p ThemePreferences) error {
	if a.windowName != DesktopWindowName {
		return ErrCapabilityUnavailable
	}
	if !p.valid() {
		return errInvalidThemePreferences
	}
	path, err := themePreferencesPath()
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	current, err := readThemePreferences(path)
	if err != nil && !errors.Is(err, errInvalidThemePreferences) {
		return err
	}
	if current != nil && *current == p {
		return nil
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".theme-preferences-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return replaceThemePreferences(tmp.Name(), path)
}
