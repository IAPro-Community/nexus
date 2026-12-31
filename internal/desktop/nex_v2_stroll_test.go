package desktop

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func half() float64 { return 0.5 }

func TestNexStrollStaysOnTheDisplayAndComesBack(t *testing.T) {
	work := application.Rect{X: 1920, Y: 0, Width: 1920, Height: 1040}
	for _, x := range []int{1920, 2700, 3680} {
		for _, random := range []float64{0, 0.3, 0.999} {
			base := application.Rect{X: x, Y: 860, Width: 160, Height: 160}
			walk, ok := planNexStroll(base, work, 0, func() float64 { return random })
			if !ok {
				t.Fatalf("no room to walk from %d", x)
			}
			if walk.target == 0 {
				t.Fatal("a stroll must go somewhere")
			}
			previous := 0
			for at := time.Duration(0); ; at += nexStrollFrame {
				dx, _, done := walk.at(at)
				if base.X+dx < work.X || base.X+dx+base.Width > work.X+work.Width {
					t.Fatalf("left the display at %d", base.X+dx)
				}
				if step := dx - previous; step > 6 || step < -6 {
					t.Fatalf("jumped %d pixels in one frame", step)
				}
				previous = dx
				if done {
					if dx != 0 {
						t.Fatalf("ended %d pixels away from home", dx)
					}
					break
				}
				if at > time.Minute {
					t.Fatal("never came back")
				}
			}
		}
	}
	if _, ok := planNexStroll(application.Rect{Width: 160, Height: 160}, application.Rect{Width: 220, Height: 600}, 0, half); ok {
		t.Fatal("a narrow display has no room for a stroll")
	}
}

func TestNexStrollNeverChangesTheChosenPlace(t *testing.T) {
	ctrl, rect := movableNex(t)
	home, saved := *rect, ctrl.GetPresenceState().Placement
	if !ctrl.BeginStroll(half) {
		t.Fatal("Nex is free and must be able to stroll")
	}
	moved := false
	for range 4000 {
		step := ctrl.StepStroll(nexStrollFrame)
		moved = moved || rect.X != home.X
		if rect.Y != home.Y {
			t.Fatal("a stroll follows the edge")
		}
		if step.Done {
			break
		}
	}
	if !moved || *rect != home {
		t.Fatalf("moved=%v rect=%+v, want to be back at %+v", moved, *rect, home)
	}
	if got := ctrl.GetPresenceState().Placement; got != saved {
		t.Fatalf("placement changed: %+v", got)
	}
}

func TestNexStrollWaitsForThePerson(t *testing.T) {
	ctrl, rect := movableNex(t)
	home := *rect
	ctrl.BeginStroll(half)
	for range 90 {
		ctrl.StepStroll(nexStrollFrame)
	}
	away := rect.X
	if away == home.X {
		t.Fatal("Nex did not leave")
	}
	ctrl.HoldStroll(true)
	if step := ctrl.StepStroll(nexStrollFrame); step.Direction != 0 || step.Done || rect.X != away {
		t.Fatalf("the mouse is near and Nex kept walking: %+v", step)
	}
	// The panel opens where Nex stands, not where it lives.
	_, _ = ctrl.SetPanelOpen(true)
	if x, _ := nexAvatarOrigin(*rect, ctrl.GetSurfaceLayout(), 160); x != away {
		t.Fatalf("the panel dragged Nex to %d, want %d", x, away)
	}
	ctrl.HoldStroll(false)
	if step := ctrl.StepStroll(nexStrollFrame); step.Direction != 0 {
		t.Fatal("Nex walked with the panel open")
	}
	_, _ = ctrl.SetPanelOpen(false)
	for range 4000 {
		if ctrl.StepStroll(nexStrollFrame).Done {
			break
		}
	}
	if *rect != home {
		t.Fatalf("Nex ended at %+v, want %+v", *rect, home)
	}
}

