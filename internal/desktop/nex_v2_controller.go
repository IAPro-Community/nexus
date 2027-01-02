package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// NexV2PresenceState persists user preferences for the Nex 2.0 shell in its
// own file (nex-v2-state.json), never mutating legacy hud-window-state.json.
type NexV2PresenceState struct {
	Placement               NexV2PlacementState `json:"placement"`
	ShowAvatar              bool                `json:"showAvatar"`
	CompactBar              bool                `json:"compactBar"`
	DoNotDisturb            bool                `json:"doNotDisturb"`
	PrivacyMode             bool                `json:"privacyMode"`
	Paused                  bool                `json:"paused"`
	ReducedMotion           bool                `json:"reducedMotion"`
	Hotkey                  string              `json:"hotkey"`
	RespectFullscreen       bool                `json:"respectFullscreen"`
	NotificationLevel       string              `json:"notificationLevel"`
	NotificationCooldownSec int                 `json:"notificationCooldownSec"`
	HudMemoryMode           string              `json:"hudMemoryMode"`
	TalkLevel               string              `json:"talkLevel"`
	Stroll                  bool                `json:"stroll"`
	QuietStart              string              `json:"quietStart"`
	QuietEnd                string              `json:"quietEnd"`
	HushUntil               int64               `json:"hushUntil,omitempty"`
	SchemaVersion           int                 `json:"schemaVersion"`
}

const (
	NexV2NotifLevelAll       = "all"
	NexV2NotifLevelImportant = "important"
	NexV2NotifLevelCritical  = "critical"
	NexV2NotifLevelQuiet     = "quiet"

	NexV2HudMemoryOnDemand   = "ondemand"
	NexV2HudMemoryPersistent = "persistent"
)

// NexV2PlatformCapabilities reports honest OS/compositor capabilities so the UI
// adapts cleanly on Wayland without invasive hacks.
type NexV2PlatformCapabilities struct {
	GlobalPositioning  bool   `json:"globalPositioning"`
	ClickThrough       bool   `json:"clickThrough"`
	GlobalHotkey       bool   `json:"globalHotkey"`
	GlobalHotkeyReason string `json:"globalHotkeyReason,omitempty"`
	SecondaryWindow    bool   `json:"secondaryWindow"`
	Tray               bool   `json:"tray"`
	AutoStart          bool   `json:"autoStart"`
	Platform           string `json:"platform"`
	Session            string `json:"session,omitempty"`
}

type NexV2HotkeyToggleAction string

const (
	NexV2HotkeyShowAndFocus NexV2HotkeyToggleAction = "show_focus"
	NexV2HotkeyHide         NexV2HotkeyToggleAction = "hide"
	NexV2HotkeyHibernate    NexV2HotkeyToggleAction = "hibernate"
)

func DefaultNexV2PresenceState() NexV2PresenceState {
	return NexV2PresenceState{
		Placement:               DefaultNexV2PlacementState(),
		ShowAvatar:              true,
		CompactBar:              false,
		DoNotDisturb:            false,
		Paused:                  false,
		ReducedMotion:           false,
		Hotkey:                  NexV2HotkeyLabel(runtime.GOOS),
		RespectFullscreen:       true,
		NotificationLevel:       NexV2NotifLevelImportant,
		NotificationCooldownSec: 30,
		HudMemoryMode:           NexV2HudMemoryPersistent,
		TalkLevel:               NexTalkChatty,
		Stroll:                  true,
		QuietStart:              nexDefaultQuietStart,
		QuietEnd:                nexDefaultQuietEnd,
		SchemaVersion:           nexPresenceSchema,
	}
}

func NormalizeNotificationLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case NexV2NotifLevelAll, NexV2NotifLevelImportant, NexV2NotifLevelCritical, NexV2NotifLevelQuiet:
		return strings.ToLower(strings.TrimSpace(level))
	default:
		return NexV2NotifLevelImportant
	}
}

func NormalizeNotificationCooldown(seconds int) int {
	switch seconds {
	case 0, 30, 120, 300:
		return seconds
	default:
		return 30
	}
}

func NormalizeHudMemoryMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case NexV2HudMemoryPersistent:
		return NexV2HudMemoryPersistent
	default:
		return NexV2HudMemoryOnDemand
	}
}

