package nexus

import (
	"strings"
	"testing"
)

func TestValidateSingleTurnExecutionMode(t *testing.T) {
	cases := []struct {
		name     string
		readOnly bool
		mode     string
		wantMode string
		wantErr  bool
	}{
		{name: "missing mode defaults to safe for writes", mode: "", wantMode: "SAFE", wantErr: true},
		{name: "safe blocks writes", mode: "safe", wantMode: "SAFE", wantErr: true},
		{name: "plan blocks writes", mode: "PLAN", wantMode: "PLAN", wantErr: true},
		{name: "yolo allows writes", mode: "yolo", wantMode: "YOLO"},
		{name: "safe allows read only review", readOnly: true, mode: "SAFE", wantMode: "SAFE"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateSingleTurnExecutionMode(tc.readOnly, tc.mode)
			if got != tc.wantMode {
				t.Fatalf("normalized mode=%q, want %q", got, tc.wantMode)
			}
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v, wantErr=%t", err, tc.wantErr)
			}
		})
	}
}

func TestRenderSingleTurnHistory(t *testing.T) {
	empty := renderSingleTurnHistory(nil)
	if empty != "" {
		t.Fatalf("nil history must render empty, got %q", empty)
	}
	systemOnly := renderSingleTurnHistory([]SingleTurnHistoryEntry{{Role: "system", Text: "plumbing"}})
	if systemOnly != "" {
		t.Fatalf("system notes must be skipped, got %q", systemOnly)
	}
	h := renderSingleTurnHistory([]SingleTurnHistoryEntry{
		{Role: "user", Text: "por que o build falhou?"},
		{Role: "assistant", Text: "O teste X não compila."},
		{Role: "user", Text: "corrija então"},
	})
	if !strings.Contains(h, "user: por que o build falhou?") ||
		!strings.Contains(h, "assistant: O teste X não compila.") {
		t.Fatalf("history missing entries: %q", h)
	}
	// Long entries are truncated, never unbounded.
	long := renderSingleTurnHistory([]SingleTurnHistoryEntry{
		{Role: "assistant", Text: strings.Repeat("a", 20000)},
	})
	if len([]rune(long)) > 6000 {
		t.Fatalf("history entry not truncated: %d runes", len([]rune(long)))
	}
	// More than maxEntries keeps only the most recent.
	many := make([]SingleTurnHistoryEntry, 0, 30)
	for i := 0; i < 30; i++ {
		many = append(many, SingleTurnHistoryEntry{Role: "user", Text: string(rune('a' + i))})
	}
	out := renderSingleTurnHistory(many)
	if !strings.Contains(out, "user: "+string(rune('a'+29))) {
		t.Fatalf("expected the most recent entry to survive, got: %.120s", out)
	}
	if strings.Contains(out, "user: a\n") {
		t.Fatalf("expected oldest entries to be dropped, got: %.200s", out)
	}
}

func TestPromptWithGuidanceKeepsTheRequestLast(t *testing.T) {
	if got := promptWithGuidance("  ", "ask"); got != "ask" {
		t.Fatalf("no guidance changed the prompt: %q", got)
	}
	if got := promptWithGuidance("route", "ask"); got != "route\n\n---\n\nask" {
		t.Fatalf("prompt = %q", got)
	}
}
