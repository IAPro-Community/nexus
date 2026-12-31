package desktop

import (
	"math"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	nexStrollFrame   = 33 * time.Millisecond
	nexStrollSpeed   = 70.0 // DIPs per second
	nexStrollMin     = 120
	nexStrollMax     = 380
	nexStrollRest    = 4 * time.Second
	nexStrollMinimal = 80
)

// NexStrollFrame is how often a stroll moves the window; nothing ticks between
// strolls.
const NexStrollFrame = nexStrollFrame

// nexStroll is one walk along the edge: from where Nex stands to a target, a
// short rest, and home. Offsets are relative to the place the person chose,
// which is never touched.
type nexStroll struct {
	from, target int
}

// NexStrollStep is what the window host has to do after a frame.
type NexStrollStep struct {
	// Direction is -1 to the left, 1 to the right and 0 while standing.
	Direction int
	Done      bool
}

func planNexStroll(home, work application.Rect, from int, random func() float64) (nexStroll, bool) {
	left := home.X - work.X
	right := work.X + work.Width - home.X - home.Width
	sign, room := -1, left
	if right > left || (right >= nexStrollMin && random() < 0.35) {
		sign, room = 1, right
	}
	if room < nexStrollMinimal {
		return nexStroll{}, false
	}
	length := nexStrollMin + int(random()*float64(nexStrollMax-nexStrollMin))
	return nexStroll{from: from, target: sign * min(length, room)}, true
}

func nexLeg(from, to int) time.Duration {
	// Easing peaks at half as much again as the average speed.
	return time.Duration(math.Abs(float64(to-from)) / nexStrollSpeed * 1.5 * float64(time.Second))
}

func nexAlong(from, to int, at, total time.Duration) (int, int) {
	if total <= 0 || at >= total {
		return to, 0
	}
	p := float64(at) / float64(total)
	direction := 1
	if to < from {
		direction = -1
	}
	return from + int(math.Round(float64(to-from)*p*p*(3-2*p))), direction
}

func (s nexStroll) at(elapsed time.Duration) (offset, direction int, done bool) {
	out, back := nexLeg(s.from, s.target), nexLeg(s.target, 0)
	switch {
	case elapsed < out:
		offset, direction = nexAlong(s.from, s.target, elapsed, out)
	case elapsed < out+nexStrollRest:
		offset = s.target
	case elapsed < out+nexStrollRest+back:
		offset, direction = nexAlong(s.target, 0, elapsed-out-nexStrollRest, back)
	default:
		done = true
	}
	return offset, direction, done
}

func (c *NexV2Controller) nexIsFreeLocked() bool {
	return !c.panelOpen && !c.settingsOpen && !c.overlayOpen && !c.cardOpen && !c.held
}

func (c *NexV2Controller) mayStrollLocked(state NexV2PresenceState) bool {
	return state.Stroll && c.caps.GlobalPositioning && state.ShowAvatar && !state.CompactBar &&
		!state.Paused && !state.ReducedMotion && !state.Silent(time.Now()) && !c.dragging.Load()
}

// BeginStroll starts a walk when Nex is free. random is injected for tests.
func (c *NexV2Controller) BeginStroll(random func() float64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	if c.stroll != nil || !c.nexIsFreeLocked() || !c.mayStrollLocked(state) {
		return false
	}
	home, display, _ := ResolveNexV2WindowRect(state.Placement, c.currentDisplaysLocked(), true)
	walk, ok := planNexStroll(home, display.WorkArea, c.away, random)
	if !ok {
		return false
	}
	c.stroll, c.strollAt = &walk, 0
	return true
}

// StepStroll advances the walk. It stands still while the mouse is near or
// something is open, and gives up when the person takes over or says no.
func (c *NexV2Controller) StepStroll(elapsed time.Duration) NexStrollStep {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stroll == nil {
		return NexStrollStep{Done: true}
	}
	if c.dragging.Load() {
		c.stroll = nil
		return NexStrollStep{Done: true}
	}
	state := c.manager.Load()
	if !c.nexIsFreeLocked() {
		return NexStrollStep{}
	}
	if !c.mayStrollLocked(state) {
		c.stroll, c.away = nil, 0
		c.applySurfaceRectLocked(state, c.currentDisplaysLocked())
		return NexStrollStep{Done: true}
	}
	c.strollAt += elapsed
	offset, direction, done := c.stroll.at(c.strollAt)
	if done {
		c.stroll = nil
	}
	if offset != c.away || done {
		c.away = offset
		c.applySurfaceRectLocked(state, c.currentDisplaysLocked())
	}
	return NexStrollStep{Direction: direction, Done: done}
}

// HoldStroll makes Nex wait while the mouse is over it.
func (c *NexV2Controller) HoldStroll(held bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.held = held
}

// awayFromHome is the placement with the current stroll applied. It is used
// only to draw the window and is never saved.
func (c *NexV2Controller) awayFromHome(placement NexV2PlacementState, displays []DisplayDescriptor) NexV2PlacementState {
	if c.away == 0 || !c.caps.GlobalPositioning {
		return placement
	}
	home, display, _ := ResolveNexV2WindowRect(placement, displays, true)
	placement.DisplayID = display.ID
	placement.Anchor = NexV2AnchorCustom
	placement.OffsetX = home.X - display.WorkArea.X + c.away
	placement.OffsetY = home.Y - display.WorkArea.Y
	return placement
}
