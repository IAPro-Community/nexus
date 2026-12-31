package desktop

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestNexV2Controller100CycleStabilityAndLegacyIsolation(t *testing.T) {
	dir := t.TempDir()
	legacyPath := filepath.Join(dir, "hud-window-state.json")
	legacySentinel := []byte(`{"appearance":"MASCOT","width":224}`)
	if err := os.WriteFile(legacyPath, legacySentinel, 0o600); err != nil {
		t.Fatal(err)
	}

	displays := []DisplayDescriptor{
		{
			ID:          "eDP-1",
			WorkArea:    application.Rect{X: 0, Y: 0, Width: 1920, Height: 1032},
			ScaleFactor: 1.25,
			Primary:     true,
		},
	}

	var mu sync.Mutex
	lastRect := application.Rect{X: 1744, Y: 856, Width: 160, Height: 160}
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(dir, "nex-v2-state.json")),
		NexV2PlatformCapabilities{
			GlobalPositioning: true,
			SecondaryWindow:   true,
			Tray:              true,
			Platform:          "linux",
			Session:           "x11",
		},
		NexV2WindowHooks{
			ApplyRect: func(r application.Rect) {
				mu.Lock()
				lastRect = r
				mu.Unlock()
			},
			GetDisplays: func() []DisplayDescriptor { return displays },
			GetRect: func() application.Rect {
				mu.Lock()
				defer mu.Unlock()
				return lastRect
			},
		},
	)

	presets := []string{"compact", "standard", "large"}
	for i := 0; i < 100; i++ {
		if open, err := ctrl.SetPanelOpen(true); err != nil || !open {
			t.Fatalf("cycle %d open failed: open=%v err=%v", i, open, err)
		}
		ctrl.HandleFocusChange(true)
		ctrl.HandleFocusChange(false)
		if open, err := ctrl.SetPanelOpen(false); err != nil || open {
			t.Fatalf("cycle %d close failed: open=%v err=%v", i, open, err)
		}
		if _, err := ctrl.SetShowAvatar(i%2 == 0); err != nil {
			t.Fatalf("cycle %d showAvatar failed: %v", i, err)
		}
		if _, err := ctrl.SetCompactBar(i%3 == 0); err != nil {
			t.Fatalf("cycle %d compactBar failed: %v", i, err)
		}
		if _, err := ctrl.SetPreset(presets[i%len(presets)]); err != nil {
			t.Fatalf("cycle %d setPreset failed: %v", i, err)
		}
		ctrl.HandleDisplayChange(displays)
	}

	// Verify final geometry stayed cleanly inside the 1920x1032 work area.
	mu.Lock()
	finalRect := lastRect
	mu.Unlock()
	if finalRect.X < 0 || finalRect.Y < 0 || finalRect.X+finalRect.Width > 1920 || finalRect.Y+finalRect.Height > 1032 {
		t.Fatalf("geometry escaped work area after 100 cycles: %+v", finalRect)
	}

	// Verify legacy HUD state file was never modified.
	gotLegacy, err := os.ReadFile(legacyPath)
	if err != nil || string(gotLegacy) != string(legacySentinel) {
		t.Fatalf("legacy hud-window-state.json mutated: %q err=%v", string(gotLegacy), err)
	}
}

func TestNexV2ControllerConcurrentTogglesAndWaylandFallback(t *testing.T) {
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{
			GlobalPositioning:  false,
			ClickThrough:       false,
			GlobalHotkey:       false,
			GlobalHotkeyReason: "Restricted on Wayland",
			SecondaryWindow:    false,
			Tray:               true,
			Platform:           "linux",
			Session:            "wayland",
		},
		NexV2WindowHooks{},
	)

	if _, err := ctrl.MoveByDelta(16, 0); err == nil {
		t.Fatal("Wayland controller must reject global MoveByDelta cleanly")
	}

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, _ = ctrl.SetPanelOpen(idx%2 == 0)
			_, _ = ctrl.SetDoNotDisturb(idx%3 == 0)
			_, _ = ctrl.SetPaused(idx%4 == 0)
			_, _ = ctrl.SetReducedMotion(idx%5 == 0)
		}(i)
	}
	wg.Wait()
	_ = ctrl.GetPresenceState()
}

