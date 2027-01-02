package registry

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// NeedsYou is the one rule for "an agent waits for a person". Screens, notices
// and the HUD use it, so none of them announces what another does not show. A
// waiting state alone is not enough: there has to be a question to read.
func (s RuntimeSession) NeedsYou() bool {
	visible := func(r rune) bool {
		return r != utf8.RuneError && !unicode.IsControl(r) && !unicode.IsSpace(r)
	}
	if !s.IsActive() || strings.IndexFunc(s.AttentionContext, visible) < 0 {
		return false
	}
	// Already answered; the agent has not reacted yet.
	if s.AttentionRevision > 0 && s.AttentionSubmittedRevision >= s.AttentionRevision {
		return false
	}
	switch s.AttentionKind {
	case "needs_user":
		switch s.PromptKind {
		case "yn", "choice", "free_text", "native_status":
			return true
		}
		return false
	case "":
		return s.AttentionReason == "QUESTION" || s.AttentionReason == "APPROVAL"
	default:
		return false
	}
}
