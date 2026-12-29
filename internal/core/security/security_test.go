package security

import (
	"os"
	"path/filepath"
	stdruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestRedaction(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
		excludes []string
	}{
		{
			name:     "OpenAI Key",
			input:    "Authorization: Bearer sk-1234567890abcdef1234567890\napi_key: sk-1234567890abcdef1234567890",
			contains: "[REDACTED",
			excludes: []string{"sk-1234567890abcdef1234567890"},
		},
		{
			name:     "Anthropic Key",
			input:    "x-api-key: sk-ant-api03-abcdef1234567890abcdef1234567890-test",
			contains: "[REDACTED",
			excludes: []string{"sk-ant-api03-abcdef1234567890abcdef1234567890-test"},
		},
		{
			name:     "Google OAuth Token",
			input:    "access_token: ya29.a0AfH6SMBxyz1234567890abcdef1234567890",
			contains: "[REDACTED",
			excludes: []string{"ya29.a0AfH6SMBxyz1234567890abcdef1234567890"},
		},
		{
			name:     "Private Key",
			input:    "-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEA0...\n-----END RSA PRIVATE KEY-----",
			contains: "[REDACTED_PRIVATE_KEY]",
			excludes: []string{"MIIEowIBAAKCAQEA0"},
		},
		{
			// A stream that ends mid-key must still be redacted; requiring the
			// END marker would leak the key material that did arrive.
			name:     "Truncated Private Key",
			input:    "output:\n-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEAtruncated",
			contains: "[REDACTED_PRIVATE_KEY]",
			excludes: []string{"MIIEowIBAAKCAQEAtruncated"},
		},
		{
			name:     "JWT Token",
			input:    "token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			contains: "[REDACTED",
			excludes: []string{"SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"},
		},
		{
			name:     "AWS Access Key",
			input:    "AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE",
			contains: "[REDACTED_AWS_KEY]",
			excludes: []string{"AKIAIOSFODNN7EXAMPLE"},
		},
		{
			name:     "GitHub Token",
			input:    "GITHUB_TOKEN=ghp_1234567890abcdefghijklmnopqrstuvwxyz",
			contains: "[REDACTED_GITHUB_TOKEN]",
			excludes: []string{"ghp_1234567890abcdefghijklmnopqrstuvwxyz"},
		},
		{
			name:     "GitHub OAuth Token",
			input:    "GITHUB_TOKEN=gho_abcdef1234567890abcdefghijklmnopqrstuvwxyz",
			contains: "[REDACTED_GITHUB_TOKEN]",
			excludes: []string{"gho_abcdef1234567890abcdefghijklmnopqrstuvwxyz"},
		},
		{
			name:     "Database Connection URI Password",
			input:    "DATABASE_URL=postgres://dbuser:s3cr3tP@ss!@localhost:5432/mydb",
			contains: "postgres://dbuser:[REDACTED]@localhost:5432/mydb",
			excludes: []string{"s3cr3tP@ss!"},
		},
		{
			name:     "Password with special chars",
			input:    "PASSWORD=myComplexP@ssw0rd!#456",
			contains: "PASSWORD=[REDACTED]",
			excludes: []string{"myComplexP@ssw0rd!#456"},
		},
		{
			name: "env block",
			input: "OPENAI_API_KEY=sk-proj-1234567890abcdef1234567890abcdef1234567890\n" +
				"ANTHROPIC_API_KEY=sk-ant-api03-abcdef1234567890abcdef1234567890-test\n" +
				"GOOGLE_API_KEY=AIzaSyD-1234567890abcdefghijklmnopqrstuvwxyz\n" +
				"GITHUB_TOKEN=ghp_1234567890abcdefghijklmnopqrstuvwxyz",
			contains: "[REDACTED",
			excludes: []string{"sk-proj-1234567890", "sk-ant-api03-abcdef", "AIzaSyD-1234567890", "ghp_1234567890"},
		},
		{
			name:     "auth.json",
			input:    `auth: {"access_token": "ya29.a0AfH6SMBxyz1234567890abcdef1234567890", "refresh_token": "1//0cdefghijklmnopqrstuvwxyzABCDEF"}`,
			contains: "[REDACTED",
			excludes: []string{"ya29.a0AfH6SMB", "1//0cdefghijklmnopqrstuvwxyz"},
		},
		{
			name:     "cookies header",
			input:    "Cookie: sessionid=abc123; csrftoken=xyz789; password=supersecret",
			contains: "[REDACTED",
			excludes: []string{"sessionid=abc123", "csrftoken=xyz789", "supersecret"},
		},
		{
			name:     "pem private key",
			input:    "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQ==\n-----END OPENSSH PRIVATE KEY-----",
			contains: "[REDACTED_PRIVATE_KEY]",
			excludes: []string{"b3BlbnNzaC1rZXktdjE"},
		},
		{
			name:     "generic credentials",
			input:    "CREDENTIALS=admin:topsecret123",
			contains: "[REDACTED",
			excludes: []string{"topsecret123"},
		},
		{
			name:     "Bearer with base64 padding",
			input:    "Authorization: Bearer abc1234567===",
			contains: "[REDACTED",
			excludes: []string{"abc1234567==="},
		},
		{
			name:     "short secret value",
			input:    "password=abcde",
			contains: "password=[REDACTED]",
			excludes: []string{"abcde"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Redact(tc.input)
			if !strings.Contains(got, tc.contains) {
				t.Fatalf("expected output to contain %q, got %q", tc.contains, got)
			}
			for _, ex := range tc.excludes {
				if strings.Contains(got, ex) {
					t.Fatalf("redaction leaked secret %q in %q", ex, got)
				}
			}
		})
	}
}

func TestRedactSlice(t *testing.T) {
	input := []string{
		"safe-arg",
		"PASSWORD=secret123",
		"Authorization: Bearer sk-ant-api03-abcdef1234567890abcdef1234567890",
	}
	res := RedactSlice(input)
	if len(res) != 3 {
		t.Fatalf("expected 3 items, got %d", len(res))
	}
	if res[0] != "safe-arg" {
		t.Errorf("expected safe-arg unchanged, got %q", res[0])
	}
	if strings.Contains(res[1], "secret123") {
		t.Errorf("expected password redacted, got %q", res[1])
	}
	if strings.Contains(res[2], "sk-ant") {
		t.Errorf("expected api key redacted, got %q", res[2])
	}
}

func TestIsolationPolicies(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	// Create host secrets
	_ = os.WriteFile(filepath.Join(hostHome, ".git-credentials"), []byte("https://user:pass@github.com\n"), 0600)
	_ = os.MkdirAll(filepath.Join(hostHome, ".ssh"), 0700)
	_ = os.WriteFile(filepath.Join(hostHome, ".ssh", "id_rsa"), []byte("fake_key"), 0600)
	_ = os.WriteFile(filepath.Join(hostHome, ".gitconfig"), []byte("[user]\nname=Developer\n"), 0600)

	// Test Developer preset
	profileDev := t.TempDir()
	devPolicy := GetPolicy(model.IsolationDeveloper)
	if err := ApplyIsolation(profileDev, devPolicy); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(filepath.Join(profileDev, ".gitconfig")); err != nil {
		t.Errorf("developer preset should share .gitconfig")
	}
	if _, err := os.Lstat(filepath.Join(profileDev, ".ssh")); err == nil {
		t.Errorf("developer preset MUST NOT share ~/.ssh")
	}
	if _, err := os.Lstat(filepath.Join(profileDev, ".git-credentials")); err == nil {
		t.Errorf("developer preset MUST NOT share ~/.git-credentials")
	}

	audit := AuditProfile("codex", "dev", profileDev, hostHome, model.IsolationDeveloper)
	if len(audit.Warnings) > 0 {
		t.Fatalf("unexpected audit warnings: %+v", audit.Warnings)
	}

	// Test Strict preset
	profileStrict := t.TempDir()
	strictPolicy := GetPolicy(model.IsolationStrict)
	if err := ApplyIsolation(profileStrict, strictPolicy); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(filepath.Join(profileStrict, ".gitconfig")); err == nil {
		t.Errorf("strict preset MUST NOT share .gitconfig")
	}
	if _, err := os.Lstat(filepath.Join(profileStrict, ".ssh")); err == nil {
		t.Errorf("strict preset MUST NOT share ~/.ssh")
	}
}

func TestApplyIsolationPreservesProfileOwnedConfigDirectory(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	hostConfig := filepath.Join(hostHome, ".config", "opencode")
	if err := os.MkdirAll(filepath.Join(hostConfig, "node_modules", "large-plugin"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostConfig, "opencode.json"), []byte(`{"plugin":"host"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostConfig, "node_modules", "large-plugin", "index.js"), []byte("host plugin"), 0600); err != nil {
		t.Fatal(err)
	}
	hostOtherConfig := filepath.Join(hostHome, ".config", "other-tool")
	if err := os.MkdirAll(hostOtherConfig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostOtherConfig, "settings.json"), []byte(`{"theme":"host"}`), 0600); err != nil {
		t.Fatal(err)
	}

	profileHome := t.TempDir()
	profileConfig := filepath.Join(profileHome, ".config", "opencode")
	if err := os.MkdirAll(profileConfig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(profileHome, ".config", "other-tool"), 0700); err != nil {
		t.Fatal(err)
	}
	profileConfigFile := filepath.Join(profileConfig, "opencode.json")
	wantConfig := []byte(`{"plugin":"profile"}`)
	if err := os.WriteFile(profileConfigFile, wantConfig, 0600); err != nil {
		t.Fatal(err)
	}
	wantModTime := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(profileConfigFile, wantModTime, wantModTime); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := ApplyIsolationPreservingConfigDirs(profileHome, GetPolicy(model.IsolationDeveloper), "opencode"); err != nil {
			t.Fatal(err)
		}
	}

	gotConfig, err := os.ReadFile(profileConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotConfig) != string(wantConfig) {
		t.Fatalf("profile config overwritten: got %q, want %q", gotConfig, wantConfig)
	}
	info, err := os.Stat(profileConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(wantModTime) {
		t.Fatalf("profile config modification time changed: got %s, want %s", info.ModTime(), wantModTime)
	}
	if _, err := os.Stat(filepath.Join(profileConfig, "node_modules", "large-plugin", "index.js")); !os.IsNotExist(err) {
		t.Fatalf("host-only config tree was copied into profile; stat error = %v", err)
	}
	dirInfo, err := os.Lstat(profileConfig)
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 {
		t.Fatal("profile-owned config directory was replaced by a link")
	}
	otherConfig, err := os.ReadFile(filepath.Join(profileHome, ".config", "other-tool", "settings.json"))
	if err != nil {
		t.Fatalf("non-preserved host config was not synchronized: %v", err)
	}
	if string(otherConfig) != `{"theme":"host"}` {
		t.Fatalf("non-preserved host config = %q, want host settings", otherConfig)
	}
}

func TestApplyIsolationSeedsEmptyPreservedConfigDirectoryOnce(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)
	hostConfig := filepath.Join(hostHome, ".config", "opencode")
	if err := os.MkdirAll(hostConfig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostConfig, "opencode.json"), []byte(`{"plugin":"host"}`), 0600); err != nil {
		t.Fatal(err)
	}

	profileHome := t.TempDir()
	profileConfig := filepath.Join(profileHome, ".config", "opencode")
	if err := os.MkdirAll(profileConfig, 0700); err != nil {
		t.Fatal(err)
	}
	policy := GetPolicy(model.IsolationDeveloper)
	if err := ApplyIsolationPreservingConfigDirs(profileHome, policy, "opencode"); err != nil {
		t.Fatal(err)
	}
	seededConfig := filepath.Join(profileConfig, "opencode.json")
	seeded, err := os.ReadFile(seededConfig)
	if err != nil {
		t.Fatalf("empty profile config was not seeded: %v", err)
	}
	if string(seeded) != `{"plugin":"host"}` {
		t.Fatalf("seeded config = %q, want host config", seeded)
	}

	wantProfileConfig := []byte(`{"plugin":"profile"}`)
	if err := os.WriteFile(seededConfig, wantProfileConfig, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ApplyIsolationPreservingConfigDirs(profileHome, policy, "opencode"); err != nil {
		t.Fatal(err)
	}
	gotProfileConfig, err := os.ReadFile(seededConfig)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotProfileConfig) != string(wantProfileConfig) {
		t.Fatalf("profile config overwritten after initial seed: got %q, want %q", gotProfileConfig, wantProfileConfig)
	}
}

func TestApplyIsolationSharesMissingConfigDirectory(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)
	hostConfig := filepath.Join(hostHome, ".config", "tool")
	if err := os.MkdirAll(hostConfig, 0700); err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"theme":"shared"}`)
	if err := os.WriteFile(filepath.Join(hostConfig, "settings.json"), want, 0600); err != nil {
		t.Fatal(err)
	}

	profileHome := t.TempDir()
	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(profileHome, ".config", "tool", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("shared config = %q, want %q", got, want)
	}
}

func TestApplyIsolationDoesNotCopyHostTreeIntoProfileOwnedConfigDirectory(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	hostCache := filepath.Join(hostHome, ".config", "omega", "Cache", "Cache_Data")
	if err := os.MkdirAll(hostCache, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostCache, "blob"), []byte("host cache"), 0600); err != nil {
		t.Fatal(err)
	}

	profileHome := t.TempDir()
	profileCache := filepath.Join(profileHome, ".config", "omega", "Cache", "Cache_Data")
	if err := os.MkdirAll(profileCache, 0700); err != nil {
		t.Fatal(err)
	}
	profileBlob := filepath.Join(profileCache, "blob")
	if err := os.WriteFile(profileBlob, []byte("profile cache"), 0600); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
			t.Fatal(err)
		}
	}

	got, err := os.ReadFile(profileBlob)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "profile cache" {
		t.Fatalf("profile-owned cache overwritten by host copy: got %q", got)
	}
	info, err := os.Lstat(filepath.Join(profileHome, ".config", "omega"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Fatal("profile-owned config directory was replaced by a link")
	}
}

