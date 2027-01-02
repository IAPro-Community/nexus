//go:build !windows && !(linux && cgo && gtk3)

package main

import (
	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// macOS gets the same behavior from the non-activating panel options. GTK4 has
// no equivalent hints.
func applyNexCompanionHints(application.Window, *desktop.NexV2Controller) {}

// Only GTK 3 shows the old picture in the wrong corner while the page redraws.
func holdNexPicture(application.Window, application.Rect, bool) {}

func placeNexWindow(application.Window, application.Rect) bool { return false }

func releaseNexPicture() {}

func keepFocusWhile(show func()) { show() }
