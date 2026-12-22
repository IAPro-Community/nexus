package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

const codexTestID = "aaaaaaaa-1111-4111-8111-111111111111"

func TestParseCodexResume(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want codexResumeRequest
		ok   bool
	}{
		{[]string{"resume"}, codexResumeRequest{}, true},
		{[]string{"resume", "--all"}, codexResumeRequest{automation: true}, true},
		{[]string{"resume", "--last", "-m", "x"}, codexResumeRequest{last: true, extra: []string{"-m", "x"}}, true},
		{[]string{"resume", codexTestID, "continue"}, codexResumeRequest{target: codexTestID, extra: []string{"continue"}}, true},
		{[]string{"resume", "-m", "x", codexTestID}, codexResumeRequest{target: codexTestID, extra: []string{"-m", "x"}}, true},
		{[]string{"resume", "meu nome"}, codexResumeRequest{target: "meu nome"}, true},
		{[]string{"--continue", "-m", "x"}, codexResumeRequest{last: true, extra: []string{"-m", "x"}}, true},
		{[]string{"resume", "--help"}, codexResumeRequest{}, false},
		{[]string{"exec", "resume", codexTestID}, codexResumeRequest{}, false},
		{nil, codexResumeRequest{}, false},
	} {
		got, ok := parseCodexResume(tc.args)
		if len(got.extra) == 0 {
			got.extra = nil
		}
		if ok != tc.ok || (ok && !reflect.DeepEqual(got, tc.want)) {
			t.Errorf("%v = %+v %v", tc.args, got, ok)
		}
	}
}

func TestLatestCodexSessionCoversEveryAccount(t *testing.T) {
	at := func(n int64) time.Time { return time.Unix(n, 0) }
	sessions := []codex.UnifiedResumeSession{
		{ID: "a", Profile: "a", Workspace: "/p", UpdatedAt: at(1)},
		{ID: "b", Profile: "b", Workspace: "/p", UpdatedAt: at(2)},
		{ID: "agent", Workspace: "/p", UpdatedAt: at(3), Automation: true},
		{ID: "other", Workspace: "/q", UpdatedAt: at(4)},
	}
	if got, ok := latestCodexSession(sessions, "/p", false); !ok || got.ID != "b" {
		t.Fatalf("got %+v", got)
	}
	if _, ok := latestCodexSession(sessions, "/none", false); ok {
		t.Fatal("matched a conversation from another project")
	}
}

func TestFindCodexSessionNeedsOneMatch(t *testing.T) {
	sessions := []codex.UnifiedResumeSession{{ID: codexTestID, Title: "Plano"}, {ID: "aaaaaaaa-2", Title: "Plano"}, {ID: "bbbbbbbb-3", Title: "Outro"}}
	for target, want := range map[string]string{codexTestID: codexTestID, "Outro": "bbbbbbbb-3", "bbbbbbbb": "bbbbbbbb-3", "Plano": "", "aaaaaaaa": "", "bbb": ""} {
		got, ok := findCodexSession(sessions, target)
		if ok != (want != "") || (ok && got.ID != want) {
			t.Errorf("%q = %+v %v", target, got, ok)
		}
	}
}

func TestCodexResumeProfile(t *testing.T) {
	s := codex.UnifiedResumeSession{ID: codexTestID, Profile: "owner", AccountID: "acct"}
	diverged := s
	diverged.Diverged = true
	for name, tc := range map[string]struct {
		s                 codex.UnifiedResumeSession
		requested, holder string
		open, creatorOnly bool
		want              string
		fails             bool
	}{
		"any account":                {s: s, want: ""},
		"explicit account":           {s: s, requested: "work", want: "work"},
		"open elsewhere":             {s: s, holder: "ia", open: true, want: "ia"},
		"open, balanced":             {s: s, requested: "balanced", holder: "ia", open: true, want: "ia"},
		"open elsewhere, explicit":   {s: s, requested: "work", holder: "ia", open: true, fails: true},
		"open outside Nexus":         {s: s, open: true, fails: true},
		"diverged":                   {s: diverged, want: "owner"},
		"creator only":               {s: s, creatorOnly: true, want: "owner"},
		"creator only, other chosen": {s: s, requested: "work", creatorOnly: true, fails: true},
	} {
		got, notice, err := codexResumeProfile(tc.s, tc.requested, tc.holder, tc.open, tc.creatorOnly)
		if (err != nil) != tc.fails || got != tc.want {
			t.Errorf("%s: %q %v", name, got, err)
		}
		if !tc.fails && (notice != "") != (got != tc.requested) {
			t.Errorf("%s: notice %q", name, notice)
		}
	}
}
