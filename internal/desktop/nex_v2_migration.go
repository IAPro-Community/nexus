package desktop

import (
	"encoding/json"
	"os"
)

// adoptPreviousHUDPlacement keeps the corner and the always-on-top choice of
// the HUD that Nex 2.0 replaces. Centered and free positions have no equivalent,
// so they fall back to the default corner.
func adoptPreviousHUDPlacement(state *NexV2PresenceState, previousPath string) {
	raw, err := os.ReadFile(previousPath)
	if err != nil {
		return
	}
	var previous struct {
		Placement   string `json:"placement"`
		AlwaysOnTop *bool  `json:"alwaysOnTop"`
	}
	if json.Unmarshal(raw, &previous) != nil {
		return
	}
	anchors := map[string]string{
		"TOP_LEFT":     NexV2AnchorTopLeft,
		"TOP_RIGHT":    NexV2AnchorTopRight,
		"BOTTOM_LEFT":  NexV2AnchorBottomLeft,
		"BOTTOM_RIGHT": NexV2AnchorBottomRight,
	}
	if anchor, ok := anchors[previous.Placement]; ok {
		state.Placement.Anchor = anchor
	}
	if previous.AlwaysOnTop != nil {
		state.Placement.AlwaysOnTop = *previous.AlwaysOnTop
	}
}