func TestNexStrollEndsWhereItIsDropped(t *testing.T) {
	ctrl, rect := movableNex(t)
	ctrl.BeginStroll(half)
	for range 90 {
		ctrl.StepStroll(nexStrollFrame)
	}
	ctrl.BeginUserMove()
	if step := ctrl.StepStroll(nexStrollFrame); !step.Done {
		t.Fatal("being carried ends the stroll")
	}
	*rect = application.Rect{X: 300, Y: 200, Width: 160, Height: 160}
	if !ctrl.RecordUserMove(*rect) {
		t.Fatal("the drag was not recorded")
	}
	_, _ = ctrl.SetPanelOpen(true)
	_, _ = ctrl.SetPanelOpen(false)
	if rect.X != 300 || rect.Y != 200 {
		t.Fatalf("Nex at %d,%d, want 300,200", rect.X, rect.Y)
	}
}

func TestNexStaysHomeWhenItShould(t *testing.T) {
	for name, change := range map[string]func(*NexV2Controller){
		"turned off":     func(c *NexV2Controller) { _, _ = c.SetStroll(false) },
		"paused":         func(c *NexV2Controller) { _, _ = c.SetPaused(true) },
		"reduced motion": func(c *NexV2Controller) { _, _ = c.SetReducedMotion(true) },
		"do not disturb": func(c *NexV2Controller) { _, _ = c.SetDoNotDisturb(true) },
		"hushed":         func(c *NexV2Controller) { _, _ = c.Hush(60) },
		"panel open":     func(c *NexV2Controller) { _, _ = c.SetPanelOpen(true) },
		"card open":      func(c *NexV2Controller) { _, _ = c.SetCardOpen(true) },
		"bubble open":    func(c *NexV2Controller) { _, _ = c.SetOverlayVisible(true) },
		"bar only":       func(c *NexV2Controller) { _, _ = c.SetDisplayMode(false, true) },
	} {
		t.Run(name, func(t *testing.T) {
			ctrl, _ := movableNex(t)
			change(ctrl)
			if ctrl.BeginStroll(half) {
				t.Fatal("Nex must stay where it is")
			}
		})
	}
}

func TestNexSilence(t *testing.T) {
	at := func(clock string) time.Time {
		parsed, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-31 "+clock, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	state := DefaultNexV2PresenceState()
	for clock, want := range map[string]bool{"21:59": false, "22:00": true, "03:00": true, "07:59": true, "08:00": false, "12:00": false} {
		if got := state.Silent(at(clock)); got != want {
			t.Fatalf("%s silent=%v, want %v", clock, got, want)
		}
	}
	state.QuietStart, state.QuietEnd = "12:00", "14:00"
	if !state.Silent(at("13:00")) || state.Silent(at("23:00")) {
		t.Fatal("silence inside one day was not respected")
	}
	state.QuietStart, state.QuietEnd = "09:00", "09:00"
	if state.Silent(at("09:00")) {
		t.Fatal("equal times turn the silence off")
	}
	state.HushUntil = at("15:00").UnixMilli()
	if !state.Silent(at("14:59")) || state.Silent(at("15:00")) {
		t.Fatal("the one hour hush was not respected")
	}
	state.DoNotDisturb = true
	if !state.Silent(at("16:00")) {
		t.Fatal("do not disturb is silence")
	}
}

func TestNexCardOpensNextToNex(t *testing.T) {
	ctrl, rect := movableNex(t)
	x, y := nexAvatarOrigin(*rect, ctrl.GetSurfaceLayout(), 160)
	if _, err := ctrl.SetCardOpen(true); err != nil {
		t.Fatal(err)
	}
	if rect.Width != nexOverlayWidth || rect.Height != 160+nexCardHeight {
		t.Fatalf("card window is %+v", *rect)
	}
	if cx, cy := nexAvatarOrigin(*rect, ctrl.GetSurfaceLayout(), 160); cx != x || cy != y {
		t.Fatalf("the card moved Nex to %d,%d", cx, cy)
	}
	ctrl.ResetTransientSurfaceState()
	if ctrl.GetCardOpen() {
		t.Fatal("a closed window has no card")
	}
}
