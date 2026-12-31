package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/IAPro-Community/nexus/internal/hudlink"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const nexV2GlobalHotkeyAccelerator = "CmdOrCtrl+Alt+Shift+N"

type nexV2GlobalShortcutRegister func(accelerator string, callback func()) error

func nexV2WindowOptions(state desktop.NexV2PlacementState, rect application.Rect, labMode bool) application.WebviewWindowOptions {
	url := "/nex-v2.html"
	width := rect.Width
	height := rect.Height
	minW := 128
	minH := 48
	maxW := 540
	maxH := 620
	if labMode {
		url = "/nex-v2.html?lab=1"
		if width < 380 {
			width = 380
		}
		if height < 340 {
			height = 340
		}
		minW = width
		minH = height
		maxW = 640
		maxH = 480
	}
	return application.WebviewWindowOptions{
		Name:      desktop.NexV2WindowName,
		Title:     "Nexus · Nex 2.0",
		Width:     width,
		Height:    height,
		MinWidth:  minW,
		MinHeight: minH,
		MaxWidth:  maxW,
		MaxHeight: maxH,
		URL:       url,
		Frameless: true,
		Hidden:    false,
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
		},
		Mac: application.MacWindow{
			DisableShadow: true,
			CornerType:    application.MacWindowCornerTypeSquare,
		},
		Linux: application.LinuxWindow{
			WindowIsTranslucent: true,
		},
		AlwaysOnTop:                state.AlwaysOnTop,
		InitialPosition:            application.WindowXY,
		X:                          rect.X,
		Y:                          rect.Y,
		BackgroundType:             application.BackgroundTypeTransparent,
		BackgroundColour:           application.NewRGBA(15, 17, 23, 0),
		DefaultContextMenuDisabled: true,
	}
}

type nexV2WindowHost struct {
	mu                  sync.Mutex
	hotkeyMu            sync.Mutex
	native              *application.App
	stateManager        *desktop.NexV2StateManager
	controller          *desktop.NexV2Controller
	caps                desktop.NexV2PlatformCapabilities
	labMode             bool
	window              application.Window
	closingForHibernate bool
}

func (h *nexV2WindowHost) Current() application.Window {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.window
}

func (h *nexV2WindowHost) IsOpen() bool {
	return h.Current() != nil
}

func (h *nexV2WindowHost) bindWindowEvents(win application.Window) {
	if win == nil {
		return
	}
	var restorer desktop.NexV2StartupRestorer
	win.OnWindowEvent(events.Common.WindowShow, func(_ *application.WindowEvent) {
		handleNexV2WindowShow(&restorer, h.labMode, func() {
			if h.native == nil || h.labMode {
				return
			}
			screens := h.native.Screen.GetAll()
			displays := nexV2DisplayDescriptors(h.native, screens)
			if h.controller != nil && len(displays) > 0 {
				reconcileNexV2Display(h.controller, displays)
				return
			}
			currentPresence := h.stateManager.Load()
			panelOpen := h.controller != nil && h.controller.GetPanelOpen()
			resolved := desktop.ResolveNexV2SurfaceRect(currentPresence, panelOpen, displays, h.caps.GlobalPositioning)
			win.SetSize(resolved.Width, resolved.Height)
			if h.caps.GlobalPositioning {
				win.SetPosition(resolved.X, resolved.Y)
			}
		}, h.reconcileDisplayLayout)
	})
	win.OnWindowEvent(events.Common.WindowDPIChanged, func(_ *application.WindowEvent) {
		h.reconcileDisplayLayout()
	})
	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		st := h.stateManager.Load()
		h.mu.Lock()
		allowDestroy := h.closingForHibernate || (!h.labMode && desktop.NormalizeHudMemoryMode(st.HudMemoryMode) == desktop.NexV2HudMemoryOnDemand)
		if allowDestroy {
			if h.window == win {
				h.window = nil
			}
			h.closingForHibernate = false
		}
		h.mu.Unlock()
		if allowDestroy {
			return
		}
		win.Hide()
		event.Cancel()
	})
}