func TestNexV2ControllerNotificationAndMemoryControls(t *testing.T) {
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{Tray: true, Platform: "linux"},
		NexV2WindowHooks{},
	)
	initial := ctrl.GetPresenceState()
	if initial.NotificationLevel != NexV2NotifLevelImportant || initial.NotificationCooldownSec != 30 || initial.HudMemoryMode != NexV2HudMemoryPersistent {
		t.Fatalf("unexpected defaults: %+v", initial)
	}

	st, err := ctrl.SetNotificationLevel("CRITICAL")
	if err != nil || st.NotificationLevel != NexV2NotifLevelCritical {
		t.Fatalf("SetNotificationLevel failed: st=%+v err=%v", st, err)
	}
	st, err = ctrl.SetNotificationLevel("bogus")
	if err != nil || st.NotificationLevel != NexV2NotifLevelImportant {
		t.Fatalf("expected invalid level to normalize to important, got %+v", st)
	}

	st, err = ctrl.SetNotificationCooldown(120)
	if err != nil || st.NotificationCooldownSec != 120 {
		t.Fatalf("SetNotificationCooldown(120) failed: st=%+v err=%v", st, err)
	}
	st, err = ctrl.SetNotificationCooldown(0)
	if err != nil || st.NotificationCooldownSec != 0 {
		t.Fatalf("SetNotificationCooldown(0) must be preserved, got %+v", st)
	}

	st, err = ctrl.SetHudMemoryMode("persistent")
	if err != nil || st.HudMemoryMode != NexV2HudMemoryPersistent {
		t.Fatalf("SetHudMemoryMode failed: st=%+v err=%v", st, err)
	}
}

func TestNexV2GlobalHotkeyCapabilityMatrix(t *testing.T) {
	tests := []struct {
		name     string
		platform string
		session  string
		want     bool
	}{
		{name: "windows", platform: "windows", want: true},
		{name: "macOS", platform: "darwin", want: true},
		{name: "linux X11", platform: "linux", session: "x11", want: true},
		{name: "linux Wayland", platform: "linux", session: "wayland", want: false},
		{name: "linux unknown session", platform: "linux", want: false},
		{name: "unknown platform", platform: "freebsd", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, reason := NexV2GlobalHotkeyCapability(test.platform, test.session)
			if got != test.want {
				t.Fatalf("capability=%v, want %v (reason=%q)", got, test.want, reason)
			}
			if test.want && reason != "" {
				t.Fatalf("supported platform has fallback reason %q", reason)
			}
			if !test.want && reason == "" {
				t.Fatal("unsupported platform/session must explain fallback")
			}
		})
	}
}

func TestNexV2HotkeyLabelMatchesCmdOrCtrlPlatformMapping(t *testing.T) {
	if got := NexV2HotkeyLabel("darwin"); got != "Cmd+Option+Shift+N" {
		t.Fatalf("macOS hotkey label=%q, want Cmd+Option+Shift+N", got)
	}
	if got := NexV2HotkeyLabel("windows"); got != "Ctrl+Alt+Shift+N" {
		t.Fatalf("Windows hotkey label=%q, want Ctrl+Alt+Shift+N", got)
	}
	if got := normalizeNexV2HotkeyLabel("darwin", ""); got != "Cmd+Option+Shift+N" {
		t.Fatalf("empty macOS hotkey label=%q, want Cmd+Option+Shift+N", got)
	}
	if got := normalizeNexV2HotkeyLabel("darwin", "Ctrl+Shift+N"); got != "Cmd+Option+Shift+N" {
		t.Fatalf("legacy macOS hotkey label=%q, want Cmd+Option+Shift+N", got)
	}
	if got := normalizeNexV2HotkeyLabel("darwin", "Ctrl+Alt+K"); got != "Cmd+Option+Shift+N" {
		t.Fatalf("custom macOS hotkey label=%q, want the registered default chord", got)
	}
	if got := normalizeNexV2HotkeyLabel("windows", "Ctrl+Alt+K"); got != "Ctrl+Alt+Shift+N" {
		t.Fatalf("custom Windows hotkey label=%q, want the registered default chord", got)
	}
}

