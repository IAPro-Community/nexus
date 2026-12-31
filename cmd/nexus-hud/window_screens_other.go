//go:build !(linux && cgo && gtk3)

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Elsewhere the screens are read again when the window shows, its scale changes
// or the system wakes up.
func watchNexScreens(func([]*application.Screen)) {}
