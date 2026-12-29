package agy

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/historysync"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestEmailFromIDTokenReadsURLSafeClaimsWithoutExposingToken(t *testing.T) {
	claims, err := json.Marshal(map[string]string{"email": "user@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	token := "header." + base64.RawURLEncoding.EncodeToString(claims) + ".signature"
	raw, err := json.Marshal(map[string]string{"id_token": token})
	if err != nil {
		t.Fatal(err)
	}
	if got := emailFromIDToken(raw); got != "user@example.com" {
		t.Fatalf("emailFromIDToken=%q, want user@example.com", got)
	}
	if got := emailFromIDToken([]byte(`{"id_token":"not-a-jwt"}`)); got != "" {
		t.Fatalf("malformed token must return empty email, got %q", got)
	}
}

func TestListConversationsReadsSharedNativeSummaryDatabase(t *testing.T) {
	dataDir, hostHome := t.TempDir(), t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_REAL_HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("HOME", hostHome)
	t.Setenv("USERPROFILE", hostHome)
	conversationDir := filepath.Join(hostHome, ".gemini", "antigravity-cli", "conversations")
	if err := os.MkdirAll(conversationDir, 0700); err != nil {
		t.Fatal(err)
	}
	databasePath := filepath.Join(hostHome, ".gemini", "antigravity-cli", "conversation_summaries.db")
	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, last_modified_time TEXT, workspace_uris TEXT)`)
	if err == nil {
		_, err = db.Exec(`INSERT INTO conversation_summaries VALUES (?, ?, ?, ?)`, "shared-chat-id", "Shared AGY chat", "2026-11-25 10:00:00.000000000+00:00", `["/workspace/shared"]`)
	}
	if err == nil {
		_, err = db.Exec(`INSERT INTO conversation_summaries VALUES (?, ?, ?, ?)`, "../outside", "Invalid path", "2026-11-25 10:00:00.000000000+00:00", `[]`)
	}
	if err != nil {
		t.Fatal(err)
	}
	// Close every handle before the test ends: on Windows an open file cannot
	// be removed, so the TempDir cleanup would fail on the leaked descriptor.
	for _, marker := range []string{
		filepath.Join(conversationDir, "shared-chat-id.db"),
		filepath.Join(filepath.Dir(conversationDir), "outside.db"),
	} {
		f, err := os.Create(marker)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := New().ListConversations(context.Background(), model.Profile{Provider: "agy", Name: "agy2"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "shared-chat-id" || got[0].ProfileID != "agy2" || got[0].Title != "Shared AGY chat" || got[0].Workspace != "/workspace/shared" {
		t.Fatalf("shared conversation = %+v", got)
	}
}

func TestAGYSecretServiceIsOptIn(t *testing.T) {
	t.Setenv("NEXUS_AGY_ENABLE_SECRET_SERVICE", "")
	if agySecretServiceEnabled() {
		t.Fatal("Secret Service must be disabled by default to avoid recurring GNOME prompts")
	}
	t.Setenv("NEXUS_AGY_ENABLE_SECRET_SERVICE", "1")
	if !agySecretServiceEnabled() {
		t.Fatal("Secret Service opt-in was not honored")
	}
}

func TestImportHostAuthCopiesOnlyAGYOAuthToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)
	t.Setenv("HOME", hostHome)
	tokenDir := filepath.Join(hostHome, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(tokenDir, 0o700); err != nil {
		t.Fatal(err)
	}
	token := `{"token":{"access_token":"access","refresh_token":"refresh","expiry":"` +
		time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano) + `"}}`
	source := filepath.Join(tokenDir, "antigravity-oauth-token")
	if err := os.WriteFile(source, []byte(token), 0o600); err != nil {
		t.Fatal(err)
	}

	profile := model.Profile{Provider: "agy", Name: "imported"}
	adapter := New()
	copied, err := adapter.ImportHostAuth(t.Context(), profile)
	if err != nil || !copied {
		t.Fatalf("import = %v, %v; want true, nil", copied, err)
	}
	if !adapter.InspectAuth(t.Context(), profile).Authenticated {
		t.Fatal("imported AGY profile was not authenticated")
	}
	home, err := config.ProfileHome("agy", profile.Name)
	if err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token")
	imported, err := os.ReadFile(destination)
	if err != nil || string(imported) != token {
		t.Fatalf("destination did not receive host token: err=%v", err)
	}
	unchanged, err := os.ReadFile(source)
	if err != nil || string(unchanged) != token {
		t.Fatalf("host AGY token changed: err=%v", err)
	}
}

func TestLinkSharedAgyItemsDoesNotOverwriteProfileSettings(t *testing.T) {
	hostHome := t.TempDir()
	host := filepath.Join(hostHome, ".gemini")
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)
	t.Setenv("HOME", hostHome)
	profile := t.TempDir()
	if err := os.MkdirAll(filepath.Join(host, "antigravity-cli"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(profile, ".gemini", "antigravity-cli"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"settings.json": `{"model":"new-model"}`,
		"history.jsonl": "history\n",
	} {
		if err := os.WriteFile(filepath.Join(host, "antigravity-cli", name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	if err := historysync.SyncProviderHistory("agy", "test", profile); err != nil {
		t.Fatalf("SyncProviderHistory failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(profile, ".gemini", "antigravity-cli", "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("profile settings must remain profile-owned, stat error=%v", err)
	}
	if _, err := os.Stat(filepath.Join(profile, ".gemini", "antigravity-cli", "history.jsonl")); err != nil {
		t.Fatalf("history should still be shared: %v", err)
	}
}

// --- InspectAuth: expired token detection ---

func TestInspectAuthExpiredTokenWithoutRefreshToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	profileDir := filepath.Join(dataDir, "profiles", "agy", "expired-no-refresh")
	homeDir := filepath.Join(profileDir, "home")
	geminiDir := filepath.Join(homeDir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0700); err != nil {
		t.Fatal(err)
	}

	// Token expired 1 hour ago, no refresh_token.
	expiredTime := time.Now().Add(-1 * time.Hour).UTC().Format(time.RFC3339Nano)
	tokenContent := `{"token":{"access_token":"ya29.expired","refresh_token":"","expiry":"` + expiredTime + `"}}`
	if err := os.WriteFile(filepath.Join(geminiDir, "antigravity-oauth-token"), []byte(tokenContent), 0600); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "expired-no-refresh"})
	if info.Authenticated {
		t.Fatal("expired token without refresh_token must NOT be authenticated")
	}
	if info.Status != "Token expired" {
		t.Fatalf("status=%q want 'Token expired'", info.Status)
	}
}

func TestInspectAuthExpiredTokenWithRefreshToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	profileDir := filepath.Join(dataDir, "profiles", "agy", "expired-with-refresh")
	homeDir := filepath.Join(profileDir, "home")
	geminiDir := filepath.Join(homeDir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0700); err != nil {
		t.Fatal(err)
	}

	// Token expired 1 hour ago, HAS refresh_token.
	expiredTime := time.Now().Add(-1 * time.Hour).UTC().Format(time.RFC3339Nano)
	tokenContent := `{"token":{"access_token":"ya29.expired","refresh_token":"1//0hRefreshToken","expiry":"` + expiredTime + `"}}`
	if err := os.WriteFile(filepath.Join(geminiDir, "antigravity-oauth-token"), []byte(tokenContent), 0600); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "expired-with-refresh"})
	if !info.Authenticated {
		t.Fatal("expired token with usable refresh_token must remain authenticated so the monitor can refresh")
	}
	if info.Health != model.HealthDegraded {
		t.Fatalf("health=%q want DEGRADED", info.Health)
	}
	if info.Status != "Token expired (refreshable)" {
		t.Fatalf("status=%q want 'Token expired (refreshable)'", info.Status)
	}
}

