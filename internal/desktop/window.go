package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// WindowState persists the window geometry and layout state across restarts.
type WindowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Maximized bool `json:"maximized"`
}

// Observe returns the state to persist for the current window. Maximized
// geometry belongs to the display, so only the flag changes and the last
// normal size and position stay available for un-maximizing.
func (s WindowState) Observe(current WindowState) WindowState {
	if current.Maximized {
		s.Maximized = true
		return s
	}
	return current
}

// HasPosition reports whether a position was saved. The zero value means the
// window was never placed, so it keeps the default centered start.
func (s WindowState) HasPosition() bool {
	return s.X != 0 || s.Y != 0
}

// ReachableOn reports whether enough of the title bar falls inside one of the
// given work areas for the user to grab the window after a display change.
func (s WindowState) ReachableOn(areas []WindowArea) bool {
	const grip = 80
	for _, area := range areas {
		if s.X+s.Width >= area.X+grip && s.X <= area.X+area.Width-grip &&
			s.Y >= area.Y-grip/4 && s.Y <= area.Y+area.Height-grip/2 {
			return true
		}
	}
	return false
}

// WindowArea is a display work area in the same coordinates as WindowState.
type WindowArea struct {
	X, Y, Width, Height int
}

// WindowStateManager safely loads and saves window geometry.
type WindowStateManager struct {
	mu       sync.RWMutex
	filePath string
}

// NewWindowStateManager initializes a WindowStateManager with a given state file path.
func NewWindowStateManager(filePath string) *WindowStateManager {
	if filePath == "" {
		home, _ := os.UserHomeDir()
		filePath = filepath.Join(home, ".local", "share", "iapro-nexus", "window-state.json")
	}
	return &WindowStateManager{filePath: filePath}
}

// Load reads the window state, returning sensible defaults if missing or corrupted.
func (m *WindowStateManager) Load() WindowState {
	m.mu.RLock()
	defer m.mu.RUnlock()

	defaultState := WindowState{
		Width:     1280,
		Height:    800,
		Maximized: false,
	}

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return defaultState
	}

	var state WindowState
	if err := json.Unmarshal(data, &state); err != nil {
		return defaultState
	}

	if state.Width < 640 {
		state.Width = 1280
	}
	if state.Height < 480 {
		state.Height = 800
	}

	return state
}

// Save persists the window state to disk.
func (m *WindowStateManager) Save(state WindowState) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(m.filePath), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.filePath, data, 0644)
}
