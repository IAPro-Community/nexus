package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/IAPro-Community/nexus/internal/app"
	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/IAPro-Community/nexus/internal/desktopcmd"
	"github.com/IAPro-Community/nexus/internal/hudlink"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

var desktopSingleInstanceID = "com.iapro.nexus.desktop"

func main() {
	nexusruntime.EnsureCLIPath()

	// Detached SessionHost workers reuse the current executable. Dispatch the
	// internal host command before Wails startup so the Desktop binary can
	// supervise providers without opening a second native window.
	if len(os.Args) > 1 && os.Args[1] == "__control-host" {
		if err := app.Run(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "nexus desktop control host: %v\n", err)
			os.Exit(1)
		}
		return
	}
	filteredArgs := os.Args[:1]
	launchMinimized := false
	for _, arg := range os.Args[1:] {
		if arg == "--minimized" {
			launchMinimized = true
			continue
		}
		filteredArgs = append(filteredArgs, arg)
	}
	os.Args = filteredArgs

	backend, err := desktop.OpenSharedBackend("Nexus Desktop")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize shared Nexus backend: %v\n", err)
		os.Exit(1)
	}

	// Start the linked tray HUD with the Desktop shell and keep both bound to
	// the same lifecycle (NEXUS_HUD_SPAWN=0 opts out).
	hudProc, hudErr := hudlink.Spawn()
	if hudErr != nil {
		fmt.Fprintf(os.Stderr, "nexus desktop: HUD companion unavailable: %v\n", hudErr)
	}
	if hudProc != nil {
		defer hudProc.Close()
	}

	windowManager := desktop.NewWindowStateManager("")
	windowState := windowManager.Load()
	desktopApp := desktop.NewAppForWindow(nil, windowManager, desktop.DesktopWindowName, desktop.BootstrapInfo{
		ServerURL:    backend.ServerURL,
		SessionToken: backend.Session.ID,
		CSRFToken:    backend.Session.CSRFToken,
	})

	var (
		window             application.Window
		saveMu             sync.Mutex
		saveTimer          *time.Timer
		saveStateFn        func()
		saveWindowStateNow func()
	)
	saveWindowStateNow = func() {
		if saveStateFn != nil {
			saveStateFn()
		}
	}

	native := application.New(application.Options{
		Name:        "IAPro Nexus",
		Description: "Autonomous AI Orchestrator and Workspace OS",
		Icon:        desktop.NexusAppIcon(),
		Services:    []application.Service{application.NewService(desktopApp)},
		Assets:      application.AssetOptions{Handler: backend.Handler, DisableLogging: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: desktopSingleInstanceID,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if window != nil {
					window.Show()
					window.Restore()
					window.Focus()
				}
			},
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
			WebviewUserDataPath:           desktop.WindowsWebviewUserDataPath("desktop"),
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
			ApplicationID:                 "com.iapro.nexus.desktop",
		},
		OnShutdown: func() {
			saveWindowStateNow()
			if hudProc != nil {
				hudProc.Close()
			}
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = backend.Close(shutdownCtx)
		},
	})

	windowOptions := application.WebviewWindowOptions{
		Name:                       desktop.DesktopWindowName,
		Title:                      "IAPro Nexus",
		Width:                      windowState.Width,
		Height:                     windowState.Height,
		MinWidth:                   800,
		MinHeight:                  600,
		URL:                        "/",
		BackgroundColour:           application.NewRGBA(15, 17, 23, 255),
		DefaultContextMenuDisabled: true,
		Hidden:                     launchMinimized,
		ZoomControlEnabled:         true,
	}
	if windowState.Maximized {
		windowOptions.StartState = application.WindowStateMaximised
	}
	if windowState.HasPosition() {
		windowOptions.InitialPosition = application.WindowXY
		windowOptions.X = windowState.X
		windowOptions.Y = windowState.Y
	}
	window = native.Window.NewWithOptions(windowOptions)
	if windowState.HasPosition() && !windowState.Maximized {
		var placeOnce sync.Once
		window.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
			placeOnce.Do(func() { placeWindow(native, window, windowState) })
		})
	}
	savedState := windowState
	var stateMu sync.Mutex
	saveStateFn = func() {
		stateMu.Lock()
		defer stateMu.Unlock()
		// Minimized and full-screen geometry is not the size to restore.
		if window.IsMinimised() || window.IsFullscreen() {
			return
		}
		width, height := window.Size()
		if width <= 0 || height <= 0 {
			return
		}
		x, y := window.Position()
		savedState = savedState.Observe(desktop.WindowState{
			Width:     width,
			Height:    height,
			X:         x,
			Y:         y,
			Maximized: window.IsMaximised(),
		})
		_ = windowManager.Save(savedState)
	}
	scheduleSave := func() {
		saveMu.Lock()
		defer saveMu.Unlock()
		if saveTimer != nil {
			saveTimer.Stop()
		}
		saveTimer = time.AfterFunc(400*time.Millisecond, saveStateFn)
	}
	window.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) { scheduleSave() })
	window.OnWindowEvent(events.Common.WindowDidMove, func(_ *application.WindowEvent) { scheduleSave() })
	window.OnWindowEvent(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		saveMu.Lock()
		if saveTimer != nil {
			saveTimer.Stop()
			saveTimer = nil
		}
		saveMu.Unlock()
		saveStateFn()
	})
	desktop.ConfigureNativeTray(native, window, "IAPro Nexus")

	// Another local surface (the HUD) can ask this window to open a flow. The
	// request arrives through the Core API and is delivered in-process here.
	desktopcmd.SetHandler(func(command desktopcmd.Command) bool {
		if window == nil {
			return false
		}
		window.Show()
		window.Focus()
		native.Event.Emit(desktopcmd.EventName, map[string]any{
			"action":     command.Action,
			"draft":      command.Draft,
			"project_id": command.ProjectID,
		})
		return true
	})
	defer desktopcmd.SetHandler(nil)
	if !backend.OwnsEmbeddedCore() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			if err := desktopcmd.FollowNavigation(ctx, backend.ServerURL, backend.Session.ID, backend.Session.CSRFToken); err != nil && ctx.Err() == nil {
				fmt.Fprintln(os.Stderr, "Nexus Desktop: navigation from the separate Core is unavailable")
			}
		}()
	}

	if err := native.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Wails v3 application error: %v\n", err)
		os.Exit(1)
	}
}

// placeWindow restores the saved absolute position. The Linux backend reads the
// initial position relative to the current monitor, and a display may have been
// disconnected since the last run.
func placeWindow(native *application.App, window application.Window, state desktop.WindowState) {
	screens := native.Screen.GetAll()
	areas := make([]desktop.WindowArea, 0, len(screens))
	for _, screen := range screens {
		area := screen.WorkArea
		areas = append(areas, desktop.WindowArea{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height})
	}
	if len(areas) > 0 && !state.ReachableOn(areas) {
		window.Center()
		return
	}
	if x, y := window.Position(); x != state.X || y != state.Y {
		window.SetPosition(state.X, state.Y)
	}
}