func TestInspectAuthExpiredTokenResolvesEmailFromGoogleAccounts(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	profileDir := filepath.Join(dataDir, "profiles", "agy", "expired-with-email")
	homeDir := filepath.Join(profileDir, "home")
	geminiDir := filepath.Join(homeDir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0700); err != nil {
		t.Fatal(err)
	}

	// Expired token.
	expiredTime := time.Now().Add(-1 * time.Hour).UTC().Format(time.RFC3339Nano)
	tokenContent := `{"token":{"access_token":"ya29.expired","refresh_token":"1//0hRefreshToken","expiry":"` + expiredTime + `"}}`
	if err := os.WriteFile(filepath.Join(geminiDir, "antigravity-oauth-token"), []byte(tokenContent), 0600); err != nil {
		t.Fatal(err)
	}

	// google_accounts.json with active email.
	accountsDir := filepath.Join(homeDir, ".gemini")
	if err := os.MkdirAll(accountsDir, 0700); err != nil {
		t.Fatal(err)
	}
	accountsContent := `{"active": "user@gmail.com"}`
	if err := os.WriteFile(filepath.Join(accountsDir, "google_accounts.json"), []byte(accountsContent), 0600); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "expired-with-email"})
	if !info.Authenticated {
		t.Fatal("expired token with refresh_token must remain authenticated (refreshable)")
	}
	if info.Email != "user@gmail.com" {
		t.Fatalf("email=%q want 'user@gmail.com' (must resolve even when expired)", info.Email)
	}
}

func TestInspectAuthValidTokenWithRefreshToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	profileDir := filepath.Join(dataDir, "profiles", "agy", "valid-with-refresh")
	homeDir := filepath.Join(profileDir, "home")
	geminiDir := filepath.Join(homeDir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0700); err != nil {
		t.Fatal(err)
	}

	// Token expires in 1 hour, HAS refresh_token.
	futureTime := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339Nano)
	tokenContent := `{"token":{"access_token":"ya29.valid","refresh_token":"1//0hRefreshToken","expiry":"` + futureTime + `"}}`
	if err := os.WriteFile(filepath.Join(geminiDir, "antigravity-oauth-token"), []byte(tokenContent), 0600); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "valid-with-refresh"})
	if !info.Authenticated {
		t.Fatal("valid token with refresh_token must be authenticated")
	}
	if info.Status != "Authenticated" {
		t.Fatalf("status=%q want 'Authenticated'", info.Status)
	}
}

// The AGY CLI writes the unified login to antigravity-oauth-token-unified.
// InspectAuth must recognize it, otherwise a logged-in profile lists as
// "Not authenticated".
func TestInspectAuthReadsUnifiedOAuthToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	profileDir := filepath.Join(dataDir, "profiles", "agy", "unified")
	geminiDir := filepath.Join(profileDir, "home", ".gemini", "antigravity-cli")
	if err := os.MkdirAll(geminiDir, 0700); err != nil {
		t.Fatal(err)
	}

	futureTime := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339Nano)
	tokenContent := `{"token":{"access_token":"ya29.unified","refresh_token":"1//0hUnified","expiry":"` + futureTime + `"},"unified":true}`
	if err := os.WriteFile(filepath.Join(geminiDir, agyUnifiedTokenName), []byte(tokenContent), 0600); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "unified"})
	if !info.Authenticated || info.Health != model.HealthHealthy {
		t.Fatalf("unified token must authenticate the profile, got authenticated=%v status=%q", info.Authenticated, info.Status)
	}
}