func TestApplyIsolationLinksEmptyProfileConfigDirectory(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	hostTool := filepath.Join(hostHome, ".config", "tool")
	if err := os.MkdirAll(hostTool, 0700); err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"theme":"host"}`)
	if err := os.WriteFile(filepath.Join(hostTool, "settings.json"), want, 0600); err != nil {
		t.Fatal(err)
	}

	profileHome := t.TempDir()
	profileTool := filepath.Join(profileHome, ".config", "tool")
	if err := os.MkdirAll(profileTool, 0700); err != nil {
		t.Fatal(err)
	}

	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(profileTool, "settings.json"))
	if err != nil {
		t.Fatalf("host config was not shared with the profile: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("shared config = %q, want %q", got, want)
	}
	info, err := os.Lstat(profileTool)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("empty profile config directory was copied instead of linked")
	}
}

func TestApplyIsolationSharesOnlyAllowlistedHostCaches(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	hostCache := filepath.Join(hostHome, ".cache")
	for _, name := range []string{"go-build", "ai-manager", "copilot", "google-chrome", "Codex"} {
		if err := os.MkdirAll(filepath.Join(hostCache, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(hostCache, "ai-manager", "agy-oauth-client.json"), []byte(`{"secret":"keep-isolated"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hostHome, ".local", "share", "yarn"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hostHome, ".wine"), 0o700); err != nil {
		t.Fatal(err)
	}

	profileHome := t.TempDir()
	if err := os.MkdirAll(filepath.Join(profileHome, ".local", "share"), 0o700); err != nil {
		t.Fatal(err)
	}
	// Legacy whole-cache link must be migrated to the allowlist.
	if err := os.Symlink(hostCache, filepath.Join(profileHome, ".cache")); err != nil {
		t.Fatal(err)
	}

	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
		t.Fatal(err)
	}

	if fi, err := os.Lstat(filepath.Join(profileHome, ".cache")); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("profile .cache must be a real directory after migration: info=%v err=%v", fi, err)
	}
	if target, err := os.Readlink(filepath.Join(profileHome, ".cache", "go-build")); err != nil || target != filepath.Join(hostCache, "go-build") {
		t.Fatalf("allowlisted cache not linked: target=%q err=%v", target, err)
	}
	for _, sensitive := range []string{"ai-manager", "copilot", "google-chrome", "Codex"} {
		if _, err := os.Lstat(filepath.Join(profileHome, ".cache", sensitive)); !os.IsNotExist(err) {
			t.Fatalf("credential-bearing cache %q was exposed to profile: %v", sensitive, err)
		}
	}
	if target, err := os.Readlink(filepath.Join(profileHome, ".local", "share", "yarn")); err != nil || target != filepath.Join(hostHome, ".local", "share", "yarn") {
		t.Fatalf("yarn cache not linked: target=%q err=%v", target, err)
	}
	if target, err := os.Readlink(filepath.Join(profileHome, ".wine")); err != nil || target != filepath.Join(hostHome, ".wine") {
		t.Fatalf("wine prefix not linked: target=%q err=%v", target, err)
	}
}

