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

// trackInputDraftLocked persists only the transitions, so continuity never
// restarts a provider under text the user has not sent.
func (sh *SessionHost) trackInputDraftLocked(input []byte) {
	draft := draftState(sh.inputDraft, input)
	if draft == sh.inputDraft {
		return
	}
	if err := sh.registry.SetLabel(sh.session.RuntimeID, registry.LabelInputDraft, strconv.FormatBool(draft)); err != nil {
		return
	}
	sh.inputDraft = draft
}
