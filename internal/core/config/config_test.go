package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestConfigLoadSaveBindings(t *testing.T) {
	cfgDir := t.TempDir()
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Strategy != "best-capacity" {
		t.Fatalf("expected default strategy best-capacity, got %s", cfg.Strategy)
	}

	// Set default profile
	if err := SetDefaultProfile("codex", "work"); err != nil {
		t.Fatal(err)
	}
	d, err := GetDefaultProfile("codex")
	if err != nil || d != "work" {
		t.Fatalf("expected default profile work, got %s (err=%v)", d, err)
	}

	// Bind workspace
	ws := filepath.Join(t.TempDir(), "project")
	if err := BindWorkspace(ws, "codex", "work"); err != nil {
		t.Fatal(err)
	}
	if bound := GetBinding(ws, "codex"); bound != "work" {
		t.Fatalf("expected bound profile work, got %s", bound)
	}

	// Unbind workspace
	if err := UnbindWorkspace(ws, "codex"); err != nil {
		t.Fatal(err)
	}
	if bound := GetBinding(ws, "codex"); bound != "" {
		t.Fatalf("expected empty bound profile after unbind, got %s", bound)
	}
}

func TestAutomaticFallbackDefaultsOptInForNewConfigsAndCanBeEnabled(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	// Account fallback switches accounts without asking. The v1->v2 migration
	// defaults historical configs to off because "the historical default is
	// not evidence of explicit authorization" — a fresh install must not be
	// more permissive than a migrated one.
	if cfg.AutomaticFallback || cfg.PreventiveSwitching {
		t.Fatal("new configs must default fallback and preventive switching to opt-in (off)")
	}

	cfg.AutomaticFallback = true
	cfg.PreventiveSwitching = true
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.AutomaticFallback || !loaded.PreventiveSwitching {
		t.Fatalf("explicit switch preferences were not persisted: %+v", loaded)
	}
}

func TestLegacyConfigDefaultDoesNotBecomeFallbackAuthorization(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("AI_CLI_CONFIG_DIR", configDir)
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	legacy := `{"config_version":1,"automatic_fallback":true,"preventive_switching":true}`
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AutomaticFallback || cfg.PreventiveSwitching || cfg.ConfigVersion != CurrentConfigVersion {
		t.Fatalf("legacy preferences migrated as authorization: automatic_fallback=%t preventive_switching=%t version=%d", cfg.AutomaticFallback, cfg.PreventiveSwitching, cfg.ConfigVersion)
	}
}

func TestConfigValidation(t *testing.T) {
	cfg := NewDefaultConfig()
	if issues := cfg.Validate(); len(issues) > 0 {
		t.Fatalf("default config should be valid, got issues: %+v", issues)
	}

	cfg.Strategy = "invalid-strategy"
	cfg.IsolationPreset = model.IsolationPreset("invalid-preset")
	cfg.MaxConcurrency = 0

	issues := cfg.Validate()
	if len(issues) != 3 {
		t.Fatalf("expected 3 validation issues, got %d: %+v", len(issues), issues)
	}
}

func TestConfigLanguageBackwardCompatibility(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != "auto" {
		t.Fatalf("language=%q", cfg.Language)
	}
	cfg.Language = "es"
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig()
	if err != nil || loaded.Language != "es" {
		t.Fatalf("language=%q err=%v", loaded.Language, err)
	}
}