// NexV2HotkeyLabel formats the persisted shortcut using the platform modifier
// that Wails resolves for CmdOrCtrl.
func NexV2HotkeyLabel(platform string) string {
	if strings.EqualFold(strings.TrimSpace(platform), "darwin") {
		return "Cmd+Option+Shift+N"
	}
	return "Ctrl+Alt+Shift+N"
}

func normalizeNexV2HotkeyLabel(platform, _ string) string {
	// NEX 2.0 currently exposes one fixed shortcut. Ignore stale or manually
	// edited labels so the UI and focused-window fallback match Wails' binding.
	return NexV2HotkeyLabel(platform)
}

func normalizeNexV2PresenceState(state NexV2PresenceState) NexV2PresenceState {
	if _, ok := ResolveNexV2Preset(state.Placement.PresetID); !ok {
		state.Placement.PresetID = "standard"
	}
	switch state.Placement.Anchor {
	case NexV2AnchorTopLeft, NexV2AnchorTopRight, NexV2AnchorBottomLeft, NexV2AnchorBottomRight, NexV2AnchorCustom:
	default:
		state.Placement.Anchor = NexV2AnchorBottomRight
	}
	state.Placement.ScaleFactor = NormalizeScaleFactor(state.Placement.ScaleFactor)
	state.Hotkey = normalizeNexV2HotkeyLabel(runtime.GOOS, state.Hotkey)
	state.NotificationLevel = NormalizeNotificationLevel(state.NotificationLevel)
	// Preserve explicit 0 ("immediate"), normalize invalid negative or unconfigured values.
	switch state.NotificationCooldownSec {
	case 0, 30, 120, 300:
	default:
		state.NotificationCooldownSec = 30
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("NEXUS_HUD_MODE")), NexV2HudMemoryPersistent) {
		state.HudMemoryMode = NexV2HudMemoryPersistent
	} else {
		state.HudMemoryMode = NormalizeHudMemoryMode(state.HudMemoryMode)
	}
	return normalizeNexCompanion(state)
}

// DefaultNexV2Capabilities resolves conservative platform capabilities before
// Wails startup completes.
func DefaultNexV2Capabilities() NexV2PlatformCapabilities {
	caps := NexV2PlatformCapabilities{
		Tray:            true,
		AutoStart:       runtime.GOOS == "linux" || runtime.GOOS == "windows" || runtime.GOOS == "darwin",
		Platform:        runtime.GOOS,
		SecondaryWindow: true,
	}
	switch runtime.GOOS {
	case "windows", "darwin":
		caps.GlobalPositioning = true
	case "linux":
		caps.Session = desktopSession()
		if caps.Session == "wayland" {
			caps.GlobalPositioning = false
			caps.SecondaryWindow = false
			caps.GlobalHotkeyReason = "Global hotkeys, positioning, and click-through are restricted by the Wayland compositor; use tray recovery or anchored panel."
		} else {
			caps.GlobalPositioning = true
			caps.SecondaryWindow = true
		}
	}
	caps.GlobalHotkey, caps.GlobalHotkeyReason = NexV2GlobalHotkeyCapability(caps.Platform, caps.Session)
	return caps
}

// NexV2GlobalHotkeyCapability reports whether the native Wails global shortcut
// backend is supported on the requested platform/session. Linux is deliberately
// limited to X11; Wayland and unknown sessions keep the tray/window fallback.
func NexV2GlobalHotkeyCapability(platform, session string) (bool, string) {
	platform = strings.ToLower(strings.TrimSpace(platform))
	session = strings.ToLower(strings.TrimSpace(session))
	switch platform {
	case "windows", "darwin":
		return true, ""
	case "linux":
		switch session {
		case "x11":
			return true, ""
		case "wayland":
			return false, "Global hotkeys are unavailable on Wayland; use tray recovery or the focused-window shortcut."
		default:
			return false, "Global hotkeys are unavailable for the unknown Linux display session; use tray recovery or the focused-window shortcut."
		}
	default:
		return false, "Global hotkeys are unavailable on this platform; use tray recovery or the focused-window shortcut."
	}
}

