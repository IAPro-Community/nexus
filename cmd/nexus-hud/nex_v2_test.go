package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestNexV2WindowOptionsFixedBoundsAndTransparentChrome(t *testing.T) {
	state := desktop.DefaultNexV2PlacementState()
	rect := application.Rect{X: 1200, Y: 700, Width: 160, Height: 160}

	got := nexV2WindowOptions(state, rect, false)
	if got.URL != "/nex-v2.html" {
		t.Fatalf("unexpected Nex 2.0 URL %q", got.URL)
	}
	if !got.Frameless || got.BackgroundType != application.BackgroundTypeTransparent || got.BackgroundColour.Alpha != 0 {
		t.Fatalf("Nex 2.0 window must be frameless and transparent: %+v", got)
	}
	if !got.Windows.DisableFramelessWindowDecorations || !got.Mac.DisableShadow || !got.Linux.WindowIsTranslucent {
		t.Fatalf("Nex 2.0 must enforce cross-platform transparent chrome: %+v", got)
	}
	if got.Width != 160 || got.Height != 160 || got.MinWidth != 128 || got.MinHeight != 48 || got.MaxWidth != 540 || got.MaxHeight != 620 {
		t.Fatalf("Nex 2.0 production window bounds mismatch: %+v", got)
	}

	lab := nexV2WindowOptions(state, rect, true)
	if lab.URL != "/nex-v2.html?lab=1" || lab.Width < 380 || lab.Height < 340 {
		t.Fatalf("unexpected Nex 2.0 lab options: %+v", lab)
	}
}

func TestNexV2GlobalShortcutRegistrationPolicy(t *testing.T) {
	t.Run("supported platform registers the requested shortcut", func(t *testing.T) {
		controller := desktop.NewNexV2Controller(
			desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
			desktop.NexV2PlatformCapabilities{Platform: "windows", GlobalHotkey: true},
			desktop.NexV2WindowHooks{},
		)
		var gotAccelerator string
		var gotCallback func()
		callbackCalled := false
		calls := 0
		err := registerNexV2GlobalShortcut(controller, func(accelerator string, callback func()) error {
			calls++
			gotAccelerator = accelerator
			gotCallback = callback
			return nil
		}, func() { callbackCalled = true })
		if err != nil {
			t.Fatal(err)
		}
		if calls != 1 || gotAccelerator != "CmdOrCtrl+Alt+Shift+N" || gotCallback == nil {
			t.Fatalf("registration calls=%d accelerator=%q callbackNil=%v", calls, gotAccelerator, gotCallback == nil)
		}
		gotCallback()
		if !callbackCalled {
			t.Fatal("registered global shortcut callback was not forwarded")
		}
	})

	t.Run("Wayland keeps the tray and focused-window fallback", func(t *testing.T) {
		controller := desktop.NewNexV2Controller(
			desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
			desktop.NexV2PlatformCapabilities{
				Platform:           "linux",
				Session:            "wayland",
				GlobalHotkeyReason: "use tray or focused-window shortcut",
			},
			desktop.NexV2WindowHooks{},
		)
		calls := 0
		err := registerNexV2GlobalShortcut(controller, func(string, func()) error {
			calls++
			return nil
		}, func() {})
		if err != nil || calls != 0 {
			t.Fatalf("unsupported session attempted registration: calls=%d err=%v", calls, err)
		}
		caps := controller.GetCapabilities()
		if caps.GlobalHotkey || !strings.Contains(caps.GlobalHotkeyReason, "tray") {
			t.Fatalf("Wayland fallback capability is not honest: %+v", caps)
		}
	})

	t.Run("registration error downgrades UI capability and retains fallback", func(t *testing.T) {
		controller := desktop.NewNexV2Controller(
			desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
			desktop.NexV2PlatformCapabilities{Platform: "darwin", GlobalHotkey: true},
			desktop.NexV2WindowHooks{},
		)
		registerErr := errors.New("shortcut already registered")
		err := registerNexV2GlobalShortcut(controller, func(string, func()) error {
			return registerErr
		}, func() {})
		if !errors.Is(err, registerErr) {
			t.Fatalf("registration error=%v, want %v", err, registerErr)
		}
		caps := controller.GetCapabilities()
		if caps.GlobalHotkey || !strings.Contains(caps.GlobalHotkeyReason, "tray recovery") {
			t.Fatalf("registration failure did not expose fallback: %+v", caps)
		}

		asyncController := desktop.NewNexV2Controller(
			desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state-async.json")),
			desktop.NexV2PlatformCapabilities{Platform: "linux", Session: "x11", GlobalHotkey: true},
			desktop.NexV2WindowHooks{},
		)
		if !handleNexV2GlobalShortcutError(asyncController, errors.New(`failed to register global shortcut "Ctrl+Shift+n": conflict`)) {
			t.Fatal("deferred Wails OS registration failure was not recognized")
		}
		if asyncController.GetCapabilities().GlobalHotkey {
			t.Fatal("deferred OS registration failure must downgrade the UI capability")
		}
		if handleNexV2GlobalShortcutError(asyncController, errors.New("unrelated Wails error")) {
			t.Fatal("unrelated Wails error was treated as a shortcut failure")
		}
	})
}

