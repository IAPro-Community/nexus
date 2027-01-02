package tui

import "testing"

func TestTerminalWarnsAtTheSameLineAsTheAccountsScreen(t *testing.T) {
	if got := percentColor(22); got != "214" {
		t.Errorf("22%% left: color %s, want the warning color", got)
	}
	if got := percentColor(25); got != "42" {
		t.Errorf("25%% left: color %s, want the healthy color", got)
	}
}