// NexV2StateManager reads and writes nex-v2-state.json atomically.
type NexV2StateManager struct {
	mu       sync.RWMutex
	filePath string
}

func NewNexV2StateManager(filePath string) *NexV2StateManager {
	if strings.TrimSpace(filePath) == "" {
		dataDir, err := config.DataDir()
		if err != nil || strings.TrimSpace(dataDir) == "" {
			dataDir = filepath.Join(os.TempDir(), "iapro-nexus")
		}
		filePath = filepath.Join(dataDir, "nex-v2-state.json")
	}
	return &NexV2StateManager{filePath: filePath}
}

func (m *NexV2StateManager) Load() NexV2PresenceState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	raw, err := os.ReadFile(m.filePath)
	if err != nil {
		state := DefaultNexV2PresenceState()
		if errors.Is(err, os.ErrNotExist) {
			adoptPreviousHUDPlacement(&state, filepath.Join(filepath.Dir(m.filePath), "hud-window-state.json"))
		}
		return state
	}
	var state NexV2PresenceState
	if err := json.Unmarshal(raw, &state); err != nil {
		return DefaultNexV2PresenceState()
	}
	return normalizeNexV2PresenceState(upgradeNexPresence(state))
}

func (m *NexV2StateManager) Save(state NexV2PresenceState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	state = normalizeNexV2PresenceState(state)
	if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.filePath)
}

// NexV2WindowHooks decouples controller logic from live Wails windows for
// deterministic unit and concurrency testing. All but GetRect and SurfacePainted
// run while the controller holds its lock, so they must not wait for the main
// thread.
type NexV2WindowHooks struct {
	ApplyRect      func(rect application.Rect)
	SetAlwaysOnTop func(enabled bool)
	SetVisible     func(visible bool)
	GetDisplays    func() []DisplayDescriptor
	GetRect        func() application.Rect
	// SurfacePainted runs once the page has drawn itself at the last size.
	SurfacePainted func()
}

// NexV2Controller manages Nex 2.0 shell presence, geometry, and settings
// separately from React model updates.
type NexV2Controller struct {
	mu           sync.Mutex
	manager      *NexV2StateManager
	caps         NexV2PlatformCapabilities
	panelOpen    bool
	settingsOpen bool
	overlayOpen  bool
	cardOpen     bool
	focused      bool
	hooks        NexV2WindowHooks
	layout       NexSurfaceLayout
	applied      application.Rect
	settles      int
	dragging     atomic.Bool
	nativeDrag   bool
	grab         atomic.Pointer[application.Rect]
	stroll       *nexStroll
	strollAt     time.Duration
	away         int
	held         bool
}

func NewNexV2Controller(manager *NexV2StateManager, caps NexV2PlatformCapabilities, hooks NexV2WindowHooks) *NexV2Controller {
	if manager == nil {
		manager = NewNexV2StateManager("")
	}
	return &NexV2Controller{
		manager: manager,
		caps:    caps,
		hooks:   hooks,
	}
}

func (c *NexV2Controller) GetPresenceState() NexV2PresenceState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.manager.Load()
}

func (c *NexV2Controller) GetCapabilities() NexV2PlatformCapabilities {
	c.mu.Lock()
	defer c.mu.Unlock()
	caps := c.caps
	if c.hooks.GetDisplays != nil {
		_ = c.hooks.GetDisplays()
	}
	return caps
}

// RecordGlobalHotkeyRegistrationFailure makes the reported capability reflect
// a native registration failure while preserving tray and focused-window
// recovery. It can only downgrade the preflight platform capability.
func (c *NexV2Controller) RecordGlobalHotkeyRegistrationFailure(reason string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.caps.GlobalHotkey = false
	reason = strings.TrimSpace(reason)
	if reason == "" {
		_, reason = NexV2GlobalHotkeyCapability(c.caps.Platform, c.caps.Session)
	}
	c.caps.GlobalHotkeyReason = reason
}

// GlobalHotkeyToggleAction resolves the native hotkey's visibility action.
// A visible unfocused window is focused; a visible focused window is hidden,
// or hibernated when the user selected on-demand memory mode.
func (c *NexV2Controller) GlobalHotkeyToggleAction(visible, focused bool) NexV2HotkeyToggleAction {
	if !visible || !focused {
		return NexV2HotkeyShowAndFocus
	}
	if NormalizeHudMemoryMode(c.GetPresenceState().HudMemoryMode) == NexV2HudMemoryOnDemand {
		return NexV2HotkeyHibernate
	}
	return NexV2HotkeyHide
}

