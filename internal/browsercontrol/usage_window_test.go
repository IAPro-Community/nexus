package browsercontrol

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUsageWindowFixedOriginsOnly(t *testing.T) {
	digest := strings.Repeat("a", 64)
	for id, want := range map[string]string{"claude": "https://claude.ai/settings/usage", "codex": "https://chatgpt.com/codex/settings/usage"} {
		if got, err := usageWindowTarget(id, digest); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	if _, err := usageWindowTarget("https://example.org", digest); err == nil {
		t.Fatal("arbitrary target")
	}
	if _, err := usageWindowTarget("claude", "../../home"); err == nil {
		t.Fatal("arbitrary path")
	}
}
func TestUsageBrowserIsolation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", root)
	first, second := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, digest := range []string{first, second} {
		if UsageLoginState(digest) != "disconnected" {
			t.Fatal("fabricated login")
		}
		dir := filepath.Join(root, "private-usage", digest, "Default")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "Preferences"), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a, err := privateDir(first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := privateDir(second)
	if err != nil || a == b {
		t.Fatal("shared profile", err)
	}
	releaseA, err := reserveUsageDir(a)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := reserveUsageDir(a); err == nil {
		again()
		t.Fatal("concurrent access")
	}
	releaseB, err := reserveUsageDir(b)
	if err != nil {
		t.Fatal("unrelated login blocked", err)
	}
	releaseB()
	releaseA()
	if err := os.WriteFile(filepath.Join(a, "SingletonLock"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if UsageLoginState(first) != "busy" || UsageLoginState(second) != "saved" {
		t.Fatal("shared lock")
	}
	if release, err := reserveUsageDir(a); err == nil {
		release()
		t.Fatal("opened active login")
	}
	_, path, err := usageStart(b, "<script>bad()</script>", "https://claude.ai/settings/usage")
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(body), "<script>") || !strings.Contains(string(body), "https://claude.ai/settings/usage") {
		t.Fatal("unsafe login page", err)
	}
}
