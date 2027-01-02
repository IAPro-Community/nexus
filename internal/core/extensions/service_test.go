package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

func sandbox(t *testing.T) string {
	t.Helper()
	host, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", host)
	return host
}
func file(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func addProfile(t *testing.T, provider, name string) string {
	t.Helper()
	dir := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
	file(t, filepath.Join(dir, "profile.json"), fmt.Sprintf(`{"provider":%q,"name":%q}`, provider, name))
	home := filepath.Join(dir, "home")
	file(t, filepath.Join(home, "auth.json"), "private-"+name)
	return home
}
func preview(t *testing.T, req Request) View {
	t.Helper()
	v, err := Preview(req)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func apply(t *testing.T, req Request) View {
	t.Helper()
	req.Token = preview(t, req).Token
	v, err := Apply(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func selectFirst(t *testing.T) Request {
	v := preview(t, Request{Operation: "status"})
	if len(v.Items) == 0 {
		t.Fatal("missing fixture")
	}
	p := v.Policy
	p.Automatic = true
	for _, i := range v.Items {
		p.Items[i.ID] = Choice{Digest: i.Variants[0].Digest}
	}
	return Request{Operation: "save", Policy: &p}
}
func wantFile(t *testing.T, path, content string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != content {
		t.Fatalf("%s got %q %v", filepath.Base(path), b, err)
	}
}
func TestTwelveProfilesNewAccountIntegrityAndRollback(t *testing.T) {
	host := sandbox(t)
	src := filepath.Join(host, ".agents", "skills", "testing")
	file(t, filepath.Join(src, "SKILL.md"), "test")
	file(t, filepath.Join(src, "references", "example"), "same")
	for n := 0; n < 12; n++ {
		provider := "claude"
		if n >= 9 {
			provider = "codex"
		}
		addProfile(t, provider, fmt.Sprint(n))
	}
	req := selectFirst(t)
	v := apply(t, req)
	if len(v.Actions) != 12 || v.History[0].Changes != 12 {
		t.Fatalf("unexpected rollout %+v", v.Actions)
	}
	for _, p := range v.Targets {
		wantFile(t, filepath.Join(p.home, p.destination(), "testing", "references", "example"), "same")
		wantFile(t, filepath.Join(p.home, "auth.json"), "private-"+p.Name)
	}
	data, _ := json.Marshal(v)
	if strings.Contains(string(data), host) || strings.Contains(string(data), "private-") {
		t.Fatal("sensitive information in response")
	}
	if apply(t, Request{Operation: "sync"}).History[0].Changes != 0 {
		t.Fatal("not idempotent")
	}
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	next := addProfile(t, "claude", "new")
	Prepare(context.Background(), "claude", "new")
	path := filepath.Join(next, ".claude", "skills", "testing", "SKILL.md")
	wantFile(t, path, "test")
	if r := apply(t, Request{Operation: "rollback"}); r.History[0].Changes != 13 {
		t.Fatalf("rollback %+v", r.Actions)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("rollback left managed skill")
	}
}

func TestConflictRestoreAndStalePreview(t *testing.T) {
	host := sandbox(t)
	home := addProfile(t, "claude", "work")
	src := filepath.Join(host, ".claude/skills/review")
	file(t, filepath.Join(src, "SKILL.md"), "host")
	dst := filepath.Join(home, ".claude/skills/review/SKILL.md")
	file(t, dst, "mine")
	req := selectFirst(t)
	v := preview(t, req)
	if len(v.Items[0].Variants) != 2 || v.Actions[0].Status != "replace" {
		t.Fatal(v)
	}
	req.Token = v.Token
	file(t, dst, "edited")
	if _, err := Apply(context.Background(), req); !errors.Is(err, ErrStale) {
		t.Fatalf("stale: %v", err)
	}
	wantFile(t, dst, "edited")
	apply(t, req)
	wantFile(t, dst, "host")
	apply(t, Request{Operation: "rollback"})
	wantFile(t, dst, "edited")
}

func TestBlockedBusyAndExcluded(t *testing.T) {
	host := sandbox(t)
	file(t, filepath.Join(host, ".claude/skills/foo/SKILL.md"), "ok")
	for _, n := range []string{"busy", "excluded", "monitor", "except", "free"} {
		addProfile(t, "claude", n)
	}
	file(t, filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "claude", "monitor", "monitoring-only"), "")
	lease, err := profilepolicy.AdmitExecution("claude", "busy")
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Release()
	req := selectFirst(t)
	for _, p := range preview(t, req).Targets {
		if p.Name == "monitor" {
			t.Fatal("monitor should be hidden")
		}
		if p.Name == "excluded" {
			req.Policy.Excluded = []string{p.ID}
		}
		if p.Name == "except" {
			c := req.Policy.Items["skill:foo"]
			c.Except = []string{p.ID}
			req.Policy.Items["skill:foo"] = c
		}
	}
	v := apply(t, req)
	if len(v.Actions) != 2 || v.Actions[0].Status != "busy" || v.Actions[1].Status != "applied" {
		t.Fatal(v.Actions)
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
	v = apply(t, Request{Operation: "sync"})
	if v.History[0].Changes != 1 {
		t.Fatal(v.Actions)
	}
}
func TestNoExternalLinksSecretsOrProjectImports(t *testing.T) {
	host := sandbox(t)
	home := addProfile(t, "codex", "work")
	file(t, filepath.Join(host, ".agents/skills/good/SKILL.md"), "good")
	file(t, filepath.Join(host, ".agents/skills/bad/SKILL.md"), "bad")
	file(t, filepath.Join(host, ".agents/skills/bad/.env"), "sensitive")
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(home, ".agents")); err != nil {
		t.Skip(err)
	}
	req := selectFirst(t)
	v := apply(t, req)
	if len(v.Items) != 1 || len(v.Warnings) != 1 || v.Actions[0].Status != "blocked" {
		t.Fatal(v)
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) != 0 {
		t.Fatal("wrote outside profile")
	}
}
func TestVersionUpdateDriftAndRestoration(t *testing.T) {
	host := sandbox(t)
	home := addProfile(t, "claude", "test")
	src := filepath.Join(host, ".agents/skills/test/SKILL.md")
	file(t, src, "one")
	apply(t, selectFirst(t))
	file(t, src, "two")
	apply(t, selectFirst(t))
	dst := filepath.Join(home, ".claude/skills/test/SKILL.md")
	wantFile(t, dst, "two")
	apply(t, Request{Operation: "rollback"})
	wantFile(t, dst, "one")
	file(t, dst, "locally changed")
	if v := apply(t, Request{Operation: "sync"}); v.Actions[0].Status != "conflict" {
		t.Fatal(v.Actions)
	}
	wantFile(t, dst, "locally changed")
}

func TestInterruptedSkillSwapRecoversOnlyVerifiedBackup(t *testing.T) {
	host := sandbox(t)
	home := addProfile(t, "claude", "work")
	file(t, filepath.Join(host, ".agents/skills/check/SKILL.md"), "approved")
	apply(t, selectFirst(t))
	l, err := load()
	if err != nil {
		t.Fatal(err)
	}
	target, ok := targetAt("claude", "work")
	if !ok {
		t.Fatal("missing profile")
	}
	key := target.ID + "|skill:check"
	digest := l.state.Policy.Items["skill:check"].Digest
	l.state.Journal = map[string]journalEntry{key: {Target: target.ID, Item: "skill:check", Previous: digest, Want: digest}}
	if err = l.save(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude/skills/check")
	if err = os.Rename(path, filepath.Join(filepath.Dir(path), ".nexus-backup-check")); err != nil {
		t.Fatal(err)
	}
	file(t, filepath.Join(path, "SKILL.md"), "local edit")
	if v := apply(t, Request{Operation: "sync"}); v.Actions[0].Status != "blocked" {
		t.Fatal(v.Actions)
	}
	wantFile(t, filepath.Join(path, "SKILL.md"), "local edit")
	wantFile(t, filepath.Join(filepath.Dir(path), ".nexus-backup-check", "SKILL.md"), "approved")
	if err = os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	apply(t, Request{Operation: "sync"})
	wantFile(t, filepath.Join(path, "SKILL.md"), "approved")
	if v := preview(t, Request{Operation: "sync"}); v.Actions[0].Status != "ready" {
		t.Fatal(v.Actions)
	}
}

func TestRollbackNewProviderAndStaleDraft(t *testing.T) {
	host := sandbox(t)
	home := addProfile(t, "codex", "work")
	file(t, filepath.Join(host, ".agents/skills/sample/SKILL.md"), "approved")
	if !slices.Contains(codex.SharedCustomizationItems(home), "skills") {
		t.Fatal("legacy behavior changed before opt-in")
	}
	req := selectFirst(t)
	req.Policy.Providers = []string{"claude"}
	v := apply(t, req)
	req.Revision = &v.Revision
	req.Policy.Providers = append(req.Policy.Providers, "codex")
	apply(t, req)
	if _, err := Preview(req); !errors.Is(err, ErrStale) {
		t.Fatal("stale draft accepted", err)
	}
	if slices.Contains(codex.SharedCustomizationItems(home), "skills") {
		t.Fatal("host link would bypass approved selection")
	}
	dst := filepath.Join(home, ".agents/skills/sample/SKILL.md")
	wantFile(t, dst, "approved")
	apply(t, Request{Operation: "rollback"})
	if _, err := os.Stat(dst); !os.IsNotExist(err) || !slices.Contains(codex.SharedCustomizationItems(home), "skills") {
		t.Fatal("rollback failed to restore original provider state", err)
	}
}