func TestNexV2ControllerGlobalHotkeyTogglePolicy(t *testing.T) {
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{Platform: "windows", GlobalHotkey: true},
		NexV2WindowHooks{},
	)

	if _, err := ctrl.SetHudMemoryMode(NexV2HudMemoryOnDemand); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		visible bool
		focused bool
		want    NexV2HotkeyToggleAction
	}{
		{name: "closed window opens", want: NexV2HotkeyShowAndFocus},
		{name: "hidden window opens", visible: false, focused: false, want: NexV2HotkeyShowAndFocus},
		{name: "visible unfocused window focuses", visible: true, focused: false, want: NexV2HotkeyShowAndFocus},
		{name: "focused on-demand window hibernates", visible: true, focused: true, want: NexV2HotkeyHibernate},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := ctrl.GlobalHotkeyToggleAction(test.visible, test.focused); got != test.want {
				t.Fatalf("action=%q, want %q", got, test.want)
			}
		})
	}

	if _, err := ctrl.SetHudMemoryMode(NexV2HudMemoryPersistent); err != nil {
		t.Fatal(err)
	}
	if got := ctrl.GlobalHotkeyToggleAction(true, true); got != NexV2HotkeyHide {
		t.Fatalf("focused persistent window action=%q, want %q", got, NexV2HotkeyHide)
	}
}

func TestNexV2ControllerGlobalHotkeyRegistrationFailureDowngradesCapability(t *testing.T) {
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{Platform: "linux", Session: "x11", GlobalHotkey: true},
		NexV2WindowHooks{},
	)

	ctrl.RecordGlobalHotkeyRegistrationFailure("shortcut already registered")
	caps := ctrl.GetCapabilities()
	if caps.GlobalHotkey {
		t.Fatal("registration failure must report global hotkey unavailable")
	}
	if caps.GlobalHotkeyReason != "shortcut already registered" {
		t.Fatalf("reason=%q, want the native registration failure", caps.GlobalHotkeyReason)
	}
}

func TestNexV2ControllerTrayDNDAndPausePersistEnableAndDisable(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "nex-v2-state.json")
	controller := NewNexV2Controller(
		NewNexV2StateManager(statePath),
		NexV2PlatformCapabilities{Tray: true, Platform: "linux", Session: "x11"},
		NexV2WindowHooks{},
	)

	for _, enabled := range []bool{true, false} {
		state, err := controller.SetDoNotDisturb(enabled)
		if err != nil || state.DoNotDisturb != enabled {
			t.Fatalf("SetDoNotDisturb(%v): state=%+v err=%v", enabled, state, err)
		}
		state, err = controller.SetPaused(enabled)
		if err != nil || state.Paused != enabled {
			t.Fatalf("SetPaused(%v): state=%+v err=%v", enabled, state, err)
		}
		persisted := NewNexV2StateManager(statePath).Load()
		if persisted.DoNotDisturb != enabled || persisted.Paused != enabled {
			t.Fatalf("tray backing state not persisted for enabled=%v: %+v", enabled, persisted)
		}
	}
}

