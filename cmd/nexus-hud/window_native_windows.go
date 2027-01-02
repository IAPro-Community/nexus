//go:build windows

package main

import (
	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Taskbar and Alt+Tab are handled by the HiddenOnTaskbar window option.
func applyNexCompanionHints(application.Window, *desktop.NexV2Controller) {}

// Only GTK 3 shows the old picture in the wrong corner while the page redraws.
func holdNexPicture(application.Window, application.Rect, bool) {}

func placeNexWindow(application.Window, application.Rect) bool { return false }

func releaseNexPicture() {}

// keepFocusWhile gives the keyboard back: Wails always activates on show.
func keepFocusWhile(show func()) {
	previous := w32.GetForegroundWindow()
	show()
	if previous != 0 {
		w32.SetForegroundWindow(previous)
	}
}
