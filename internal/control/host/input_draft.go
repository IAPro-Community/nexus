package host

import (
	"bytes"
	"strconv"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// draftState reports whether the input leaves unsent text behind. Escape
// sequences (arrows, focus and mouse reports) type nothing.
func draftState(current bool, input []byte) bool {
	if len(input) == 0 || input[0] == 0x1b {
		return current
	}
	// Enter sends; Ctrl-C and Ctrl-U discard.
	if i := bytes.LastIndexAny(input, "\r\x03\x15"); i >= 0 {
		return len(input) > i+1
	}
	return true
}

const (
	bracketedPasteStart = "\x1b[200~"
	bracketedPasteEnd   = "\x1b[201~"
)

// matchPrefixPartial reports how many trailing bytes of data form a proper
// (non-empty, incomplete) prefix of marker. 0 means no partial match.
func matchPrefixPartial(data []byte, marker string) int {
	limit := len(marker) - 1
	if limit > len(data) {
		limit = len(data)
	}
	for n := limit; n > 0; n-- {
		if bytes.HasSuffix(data, []byte(marker[:n])) {
			return n
		}
	}
	return 0
}

// draftTracker carries bracketed-paste state across input chunks. Bytes inside
// ESC[200~ ... ESC[201~ are pasted text: an embedded CR never submits, so the
// draft stays set; fragmented start/end sequences are stitched back together.
type draftTracker struct {
	partial []byte // trailing bytes waiting for the rest of a sequence
	inPaste bool
}

// apply consumes one input chunk and returns the resulting draft flag.
func (t *draftTracker) apply(current bool, input []byte) bool {
	if len(input) == 0 {
		return current
	}
	// A lone ESC is held because it may open a paste marker. When the next
	// chunk does not continue a sequence it was the Esc key, and the new bytes
	// are ordinary input that must be evaluated on their own.
	if !t.inPaste && len(t.partial) == 1 && input[0] != '[' {
		t.partial = nil
	}
	data := input
	if len(t.partial) > 0 {
		data = append(append([]byte(nil), t.partial...), data...)
		t.partial = nil
	}
	draft := current
	i := 0
	for i < len(data) {
		if t.inPaste {
			rest := data[i:]
			if idx := bytes.Index(rest, []byte(bracketedPasteEnd)); idx >= 0 {
				if idx > 0 {
					draft = true
				}
				t.inPaste = false
				i += idx + len(bracketedPasteEnd)
				continue
			}
			if n := matchPrefixPartial(rest, bracketedPasteEnd); n > 0 {
				if len(rest) > n {
					draft = true
				}
				t.partial = append([]byte(nil), rest[len(rest)-n:]...)
				return draft
			}
			if len(rest) > 0 {
				draft = true
			}
			return draft
		}
		rest := data[i:]
		if idx := bytes.Index(rest, []byte(bracketedPasteStart)); idx >= 0 {
			if idx > 0 {
				draft = draftState(draft, rest[:idx])
			}
			t.inPaste = true
			i += idx + len(bracketedPasteStart)
			continue
		}
		if n := matchPrefixPartial(rest, bracketedPasteStart); n > 0 {
			if len(rest) > n {
				draft = draftState(draft, rest[:len(rest)-n])
			}
			t.partial = append([]byte(nil), rest[len(rest)-n:]...)
			return draft
		}
		draft = draftState(draft, rest)
		return draft
	}
	return draft
}

// setInputDraftLocked persists only the transition, so continuity never sees
// redundant registry writes.
func (sh *SessionHost) setInputDraftLocked(draft bool) {
	if draft == sh.inputDraft {
		return
	}
	if sh.registry != nil {
		if err := sh.registry.SetLabel(sh.session.RuntimeID, registry.LabelInputDraft, strconv.FormatBool(draft)); err != nil {
			return
		}
	}
	sh.inputDraft = draft
}

// clearInputDraftLocked resets the paste parser and the persisted draft flag
// after an explicit submit or a discarded input.
func (sh *SessionHost) clearInputDraftLocked() {
	sh.draft = draftTracker{}
	sh.setInputDraftLocked(false)
}

// trackInputDraftLocked persists only the transitions, so continuity never
// restarts a provider under text the user has not sent.
func (sh *SessionHost) trackInputDraftLocked(input []byte) {
	sh.setInputDraftLocked(sh.draft.apply(sh.inputDraft, input))
}