// handleNexV2WindowShow applies startup geometry once, then reconciles the
// current display layout on each later show after a possible monitor change.
// The initial restore already applies geometry, so it must not be applied twice.
func handleNexV2WindowShow(restorer *desktop.NexV2StartupRestorer, labMode bool, restore, reconcile func()) {
	restored := false
	restorer.Run(func() {
		restored = true
		if restore != nil {
			restore()
		}
	})
	if !labMode && !restored && reconcile != nil {
		reconcile()
	}
}

func nexV2DisplayDescriptors(native *application.App, screens []*application.Screen) []desktop.DisplayDescriptor {
	if native == nil || len(screens) == 0 {
		return nil
	}
	primary := native.Screen.GetPrimary()
	displays := make([]desktop.DisplayDescriptor, 0, len(screens))
	for _, screen := range screens {
		if screen == nil {
			continue
		}
		displays = append(displays, desktop.DisplayDescriptor{
			ID:          screen.ID,
			WorkArea:    screen.WorkArea,
			ScaleFactor: screen.ScaleFactor,
			Primary:     primary != nil && screen.ID == primary.ID,
		})
	}
	return displays
}

func (h *nexV2WindowHost) reconcileDisplayLayout() {
	if h == nil || h.native == nil || h.controller == nil {
		return
	}
	reconcileNexV2Display(h.controller, nexV2DisplayDescriptors(h.native, h.native.Screen.GetAll()))
}

func reconcileNexV2Display(controller *desktop.NexV2Controller, displays []desktop.DisplayDescriptor) {
	if controller == nil || len(displays) == 0 {
		return
	}
	controller.HandleDisplayChange(displays)
}

func registerNexV2DisplayLifecycleHooks(native *application.App, host *nexV2WindowHost) {
	if native == nil || host == nil {
		return
	}
	native.Event.OnApplicationEvent(events.Common.SystemDidWake, func(_ *application.ApplicationEvent) {
		host.reconcileDisplayLayout()
	})
	// Wails v3 listeners for macOS display-topology events run concurrently
	// with its internal screen-cache refresh, so there is no safe post-refresh
	// callback here. WindowShow and per-window DPI changes remain safe refresh
	// points; macOS/Linux topology changes without those lifecycle events cannot
	// be observed through the public Wails API in this version.
}

func (h *nexV2WindowHost) newWindowDirect() (application.Window, error) {
	if h.native == nil {
		return nil, fmt.Errorf("native application unavailable")
	}
	presence := h.stateManager.Load()
	panelOpen := h.controller != nil && h.controller.GetPanelOpen()
	initialRect := desktop.ResolveNexV2SurfaceRect(presence, panelOpen, nil, h.caps.GlobalPositioning)
	win := h.native.Window.NewWithOptions(nexV2WindowOptions(presence.Placement, initialRect, h.labMode))
	if win == nil {
		return nil, fmt.Errorf("failed to create Nex 2.0 WebviewWindow")
	}
	h.bindWindowEvents(win)
	h.mu.Lock()
	h.window = win
	h.closingForHibernate = false
	h.mu.Unlock()
	return win, nil
}

func (h *nexV2WindowHost) EnsureOpen() error {
	return application.InvokeSyncWithError(h.ensureOpenDirect)
}

func (h *nexV2WindowHost) ensureOpenDirect() error {
	if win := h.Current(); win != nil {
		win.Show()
		win.Restore()
		win.Focus()
		return nil
	}
	win, err := h.newWindowDirect()
	if err != nil {
		return err
	}
	win.Show()
	win.Focus()
	return nil
}

func (h *nexV2WindowHost) Close() error {
	return application.InvokeSyncWithError(h.closeDirect)
}

func (h *nexV2WindowHost) closeDirect() error {
	win := h.Current()
	if win == nil {
		return nil
	}
	h.mu.Lock()
	h.closingForHibernate = true
	h.mu.Unlock()
	win.Close()
	h.mu.Lock()
	if h.window == win {
		h.window = nil
	}
	h.closingForHibernate = false
	h.mu.Unlock()
	return nil
}

func resetNexV2TransientSurfaceState(controller *desktop.NexV2Controller) {
	if controller == nil {
		return
	}
	controller.ResetTransientSurfaceState()
}