func TestIntelligenceConfigDefaultsOffAndPersistsWithoutSecret(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Intelligence.Mode != IntelligenceOff {
		t.Fatalf("expected intelligence OFF by default, got %q", cfg.Intelligence.Mode)
	}
	cfg.Intelligence = IntelligenceConfig{
		Mode: IntelligenceCLI, Provider: "claude", Profile: "work", Model: "claude-sonnet",
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Intelligence.Mode != IntelligenceCLI || loaded.Intelligence.Provider != "claude" || loaded.Intelligence.Profile != "work" {
		t.Fatalf("unexpected intelligence config: %+v", loaded.Intelligence)
	}
}

func TestConfigValidationRejectsInvalidIntelligenceMode(t *testing.T) {
	cfg := NewDefaultConfig()
	cfg.Intelligence.Mode = IntelligenceMode("MAGIC")
	issues := cfg.Validate()
	if len(issues) != 1 {
		t.Fatalf("expected one intelligence validation issue, got %v", issues)
	}
}

func TestValidateProfileNameRejectsFlagLikeNames(t *testing.T) {
	if err := ValidateProfileName("--with"); err == nil {
		t.Fatal("profile names starting with '-' must be rejected")
	}
	if err := ValidateProfileName("kivergmail"); err != nil {
		t.Fatalf("valid name rejected: %v", err)
	}
}

func TestProfileSandboxXDGDetectionPreservesCustomProfilesPath(t *testing.T) {
	realHome := t.TempDir()
	customXDG := filepath.Join(string(filepath.Separator), "opt", "nexus-custom", "profiles", "config")
	t.Setenv("NEXUS_CONFIG_DIR", "")
	t.Setenv("AI_MANAGER_CONFIG_DIR", "")
	t.Setenv("AI_CLI_CONFIG_DIR", "")
	t.Setenv("NEXUS_REAL_HOME", realHome)
	t.Setenv("AI_REAL_HOME", "")
	t.Setenv("HOME", realHome)
	t.Setenv("XDG_CONFIG_HOME", customXDG)

	got, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	want := filepath.Join(customXDG, "nexus")
	if got != want {
		t.Fatalf("expected non-sandbox /profiles/ XDG path %q, got %q", want, got)
	}

	sandboxXDG := filepath.Join(realHome, ".local", "share", "ai-manager", "profiles", "agy", "demo", "home", ".config")
	t.Setenv("XDG_CONFIG_HOME", sandboxXDG)
	got, err = ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir under sandbox: %v", err)
	}
	if got == filepath.Join(sandboxXDG, "nexus") {
		t.Fatalf("sandbox XDG directory must be ignored, got %q", got)
	}
}

// Intelligence endpoints are remotely writable and the probe forwards the
// resolved api key as Bearer to the configured base_url. The endpoint
// validation must refuse local key files, plaintext remote endpoints and
// malformed env names — the same fail-closed posture as the Voice STT store.
func TestIntelligenceEndpointValidation(t *testing.T) {
	cases := []struct {
		name    string
		cfg     IntelligenceConfig
		wantErr bool
	}{
		{
			name: "off mode ignores endpoint fields",
			cfg:  IntelligenceConfig{Mode: IntelligenceOff, BaseURL: "not-a-url", APIKeyFile: "/etc/passwd"},
		},
		{
			name:    "remote http refused",
			cfg:     IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "http://api.example.com/v1", APIKeyEnv: "KEY"},
			wantErr: true,
		},
		{
			name: "remote https accepted",
			cfg:  IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "https://api.example.com/v1", APIKeyEnv: "KEY"},
		},
		{
			name: "loopback http accepted",
			cfg:  IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "http://127.0.0.1:8080/v1", APIKeyEnv: "KEY"},
		},
		{
			name:    "api key file refused (local file exfiltration)",
			cfg:     IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "https://api.example.com", APIKeyFile: "/home/user/secret.txt"},
			wantErr: true,
		},
		{
			name:    "bad env name refused",
			cfg:     IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "https://api.example.com", APIKeyEnv: "not a name!"},
			wantErr: true,
		},
		{
			name:    "missing host refused",
			cfg:     IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "https://", APIKeyEnv: "KEY"},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.validateEndpoint()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
	// Validate() surfaces the endpoint issues for the whole config.
	cfg := Config{Intelligence: IntelligenceConfig{Mode: IntelligenceOpenAICompatible, BaseURL: "http://api.example.com", APIKeyFile: "/etc/passwd"}}
	issues := cfg.Validate()
	found := 0
	for _, issue := range issues {
		if strings.Contains(issue, "api_key_file") || strings.Contains(issue, "https") {
			found++
		}
	}
	if found == 0 {
		t.Fatalf("Validate() must surface endpoint issues, got %v", issues)
	}
}
