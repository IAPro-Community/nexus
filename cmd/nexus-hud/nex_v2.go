package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/IAPro-Community/nexus/internal/hudlink"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	nexV2GlobalHotkeyAccelerator = "CmdOrCtrl+Alt+Shift+N"
	nexMoveSaveDelay             = 400 * time.Millisecond
	nexRevealTimeout             = 10 * time.Second
)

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
		Title:     "Nexus · Nex",
		Width:     width,
		Height:    height,
		MinWidth:  minW,
		MinHeight: minH,
		MaxWidth:  maxW,
		MaxHeight: maxH,
		URL:       url,
		Frameless: true,
		// Shown by ensureVisibleDirect, once the native hints are in place.
		Hidden: true,
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
			HiddenOnTaskbar:                   true,
		},
		Mac: application.MacWindow{
			DisableShadow: true,
			CornerType:    application.MacWindowCornerTypeSquare,
			WindowClass:   application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{
				NonActivating:          true,
				BecomesKeyOnlyIfNeeded: true,
			},
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary |
				application.MacWindowCollectionBehaviorIgnoresCycle,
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
	moveTimer           *time.Timer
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
	win.OnWindowEvent(events.Common.WindowDidMove, func(_ *application.WindowEvent) { h.scheduleMoveSave() })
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

// refreshScreens follows a screen that was plugged in, unplugged or resized.
// With none left there is nowhere to go: Nex keeps its place for the next one.
func (h *nexV2WindowHost) refreshScreens(screens []*application.Screen) {
	if h.native == nil || !nexScreensMoved(h.native.Screen.GetAll(), screens) {
		return
	}
	if err := h.native.Screen.LayoutScreens(screens); err != nil {
		fmt.Fprintf(os.Stderr, "Nexus Nex could not read the screens: %v\n", err)
		return
	}
	if h.Current() != nil {
		h.reconcileDisplayLayout()
		// The page may have to open the speech to the other side.
		h.native.Event.Emit(desktop.NexV2ShellChangedEvent)
	}
}

// nexScreensMoved tells whether the area available to Nex is another one.
func nexScreensMoved(before, after []*application.Screen) bool {
	return len(after) > 0 && !slices.EqualFunc(before, after, func(a, b *application.Screen) bool {
		return a.ID == b.ID && a.WorkArea == b.WorkArea && a.ScaleFactor == b.ScaleFactor && a.IsPrimary == b.IsPrimary
	})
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
	// points; macOS topology changes without those lifecycle events cannot be
	// observed through the public Wails API in this version. Linux uses
	// watchNexScreens.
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
		return nil, fmt.Errorf("failed to create Nex WebviewWindow")
	}
	h.bindWindowEvents(win)
	h.mu.Lock()
	h.window = win
	h.closingForHibernate = false
	h.mu.Unlock()
	return win, nil
}

// scheduleMoveSave keeps the place where the person drops Nex. The controller
// tells a drag apart from the moves the program makes.
func (h *nexV2WindowHost) scheduleMoveSave() {
	if h.controller == nil || h.labMode {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.moveTimer != nil {
		h.moveTimer.Stop()
	}
	h.moveTimer = time.AfterFunc(nexMoveSaveDelay, func() {
		win := h.Current()
		if win == nil || !win.IsVisible() {
			return
		}
		rect := nexWindowRect(win)
		if h.controller.RecordUserMove(rect) {
			if h.native != nil {
				h.native.Event.Emit(desktop.NexV2ShellChangedEvent)
			}
		} else if back, moved := h.controller.SettleWindow(rect); moved {
			win.SetPosition(back.X, back.Y)
		}
	})
}

// placeNex sizes and places the window in one go on the main thread, or it is
// seen half way. A stroll only moves: resizing on every frame makes GTK lay out
// again.
func placeNex(win application.Window, rect application.Rect, positioned bool) {
	if win == nil {
		return
	}
	if width, height := win.Size(); width != rect.Width || height != rect.Height {
		holdNexPicture(win, rect, positioned)
		win.SetSize(rect.Width, rect.Height)
		if positioned && placeNexWindow(win, rect) {
			return
		}
	}
	if positioned {
		win.SetPosition(rect.X, rect.Y)
	}
}

func nexWindowRect(win application.Window) application.Rect {
	if win == nil {
		return application.Rect{}
	}
	x, y := win.Position()
	w, height := win.Size()
	return application.Rect{X: x, Y: y, Width: w, Height: height}
}

// EnsureVisible shows Nex without taking the keyboard from whoever is typing.
// Everything Nex does on its own goes through here; EnsureOpen is only for a
// click, the shortcut or the tray.
func (h *nexV2WindowHost) EnsureVisible() error {
	return application.InvokeSyncWithError(h.ensureVisibleDirect)
}

func (h *nexV2WindowHost) ensureVisibleDirect() error {
	return h.showDirect(false)
}

// showDirect opens the window if needed. A new one appears only when its page
// is ready: before that it would be an empty dark square on the desktop.
func (h *nexV2WindowHost) showDirect(focus bool) error {
	present := func(win application.Window) {
		if !win.IsVisible() {
			if focus {
				win.Show()
			} else {
				keepFocusWhile(func() { win.Show() })
			}
		}
		if focus {
			win.Restore()
			win.Focus()
		}
	}
	if win := h.Current(); win != nil {
		present(win)
		return nil
	}
	win, err := h.newWindowDirect()
	if err != nil {
		return err
	}
	applyNexCompanionHints(win, h.controller)
	var once sync.Once
	reveal := func() {
		once.Do(func() {
			application.InvokeSync(func() {
				if h.Current() != win {
					return
				}
				present(win)
				// GTK does not report the first show, so place Nex here too.
				if !h.labMode {
					h.reconcileDisplayLayout()
				}
			})
		})
	}
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) { reveal() })
	time.AfterFunc(nexRevealTimeout, reveal)
	return nil
}