func (c *NexV2Controller) GetPanelOpen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.panelOpen
}

// ResolveNexV2SurfaceRect computes the bounded native window rect for collapsed,
// compact-bar, or expanded-panel states.
func ResolveNexV2SurfaceRect(
	state NexV2PresenceState,
	panelOpen bool,
	displays []DisplayDescriptor,
	globalPositioning bool,
) application.Rect {
	return ResolveNexV2SurfaceRectForState(state, panelOpen, false, 0, displays, globalPositioning)
}

// ResolveNexV2SurfaceRectForState computes the bounded native window rect across
// all Nex 2.0 shell states (collapsed square avatar, compact bar, overlay
// banner/notification, settings drawer, or expanded panel).
func ResolveNexV2SurfaceRectForState(
	state NexV2PresenceState,
	panelOpen bool,
	settingsOpen bool,
	overlayHeight int,
	displays []DisplayDescriptor,
	globalPositioning bool,
) application.Rect {
	baseRect, display, _ := ResolveNexV2WindowRect(state.Placement, displays, globalPositioning)
	effectiveCompactBar := state.CompactBar || !state.ShowAvatar
	hasOverlay := overlayHeight > 0 && state.ShowAvatar
	if !panelOpen && !settingsOpen && !effectiveCompactBar && !hasOverlay {
		return baseRect
	}

	var targetW, targetH int
	switch {
	case panelOpen || settingsOpen:
		targetW, targetH = 440, 540
		if panelOpen && !settingsOpen {
			targetH = 620
		}
		if state.ShowAvatar && baseRect.Height > 160 {
			targetH += baseRect.Height - 160
		}
		if state.ShowAvatar && state.CompactBar {
			targetH += 48
		}
		if targetH > 620 {
			targetH = 620
		}
	case effectiveCompactBar:
		targetW = 360
		if state.ShowAvatar {
			targetH = baseRect.Height + 64
			if hasOverlay {
				targetH += overlayHeight
			}
		} else {
			targetH = 56
		}
	default:
		// Collapsed avatar with a bubble, an offline banner or the quick card.
		targetW = nexOverlayWidth
		targetH = baseRect.Height + overlayHeight
	}

	if !globalPositioning {
		return application.Rect{
			X:      0,
			Y:      0,
			Width:  targetW,
			Height: targetH,
		}
	}

	layout := nexSurfaceLayout(baseRect, display.WorkArea)
	x, y := baseRect.X, baseRect.Y
	if layout.GrowsLeft {
		x = baseRect.X + baseRect.Width - targetW
	}
	if layout.GrowsUp {
		y = baseRect.Y + baseRect.Height - targetH
	}
	return clampRectToWorkArea(application.Rect{
		X:      x,
		Y:      y,
		Width:  targetW,
		Height: targetH,
	}, display.WorkArea)
}

func (c *NexV2Controller) applySurfaceRectLocked(state NexV2PresenceState, displays []DisplayDescriptor) {
	if c.hooks.ApplyRect == nil {
		return
	}
	state.Placement = c.awayFromHome(state.Placement, displays)
	rect := ResolveNexV2SurfaceRectForState(
		state,
		c.panelOpen,
		c.settingsOpen,
		c.overlayHeightLocked(),
		displays,
		c.caps.GlobalPositioning,
	)
	base, display, _ := ResolveNexV2WindowRect(state.Placement, displays, c.caps.GlobalPositioning)
	c.layout = NexSurfaceLayout{GrowsLeft: true, GrowsUp: true}
	if c.caps.GlobalPositioning {
		c.layout = nexSurfaceLayout(base, display.WorkArea)
	}
	grab := nexGrabArea(state, rect, c.layout)
	c.grab.Store(&grab)
	c.applied, c.settles = rect, 0
	c.dragging.Store(false)
	c.hooks.ApplyRect(rect)
}