func (h *nexV2WindowHost) ToggleFromGlobalHotkey() error {
	h.hotkeyMu.Lock()
	defer h.hotkeyMu.Unlock()
	return application.InvokeSyncWithError(func() error {
		win := h.Current()
		visible := win != nil && win.IsVisible()
		focused := win != nil && win.IsFocused()
		if h.controller == nil {
			return h.ensureOpenDirect()
		}
		switch h.controller.GlobalHotkeyToggleAction(visible, focused) {
		case desktop.NexV2HotkeyShowAndFocus:
			return h.ensureOpenDirect()
		case desktop.NexV2HotkeyHide:
			if win != nil {
				win.Hide()
			}
			return nil
		case desktop.NexV2HotkeyHibernate:
			resetNexV2TransientSurfaceState(h.controller)
			return h.closeDirect()
		default:
			return fmt.Errorf("unknown Nex 2.0 hotkey toggle action")
		}
	})
}

func registerNexV2GlobalShortcut(
	controller *desktop.NexV2Controller,
	register nexV2GlobalShortcutRegister,
	callback func(),
) error {
	if controller == nil {
		return fmt.Errorf("nex 2.0 controller unavailable")
	}
	if !controller.GetCapabilities().GlobalHotkey {
		return nil
	}
	if register == nil {
		err := fmt.Errorf("native global shortcut registrar unavailable")
		controller.RecordGlobalHotkeyRegistrationFailure(nexV2GlobalHotkeyFallbackReason(err))
		return err
	}
	if err := register(nexV2GlobalHotkeyAccelerator, callback); err != nil {
		controller.RecordGlobalHotkeyRegistrationFailure(nexV2GlobalHotkeyFallbackReason(err))
		return err
	}
	return nil
}

func nexV2GlobalHotkeyFallbackReason(err error) string {
	if err == nil {
		return "Global shortcut unavailable; use tray recovery or the focused-window shortcut."
	}
	return fmt.Sprintf("Global shortcut registration failed: %v; use tray recovery or the focused-window shortcut.", err)
}

func handleNexV2GlobalShortcutError(controller *desktop.NexV2Controller, err error) bool {
	if controller == nil || err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	if !strings.Contains(message, "global shortcut") || !strings.Contains(message, "shift+n") {
		return false
	}
	controller.RecordGlobalHotkeyRegistrationFailure(nexV2GlobalHotkeyFallbackReason(err))
	return true
}

func shouldOpenNexV2OnSecondInstance(args []string, mode string, labMode bool) bool {
	if !labMode && desktop.NormalizeHudMemoryMode(mode) == desktop.NexV2HudMemoryOnDemand && hudlink.Linked(args, nil) {
		return false
	}
	return true
}