func TestFetchLiveQuotaRefusesExpiredAccessToken(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	// Force refresh failure: no usable oauth client credentials in this test.
	t.Setenv("NEXUS_AGY_OAUTH_CLIENT_ID", "")
	t.Setenv("NEXUS_AGY_OAUTH_CLIENT_SECRET", "")
	prevLook := agyOAuthLookPath
	agyOAuthLookPath = func(string) (string, error) { return "", fmt.Errorf("agy binary not found in test") }
	t.Cleanup(func() { agyOAuthLookPath = prevLook })

	home := filepath.Join(dataDir, "profiles", "agy", "expired-probe", "home")
	tokenDir := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(tokenDir, 0700); err != nil {
		t.Fatal(err)
	}
	expiredTime := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	tokenContent := `{"token":{"access_token":"ya29.expired","refresh_token":"1//0hRefresh","expiry":"` + expiredTime + `"}}`
	if err := os.WriteFile(filepath.Join(tokenDir, "antigravity-oauth-token"), []byte(tokenContent), 0600); err != nil {
		t.Fatal(err)
	}

	// When refresh cannot renew the access_token, the live probe must refuse to spawn.
	if _, ok := New().fetchLiveQuota(context.Background(), model.Profile{Provider: "agy", Name: "expired-probe"}); ok {
		t.Fatal("fetchLiveQuota must refuse to spawn AGY when the access token remains expired")
	}
}

func TestInspectAuthNoTokenFile(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	// Create empty profile dir with no token files.
	profileDir := filepath.Join(dataDir, "profiles", "agy", "no-token")
	if err := os.MkdirAll(filepath.Join(profileDir, "home", ".gemini"), 0700); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "no-token"})
	if info.Authenticated {
		t.Fatal("no token file must NOT be authenticated")
	}
}

func TestInspectAuthLoginKeyringAloneIsNotAuthenticated(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())

	profileDir := filepath.Join(dataDir, "profiles", "agy", "keyring-only")
	keyringsDir := filepath.Join(profileDir, "home", ".local", "share", "keyrings")
	if err := os.MkdirAll(keyringsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keyringsDir, "login.keyring"), []byte("not-agy-oauth"), 0600); err != nil {
		t.Fatal(err)
	}

	info := New().InspectAuth(context.Background(), model.Profile{Provider: "agy", Name: "keyring-only"})
	if info.Authenticated {
		t.Fatal("desktop login.keyring alone must NOT count as AGY authentication")
	}
}

// TestClassifyErrorAgyIndividualWeeklyQuota locks the exact production
// surface (2026-11-14): without recognizing this text the fallback executor
// treated the failure as Unknown and never rotated to the other account.
func TestClassifyErrorAgyIndividualWeeklyQuota(t *testing.T) {
	a := &Adapter{}
	output := "⚠ Individual quota reached. Please upgrade your subscription to increase your limits. Resets in 167h58m45s.\nError ID: 9afeb906-c1f0-4b24-8f6e-8382bc642753-353"
	failure := a.ClassifyError(nil, output)
	if failure.Kind != model.FailureQuota {
		t.Fatalf("expected quota failure, got %s", failure.Kind)
	}
	if failure.ResetAt == nil {
		t.Fatal("expected ResetAt parsed from the weekly reset window")
	}
	if delta := time.Until(*failure.ResetAt); delta <= 0 || delta > 168*time.Hour {
		t.Fatalf("expected reset within a weekly window, got %v", delta)
	}
}

func TestLogoutUsesPrivateProfileHome(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	a := &Adapter{}
	for _, name := range []string{"", ".", "..", "two/components"} {
		if err := a.Logout(context.Background(), model.Profile{Name: name}); err == nil {
			t.Errorf("invalid profile name accepted: %q", name)
		}
	}
	p := model.Profile{Name: "isolated"}
	if err := a.Logout(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	home, err := config.ProfileHome(string(a.ID()), p.Name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".gemini"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"google_accounts.json", "keep.txt"} {
		if err := os.WriteFile(filepath.Join(home, ".gemini", file), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Logout(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "google_accounts.json")); !os.IsNotExist(err) {
		t.Fatal("logout did not remove account metadata")
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "keep.txt")); err != nil {
		t.Fatal(err)
	}
}
