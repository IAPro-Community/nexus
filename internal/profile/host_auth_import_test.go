package profile

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	coreprovider "github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/core/provider/authcopy"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

type fakeHostSessionProvider struct {
	installed       bool
	source          bool
	invalidImported bool
}

func (f fakeHostSessionProvider) ID() model.ProviderID { return model.ProviderCodex }
func (f fakeHostSessionProvider) Name() string         { return "fake codex" }
func (f fakeHostSessionProvider) Detect(context.Context) model.DetectionResult {
	return model.DetectionResult{Installed: f.installed}
}
func (f fakeHostSessionProvider) Capabilities() model.Capabilities { return model.Capabilities{} }
func (f fakeHostSessionProvider) Prepare(context.Context, model.Profile) error {
	return nil
}
func (f fakeHostSessionProvider) Run(context.Context, model.Profile, []string) (model.Failure, error) {
	return model.Failure{}, nil
}
func (f fakeHostSessionProvider) Login(context.Context, model.Profile) error  { return nil }
func (f fakeHostSessionProvider) Logout(context.Context, model.Profile) error { return nil }
func (f fakeHostSessionProvider) InspectAuth(_ context.Context, p model.Profile) model.AccountInfo {
	home, _ := Home(p.Provider, p.Name)
	if _, err := os.Stat(filepath.Join(home, "imported-session")); err == nil && !f.invalidImported {
		return model.AccountInfo{Authenticated: true, Email: "host@example.test"}
	}
	return model.AccountInfo{Authenticated: false}
}
func (f fakeHostSessionProvider) ImportHostAuth(_ context.Context, p model.Profile) (bool, error) {
	home, _ := Home(p.Provider, p.Name)
	if _, err := os.Stat(filepath.Join(home, "reserved-auth")); err == nil {
		return false, authcopy.ErrDestinationExists
	}
	if !f.source {
		return false, nil
	}
	if err := os.WriteFile(filepath.Join(home, "imported-session"), []byte("fixture"), 0o600); err != nil {
		return false, err
	}
	return true, nil
}

var _ coreprovider.Provider = fakeHostSessionProvider{}
var _ coreprovider.AuthProvider = fakeHostSessionProvider{}
var _ coreprovider.HostAuthImporter = fakeHostSessionProvider{}

type fakeAuthenticatedProviderWithoutImporter struct{}

func (fakeAuthenticatedProviderWithoutImporter) ID() model.ProviderID { return model.ProviderCursor }
func (fakeAuthenticatedProviderWithoutImporter) Name() string         { return "Cursor CLI fixture" }
func (fakeAuthenticatedProviderWithoutImporter) Detect(context.Context) model.DetectionResult {
	return model.DetectionResult{Installed: true}
}
func (fakeAuthenticatedProviderWithoutImporter) Capabilities() model.Capabilities {
	return model.Capabilities{}
}
func (fakeAuthenticatedProviderWithoutImporter) Prepare(context.Context, model.Profile) error {
	return nil
}
func (fakeAuthenticatedProviderWithoutImporter) Run(context.Context, model.Profile, []string) (model.Failure, error) {
	return model.Failure{}, nil
}
func (fakeAuthenticatedProviderWithoutImporter) Login(context.Context, model.Profile) error {
	return nil
}
func (fakeAuthenticatedProviderWithoutImporter) Logout(context.Context, model.Profile) error {
	return nil
}
func (fakeAuthenticatedProviderWithoutImporter) InspectAuth(context.Context, model.Profile) model.AccountInfo {
	return model.AccountInfo{Authenticated: true, Status: "Authenticated"}
}

var _ coreprovider.Provider = fakeAuthenticatedProviderWithoutImporter{}
var _ coreprovider.AuthProvider = fakeAuthenticatedProviderWithoutImporter{}

func setupHostImportTest(t *testing.T) {
	t.Helper()
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
}

func TestImportHostSessionRequiresExplicitLoginInsteadOfCopying(t *testing.T) {
	setupHostImportTest(t)
	adapter := fakeHostSessionProvider{installed: true, source: true}
	result, profiles := importHostSession(t.Context(), adapter, nil)
	if result.Status != HostSessionLoginRequired || result.Profile != "" {
		t.Fatalf("import = %+v, want LOGIN_REQUIRED with no created profile", result)
	}
	if len(profiles) != 0 {
		t.Fatalf("tracked profiles = %d, want 0", len(profiles))
	}
	stored, err := List()
	if err != nil || len(stored) != 0 {
		t.Fatalf("persisted profiles = %v, %v; want empty", stored, err)
	}
}

func TestImportHostSessionRecognizesAuthenticatedProfileWithoutImporter(t *testing.T) {
	setupHostImportTest(t)
	profile, err := Create("cursor", "existing")
	if err != nil {
		t.Fatal(err)
	}
	profiles := []model.Profile{profile}
	adapter := fakeAuthenticatedProviderWithoutImporter{}
	if _, ok := any(adapter).(coreprovider.HostAuthImporter); ok {
		t.Fatal("fixture unexpectedly implements HostAuthImporter")
	}

	result, updated := importHostSession(t.Context(), adapter, profiles)
	if result.Status != HostSessionAlreadyAuthenticated || result.Profile != profile.Name {
		t.Fatalf("import = %+v, want authenticated profile without import", result)
	}
	if len(updated) != 1 || updated[0].Name != profile.Name {
		t.Fatalf("profiles after import = %+v, want the existing profile unchanged", updated)
	}
}