func (h *nexV2WindowHost) EnsureOpen() error {
	return application.InvokeSyncWithError(h.ensureOpenDirect)
}

func (h *nexV2WindowHost) ensureOpenDirect() error {
	return h.showDirect(true)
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
			return fmt.Errorf("unknown Nex hotkey toggle action")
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
	// The controller calls these while it holds its lock, and the main thread
	// asks the controller things: a hook that waited for it would freeze Nex.
	var wanted atomic.Pointer[application.Rect]
	controller := desktop.NewNexV2Controller(stateManager, caps, desktop.NexV2WindowHooks{
		ApplyRect: func(rect application.Rect) {
			if host.Current() == nil || labMode || wanted.Swap(&rect) != nil {
				return
			}
			application.InvokeAsync(func() {
				if next := wanted.Swap(nil); next != nil {
					placeNex(host.Current(), *next, caps.GlobalPositioning)
				}
			})
		},
		SurfacePainted: releaseNexPicture,
		SetAlwaysOnTop: func(enabled bool) {
			if window := host.Current(); window != nil {
				application.InvokeAsync(func() { window.SetAlwaysOnTop(enabled) })
			}
		},
		SetVisible: func(visible bool) {
			// Opening asks the controller again, so it starts after the lock is free.
			go application.InvokeSync(func() {
				if visible {
					_ = host.ensureOpenDirect()
					return
				}
				if desktop.NormalizeHudMemoryMode(stateManager.Load().HudMemoryMode) == desktop.NexV2HudMemoryOnDemand && !labMode {
					_ = host.closeDirect()
					return
				}
				if window := host.Current(); window != nil {
					window.Hide()
				}
			})
		},
		GetDisplays: collectDisplays,
		GetRect: func() application.Rect {
			return nexWindowRect(host.Current())
		},
	})
	host.controller = controller

	watcherCtx, stopWatcher := context.WithCancel(context.Background())

	native = application.New(application.Options{
		Name:        "Nexus · Nex",
		Description: "Nex, the Nexus desktop companion",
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
				fmt.Fprintf(os.Stderr, "Nexus Nex global hotkey unavailable; tray/window fallback remains active: %v\n", err)
				return
			}
			fmt.Fprintf(os.Stderr, "Nexus Nex Wails warning: %v\n", err)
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
				fmt.Fprintf(os.Stderr, "Nexus Nex global hotkey toggle failed: %v\n", err)
			}
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Nexus Nex global hotkey unavailable; tray/window fallback remains active: %v\n", err)
		}
	}

	if !labMode {
		native.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(_ *application.ApplicationEvent) {
			application.InvokeAsync(func() { watchNexScreens(host.refreshScreens) })
		})
	}

	if labMode || desktop.NormalizeHudMemoryMode(presence.HudMemoryMode) == desktop.NexV2HudMemoryPersistent {
		native.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(_ *application.ApplicationEvent) {
			if err := host.EnsureVisible(); err != nil {
				fmt.Fprintf(os.Stderr, "Nexus Nex window init warning: %v\n", err)
			}
		})
	}

	configureNexV2Tray(native, host, controller)

	fetchHUD, reportHub := newCoreHUDClient(backend.ServerURL, backend.Session)
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: controller.GetPresenceState,
		InteractionOpen: func() bool {
			return controller.GetPanelOpen() || controller.GetSettingsOpen() || controller.GetCardOpen()
		},
		WindowHost: host,
		FetchHUD:   fetchHUD,
		ReportHub:  reportHub,
		OnFactsChanged: func() {
			native.Event.Emit(desktop.NexFactsChangedEvent)
		},
	})
	go watcher.Run(watcherCtx)
	if !labMode {
		go newNexStrollRunner(controller, func() bool {
			window := host.Current()
			return window != nil && window.IsVisible()
		}, func(direction int) {
			native.Event.Emit(desktop.NexStrollEvent, direction)
		}).Run(watcherCtx)
	}

	if linked && !backend.OwnsEmbeddedCore() {
		go watchLinkedCore(native, backend.ServerURL)
	}

	if err := native.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Nexus Nex Wails v3 error: %v\n", err)
		os.Exit(1)
	}
}

func configureNexV2Tray(native *application.App, host *nexV2WindowHost, controller *desktop.NexV2Controller) {
	tray := desktop.NewNexHUDTray(native, "Nexus · Nex")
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
