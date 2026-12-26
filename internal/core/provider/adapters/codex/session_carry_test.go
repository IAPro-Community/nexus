package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const carryID = "aaaaaaaa-1111-4111-8111-111111111111"

// newAccounts creates signed-in Codex accounts in a temporary Nexus and returns
// their homes. Account x signs in as account-x / x@example.test.
func newAccounts(t *testing.T, names ...string) map[string]string {
	t.Helper()
	data, host := t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", host)
	t.Setenv("AI_REAL_HOME", host)
	homes := map[string]string{"host": filepath.Join(host, ".codex")}
	for _, name := range names {
		root := filepath.Join(data, "profiles", "codex", name)
		homes[name] = filepath.Join(root, "home")
		writeAuth(t, filepath.Join(homes[name], "auth.json"), "account-"+name, name+"@example.test")
		writeFile(t, filepath.Join(root, "profile.json"), fmt.Sprintf(`{"provider":"codex","name":%q}`, name), time.Now())
	}
	return homes
}

func rolloutFile(home, id string) string {
	return filepath.Join(home, "sessions", "2026", "01", "02", "rollout-2026-01-02T03-04-05-"+id+".jsonl")
}

func writeFile(t *testing.T, path, content string, at time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func wantFile(t *testing.T, path, content string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != content {
		t.Fatalf("%s = %q, %v; want %q", path, got, err, content)
	}
}

func TestCarrySessionBringsTheLatestVersionBackAndForth(t *testing.T) {
	homes := newAccounts(t, "a", "b")
	a, b := rolloutFile(homes["a"], carryID), rolloutFile(homes["b"], carryID)
	writeFile(t, a, "1\n", time.Unix(100, 0))
	if err := CarrySession("b", carryID); err != nil {
		t.Fatal(err)
	}
	wantFile(t, b, "1\n")
	if !readCrossAccountSessionIDs(homes["b"])[carryID] {
		t.Fatal("a carried conversation must not feed the other account's quota")
	}
	writeFile(t, b, "1\n2\n", time.Unix(200, 0))
	if err := CarrySession("a", carryID); err != nil {
		t.Fatal(err)
	}
	wantFile(t, a, "1\n2\n")
	if err := CarrySession("a", carryID); err != nil {
		t.Fatal(err)
	}
	wantFile(t, a, "1\n2\n")
}

func TestCarrySessionNeverOverwritesDivergingCopies(t *testing.T) {
	homes := newAccounts(t, "a", "b", "c")
	a, b := rolloutFile(homes["a"], carryID), rolloutFile(homes["b"], carryID)
	writeFile(t, a, "1\na\n", time.Unix(100, 0))
	writeFile(t, b, "1\nb\n", time.Unix(200, 0))
	if err := CarrySession("a", carryID); err != nil {
		t.Fatal(err)
	}
	if err := CarrySession("c", carryID); err != nil {
		t.Fatal(err)
	}
	wantFile(t, rolloutFile(homes["c"], carryID), "1\nb\n")
	wantFile(t, a, "1\na\n")
	wantFile(t, b, "1\nb\n")
}

func TestCarrySessionHandlesCompressedAndLegacyFiles(t *testing.T) {
	homes := newAccounts(t, "a", "b")
	b := rolloutFile(homes["b"], carryID)
	writeFile(t, rolloutFile(homes["host"], carryID)+".zst", "zst", time.Unix(100, 0))
	if err := CarrySession("b", carryID); err != nil {
		t.Fatal(err)
	}
	wantFile(t, b+".zst", "zst")
	// Another account reopened it: Codex expanded the file and went on.
	writeFile(t, rolloutFile(homes["a"], carryID), "1\n2\n", time.Unix(200, 0))
	if err := CarrySession("b", carryID); err != nil {
		t.Fatal(err)
	}
	wantFile(t, b, "1\n2\n")
	if _, err := os.Stat(b + ".zst"); !os.IsNotExist(err) {
		t.Fatal("two files for one conversation")
	}
	legacy := "bbbbbbbb-2222-4222-8222-222222222222"
	writeFile(t, rolloutFile(filepath.Join(homes["b"], ".codex"), legacy), "old\n", time.Unix(100, 0))
	if err := CarrySession("b", legacy); err != nil {
		t.Fatal(err)
	}
	wantFile(t, rolloutFile(homes["b"], legacy), "old\n")
	if err := CarrySession("b", "cccccccc-3333-4333-8333-333333333333"); err != nil {
		t.Fatalf("unknown conversations are Codex's to report: %v", err)
	}
}

func TestSessionHolderFollowsTheWriterLock(t *testing.T) {
	homes := newAccounts(t, "a", "b")
	lock := filepath.Join(homes["b"], "thread-writer-locks", carryID+".lock")
	writeFile(t, lock, "", time.Now())
	if _, open := SessionHolder(carryID); open {
		t.Fatal("a leftover lock file is not an open conversation")
	}
	f, err := os.Open(lock)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := flockExclusive(f, false); err != nil {
		t.Fatal(err)
	}
	if profile, open := SessionHolder(carryID); !open || profile != "b" {
		t.Fatalf("holder = %q %v", profile, open)
	}
}

func TestResumeSessionID(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--no-daemon", "resume", carryID}, carryID},
		{[]string{"exec", "resume", "--json", carryID, "oi"}, carryID},
		{[]string{"resume", "--last"}, ""},
		{[]string{carryID}, ""},
	} {
		if got := ResumeSessionID(tc.args); got != tc.want {
			t.Errorf("%v = %q", tc.args, got)
		}
	}
}

func TestAccountCheckEnabled(t *testing.T) {
	const row = "cli_resume_account_check                 under development  "
	if accountCheckEnabled("a stable true\n"+row+"false\n") || !accountCheckEnabled(row+"true\n") || accountCheckEnabled("") {
		t.Fatal("feature state misread")
	}
}

func TestCompressedCopiesAreComparedByContentSize(t *testing.T) {
	dir := t.TempDir()
	plain, zst := filepath.Join(dir, "a.jsonl"), filepath.Join(dir, "a.jsonl.zst")
	// Headers written by zstd for 12 and 300 bytes of content.
	small, large := "\x28\xb5\x2f\xfd\x20\x0c", "\x28\xb5\x2f\xfd\x60\x2c\x00"
	for _, tc := range []struct {
		name                  string
		header                string
		plainAt, zstAt        int64
		plainWins, storedWins bool
	}{
		{"same conversation", small, 200, 100, true, true},
		{"compressed went on", large, 100, 200, false, true},
		{"longer but older", large, 200, 100, false, false},
		{"no recorded size", "garbage", 200, 100, true, false},
	} {
		writeFile(t, plain, "twelve bytes", time.Unix(tc.plainAt, 0))
		writeFile(t, zst, tc.header, time.Unix(tc.zstAt, 0))
		if got := continues(plain, zst); got != tc.plainWins {
			t.Errorf("%s: plain continues = %v", tc.name, got)
		}
		if got := continues(zst, plain); got != tc.storedWins {
			t.Errorf("%s: compressed continues = %v", tc.name, got)
		}
	}
}