// SetPanelOpen serializes panel open/close requests to prevent toggle races.
func (c *NexV2Controller) SetPanelOpen(open bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.panelOpen = open
	c.applySurfaceRectLocked(c.manager.Load(), c.currentDisplaysLocked())
	return c.panelOpen, nil
}

// SetSettingsOpen expands or restores the native surface when the Nex 2.0
// settings drawer opens or closes.
func (c *NexV2Controller) SetSettingsOpen(open bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.settingsOpen = open
	c.applySurfaceRectLocked(c.manager.Load(), c.currentDisplaysLocked())
	return c.settingsOpen, nil
}

// GetSettingsOpen reports whether the Nex 2.0 settings drawer is currently open.
func (c *NexV2Controller) GetSettingsOpen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settingsOpen
}

// SetOverlayVisible expands or restores the collapsed surface for transient
// overlays (notification bubbles or offline banners).
func (c *NexV2Controller) SetOverlayVisible(visible bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.overlayOpen = visible
	c.applySurfaceRectLocked(c.manager.Load(), c.currentDisplaysLocked())
	return c.overlayOpen, nil
}

// ResetTransientSurfaceState clears UI state owned by a native webview that is
// about to be destroyed. The replacement webview starts with those surfaces
// closed, so this must not resize or move the closing window.
func (c *NexV2Controller) ResetTransientSurfaceState() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.resetTransientSurfaceStateLocked()
}

func (c *NexV2Controller) resetTransientSurfaceStateIfPresenceHiddenLocked(state NexV2PresenceState) {
	if state.ShowAvatar || state.CompactBar {
		return
	}
	c.resetTransientSurfaceStateLocked()
}

func (c *NexV2Controller) resetTransientSurfaceStateLocked() {
	c.panelOpen = false
	c.settingsOpen = false
	c.overlayOpen = false
	c.cardOpen = false
	c.held = false
}

