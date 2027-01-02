package app

import (
	"strings"
	"testing"
)

func TestResetArgumentsRequireExplicitReview(t *testing.T) {
	for _, cmd := range []string{"redeem --all", "redeem codex:work", "redeem --apply", "redeem --all --dry-run --allow-claude-once", "redeem codex:work --dry-run --allow-claude-once", "cancel --all", "refresh", "redeem --apply token --all"} {
		if _, _, err := resetArgs(strings.Fields(cmd)); err == nil {
			t.Errorf("accepted %q", cmd)
		}
	}
	for cmd, op := range map[string]string{"--json": "list", "history --json": "history", "refresh --all --json": "refresh", "redeem --dry-run --all --json": "preview", "redeem --allow-claude-once claude:a claude:b --dry-run --json": "preview", "redeem --apply token --json": "apply", "cancel codex:work --json": "cancel"} {
		r, jsonMode, err := resetArgs(strings.Fields(cmd))
		if err != nil || !jsonMode || r.Operation != op || r.AllowClaudeOnce != strings.Contains(cmd, "--allow-claude-once") {
			t.Errorf("invalid %q: %v %+v", cmd, err, r)
		}
	}
}