func TestApplyIsolationKeepsCredentialConfigHostOnly(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	for _, name := range []string{"gh", "github-copilot", "antigravity", "Codex", "google-chrome", "cursor", "opencode"} {
		dir := filepath.Join(hostHome, ".config", name)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"token":"secret"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	benign := filepath.Join(hostHome, ".config", "tool")
	if err := os.MkdirAll(benign, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(benign, "settings.json"), []byte(`{"theme":"host"}`), 0600); err != nil {
		t.Fatal(err)
	}
	profileHome := t.TempDir()
	// Simulate a pre-existing profile that still links opencode and gh.
	profileConfig := filepath.Join(profileHome, ".config")
	if err := os.MkdirAll(profileConfig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(hostHome, ".config", "opencode"), filepath.Join(profileConfig, "opencode")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(hostHome, ".config", "gh"), filepath.Join(profileConfig, "gh")); err != nil {
		t.Fatal(err)
	}

	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(profileConfig, "opencode"),
		filepath.Join(profileConfig, "gh"),
		filepath.Join(profileConfig, "github-copilot"),
		filepath.Join(profileConfig, "antigravity"),
		filepath.Join(profileConfig, "Codex"),
		filepath.Join(profileConfig, "google-chrome"),
		filepath.Join(profileConfig, "cursor"),
	} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("credential-bearing config %s was exposed to profile: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(profileConfig, "tool", "settings.json")); err != nil {
		t.Fatalf("benign host config was not shared: %v", err)
	}

	// The OpenCode provider keeps its own config tree; a profile-owned config
	// directory must survive even though other providers never inherit it.
	if err := ApplyIsolationPreservingConfigDirs(profileHome, GetPolicy(model.IsolationDeveloper), "opencode"); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(profileConfig, "opencode", "auth.json")); err != nil || !strings.Contains(string(got), "secret") {
		t.Fatalf("OpenCode provider config was not seeded: %v %q", err, got)
	}
	// Strict mode must remove even the preserved shared config link.
	strict := t.TempDir()
	strictConfig := filepath.Join(strict, ".config")
	if err := os.MkdirAll(strictConfig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(benign, filepath.Join(strictConfig, "tool")); err != nil {
		t.Fatal(err)
	}
	if err := ApplyIsolation(strict, GetPolicy(model.IsolationStrict)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(strictConfig, "tool")); !os.IsNotExist(err) {
		t.Fatalf("strict mode kept host config link: %v", err)
	}
}