func runNexV2HUD(backend *desktop.SharedBackend, desktopApp *desktop.App, linked bool) {
	labMode := os.Getenv("NEXUS_HUD_LAB") == "1"
	instanceID := hudSingleInstanceID
	if labMode {
		instanceID = fmt.Sprintf("com.iapro.nexus.hud.lab.p%d", os.Getpid())
	}

	stateManager := desktop.NewNexV2StateManager("")
	presence := stateManager.Load()
	caps := desktop.DefaultNexV2Capabilities()
	if labMode {
		caps.GlobalHotkey = false
		caps.GlobalHotkeyReason = "Global hotkey registration is disabled in the NEX lab; use tray recovery or the focused-window shortcut."
	}

	host := &nexV2WindowHost{
		stateManager: stateManager,
		caps:         caps,
		labMode:      labMode,
	}
	var native *application.App
	collectDisplays := func() []desktop.DisplayDescriptor {
		if native == nil {
			return nil
		}
		return nexV2DisplayDescriptors(native, native.Screen.GetAll())
	}
	controller := desktop.NewNexV2Controller(stateManager, caps, desktop.NexV2WindowHooks{
		ApplyRect: func(rect application.Rect) {
			window := host.Current()
			if window == nil || labMode {
				return
			}
			window.SetSize(rect.Width, rect.Height)
			if caps.GlobalPositioning {
				window.SetPosition(rect.X, rect.Y)
			}
		},
		SetAlwaysOnTop: func(enabled bool) {
			if window := host.Current(); window != nil {
				window.SetAlwaysOnTop(enabled)
			}
		},
		SetVisible: func(visible bool) {
			if visible {
				_ = host.EnsureOpen()
				return
			}
			if desktop.NormalizeHudMemoryMode(stateManager.Load().HudMemoryMode) == desktop.NexV2HudMemoryOnDemand && !labMode {
				_ = host.Close()
				return
			}
			if window := host.Current(); window != nil {
				window.Hide()
			}
		},
		GetDisplays: collectDisplays,
		GetRect: func() application.Rect {
			window := host.Current()
			if window == nil {
				return application.Rect{}
			}
			x, y := window.Position()
			w, h := window.Size()
			return application.Rect{X: x, Y: y, Width: w, Height: h}
		},
	})
	host.controller = controller

	watcherCtx, stopWatcher := context.WithCancel(context.Background())

	native = application.New(application.Options{
		Name:        "Nexus · Nex 2.0",
		Description: "Nexus Nex 2.0 desktop presence",
		Icon:        desktop.NexHUDAppIcon(),
		Services: []application.Service{
			application.NewService(desktopApp),
			application.NewService(controller),
		},
		Assets: application.AssetOptions{Handler: backend.Handler, DisableLogging: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if shouldOpenNexV2OnSecondInstance(data.Args, stateManager.Load().HudMemoryMode, labMode) {
					_ = host.EnsureOpen()
				}
			},
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
			WebviewUserDataPath:           desktop.WindowsWebviewUserDataPath("hud-v2"),
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
			ApplicationID:                 "com.iapro.nexus.hud",
		},
		ErrorHandler: func(err error) {
			if handleNexV2GlobalShortcutError(controller, err) {
				fmt.Fprintf(os.Stderr, "Nexus Nex 2.0 global hotkey unavailable; tray/window fallback remains active: %v\n", err)
				return
			}
			fmt.Fprintf(os.Stderr, "Nexus Nex 2.0 Wails warning: %v\n", err)
		},
		OnShutdown: func() {
			stopWatcher()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if backend != nil {
				_, reportHub := newCoreHUDClient(backend.ServerURL, backend.Session)
				_ = reportHub(shutdownCtx, false, false, "nex_offline")
				_ = backend.Close(shutdownCtx)
			}
		},
	})
	host.native = native
	registerNexV2DisplayLifecycleHooks(native, host)
	if !labMode {
		if err := registerNexV2GlobalShortcut(controller, native.GlobalShortcut.Register, func() {
			if err := host.ToggleFromGlobalHotkey(); err != nil {
				fmt.Fprintf(os.Stderr, "Nexus Nex 2.0 global hotkey toggle failed: %v\n", err)
			}
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Nexus Nex 2.0 global hotkey unavailable; tray/window fallback remains active: %v\n", err)
		}
	}

	if labMode || desktop.NormalizeHudMemoryMode(presence.HudMemoryMode) == desktop.NexV2HudMemoryPersistent {
		if _, err := host.newWindowDirect(); err != nil {
			fmt.Fprintf(os.Stderr, "Nexus Nex 2.0 window init warning: %v\n", err)
		}
	}

	configureNexV2Tray(native, host, controller)

	fetchHUD, reportHub := newCoreHUDClient(backend.ServerURL, backend.Session)
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: controller.GetPresenceState,
		InteractionOpen: func() bool {
			return controller.GetPanelOpen() || controller.GetSettingsOpen()
		},
		WindowHost: host,
		FetchHUD:   fetchHUD,
		ReportHub:  reportHub,
	})
	go watcher.Run(watcherCtx)

	if linked && !backend.OwnsEmbeddedCore() {
		go watchLinkedCore(native, backend.ServerURL)
	}

	if err := native.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Nexus Nex 2.0 Wails v3 error: %v\n", err)
		os.Exit(1)
	}
}