func (c *NexV2Controller) SetPreset(presetID string) (NexV2PresenceState, error) {
	// Asked before the lock: the answer comes from the main thread.
	var shown application.Rect
	if c.hooks.GetRect != nil {
		shown = c.hooks.GetRect()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := ResolveNexV2Preset(presetID); !ok {
		return c.manager.Load(), fmt.Errorf("unknown Nex preset %q", presetID)
	}
	state := c.manager.Load()
	displays := c.currentDisplaysLocked()
	currentRect, display, _ := ResolveNexV2WindowRect(state.Placement, displays, c.caps.GlobalPositioning)
	collapsedAvatar := !c.panelOpen && !c.settingsOpen && !c.overlayOpen && !c.cardOpen && !state.CompactBar && state.ShowAvatar
	if collapsedAvatar && shown.Width > 0 && shown.Height > 0 {
		shown.X -= c.away
		currentRect = shown
	}
	_, nextPlacement, _ := SwitchNexV2Preset(currentRect, presetID, display, c.caps.GlobalPositioning)
	nextPlacement.AlwaysOnTop = state.Placement.AlwaysOnTop
	state.Placement = nextPlacement
	if err := c.manager.Save(state); err != nil {
		return state, err
	}
	c.applySurfaceRectLocked(state, displays)
	return state, nil
}

func (c *NexV2Controller) SetAlwaysOnTop(enabled bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.Placement.AlwaysOnTop = enabled
	if err := c.manager.Save(state); err != nil {
		return state, err
	}
	if c.hooks.SetAlwaysOnTop != nil {
		c.hooks.SetAlwaysOnTop(enabled)
	}
	return state, nil
}

func (c *NexV2Controller) SetShowAvatar(visible bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.ShowAvatar = visible
	if err := c.manager.Save(state); err != nil {
		return state, err
	}
	c.resetTransientSurfaceStateIfPresenceHiddenLocked(state)
	c.applySurfaceRectLocked(state, c.currentDisplaysLocked())
	if c.hooks.SetVisible != nil {
		c.hooks.SetVisible(visible || state.CompactBar || c.panelOpen || c.settingsOpen || c.overlayOpen || c.cardOpen)
	}
	return state, nil
}

func (c *NexV2Controller) SetCompactBar(enabled bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.CompactBar = enabled
	if err := c.manager.Save(state); err != nil {
		return state, err
	}
	c.resetTransientSurfaceStateIfPresenceHiddenLocked(state)
	c.applySurfaceRectLocked(state, c.currentDisplaysLocked())
	if c.hooks.SetVisible != nil {
		c.hooks.SetVisible(state.ShowAvatar || enabled || c.panelOpen || c.settingsOpen || c.overlayOpen || c.cardOpen)
	}
	return state, nil
}

// SetDisplayMode atomically switches between Avatar (showAvatar=true, compactBar=false),
// Bar (showAvatar=false, compactBar=true), and Both (showAvatar=true, compactBar=true)
// without an intermediate hidden frame or size mismatch.
func (c *NexV2Controller) SetDisplayMode(showAvatar bool, compactBar bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.ShowAvatar = showAvatar
	state.CompactBar = compactBar
	if err := c.manager.Save(state); err != nil {
		return state, err
	}
	c.resetTransientSurfaceStateIfPresenceHiddenLocked(state)
	c.applySurfaceRectLocked(state, c.currentDisplaysLocked())
	if c.hooks.SetVisible != nil {
		c.hooks.SetVisible(state.ShowAvatar || state.CompactBar || c.panelOpen || c.settingsOpen || c.overlayOpen || c.cardOpen)
	}
	return state, nil
}

func (c *NexV2Controller) SetDoNotDisturb(enabled bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.DoNotDisturb = enabled
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetPrivacyMode(enabled bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.PrivacyMode = enabled
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetPaused(paused bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.Paused = paused
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetReducedMotion(enabled bool) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.ReducedMotion = enabled
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetNotificationLevel(level string) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.NotificationLevel = NormalizeNotificationLevel(level)
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetNotificationCooldown(seconds int) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.NotificationCooldownSec = NormalizeNotificationCooldown(seconds)
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) SetHudMemoryMode(mode string) (NexV2PresenceState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	state.HudMemoryMode = NormalizeHudMemoryMode(mode)
	return state, c.manager.Save(state)
}

func (c *NexV2Controller) MoveByDelta(dx, dy int) (NexV2PlacementState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	if !c.caps.GlobalPositioning {
		return state.Placement, fmt.Errorf("global positioning unavailable on %s/%s", c.caps.Platform, c.caps.Session)
	}
	displays := c.currentDisplaysLocked()
	rect, display, _ := ResolveNexV2WindowRect(state.Placement, displays, true)
	rect.X += dx
	rect.Y += dy
	rect = clampRectToWorkArea(rect, display.WorkArea)
	state.Placement.DisplayID = display.ID
	state.Placement.Anchor = NexV2AnchorCustom
	state.Placement.OffsetX = rect.X - display.WorkArea.X
	state.Placement.OffsetY = rect.Y - display.WorkArea.Y
	state.Placement.ScaleFactor = display.ScaleFactor
	if err := c.manager.Save(state); err != nil {
		return state.Placement, err
	}
	c.applySurfaceRectLocked(state, displays)
	return state.Placement, nil
}

// HandleDisplayChange re-resolves and clamps window geometry after hotplug or
// suspend/resume without losing the user's preferred preset.
func (c *NexV2Controller) HandleDisplayChange(displays []DisplayDescriptor) NexV2PresenceState {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.manager.Load()
	c.stroll, c.away = nil, 0
	rect, display, fellBack := ResolveNexV2WindowRect(state.Placement, displays, c.caps.GlobalPositioning)
	if fellBack || state.Placement.DisplayID == "" {
		state.Placement.DisplayID = display.ID
	}
	state.Placement.ScaleFactor = display.ScaleFactor
	if c.caps.GlobalPositioning {
		state.Placement.OffsetX = rect.X - display.WorkArea.X
		state.Placement.OffsetY = rect.Y - display.WorkArea.Y
	}
	_ = c.manager.Save(state)
	c.applySurfaceRectLocked(state, displays)
	return state
}

// HandleFocusChange records focus transitions without triggering blur-time
// placement corruption or forced hiding.
func (c *NexV2Controller) HandleFocusChange(focused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.focused = focused
}

func (c *NexV2Controller) currentDisplaysLocked() []DisplayDescriptor {
	if c.hooks.GetDisplays != nil {
		return c.hooks.GetDisplays()
	}
	return nil
}