func TestApplyIsolationStrictRemovesSharedCacheLinks(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	hostCache := filepath.Join(hostHome, ".cache")
	if err := os.MkdirAll(filepath.Join(hostCache, "go-build"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hostHome, ".local", "share", "yarn"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(hostHome, ".wine"), 0o700); err != nil {
		t.Fatal(err)
	}
	profileHome := t.TempDir()
	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
		t.Fatal(err)
	}
	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationStrict)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(profileHome, ".cache", "go-build"),
		filepath.Join(profileHome, ".local", "share", "yarn"),
		filepath.Join(profileHome, ".wine"),
	} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("strict mode kept shared cache link %s: %v", path, err)
		}
	}
}

func TestApplyIsolationHonorsBuildCacheIsolationEnv(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)
	t.Setenv("NEXUS_ISOLATE_BUILD_CACHES", "1")
	if err := os.MkdirAll(filepath.Join(hostHome, ".cache", "go-build"), 0o700); err != nil {
		t.Fatal(err)
	}
	profileHome := t.TempDir()
	if err := ApplyIsolation(profileHome, GetPolicy(model.IsolationDeveloper)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(profileHome, ".cache", "go-build")); !os.IsNotExist(err) {
		t.Fatalf("NEXUS_ISOLATE_BUILD_CACHES=1 exposed host go-build cache: %v", err)
	}
}

func TestFindHostHomeHonorsNexusRealHome(t *testing.T) {
	hostHome := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", t.TempDir())
	if got := FindHostHome(); got != hostHome {
		t.Fatalf("FindHostHome() = %q, want NEXUS_REAL_HOME %q", got, hostHome)
	}
}

func TestFindHostHomeStripsProfileSandboxPrefix(t *testing.T) {
	var baseRoot string
	if stdruntime.GOOS == "windows" {
		baseRoot = t.TempDir()
	} else {
		var err error
		baseRoot, err = os.MkdirTemp("/tmp", "nexus-host-home-*")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(baseRoot) })
	}

	realHome := filepath.Join(baseRoot, "host-user")
	sandboxHome := filepath.Join(realHome, ".local", "share", "ai-manager", "profiles", "agy", "demo", "home")
	if err := os.MkdirAll(sandboxHome, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXUS_REAL_HOME", "")
	t.Setenv("AI_REAL_HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("HOME", sandboxHome)

	if got := FindHostHome(); got != realHome {
		t.Fatalf("FindHostHome() = %q, want %q", got, realHome)
	}
}