func TestNexV2ControllerSurfaceRectTransitions(t *testing.T) {
	displays := []DisplayDescriptor{
		{
			ID:          "DP-1",
			WorkArea:    application.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
			ScaleFactor: 1.0,
			Primary:     true,
		},
	}
	var lastRect application.Rect
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{GlobalPositioning: true, Platform: "linux", Session: "x11"},
		NexV2WindowHooks{
			ApplyRect:   func(r application.Rect) { lastRect = r },
			GetDisplays: func() []DisplayDescriptor { return displays },
		},
	)

	if open, err := ctrl.SetPanelOpen(true); err != nil || !open {
		t.Fatalf("SetPanelOpen(true) failed: open=%v err=%v", open, err)
	}
	if lastRect.Width != 440 || lastRect.Height != 620 {
		t.Fatalf("expected 440x620 when panel open, got %+v", lastRect)
	}

	if open, err := ctrl.SetPanelOpen(false); err != nil || open {
		t.Fatalf("SetPanelOpen(false) failed: open=%v err=%v", open, err)
	}
	if lastRect.Width != 160 || lastRect.Height != 160 {
		t.Fatalf("expected 160x160 square preset when panel closed, got %+v", lastRect)
	}

	if _, err := ctrl.SetCompactBar(true); err != nil {
		t.Fatalf("SetCompactBar(true) failed: %v", err)
	}
	if lastRect.Width != 360 || lastRect.Height != 224 {
		t.Fatalf("expected 360x224 stacked avatar+compact bar rect, got %+v", lastRect)
	}

	if _, err := ctrl.SetShowAvatar(false); err != nil {
		t.Fatalf("SetShowAvatar(false) failed: %v", err)
	}
	if lastRect.Width != 360 || lastRect.Height != 56 {
		t.Fatalf("expected 360x56 bar-only rect when avatar hidden, got %+v", lastRect)
	}

	if _, err := ctrl.SetCompactBar(false); err != nil {
		t.Fatalf("SetCompactBar(false) failed: %v", err)
	}
	if lastRect.Width != 360 || lastRect.Height != 56 {
		t.Fatalf("expected 360x56 fallback compact bar rect when avatar hidden and compactBar=false, got %+v", lastRect)
	}

	if _, err := ctrl.SetShowAvatar(true); err != nil {
		t.Fatalf("SetShowAvatar(true) failed: %v", err)
	}
	if lastRect.Width != 160 || lastRect.Height != 160 {
		t.Fatalf("expected 160x160 collapsed avatar rect after restoring avatar, got %+v", lastRect)
	}

	if open, err := ctrl.SetSettingsOpen(true); err != nil || !open {
		t.Fatalf("SetSettingsOpen(true) failed: open=%v err=%v", open, err)
	}
	if lastRect.Width != 440 || lastRect.Height != 540 {
		t.Fatalf("expected 440x540 settings rect, got %+v", lastRect)
	}

	if _, err := ctrl.SetPreset("large"); err != nil {
		t.Fatalf("SetPreset(large) while settings open failed: %v", err)
	}
	if lastRect.Width != 440 || lastRect.Height != 572 {
		t.Fatalf("expected SetPreset(large) while settings open to keep expanded 440x572 rect, got %+v", lastRect)
	}

	if open, err := ctrl.SetSettingsOpen(false); err != nil || open {
		t.Fatalf("SetSettingsOpen(false) failed: open=%v err=%v", open, err)
	}
	if lastRect.Width != 192 || lastRect.Height != 192 {
		t.Fatalf("expected 192x192 collapsed large avatar rect after closing settings, got %+v", lastRect)
	}

	if shown, err := ctrl.SetOverlayVisible(true); err != nil || !shown {
		t.Fatalf("SetOverlayVisible(true) failed: shown=%v err=%v", shown, err)
	}
	if lastRect.Width != 360 || lastRect.Height != 192+nexBubbleHeight {
		t.Fatalf("expected the bubble rect for large avatar, got %+v", lastRect)
	}

	if shown, err := ctrl.SetOverlayVisible(false); err != nil || shown {
		t.Fatalf("SetOverlayVisible(false) failed: shown=%v err=%v", shown, err)
	}
	if lastRect.Width != 192 || lastRect.Height != 192 {
		t.Fatalf("expected 192x192 rect after clearing overlay, got %+v", lastRect)
	}

	// Atomic display mode switches: Avatar -> Bar -> Both.
	if st, err := ctrl.SetDisplayMode(false, true); err != nil || st.ShowAvatar || !st.CompactBar {
		t.Fatalf("SetDisplayMode(false, true) failed: st=%+v err=%v", st, err)
	}
	if lastRect.Width != 360 || lastRect.Height != 56 {
		t.Fatalf("expected 360x56 bar-only rect after SetDisplayMode(false, true), got %+v", lastRect)
	}
	if st, err := ctrl.SetDisplayMode(true, true); err != nil || !st.ShowAvatar || !st.CompactBar {
		t.Fatalf("SetDisplayMode(true, true) failed: st=%+v err=%v", st, err)
	}
	if lastRect.Width != 360 || lastRect.Height != 192+64 {
		t.Fatalf("expected 360x256 both-mode rect for large avatar, got %+v", lastRect)
	}
	if st, err := ctrl.SetDisplayMode(true, false); err != nil || !st.ShowAvatar || st.CompactBar {
		t.Fatalf("SetDisplayMode(true, false) failed: st=%+v err=%v", st, err)
	}
	if lastRect.Width != 192 || lastRect.Height != 192 {
		t.Fatalf("expected 192x192 avatar-only rect after SetDisplayMode(true, false), got %+v", lastRect)
	}

	if updated, err := ctrl.SetPrivacyMode(true); err != nil || !updated.PrivacyMode {
		t.Fatalf("SetPrivacyMode(true) failed: updated=%+v err=%v", updated, err)
	}
	if reloaded := ctrl.GetPresenceState(); !reloaded.PrivacyMode {
		t.Fatalf("expected persisted PrivacyMode=true, got %+v", reloaded)
	}
}