func TestImportHostSessionDoesNotLeaveEmptyProfileWithoutSource(t *testing.T) {
	setupHostImportTest(t)
	result, profiles := importHostSession(
		t.Context(), fakeHostSessionProvider{installed: true}, nil,
	)
	if result.Status != HostSessionLoginRequired {
		t.Fatalf("import = %+v, want login required", result)
	}
	if len(profiles) != 0 {
		t.Fatalf("profiles after unsuccessful import = %d, want 0", len(profiles))
	}
	stored, err := List()
	if err != nil || len(stored) != 0 {
		t.Fatalf("persisted profiles after unsuccessful import = %v, %v", stored, err)
	}
}

func TestImportHostSessionPreservesPendingProfileWithoutCopying(t *testing.T) {
	setupHostImportTest(t)
	pending, err := Create("codex", "codex")
	if err != nil {
		t.Fatal(err)
	}
	home, _ := Home("codex", pending.Name)
	if err := os.WriteFile(filepath.Join(home, "reserved-auth"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, profiles := importHostSession(
		t.Context(), fakeHostSessionProvider{installed: true, source: true}, []model.Profile{pending},
	)
	if result.Status != HostSessionLoginRequired || result.Profile != pending.Name {
		t.Fatalf("import with pending profile = %+v, want LOGIN_REQUIRED on pending profile", result)
	}
	if len(profiles) != 1 {
		t.Fatalf("tracked profiles = %d, want 1", len(profiles))
	}
	if _, err := os.Stat(filepath.Join(home, "reserved-auth")); err != nil {
		t.Fatalf("pending profile credentials were not preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "imported-session")); !os.IsNotExist(err) {
		t.Fatalf("host session must NOT be copied into pending profile (err=%v)", err)
	}
}

func TestImportHostSessionSkipsUnavailableProviders(t *testing.T) {
	setupHostImportTest(t)
	result, profiles := importHostSession(t.Context(), fakeHostSessionProvider{}, nil)
	if result.Status != HostSessionNotInstalled || len(profiles) != 0 {
		t.Fatalf("unavailable provider import = %+v, profiles=%d", result, len(profiles))
	}
}

func TestImportHostSessionsDoesNotCopyHostCodexCredential(t *testing.T) {
	dataDir := t.TempDir()
	configDir := t.TempDir()
	hostHome := t.TempDir()
	binDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", configDir)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("HOME", hostHome)
	t.Setenv("PATH", binDir)

	codexCLI := filepath.Join(binDir, "codex")
	if err := os.WriteFile(codexCLI, []byte("#!/bin/sh\nprintf 'codex 0.1.0\\n'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	previousBinaryLookPath := spec.BinaryLookPath
	spec.BinaryLookPath = func(name string) (string, error) {
		if name == "codex" {
			return codexCLI, nil
		}
		return "", errors.New("fixture provider is not installed")
	}
	t.Cleanup(func() { spec.BinaryLookPath = previousBinaryLookPath })
	payload, err := json.Marshal(map[string]any{
		"email":                       "fixture@example.test",
		"https://api.openai.com/auth": map[string]string{"chatgpt_account_id": "fixture-account"},
	})
	if err != nil {
		t.Fatal(err)
	}
	jwt := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." +
		base64.RawURLEncoding.EncodeToString(payload) + ".fixture-signature"
	hostAuth, err := json.Marshal(map[string]any{"tokens": map[string]string{
		"id_token": jwt, "access_token": "fixture-access", "refresh_token": "fixture-refresh",
	}})
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(hostHome, ".codex", "auth.json")
	if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, hostAuth, 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := ImportHostSessions(t.Context())
	if err != nil {
		t.Fatalf("import host sessions: %v", err)
	}
	var codexResult *HostSessionImportResult
	for i := range results {
		if results[i].Provider == "codex" {
			codexResult = &results[i]
			break
		}
	}
	if codexResult == nil || codexResult.Status != HostSessionLoginRequired || codexResult.Profile != "" {
		t.Fatalf("Codex import result = %+v, want LOGIN_REQUIRED with no copied profile", codexResult)
	}
	if profileHome, err := config.ProfileHome("codex", "codex"); err == nil {
		if _, statErr := os.Stat(filepath.Join(profileHome, "auth.json")); !os.IsNotExist(statErr) {
			t.Fatalf("isolated auth.json must NOT be copied from host (err=%v)", statErr)
		}
	}
	encodedResults, err := json.Marshal(results)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"fixture-access", "fixture-refresh", "fixture@example.test"} {
		if strings.Contains(string(encodedResults), secret) {
			t.Fatalf("host session response exposed sensitive data %q", secret)
		}
	}
}
