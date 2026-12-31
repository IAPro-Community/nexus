package desktop

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestNexStaysOnScreenAndTalksByDefault(t *testing.T) {
	state := DefaultNexV2PresenceState()
	if state.HudMemoryMode != NexV2HudMemoryPersistent || state.TalkLevel != NexTalkChatty || !state.Stroll {
		t.Fatalf("defaults=%+v, want a present, chatty and strolling Nex", state)
	}
	if state.QuietStart != "22:00" || state.QuietEnd != "08:00" {
		t.Fatalf("quiet hours=%s-%s", state.QuietStart, state.QuietEnd)
	}
}

// People who already had Nex get the companion once. What they chose for
// themselves stays, and a later change of mode is not undone.
func TestNexCompanionUpgradeRunsOnceAndKeepsOtherChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nex-v2-state.json")
	old := []byte(`{"placement":{"anchor":"TOP_LEFT","presetId":"large","alwaysOnTop":false},"showAvatar":true,"doNotDisturb":true,"notificationLevel":"critical","hudMemoryMode":"ondemand"}`)
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	manager := NewNexV2StateManager(path)
	got := manager.Load()
	if got.HudMemoryMode != NexV2HudMemoryPersistent || got.TalkLevel != NexTalkChatty || !got.Stroll {
		t.Fatalf("upgrade did not turn the companion on: %+v", got)
	}
	if !got.DoNotDisturb || got.NotificationLevel != "critical" || got.Placement.PresetID != "large" || got.Placement.AlwaysOnTop {
		t.Fatalf("upgrade changed unrelated choices: %+v", got)
	}

	got.HudMemoryMode, got.TalkLevel, got.Stroll = NexV2HudMemoryOnDemand, NexTalkQuiet, false
	if err := manager.Save(got); err != nil {
		t.Fatal(err)
	}
	again := manager.Load()
	if again.HudMemoryMode != NexV2HudMemoryOnDemand || again.TalkLevel != NexTalkQuiet || again.Stroll {
		t.Fatalf("a later choice was undone: %+v", again)
	}
}

func TestNexPresenceNormalizesTalkAndQuietHours(t *testing.T) {
	manager := NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json"))
	state := DefaultNexV2PresenceState()
	state.TalkLevel, state.QuietStart, state.QuietEnd = "loud", "25:99", ""
	if err := manager.Save(state); err != nil {
		t.Fatal(err)
	}
	got := manager.Load()
	if got.TalkLevel != NexTalkChatty || got.QuietStart != "22:00" || got.QuietEnd != "08:00" {
		t.Fatalf("invalid values were kept: %+v", got)
	}
}

func movableNex(t *testing.T) (*NexV2Controller, *application.Rect) {
	t.Helper()
	rect := &application.Rect{}
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{GlobalPositioning: true, Platform: "linux", Session: "x11"},
		NexV2WindowHooks{
			ApplyRect: func(r application.Rect) { *rect = r },
			GetRect:   func() application.Rect { return *rect },
			GetDisplays: func() []DisplayDescriptor {
				return []DisplayDescriptor{
					{ID: "DP-1", WorkArea: application.Rect{Width: 1920, Height: 1080}, ScaleFactor: 1, Primary: true},
					{ID: "DP-2", WorkArea: application.Rect{X: 1920, Width: 1920, Height: 1080}, ScaleFactor: 1},
				}
			},
		},
	)
	_, _ = ctrl.SetQuietHours("00:00", "00:00")
	_, _ = ctrl.SetPanelOpen(false)
	return ctrl, rect
}

func nexAvatarOrigin(rect application.Rect, layout NexSurfaceLayout, size int) (int, int) {
	x, y := rect.X, rect.Y
	if layout.GrowsLeft {
		x = rect.X + rect.Width - size
	}
	if layout.GrowsUp {
		y = rect.Y + rect.Height - size
	}
	return x, y
}

// Wherever Nex is dropped, opening and closing the panel leaves Nex itself
// where it was. The panel grows towards the side that has room.
func TestNexKeepsThePlaceWhereItWasDropped(t *testing.T) {
	for name, drop := range map[string][2]int{
		"top left": {40, 30}, "top right": {1700, 30}, "bottom left": {40, 880},
		"bottom right": {1700, 880}, "second display": {2100, 860},
	} {
		t.Run(name, func(t *testing.T) {
			ctrl, rect := movableNex(t)
			*rect = application.Rect{X: drop[0], Y: drop[1], Width: 160, Height: 160}
			ctrl.BeginUserMove()
			if !ctrl.RecordUserMove(*rect) {
				t.Fatal("the drag was not recorded")
			}
			for range 3 {
				_, _ = ctrl.SetPanelOpen(true)
				if x, y := nexAvatarOrigin(*rect, ctrl.GetSurfaceLayout(), 160); x != drop[0] || y != drop[1] {
					t.Fatalf("panel moved Nex to %d,%d: %+v", x, y, *rect)
				}
				if rect.X < 0 || rect.Y < 0 || rect.Y+rect.Height > 1080 {
					t.Fatalf("panel left the display: %+v", *rect)
				}
				_, _ = ctrl.SetPanelOpen(false)
				if rect.X != drop[0] || rect.Y != drop[1] {
					t.Fatalf("closing the panel moved Nex: %+v", *rect)
				}
			}
		})
	}
}

