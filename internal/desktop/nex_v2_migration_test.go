package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

// Someone who moved the previous HUD to a corner keeps that corner on the
// first Nex 2.0 start.
func TestNexV2StateStartsFromThePreviousHUDCorner(t *testing.T) {
	for old, want := range map[string]string{
		"TOP_LEFT":     NexV2AnchorTopLeft,
		"TOP_RIGHT":    NexV2AnchorTopRight,
		"BOTTOM_LEFT":  NexV2AnchorBottomLeft,
		"BOTTOM_RIGHT": NexV2AnchorBottomRight,
		"LEFT_CENTER":  NexV2AnchorBottomRight,
		"CUSTOM":       NexV2AnchorBottomRight,
	} {
		dir := t.TempDir()
		saved := []byte(`{"placement":"` + old + `","alwaysOnTop":false}`)
		if err := os.WriteFile(filepath.Join(dir, "hud-window-state.json"), saved, 0o600); err != nil {
			t.Fatal(err)
		}
		state := NewNexV2StateManager(filepath.Join(dir, "nex-v2-state.json")).Load()
		if state.Placement.Anchor != want || state.Placement.AlwaysOnTop {
			t.Fatalf("%s: anchor=%q alwaysOnTop=%v, want %q and false", old, state.Placement.Anchor, state.Placement.AlwaysOnTop, want)
		}
	}
}

func TestNexV2StateIgnoresThePreviousHUDOnceItHasItsOwnFile(t *testing.T) {
	dir := t.TempDir()
	manager := NewNexV2StateManager(filepath.Join(dir, "nex-v2-state.json"))
	saved := []byte(`{"placement":"TOP_LEFT","alwaysOnTop":false}`)
	if err := os.WriteFile(filepath.Join(dir, "hud-window-state.json"), saved, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Save(DefaultNexV2PresenceState()); err != nil {
		t.Fatal(err)
	}
	if got := manager.Load().Placement.Anchor; got != NexV2AnchorBottomRight {
		t.Fatalf("anchor=%q, want the saved Nex 2.0 one", got)
	}
}
