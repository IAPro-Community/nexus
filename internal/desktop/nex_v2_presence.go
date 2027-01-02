package desktop

import (
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	NexTalkQuiet     = "quiet"
	NexTalkCompanion = "companion"
	NexTalkChatty    = "chatty"

	nexDefaultQuietStart = "22:00"
	nexDefaultQuietEnd   = "08:00"

	// 1: Nex stays on screen, talks and strolls.
	nexPresenceSchema = 1
	// Window managers may round a position by a pixel or two.
	nexMoveTolerance = 3
	nexMaxSettles    = 3

	nexOverlayWidth  = 360
	nexBubbleHeight  = 124
	nexCardHeight    = 268
	nexMaxHushMinute = 24 * 60
)

// NexSurfaceLayout tells the page which corner of the window holds Nex, so the
// panel and the speech grow away from it instead of pushing it around.
type NexSurfaceLayout struct {
	GrowsLeft bool `json:"growsLeft"`
	GrowsUp   bool `json:"growsUp"`
}

// upgradeNexPresence turns the companion on once for a file written before it
// existed. Everything else the person chose is left alone.
func upgradeNexPresence(state NexV2PresenceState) NexV2PresenceState {
	if state.SchemaVersion >= nexPresenceSchema {
		return state
	}
	fresh := DefaultNexV2PresenceState()
	state.HudMemoryMode = fresh.HudMemoryMode
	state.TalkLevel = fresh.TalkLevel
	state.Stroll = fresh.Stroll
	state.QuietStart, state.QuietEnd = fresh.QuietStart, fresh.QuietEnd
	state.SchemaVersion = nexPresenceSchema
	return state
}

func normalizeNexCompanion(state NexV2PresenceState) NexV2PresenceState {
	state.TalkLevel = NormalizeNexTalkLevel(state.TalkLevel)
	if !validClock(state.QuietStart) || !validClock(state.QuietEnd) {
		state.QuietStart, state.QuietEnd = nexDefaultQuietStart, nexDefaultQuietEnd
	}
	state.SchemaVersion = nexPresenceSchema
	return state
}

// NormalizeNexTalkLevel falls back to the default for unknown values.
func NormalizeNexTalkLevel(level string) string {
	switch level = strings.ToLower(strings.TrimSpace(level)); level {
	case NexTalkQuiet, NexTalkCompanion, NexTalkChatty:
		return level
	default:
		return NexTalkChatty
	}
}

func validClock(value string) bool {
	_, err := time.Parse("15:04", value)
	return err == nil && len(value) == 5
}

// nexSurfaceLayout opens towards the half of the display that has more room.
func nexSurfaceLayout(base, work application.Rect) NexSurfaceLayout {
	return NexSurfaceLayout{
		GrowsLeft: base.X+base.Width/2 >= work.X+work.Width/2,
		GrowsUp:   base.Y+base.Height/2 >= work.Y+work.Height/2,
	}
}

func displayAt(rect application.Rect, displays []DisplayDescriptor) (DisplayDescriptor, bool) {
	x, y := rect.X+rect.Width/2, rect.Y+rect.Height/2
	for _, display := range displays {
		work := display.WorkArea
		if x >= work.X && x < work.X+work.Width && y >= work.Y && y < work.Y+work.Height {
			return display, true
		}
	}
	return DisplayDescriptor{}, false
}

func nearRect(a, b application.Rect) bool {
	near := func(p, q int) bool { return p-q <= nexMoveTolerance && q-p <= nexMoveTolerance }
	return near(a.X, b.X) && near(a.Y, b.Y)
}

// GetSurfaceLayout reports the corner of the window that holds Nex.
func (c *NexV2Controller) GetSurfaceLayout() NexSurfaceLayout {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.layout
}

// BeginUserMove is called by the page when a press starts on the part of Nex
// that drags the window. Only a move after it counts as the person's choice:
// window managers also move windows on their own. It answers whether the page
// has to start the drag, which it does not where the window already did.
func (c *NexV2Controller) BeginUserMove() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dragging.Store(c.caps.GlobalPositioning)
	return !c.nativeDrag
}

// UseNativeDrag says that the window itself starts the drags of Nex.
func (c *NexV2Controller) UseNativeDrag() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nativeDrag = true
}

// SurfacePainted is called by the page after it drew itself at a new size.
func (c *NexV2Controller) SurfacePainted() {
	if c.hooks.SurfacePainted != nil {
		c.hooks.SurfacePainted()
	}
}

// GrabAt tells whether a press at this point of the window picks Nex up. It
// runs on the main thread and takes no lock: whoever holds the lock may be
// waiting for that same thread to move the window.
func (c *NexV2Controller) GrabAt(x, y int) bool {
	area := c.grab.Load()
	if area == nil || x < area.X || y < area.Y || x >= area.X+area.Width || y >= area.Y+area.Height {
		return false
	}
	c.dragging.Store(c.caps.GlobalPositioning)
	return true
}

