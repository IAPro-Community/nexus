package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/IAPro-Community/nexus/internal/app"
	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/IAPro-Community/nexus/internal/hudlink"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var hudSingleInstanceID = "com.iapro.nexus.hud"

func main() {
	// HUD can also be the binary that spawned a detached SessionHost. Handle
	// the internal worker command before creating the Wails surface.
	if len(os.Args) > 1 && os.Args[1] == "__control-host" {
		if err := app.Run(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "nexus HUD control host: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// A HUD attached to an already-running Web Core does not initialize its own
	// app.Core, so resolve the saved language in this process before any toast.
	appConfig, _ := config.LoadConfig()
	localization.Set(localization.Resolve("", appConfig.Language))

	// Nex is the only native HUD. Turned off, there is nothing to show, so
	// leave before opening a backend.
	if !desktop.NexV2DesktopEnabled() {
		fmt.Fprintln(os.Stderr, "Nexus HUD is turned off (NEX_V2).")
		return
	}

	if runtime.GOOS == "linux" {
		desktop.PreferXWayland(desktop.XServerReachable)
	}

	// Linked mode: started as a companion of a Nexus workspace surface. The
	// HUD follows its core out (see watchLinkedCore) and stays distinguishable
	// from a standalone or login-autostart launch.
	linked := hudlink.Linked(os.Args[1:], os.Getenv)

	backend, err := desktop.OpenSharedBackend("Nexus HUD")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize shared Nexus backend: %v\n", err)
		os.Exit(1)
	}
	preferencesStore, preferencesErr := nexus.OpenStore()
	if preferencesErr != nil {
		fmt.Fprintf(os.Stderr, "Failed to load Nexus HUD notification preferences: %v\n", preferencesErr)
	} else {
		defer preferencesStore.Close()
		if err := nexus.ApplyNativeNotificationPreferencesFromStore(preferencesStore); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to apply Nexus HUD notification preferences: %v\n", err)
		}
	}
	notificationCtx, stopNotifications := context.WithCancel(context.Background())
	preferencesSyncDone := make(chan struct{})
	if preferencesStore == nil {
		close(preferencesSyncDone)
	} else {
		go func() {
			defer close(preferencesSyncDone)
			watchHUDNotificationPreferences(notificationCtx, preferencesStore)
		}()
	}
	defer func() {
		stopNotifications()
		<-preferencesSyncDone
	}()

	desktopApp := desktop.NewAppForWindow(nil, desktop.NewWindowStateManager(""), desktop.HUDWindowName, desktop.BootstrapInfo{
		ServerURL:    backend.ServerURL,
		SessionToken: backend.Session.ID,
		CSRFToken:    backend.Session.CSRFToken,
	})
	runNexV2HUD(backend, desktopApp, linked)
}

func watchHUDNotificationPreferences(ctx context.Context, preferencesStore *store.Store) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			preferences, err := preferencesStore.GetCapacityPreferences()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to refresh Nexus HUD notification preferences: %v\n", err)
				continue
			}
			nexus.ApplyNativeNotificationPreferences(preferences)
		}
	}
}

// watchLinkedCore keeps the HUD bound to the Nexus core that launched it: the
// listen file for that exact core URL must stay live, so when the companion
// core stops (or dies hard) the HUD follows even if another local core exists.
func watchLinkedCore(app *application.App, coreURL string) {
	const (
		startGrace    = 20 * time.Second
		probeInterval = 3 * time.Second
		maxFailures   = 4
	)
	time.Sleep(startGrace)
	failures := 0
	for {
		time.Sleep(probeInterval)
		if _, err := web.ListenStateForURL(coreURL); err != nil {
			failures++
			if failures >= maxFailures {
				app.Quit()
				return
			}
			continue
		}
		failures = 0
	}
}
