package host

import "testing"

func TestDraftState(t *testing.T) {
	for _, tc := range []struct {
		current bool
		input   string
		want    bool
	}{
		{false, "h", true},
		{true, "\r", false},
		{true, "\x03", false},
		{false, "\x1b[I", false},
		{true, "\x1b[A", true},
		{false, "ls\rmore", true},
	} {
		if got := draftState(tc.current, []byte(tc.input)); got != tc.want {
			t.Errorf("draftState(%v, %q)=%v, want %v", tc.current, tc.input, got, tc.want)
		}
	}
}

func TestDraftTrackerBracketedPaste(t *testing.T) {
	var complete draftTracker
	if !complete.apply(false, []byte("\x1b[200~hello\x1b[201~")) {
		t.Fatal("complete paste must set draft")
	}

	var withEnter draftTracker
	if !withEnter.apply(false, []byte("\x1b[200~line1\rline2\x1b[201~")) {
		t.Fatal("CR inside paste must not submit or clear the draft")
	}

	var fragmented draftTracker
	draft := false
	for _, chunk := range []string{"\x1b[2", "00~hel", "lo\rwor", "ld\x1b[20", "1~"} {
		draft = fragmented.apply(draft, []byte(chunk))
	}
	if !draft {
		t.Fatal("fragmented paste must preserve the draft text")
	}
	if fragmented.apply(draft, []byte("\r")) {
		t.Fatal("explicit Enter after paste must clear the draft")
	}

	var partial draftTracker
	if partial.apply(false, []byte("\x1b[20")) {
		t.Fatal("incomplete paste marker alone must not set draft")
	}
	if !partial.apply(false, []byte("0~x\x1b[201~")) {
		t.Fatal("completed marker with pasted text must set draft")
	}

	var plain draftTracker
	if plain.apply(true, []byte("\r")) {
		t.Fatal("plain Enter outside paste must clear the draft")
	}
}

func TestDraftTrackerLoneEscapeDoesNotSwallowTheNextKey(t *testing.T) {
	for _, tc := range []struct {
		name    string
		current bool
		chunks  []string
		want    bool
	}{
		{"enter after escape submits", true, []string{"\x1b", "\r"}, false},
		{"text after escape is a draft", false, []string{"\x1b", "h"}, true},
		{"text chunk after escape is a draft", false, []string{"\x1b", "hello"}, true},
		{"escape alone keeps the draft", true, []string{"\x1b"}, true},
		{"split arrow types nothing", false, []string{"\x1b", "[A"}, false},
		{"split arrow keeps the draft", true, []string{"\x1b[", "A"}, true},
		{"paste split after escape", false, []string{"\x1b", "[200~a\rb\x1b", "[201~"}, true},
		{"empty chunk keeps the held escape", false, []string{"\x1b", "", "[200~x\x1b[201~"}, true},
	} {
		var tracker draftTracker
		draft := tc.current
		for _, chunk := range tc.chunks {
			draft = tracker.apply(draft, []byte(chunk))
		}
		if draft != tc.want {
			t.Errorf("%s: draft=%v, want %v", tc.name, draft, tc.want)
		}
	}
}
