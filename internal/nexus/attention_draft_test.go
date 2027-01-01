package nexus

import (
	"errors"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// The person has to know that the terminal holds text they did not send.
func TestUnsentTextRefusalIsNamed(t *testing.T) {
	err := attentionRefusal(protocol.Response{Error: "ATTENTION_INPUT_DRAFT"})
	if !errors.Is(err, ErrAttentionDraft) || !errors.Is(err, registry.ErrAttentionConflict) {
		t.Fatalf("err=%v", err)
	}
	if other := attentionRefusal(protocol.Response{Error: "ATTENTION_ANSWERED_AT_TERMINAL"}); errors.Is(other, ErrAttentionDraft) {
		t.Fatalf("err=%v", other)
	}
}