func configureNexV2Tray(native *application.App, host *nexV2WindowHost, controller *desktop.NexV2Controller) {
	tray := desktop.NewNexHUDTray(native, "Nexus · Nex 2.0")
	if tray == nil || native == nil {
		return
	}
	initial := controller.GetPresenceState()
	menu := native.NewMenu()
	// A menu action changes the mode and resizes the window behind the page's
	// back, so every item tells the page to read the shell again.
	onClick := func(item *application.MenuItem, action func()) {
		item.OnClick(func(_ *application.Context) {
			action()
			native.Event.Emit(desktop.NexV2ShellChangedEvent)
		})
	}
	onClick(menu.Add(localization.T("hud.tray.avatar")), func() {
		st := controller.GetPresenceState()
		nextShow := !st.ShowAvatar
		_, _ = controller.SetShowAvatar(nextShow)
		if nextShow {
			_ = host.EnsureOpen()
		}
	})
	onClick(menu.Add(localization.T("hud.tray.panel")), func() {
		_, _ = controller.SetPanelOpen(true)
		_ = host.EnsureOpen()
	})
	onClick(menu.Add(localization.T("hud.tray.compact")), func() {
		st := controller.GetPresenceState()
		nextCompact := !st.CompactBar
		_, _ = controller.SetCompactBar(nextCompact)
		if nextCompact {
			_ = host.EnsureOpen()
		}
	})
	onDemandItem := menu.AddCheckbox(
		localization.T("hud.tray.ondemand"),
		desktop.NormalizeHudMemoryMode(initial.HudMemoryMode) == desktop.NexV2HudMemoryOnDemand,
	)
	onClick(onDemandItem, func() {
		st := controller.GetPresenceState()
		nextMode := desktop.NexV2HudMemoryPersistent
		if desktop.NormalizeHudMemoryMode(st.HudMemoryMode) == desktop.NexV2HudMemoryPersistent {
			nextMode = desktop.NexV2HudMemoryOnDemand
		}
		updated, err := controller.SetHudMemoryMode(nextMode)
		if err == nil {
			onDemandItem.SetChecked(desktop.NormalizeHudMemoryMode(updated.HudMemoryMode) == desktop.NexV2HudMemoryOnDemand)
			if desktop.NormalizeHudMemoryMode(updated.HudMemoryMode) == desktop.NexV2HudMemoryPersistent {
				_ = host.EnsureOpen()
			}
		}
	})
	dndItem := menu.AddCheckbox(localization.T("hud.tray.dnd"), initial.DoNotDisturb)
	onClick(dndItem, func() {
		st := controller.GetPresenceState()
		updated, err := controller.SetDoNotDisturb(!st.DoNotDisturb)
		if err == nil {
			dndItem.SetChecked(updated.DoNotDisturb)
		}
	})
	pausedItem := menu.AddCheckbox(localization.T("hud.tray.pause"), initial.Paused)
	onClick(pausedItem, func() {
		st := controller.GetPresenceState()
		updated, err := controller.SetPaused(!st.Paused)
		if err == nil {
			pausedItem.SetChecked(updated.Paused)
		}
	})
	// The HUD has its own login entry. Keep the switch for whoever already
	// enabled it in the previous HUD.
	autoStart, _ := native.Autostart.IsEnabled()
	autoStartItem := menu.AddCheckbox(localization.T("hud.tray.autostart"), autoStart)
	onClick(autoStartItem, func() {
		enabled, err := native.Autostart.IsEnabled()
		if err == nil {
			if enabled {
				err = native.Autostart.Disable()
			} else {
				err = native.Autostart.Enable()
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Nexus HUD autostart: %v\n", err)
		}
		current, _ := native.Autostart.IsEnabled()
		autoStartItem.SetChecked(current)
	})
	menu.Add(localization.T("tray.quit")).OnClick(func(_ *application.Context) {
		native.Quit()
	})
	tray.SetMenu(menu)
	tray.OnClick(func() {
		if window := host.Current(); window != nil && window.IsVisible() {
			if desktop.NormalizeHudMemoryMode(controller.GetPresenceState().HudMemoryMode) == desktop.NexV2HudMemoryOnDemand {
				resetNexV2TransientSurfaceState(controller)
				_ = host.Close()
				return
			}
			window.Hide()
			return
		}
		_ = host.EnsureOpen()
	})
}