func TestNexDragWithThePanelOpenMovesNexToo(t *testing.T) {
	ctrl, rect := movableNex(t)
	*rect = application.Rect{X: 1000, Y: 800, Width: 160, Height: 160}
	ctrl.BeginUserMove()
	ctrl.RecordUserMove(*rect)
	_, _ = ctrl.SetPanelOpen(true)
	rect.X, rect.Y = rect.X-100, rect.Y+20
	ctrl.BeginUserMove()
	if !ctrl.RecordUserMove(*rect) {
		t.Fatal("dragging the open panel was not recorded")
	}
	_, _ = ctrl.SetPanelOpen(false)
	if rect.X != 900 || rect.Y != 820 {
		t.Fatalf("Nex at %d,%d, want 900,820", rect.X, rect.Y)
	}
}

func TestNexOwnMovesAreNotTakenForADrag(t *testing.T) {
	ctrl, rect := movableNex(t)
	_, _ = ctrl.SetPanelOpen(true)
	if ctrl.RecordUserMove(*rect) {
		t.Fatal("a move made by the program was saved as a drag")
	}
	// GNOME pushes a window that is still too large back into the screen.
	want, pushed := *rect, *rect
	pushed.X -= 160
	if ctrl.RecordUserMove(pushed) {
		t.Fatal("a move made by the window manager was saved as a drag")
	}
	for range nexMaxSettles {
		if back, ok := ctrl.SettleWindow(pushed); !ok || back != want {
			t.Fatalf("settle=%+v %v, want %+v", back, ok, want)
		}
	}
	if _, ok := ctrl.SettleWindow(pushed); ok {
		t.Fatal("Nex must not fight the window manager forever")
	}
	if got := ctrl.GetPresenceState().Placement.Anchor; got != NexV2AnchorBottomRight {
		t.Fatalf("anchor=%q, want the corner to stay", got)
	}

	wayland := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{Platform: "linux", Session: "wayland"}, NexV2WindowHooks{})
	wayland.BeginUserMove()
	if wayland.RecordUserMove(application.Rect{X: 500, Y: 500, Width: 160, Height: 160}) {
		t.Fatal("Wayland reports no usable position and must not save one")
	}
}

func TestNexIsPickedUpOnlyByItsBody(t *testing.T) {
	ctrl, _ := movableNex(t)
	ctrl.UseNativeDrag()
	_, _ = ctrl.SetPanelOpen(true) // 440x620, Nex in the bottom right corner
	if ctrl.GrabAt(40, 40) {
		t.Fatal("pressing the panel must not drag the window")
	}
	if !ctrl.GrabAt(400, 580) {
		t.Fatal("pressing Nex must pick it up")
	}
	if ctrl.BeginUserMove() {
		t.Fatal("the page must not start a second drag")
	}
}

// The main thread asks while another goroutine holds the lock and waits for
// that same thread to resize the window.
func TestPickingNexUpNeverWaitsForAWindowChange(t *testing.T) {
	var ctrl *NexV2Controller
	answered, painted := make(chan bool, 1), 0
	ctrl = NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{Platform: "linux", GlobalPositioning: true},
		NexV2WindowHooks{
			ApplyRect: func(application.Rect) {
				done := make(chan bool, 1)
				go func() { done <- ctrl.GrabAt(400, 580) }()
				select {
				case <-done:
					answered <- true
				case <-time.After(2 * time.Second):
					answered <- false
				}
			},
			SurfacePainted: func() { painted++ },
		})
	_, _ = ctrl.SetPanelOpen(true)
	if !<-answered {
		t.Fatal("the grab waited for the window change: Nex would freeze")
	}
	ctrl.SurfacePainted()
	NewNexV2Controller(nil, NexV2PlatformCapabilities{}, NexV2WindowHooks{}).SurfacePainted()
	if painted != 1 {
		t.Fatalf("painted=%d", painted)
	}
}

// GetRect waits for the main thread, which may be asking the controller.
func TestChangingSizeAsksForTheWindowBeforeTheLock(t *testing.T) {
	var ctrl *NexV2Controller
	free := false
	ctrl = NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{Platform: "linux", GlobalPositioning: true},
		NexV2WindowHooks{GetRect: func() application.Rect {
			if free = ctrl.mu.TryLock(); free {
				ctrl.mu.Unlock()
			}
			return application.Rect{X: 10, Y: 10, Width: 160, Height: 160}
		}})
	if _, err := ctrl.SetPreset("large"); err != nil {
		t.Fatal(err)
	}
	if !free {
		t.Fatal("the window was asked with the lock held: Nex could freeze")
	}
}

func TestNexSurfaceKeepsRoomForSpeechNextToTheCompactBar(t *testing.T) {
	displays := []DisplayDescriptor{{ID: "0", Primary: true, ScaleFactor: 1, WorkArea: application.Rect{Y: 32, Width: 1920, Height: 1048}}}
	state := DefaultNexV2PresenceState()
	state.CompactBar = true
	quiet := ResolveNexV2SurfaceRectForState(state, false, false, 0, displays, true)
	talking := ResolveNexV2SurfaceRectForState(state, false, false, 124, displays, true)
	if talking.Height != quiet.Height+124 {
		t.Fatalf("speech is cut off: height %d while talking, %d in silence", talking.Height, quiet.Height)
	}
	if talking.Y+talking.Height != quiet.Y+quiet.Height {
		t.Fatalf("Nex must not move when it talks: %+v, %+v", quiet, talking)
	}
}