// nexGrabArea is where Nex stands inside its window.
func nexGrabArea(state NexV2PresenceState, window application.Rect, layout NexSurfaceLayout) application.Rect {
	if !state.ShowAvatar {
		return application.Rect{}
	}
	preset, _ := ResolveNexV2Preset(state.Placement.PresetID)
	area := application.Rect{Width: min(preset.Width, window.Width), Height: min(preset.Height, window.Height)}
	if layout.GrowsLeft {
		area.X = window.Width - area.Width
	}
	if layout.GrowsUp {
		area.Y = window.Height - area.Height
	}
	return area
}

// SettleWindow answers a move nobody asked for by naming the place where the
// window belongs. It gives up after a few tries so that Nex never fights a
// window manager that insists.
func (c *NexV2Controller) SettleWindow(rect application.Rect) (application.Rect, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.caps.GlobalPositioning || c.dragging.Load() || c.stroll != nil || c.applied.Width <= 0 ||
		nearRect(rect, c.applied) || c.settles >= nexMaxSettles {
		return application.Rect{}, false
	}
	c.settles++
	return c.applied, true
}

// RecordUserMove saves where the person dropped the window. It returns false
// for moves made by anyone else and where the system hides the position.
func (c *NexV2Controller) RecordUserMove(rect application.Rect) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.dragging.Load() || rect.Width <= 0 || rect.Height <= 0 || nearRect(rect, c.applied) {
		return false
	}
	c.dragging.Store(false)
	c.stroll, c.away = nil, 0
	state := c.manager.Load()
	displays := c.currentDisplaysLocked()
	base, display, _ := ResolveNexV2WindowRect(state.Placement, displays, true)
	home := application.Rect{X: rect.X, Y: rect.Y, Width: base.Width, Height: base.Height}
	if c.layout.GrowsLeft {
		home.X = rect.X + rect.Width - base.Width
	}
	if c.layout.GrowsUp {
		home.Y = rect.Y + rect.Height - base.Height
	}
	if found, ok := displayAt(home, displays); ok {
		display = found
	}
	home = clampRectToWorkArea(home, display.WorkArea)
	state.Placement.DisplayID = display.ID
	state.Placement.Anchor = NexV2AnchorCustom
	state.Placement.OffsetX = home.X - display.WorkArea.X
	state.Placement.OffsetY = home.Y - display.WorkArea.Y
	state.Placement.ScaleFactor = NormalizeScaleFactor(display.ScaleFactor)
	if c.manager.Save(state) != nil {
		return false
	}
	c.applied = rect
	return true
}

func (c *NexV2Controller) updatePresence(change func(*NexV2PresenceState)) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	change(&state)
	state = normalizeNexV2PresenceState(state)
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetTalkLevel(level string) (NexV2PresenceState, error) {
	return c.updatePresence(func(s *NexV2PresenceState) { s.TalkLevel = level })
}

func (c *NexV2Controller) SetStroll(enabled bool) (NexV2PresenceState, error) {
	return c.updatePresence(func(s *NexV2PresenceState) { s.Stroll = enabled })
}

// SetQuietHours takes local times as HH:MM. Equal times turn the silence off.
func (c *NexV2Controller) SetQuietHours(start, end string) (NexV2PresenceState, error) {
	return c.updatePresence(func(s *NexV2PresenceState) { s.QuietStart, s.QuietEnd = start, end })
}

// Hush silences Nex for some minutes; zero lets it talk again.
func (c *NexV2Controller) Hush(minutes int) (NexV2PresenceState, error) {
	return c.updatePresence(func(s *NexV2PresenceState) {
		s.HushUntil = 0
		if minutes > 0 {
			s.HushUntil = time.Now().Add(time.Duration(min(minutes, nexMaxHushMinute)) * time.Minute).UnixMilli()
		}
	})
}

// Silent tells whether Nex must neither talk nor appear on its own.
func (s NexV2PresenceState) Silent(now time.Time) bool {
	if s.DoNotDisturb || strings.EqualFold(s.NotificationLevel, NexV2NotifLevelQuiet) || now.UnixMilli() < s.HushUntil {
		return true
	}
	clock := now.Format("15:04")
	if s.QuietStart <= s.QuietEnd {
		return clock >= s.QuietStart && clock < s.QuietEnd
	}
	return clock >= s.QuietStart || clock < s.QuietEnd
}

// SetCardOpen makes room for the quick card or the menu next to Nex.
func (c *NexV2Controller) SetCardOpen(open bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cardOpen = open
	c.applySurfaceRectLocked(c.manager.Load(), c.currentDisplaysLocked())
	return c.cardOpen, nil
}

func (c *NexV2Controller) GetCardOpen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cardOpen
}

func (c *NexV2Controller) overlayHeightLocked() int {
	switch {
	case c.cardOpen:
		return nexCardHeight
	case c.overlayOpen:
		return nexBubbleHeight
	default:
		return 0
	}
}
