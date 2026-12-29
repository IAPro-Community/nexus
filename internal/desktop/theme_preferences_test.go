package desktop

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const testThemeJSON = `{"scheme":"high-contrast","accent":"cyan","density":"comfortable","visualFinish":"subtle-gradient","reducedMotion":true,"preset":"high-contrast-light","isCustomized":false,"fontScale":1.25,"fontFamily":"readable","iconStyle":"bold"}`

func testNativeTheme(t *testing.T) ThemePreferences {
	t.Helper()
	var p ThemePreferences
	if err := json.Unmarshal([]byte(testThemeJSON), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestThemePreferencesRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nexus")
	t.Setenv("NEXUS_DATA_DIR", dir)
	desktop := NewApp(nil, nil)
	hud := NewAppForWindow(nil, nil, HUDWindowName)
	if got, err := hud.LoadThemePreferences(); err != nil || got != nil {
		t.Fatalf("missing theme = %+v, %v", got, err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read created the preferences directory: %v", err)
	}
	p := testNativeTheme(t)
	if err := desktop.SaveThemePreferences(p); err != nil {
		t.Fatal(err)
	}
	if got, err := hud.LoadThemePreferences(); err != nil || got == nil || *got != p {
		t.Fatalf("HUD theme = %+v, %v", got, err)
	}
	path := filepath.Join(dir, "theme-preferences.json")
	if data, err := os.ReadFile(path); err != nil || string(data) != testThemeJSON {
		t.Fatalf("unexpected theme file %s, %v", data, err)
	}
	then := time.Unix(1700000000, 0)
	if err := os.Chtimes(path, then, then); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && before.Mode().Perm() != 0o600 {
		t.Fatalf("theme file mode = %v", before.Mode())
	}
	if err := desktop.SaveThemePreferences(p); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("unchanged preferences were rewritten: %v", err)
	}
	p.ReducedMotion, p.IsCustomized, p.FontScale = false, true, 2
	p.Preset = "new-theme-2027"
	if err := desktop.SaveThemePreferences(p); err != nil {
		t.Fatal(err)
	}
	if got, err := hud.LoadThemePreferences(); err != nil || got == nil || *got != p {
		t.Fatalf("updated HUD theme = %+v, %v", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 || entries[0].Name() != "theme-preferences.json" {
		t.Fatalf("unexpected preference files = %v, %v", entries, err)
	}
}

func TestThemePreferencesDesktopOnly(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	p := testNativeTheme(t)
	for _, name := range []string{HUDWindowName, HUDPopupWindowName, NexV2WindowName, "unknown"} {
		app := NewAppForWindow(nil, nil, name)
		if err := app.SaveThemePreferences(p); !errors.Is(err, ErrCapabilityUnavailable) {
			t.Fatalf("%q save error = %v", name, err)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("read-only windows created files = %v, %v", entries, err)
	}
}

func TestThemePreferencesReplaceWhileReading(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	desktop := NewApp(nil, nil)
	hud := NewAppForWindow(nil, nil, HUDWindowName)
	before := testNativeTheme(t)
	if err := desktop.SaveThemePreferences(before); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(filepath.Join(dir, "theme-preferences.json"))
	if err != nil {
		t.Fatal(err)
	}
	after := before
	after.Preset = "midnight"
	var snapshot ThemePreferences
	if err := json.NewDecoder(reader).Decode(&snapshot); err != nil || snapshot != before {
		reader.Close()
		t.Fatalf("open reader lost original theme: %+v, %v", snapshot, err)
	}
	// Windows may prevent replacement until the HUD closes its reader.
	closed := make(chan error, 1)
	time.AfterFunc(20*time.Millisecond, func() { closed <- reader.Close() })
	saveErr := desktop.SaveThemePreferences(after)
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	if saveErr != nil {
		t.Fatalf("replace theme during a HUD read: %v", saveErr)
	}
	if got, err := hud.LoadThemePreferences(); err != nil || got == nil || *got != after {
		t.Fatalf("fresh reader missed replacement theme: %+v, %v", got, err)
	}
}

func TestThemePreferencesRejectUnsafeChoices(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	desktop := NewApp(nil, nil)
	p := testNativeTheme(t)
	p.FontScale = 0.7
	if err := desktop.SaveThemePreferences(p); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*ThemePreferences){
		"scheme":       func(v *ThemePreferences) { v.Scheme = "red" },
		"accent":       func(v *ThemePreferences) { v.Accent = "#123456" },
		"density":      func(v *ThemePreferences) { v.Density = "20px" },
		"visualFinish": func(v *ThemePreferences) { v.VisualFinish = "url(file:///private)" },
		"preset":       func(v *ThemePreferences) { v.Preset = "__proto__" },
		"presetCSS":    func(v *ThemePreferences) { v.Preset = "dark;background:red" },
		"presetLong":   func(v *ThemePreferences) { v.Preset = strings.Repeat("a", 65) },
		"presetUpper":  func(v *ThemePreferences) { v.Preset = "DARK" },
		"presetEmpty":  func(v *ThemePreferences) { v.Preset = "" },
		"fontFamily":   func(v *ThemePreferences) { v.FontFamily = "system; display:none" },
		"iconStyle":    func(v *ThemePreferences) { v.IconStyle = strings.Repeat("x", 5000) },
		"belowRange":   func(v *ThemePreferences) { v.FontScale = 0.69 },
		"aboveRange":   func(v *ThemePreferences) { v.FontScale = 2.01 },
		"nonFinite":    func(v *ThemePreferences) { v.FontScale = math.NaN() },
	} {
		bad := p
		change(&bad)
		if err := desktop.SaveThemePreferences(bad); !errors.Is(err, errInvalidThemePreferences) {
			t.Errorf("%s save error = %v", name, err)
		}
	}
	if got, err := desktop.LoadThemePreferences(); err != nil || got == nil || *got != p {
		t.Fatalf("invalid save changed desktop theme = %+v, %v", got, err)
	}
}

func TestThemePreferencesRejectMalformedFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	path := filepath.Join(dir, "theme-preferences.json")
	hud := NewAppForWindow(nil, nil, HUDWindowName)
	for name, data := range map[string]string{
		"missing":   strings.Replace(testThemeJSON, `"reducedMotion":true,`, "", 1),
		"null":      strings.Replace(testThemeJSON, "false", "null", 1),
		"unknown":   strings.Replace(testThemeJSON, "{", `{"css":"display:none",`, 1),
		"freeCSS":   strings.Replace(testThemeJSON, "cyan", "var(--anything)", 1),
		"trailing":  testThemeJSON + "{}",
		"oversized": testThemeJSON + strings.Repeat(" ", maxThemePreferencesBytes),
		"truncated": testThemeJSON[:24],
	} {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := hud.LoadThemePreferences(); !errors.Is(err, errInvalidThemePreferences) || got != nil {
			t.Errorf("%s theme = %+v, %v", name, got, err)
		}
	}
	p := testNativeTheme(t)
	if err := NewApp(nil, nil).SaveThemePreferences(p); err != nil {
		t.Fatal(err)
	}
	if got, err := hud.LoadThemePreferences(); err != nil || got == nil || *got != p {
		t.Fatalf("recovered theme = %+v, %v", got, err)
	}
}

func TestThemePreferencesIsolation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte(testThemeJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(configPath, filepath.Join(dir, "theme-preferences.json")); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlink creation unavailable: %v", err)
		}
		t.Fatal(err)
	}
	app := NewApp(nil, nil)
	if got, err := app.LoadThemePreferences(); err == nil || got != nil {
		t.Fatalf("followed a linked theme file: %+v, %v", got, err)
	}
	p := testNativeTheme(t)
	p.FontScale = 1
	if err := app.SaveThemePreferences(p); err == nil {
		t.Fatal("accepted a linked theme file")
	}
	if data, err := os.ReadFile(configPath); err != nil || string(data) != testThemeJSON {
		t.Fatalf("linked config was changed: %v", err)
	}
}