func TestNexV2ControllerResetTransientSurfaceStateDoesNotApplyRect(t *testing.T) {
	applyCalls := 0
	ctrl := NewNexV2Controller(
		NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		NexV2PlatformCapabilities{GlobalPositioning: true, Platform: "linux", Session: "x11"},
		NexV2WindowHooks{
			ApplyRect: func(application.Rect) { applyCalls++ },
			GetDisplays: func() []DisplayDescriptor {
				return []DisplayDescriptor{{
					ID: "DP-1", WorkArea: application.Rect{Width: 1920, Height: 1080}, ScaleFactor: 1,
				}}
			},
		},
	)
	if _, err := ctrl.SetPanelOpen(true); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.SetSettingsOpen(true); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.SetOverlayVisible(true); err != nil {
		t.Fatal(err)
	}
	applyCallsBeforeReset := applyCalls

	ctrl.ResetTransientSurfaceState()

	if applyCalls != applyCallsBeforeReset {
		t.Fatalf("reset applied geometry while destroying a window: calls before=%d after=%d", applyCallsBeforeReset, applyCalls)
	}
	ctrl.mu.Lock()
	defer ctrl.mu.Unlock()
	if ctrl.panelOpen || ctrl.settingsOpen || ctrl.overlayOpen {
		t.Fatalf("transient UI state was not fully reset: panel=%t settings=%t overlay=%t", ctrl.panelOpen, ctrl.settingsOpen, ctrl.overlayOpen)
	}
}

