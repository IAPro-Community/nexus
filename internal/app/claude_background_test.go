package app

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
)

func TestPickClaudeConversation(t *testing.T) {
	items := []conversation.Conversation{{ID: "new"}, {ID: "terminal"}, {ID: "old"}, {ID: "older"}}
	empty := func(c conversation.Conversation) bool { return c.ID == "new" }
	background := []claude.BackgroundSession{{ID: "job", SessionID: "new", MovedFrom: "old", Running: true}}
	stopped := []claude.BackgroundSession{{ID: "job", SessionID: "new", MovedFrom: "old"}}
	open := map[string]bool{"terminal": true}

	got := pickClaudeConversation(items, background, open, false, empty)
	if got.background == nil || got.background.ID != "job" {
		t.Fatalf("running background conversation not chosen: %+v", got)
	}
	// Its new transcript may not exist yet; the old one leads to the session.
	got = pickClaudeConversation(items[2:], background, open, false, empty)
	if got.background == nil {
		t.Fatalf("moved conversation not followed: %+v", got)
	}
	got = pickClaudeConversation(items, stopped, open, false, empty)
	if got.background != nil || got.id != "old" || !got.skippedOpen {
		t.Fatalf("empty and open conversations must be skipped: %+v", got)
	}
	got = pickClaudeConversation(items, background, open, true, empty)
	if got.background != nil || got.id != "terminal" || got.skippedOpen {
		t.Fatalf("a fork may copy an open conversation: %+v", got)
	}
	got = pickClaudeConversation(items[1:2], nil, open, false, empty)
	if got.id != "" || !got.skippedOpen {
		t.Fatalf("only open conversations: %+v", got)
	}
}

func TestTakeResumeTarget(t *testing.T) {
	for _, args := range [][]string{{"--yolo", "--resume", "id"}, {"-r", "id", "--yolo"}, {"--resume=id", "--yolo"}} {
		original := slices.Clone(args)
		id, rest := takeResumeTarget(args)
		if id != "id" || !slices.Equal(rest, []string{"--yolo"}) || !slices.Equal(args, original) {
			t.Fatalf("args=%v id=%q rest=%v", args, id, rest)
		}
	}
	if id, _ := takeResumeTarget([]string{"--resume", "--yolo"}); id != "" {
		t.Fatalf("picker mistaken for id %q", id)
	}
}

func TestFindClaudeBackground(t *testing.T) {
	sessions := []claude.BackgroundSession{{ID: "4b378624", Name: "Parse"}, {ID: "4b999999", Name: "Docs"}}
	for _, target := range []string{"4b378624", "4b3", "parse"} {
		if s, err := findClaudeBackground(sessions, target); err != nil || s.ID != "4b378624" {
			t.Fatalf("%s: %+v %v", target, s, err)
		}
	}
	for _, target := range []string{"4b", "missing"} {
		if _, err := findClaudeBackground(sessions, target); err == nil {
			t.Fatalf("%s matched", target)
		}
	}
}

func TestQuotaExhaustedNeedsMeasuredEvidence(t *testing.T) {
	now := time.Now()
	zero, some, past, future := 0.0, 40.0, now.Add(-time.Minute), now.Add(time.Hour)
	for name, c := range map[string]struct {
		windows []model.UsageWindow
		want    bool
	}{
		"unknown":       {nil, false},
		"available":     {[]model.UsageWindow{{Kind: "5h", RemainingPercent: &some, ResetTime: &future}}, false},
		"already reset": {[]model.UsageWindow{{Kind: "5h", RemainingPercent: &zero, ResetTime: &past}}, false},
		"exhausted":     {[]model.UsageWindow{{Kind: "5h", RemainingPercent: &zero, ResetTime: &future}}, true},
	} {
		if got, reset := quotaExhausted(model.UsageSnapshot{Windows: c.windows}, now); got != c.want || (got && !reset.Equal(future)) {
			t.Errorf("%s: exhausted=%v reset=%v", name, got, reset)
		}
	}
}

func TestMovingASessionNeedsAnExplicitChoice(t *testing.T) {
	s := claude.BackgroundSession{ID: "job", Profile: "ia8"}
	for answer, want := range map[string]bool{"1\n": true, "2\n": false} {
		if move, err := askMoveClaudeSession(strings.NewReader(answer), &bytes.Buffer{}, s, "", true, time.Now()); err != nil || move != want {
			t.Fatalf("%q: move=%v err=%v", answer, move, err)
		}
	}
	for _, answer := range []string{"\n", "", "x\n"} {
		if move, err := askMoveClaudeSession(strings.NewReader(answer), &bytes.Buffer{}, s, "ia3", false, time.Time{}); err == nil || move {
			t.Fatalf("%q must cancel", answer)
		}
	}
}

func TestBackgroundNoticeOnlyForTheSessionThatJustEnded(t *testing.T) {
	now := time.Now()
	session := claude.BackgroundSession{ID: "4b378624", Profile: "ia8", Workspace: "/work", Running: true, CreatedAt: now.Add(-2 * time.Second)}
	var out bytes.Buffer
	noticeClaudeBackground(&out, []claude.BackgroundSession{session}, "/work", now)
	if !strings.Contains(out.String(), "claude attach 4b378624") || !strings.Contains(out.String(), "ia8") {
		t.Fatalf("notice=%q", out.String())
	}
	out.Reset()
	noticeClaudeBackground(&out, []claude.BackgroundSession{session}, "/elsewhere", now)
	noticeClaudeBackground(&out, []claude.BackgroundSession{session}, "/work", now.Add(time.Hour))
	if out.Len() != 0 {
		t.Fatalf("unexpected notice %q", out.String())
	}
}
