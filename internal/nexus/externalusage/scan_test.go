package externalusage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func scan(t *testing.T, s *store.Store, provider, dir string) ScanReport {
	t.Helper()
	report, err := Scan(t.Context(), s, Source{provider, dir})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func totals(t *testing.T, s *store.Store) (messages, input, output, cached int64) {
	t.Helper()
	buckets, err := s.ListLocalUsage(t.Context(), time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range buckets {
		messages, input, output, cached = messages+b.Messages, input+b.InputTokens, output+b.OutputTokens, cached+b.CacheReadTokens
	}
	return
}

func stamp() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func claudeFixture(id string, tokens int) string {
	return fmt.Sprintf(`{"type":"assistant","sessionId":"s1","cwd":"/work/secret-parent/shop","timestamp":%q,"message":{"id":%q,"model":"claude-test","usage":{"input_tokens":%d,"output_tokens":4,"cache_read_input_tokens":3,"cache_creation_input_tokens":2}}}`+"\n",
		stamp(), id, tokens)
}

func TestClaudeScanIsIncrementalAndNeverCountsTwice(t *testing.T) {
	root, s := t.TempDir(), openStore(t)
	file := filepath.Join(root, "project", "session.jsonl")
	write(t, file, claudeFixture("same", 10)+claudeFixture("second", 20)+`{"type":"assistant"`)
	if r := scan(t, s, "claude", root); r.Messages != 2 || r.HasMore {
		t.Fatalf("first pass: %+v", r)
	}
	if r := scan(t, s, "claude", root); r.Messages != 0 || r.Bytes != 0 {
		t.Fatalf("nothing changed: %+v", r)
	}
	write(t, file, claudeFixture("same", 25)[len(`{"type":"assistant"`):])
	if r := scan(t, s, "claude", root); r.Messages != 1 {
		t.Fatalf("completed line missed: %+v", r)
	}
	if n, in, _, _ := totals(t, s); n != 2 || in != 45 {
		t.Fatalf("messages=%d input=%d", n, in)
	}
	buckets, _ := s.ListLocalUsage(t.Context(), time.Now().Add(-time.Hour))
	if buckets[0].Project != "shop" {
		t.Fatalf("project=%q", buckets[0].Project)
	}
}

func codexMeta(id string) string {
	return fmt.Sprintf(`{"timestamp":%q,"type":"session_meta","payload":{"id":%q,"cwd":"/work/api"}}`+"\n", stamp(), id)
}

func codexTurn(model string) string {
	return fmt.Sprintf(`{"timestamp":%q,"type":"turn_context","payload":{"cwd":"/work/api","model":%q}}`+"\n", stamp(), model)
}

func codexCount(totalIn, in, cached, out int) string {
	return fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":%d,"total_tokens":%d},"last_token_usage":{"input_tokens":%d,"cached_input_tokens":%d,"output_tokens":%d,"total_tokens":%d}}}}`+"\n",
		stamp(), totalIn, totalIn+out, in, cached, out, in+out)
}

func TestCodexScanKeepsContextAndSkipsRepeatedCounters(t *testing.T) {
	root, s := t.TempDir(), openStore(t)
	file := filepath.Join(root, "2026", "rollout-a.jsonl")
	first := codexCount(100, 100, 60, 7)
	write(t, file, codexMeta("a")+codexTurn("gpt-test")+first+first)
	scan(t, s, "codex", root)
	// A later pass only sees the new lines, but the model came before them.
	write(t, file, codexCount(180, 80, 70, 3))
	scan(t, s, "codex", root)
	// A fork copies the counters of the session it came from.
	write(t, filepath.Join(root, "2026", "rollout-b.jsonl"), codexMeta("b")+codexTurn("gpt-test")+first)
	scan(t, s, "codex", root)
	if n, in, out, cached := totals(t, s); n != 2 || in != 50 || out != 10 || cached != 130 {
		t.Fatalf("messages=%d input=%d output=%d cached=%d", n, in, out, cached)
	}
	buckets, _ := s.ListLocalUsage(t.Context(), time.Now().Add(-time.Hour))
	for _, b := range buckets {
		if b.Model != "gpt-test" || b.Project != "api" {
			t.Fatalf("context lost: %+v", b)
		}
	}
}

func TestUsageIsAttributedOnlyToTheRunThatOwnedTheSession(t *testing.T) {
	root, s := t.TempDir(), openStore(t)
	write(t, filepath.Join(root, "session.jsonl"), claudeFixture("m", 10))
	scan(t, s, "claude", root)
	profileOf := func() string {
		buckets, err := s.ListLocalUsage(t.Context(), time.Now().Add(-time.Hour))
		if err != nil || len(buckets) != 1 {
			t.Fatalf("%+v %v", buckets, err)
		}
		return buckets[0].Profile
	}
	if got := profileOf(); got != "" {
		t.Fatalf("guessed account %q", got)
	}
	now := time.Now()
	runs := []store.LocalUsageRun{
		{RuntimeID: "old", Provider: "claude", SessionHash: Digest("s1"), Profile: "ia1", StartedAt: now.Add(-3 * time.Hour), EndedAt: now.Add(-2 * time.Hour)},
		{RuntimeID: "other", Provider: "claude", SessionHash: Digest("s2"), Profile: "ia3", StartedAt: now.Add(-time.Hour)},
	}
	if err := s.SaveLocalUsageRuns(t.Context(), runs); err != nil {
		t.Fatal(err)
	}
	if got := profileOf(); got != "" {
		t.Fatalf("a finished run or another session claimed the usage: %q", got)
	}
	runs = append(runs, store.LocalUsageRun{RuntimeID: "new", Provider: "claude", SessionHash: Digest("s1"), Profile: "ia2", StartedAt: now.Add(-time.Hour)})
	if err := s.SaveLocalUsageRuns(t.Context(), runs); err != nil {
		t.Fatal(err)
	}
	if got := profileOf(); got != "ia2" {
		t.Fatalf("profile=%q", got)
	}
	// A longer run of the same session recorded later does not take the usage.
	runs = append(runs, store.LocalUsageRun{RuntimeID: "older", Provider: "claude", SessionHash: Digest("s1"), Profile: "ia4", StartedAt: now.Add(-4 * time.Hour)})
	if err := s.SaveLocalUsageRuns(t.Context(), runs); err != nil {
		t.Fatal(err)
	}
	if got := profileOf(); got != "ia2" {
		t.Fatalf("profile after an older run = %q", got)
	}
}

func TestDisabledReadingStoresNothingAndClearForgetsEverything(t *testing.T) {
	root, s := t.TempDir(), openStore(t)
	write(t, filepath.Join(root, "session.jsonl"), claudeFixture("m", 10))
	scan(t, s, "claude", root)
	if err := s.ClearLocalUsage(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan(t.Context(), s, Source{"claude", root}); err != store.ErrLocalUsageDisabled {
		t.Fatalf("err=%v", err)
	}
	if n, _, _, _ := totals(t, s); n != 0 {
		t.Fatalf("messages=%d", n)
	}
	if err := s.SetLocalUsageEnabled(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	if r := scan(t, s, "claude", root); r.Messages != 1 {
		t.Fatalf("enabling again must read from the start: %+v", r)
	}
}

func TestScanStepsOverALineLargerThanOnePass(t *testing.T) {
	root, s := t.TempDir(), openStore(t)
	huge := `{"type":"user","text":"` + strings.Repeat("x", maxBytesPerFile+1000) + "\"}\n"
	write(t, filepath.Join(root, "session.jsonl"), huge+claudeFixture("after", 10))
	if r := scan(t, s, "claude", root); !r.HasMore || r.Bytes == 0 {
		t.Fatalf("stuck: %+v", r)
	}
	if r := scan(t, s, "claude", root); r.Messages != 1 {
		t.Fatalf("message after the huge line lost: %+v", r)
	}
}

func TestScanNeverFollowsLinks(t *testing.T) {
	root, s := t.TempDir(), openStore(t)
	outside := filepath.Join(t.TempDir(), "outside.jsonl")
	write(t, outside, claudeFixture("outside", 99))
	if err := os.Symlink(outside, filepath.Join(root, "linked.jsonl")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if r := scan(t, s, "claude", root); r.Files != 0 {
		t.Fatalf("followed a link: %+v", r)
	}
	link := filepath.Join(t.TempDir(), "root")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan(context.Background(), s, Source{"claude", link}); err == nil {
		t.Fatal("scanned a linked source")
	}
}

func TestImplausibleRecordsAreIgnored(t *testing.T) {
	good := claudeFixture("a", 3)
	for name, line := range map[string]string{
		"future":     strings.Replace(good, stamp()[:4], "2999", 1),
		"huge model": strings.Replace(good, "claude-test", strings.Repeat("x", 129), 1),
		"negative":   strings.Replace(good, `"input_tokens":3`, `"input_tokens":-3`, 1),
	} {
		if _, ok := parseClaudeLine([]byte(line), nil); ok {
			t.Errorf("%s accepted", name)
		}
	}
	if _, ok := parseClaudeLine([]byte(good), nil); !ok {
		t.Error("valid record rejected")
	}
}

func TestProjectNameHidesPathAndUser(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	t.Setenv("USERPROFILE", "/home/someone")
	for cwd, want := range map[string]string{
		"/home/someone": "~", "/home/someone/shop/": "shop", `C:\code\api`: "api", "": "",
	} {
		if got := projectName(cwd); got != want {
			t.Errorf("projectName(%q)=%q, want %q", cwd, got, want)
		}
	}
}