func TestNexV2ControllerHidingPresenceResetsTransientSurfacesBeforeVisibilityHook(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*NexV2Controller) error
		hide    func(*NexV2Controller) error
	}{
		{
			name: "avatar",
			hide: func(controller *NexV2Controller) error {
				_, err := controller.SetShowAvatar(false)
				return err
			},
		},
		{
			name: "compact bar",
			prepare: func(controller *NexV2Controller) error {
				_, err := controller.SetShowAvatar(false)
				if err != nil {
					return err
				}
				_, err = controller.SetCompactBar(true)
				return err
			},
			hide: func(controller *NexV2Controller) error {
				_, err := controller.SetCompactBar(false)
				return err
			},
		},
		{
			name: "display mode",
			hide: func(controller *NexV2Controller) error {
				_, err := controller.SetDisplayMode(false, false)
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var visibilityCalls []bool
			controller := NewNexV2Controller(
				NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
				NexV2PlatformCapabilities{Platform: "linux", Session: "x11"},
				NexV2WindowHooks{SetVisible: func(visible bool) {
					visibilityCalls = append(visibilityCalls, visible)
				}},
			)
			if test.prepare != nil {
				if err := test.prepare(controller); err != nil {
					t.Fatal(err)
				}
				visibilityCalls = nil
			}
			if _, err := controller.SetPanelOpen(true); err != nil {
				t.Fatal(err)
			}
			if _, err := controller.SetSettingsOpen(true); err != nil {
				t.Fatal(err)
			}
			if _, err := controller.SetOverlayVisible(true); err != nil {
				t.Fatal(err)
			}

			if err := test.hide(controller); err != nil {
				t.Fatal(err)
			}
			if controller.GetPanelOpen() || controller.GetSettingsOpen() {
				t.Fatal("hidden presence retained panel or settings state")
			}
			controller.mu.Lock()
			overlayOpen := controller.overlayOpen
			controller.mu.Unlock()
			if overlayOpen {
				t.Fatal("hidden presence retained transient overlay state")
			}
			if len(visibilityCalls) == 0 || visibilityCalls[len(visibilityCalls)-1] {
				t.Fatalf("visibility hook did not receive a final hidden state: %v", visibilityCalls)
			}
		})
	}
}

func TestNexV2ControllerDisplayTopologyRemovalFallsBackAndClamps(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "nex-v2-state.json")
	manager := NewNexV2StateManager(statePath)
	state := DefaultNexV2PresenceState()
	state.Placement = NexV2PlacementState{
		DisplayID:   "left-monitor",
		Anchor:      NexV2AnchorCustom,
		OffsetX:     1800,
		OffsetY:     900,
		PresetID:    "standard",
		AlwaysOnTop: true,
		ScaleFactor: 2.0,
	}
	if err := manager.Save(state); err != nil {
		t.Fatal(err)
	}

	var lastRect application.Rect
	controller := NewNexV2Controller(
		manager,
		NexV2PlatformCapabilities{Platform: "linux", Session: "x11", GlobalPositioning: true},
		NexV2WindowHooks{ApplyRect: func(rect application.Rect) { lastRect = rect }},
	)
	leftMonitor := DisplayDescriptor{
		ID:          "left-monitor",
		WorkArea:    application.Rect{X: -1920, Y: 0, Width: 1920, Height: 1080},
		ScaleFactor: 2.0,
	}
	primary := DisplayDescriptor{
		ID:          "primary",
		WorkArea:    application.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		ScaleFactor: 1.25,
		Primary:     true,
	}

	controller.HandleDisplayChange([]DisplayDescriptor{leftMonitor, primary})
	initial := controller.GetPresenceState().Placement
	if initial.DisplayID != "left-monitor" || initial.ScaleFactor != 2.0 {
		t.Fatalf("initial mixed-DPI display state=%+v, want left monitor at 2.0x", initial)
	}
	if lastRect.X < leftMonitor.WorkArea.X || lastRect.X+lastRect.Width > leftMonitor.WorkArea.X+leftMonitor.WorkArea.Width {
		t.Fatalf("initial rect escaped negative-origin display: %+v", lastRect)
	}

	controller.HandleDisplayChange([]DisplayDescriptor{primary})
	fallback := controller.GetPresenceState().Placement
	if fallback.DisplayID != "primary" || fallback.ScaleFactor != primary.ScaleFactor {
		t.Fatalf("fallback display state=%+v, want primary at %.2fx", fallback, primary.ScaleFactor)
	}
	if lastRect.X < primary.WorkArea.X || lastRect.Y < primary.WorkArea.Y ||
		lastRect.X+lastRect.Width > primary.WorkArea.X+primary.WorkArea.Width ||
		lastRect.Y+lastRect.Height > primary.WorkArea.Y+primary.WorkArea.Height {
		t.Fatalf("fallback rect escaped primary work area: %+v", lastRect)
	}
}
