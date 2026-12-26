package desktop

import (
	"errors"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// NotifyRuntimeAttention is invoked solely by the standalone native HUD
// capsule when a NEW canonical runtime attention fingerprint appears.
// It does not read or transmit prompts, credentials or terminal output.
// The frontend deduplicates current waits; the notifier also throttles tags.
// The body names the blocked task via the same privacy-conscious projection
// the native monitor uses (project/agent names only, never AttentionContext).
func (h *HUDController) NotifyRuntimeAttention(runtimeID, fingerprint string) error {
	runtimeID = strings.TrimSpace(runtimeID)
	fingerprint = strings.TrimSpace(fingerprint)
	if runtimeID == "" || fingerprint == "" || len(runtimeID) > 128 || len(fingerprint) > 128 {
		return errors.New("invalid runtime attention identity")
	}
	identity := nexus.HUDAttentionPayload(nexus.HUDRuntimeAttention{
		RuntimeID: runtimeID,
		// The web→Wails call site carries only the identity pair; named fields
		// arrive through the native monitor path instead. The generic body
		// stays honest rather than inventing a project or agent name.
		Fingerprint: fingerprint,
	})
	return notify.Default().Notify(notify.Payload{
		Title: "Nexus · Intervenção necessária",
		Body:  identity,
		Tag:   "hud-attention:" + runtimeID + ":" + fingerprint,
	})
}