func TestReconcileNexV2DisplayUsesControllerDisplayChange(t *testing.T) {
	controller := desktop.NewNexV2Controller(
		desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		desktop.NexV2PlatformCapabilities{Platform: "linux", Session: "x11", GlobalPositioning: true},
		desktop.NexV2WindowHooks{},
	)

	reconcileNexV2Display(controller, []desktop.DisplayDescriptor{{
		ID:          "DP-2",
		WorkArea:    application.Rect{X: 1920, Y: 0, Width: 1920, Height: 1080},
		ScaleFactor: 1.5,
		Primary:     true,
	}})
	if got := controller.GetPresenceState().Placement.DisplayID; got != "DP-2" {
		t.Fatalf("reconciled display id=%q, want DP-2", got)
	}
}

func TestNexV2WindowShowRestoresOnceAndReconcilesSubsequentShows(t *testing.T) {
	var restorer desktop.NexV2StartupRestorer
	restoreCalls := 0
	reconcileCalls := 0
	geometryApplications := 0
	restore := func() {
		restoreCalls++
		geometryApplications++
	}
	reconcile := func() {
		reconcileCalls++
		geometryApplications++
	}

	for range 3 {
		handleNexV2WindowShow(&restorer, false, restore, reconcile)
	}

	if restoreCalls != 1 {
		t.Fatalf("startup geometry restore calls=%d, want 1", restoreCalls)
	}
	if reconcileCalls != 2 {
		t.Fatalf("later show reconciliations=%d, want 2", reconcileCalls)
	}
	if geometryApplications != 3 {
		t.Fatalf("geometry applications=%d for 3 show events, want exactly 1 per event", geometryApplications)
	}
}

func TestNexV2WindowShowSkipsDisplayReconciliationInLabMode(t *testing.T) {
	var restorer desktop.NexV2StartupRestorer
	restoreCalls := 0
	reconcileCalls := 0
	restore := func() { restoreCalls++ }
	reconcile := func() { reconcileCalls++ }

	for range 3 {
		handleNexV2WindowShow(&restorer, true, restore, reconcile)
	}

	if restoreCalls != 1 {
		t.Fatalf("startup callback calls=%d, want the once-only callback", restoreCalls)
	}
	if reconcileCalls != 0 {
		t.Fatalf("lab mode reconciled/persisted display layout %d times", reconcileCalls)
	}
}

func TestNexV2HibernateResetsTransientSurfaceState(t *testing.T) {
	controller := desktop.NewNexV2Controller(
		desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "nex-v2-state.json")),
		desktop.NexV2PlatformCapabilities{Platform: "linux", Session: "x11", GlobalPositioning: true},
		desktop.NexV2WindowHooks{},
	)
	if _, err := controller.SetPanelOpen(true); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.SetSettingsOpen(true); err != nil {
		t.Fatal(err)
	}

	resetNexV2TransientSurfaceState(controller)

	if controller.GetPanelOpen() {
		t.Fatal("hibernation must close transient panel state before creating a new webview")
	}
	if controller.GetSettingsOpen() {
		t.Fatal("hibernation must close transient settings state before creating a new webview")
	}
}

func TestNexScreensMovedFollowsAreaAndIgnoresAnEmptyDesktop(t *testing.T) {
	screen := func(width, top int) []*application.Screen {
		return []*application.Screen{{ID: "0", ScaleFactor: 1, IsPrimary: true, WorkArea: application.Rect{Y: top, Width: width, Height: 900 - top}}}
	}
	for name, tc := range map[string]struct {
		before, after []*application.Screen
		want          bool
	}{
		"first screen after starting with none": {nil, screen(1440, 0), true},
		"desktop panel takes its strip":         {screen(1440, 0), screen(1440, 32), true},
		"another resolution":                    {screen(1440, 32), screen(1920, 32), true},
		"same screen again":                     {screen(1440, 32), screen(1440, 32), false},
		"every screen gone":                     {screen(1440, 32), nil, false},
	} {
		if got := nexScreensMoved(tc.before, tc.after); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}
