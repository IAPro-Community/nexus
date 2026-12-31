// Package desktopcmd carries UI actions requested by another surface (for
// example the HUD) to the Desktop window that owns the webview.
//
// The command travels through the Core HTTP API because the HUD may run as a
// separate process. Only a Core embedded in the Desktop registers a handler;
// when no Desktop window exists the request fails instead of being queued, so
// the caller can explain that the app is closed.
package desktopcmd

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

// ActionNewAgent opens the new agent dialog in the Desktop window.
const ActionNewAgent = "new-agent"
const ActionAgents = "agents"
const ActionOverview = "overview"

// ActionOpenChat opens the project's Workspace Chat surface in the Desktop
// window. The Nex v2 assistant uses it to hand multi-turn work to the single
// persisted chat (review item 6: one conversation surface, not three).
const ActionOpenChat = "open-chat"

// ActionOpenRuntime opens the terminal of one session. It carries only the
// runtime id; the Desktop looks everything else up in its own data.
const ActionOpenRuntime = "open-runtime"

// EventName is the Wails event emitted to the Desktop webview after a command
// is accepted.
const EventName = "nexus:desktop-command"

var (
	mu      sync.RWMutex
	handler func(command Command) bool
)

// Command contains the small, user-requested payload needed by one Desktop
// flow. Drafts are carried only for ActionOpenChat and are never submitted by
// the command bridge.
type Command struct {
	Action    string
	Draft     string
	ProjectID string
	RuntimeID string
}

var runtimeIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

var navigable = map[string]bool{
	ActionAgents: true, ActionNewAgent: true, ActionOverview: true, ActionOpenRuntime: true,
}

var (
	ErrUnknownAction       = errors.New("unknown desktop action")
	ErrDraftTooLong        = errors.New("draft exceeds 8000 characters")
	ErrProjectIDTooLong    = errors.New("project_id exceeds 256 characters")
	ErrChatContextForOther = errors.New("chat context is only supported for open-chat")
	ErrInvalidRuntimeID    = errors.New("a valid runtime_id is required only for open-runtime")
)

// Validate normalizes and bounds a command before it crosses the Desktop
// process boundary. Drafts and project scope are accepted only for open-chat,
// and a runtime id only for open-runtime.
func Validate(command Command) (Command, error) {
	command.Action = strings.TrimSpace(command.Action)
	command.ProjectID = strings.TrimSpace(command.ProjectID)
	if command.Action != ActionOpenChat && !navigable[command.Action] {
		return Command{}, ErrUnknownAction
	}
	if utf8.RuneCountInString(command.Draft) > 8000 {
		return Command{}, ErrDraftTooLong
	}
	if utf8.RuneCountInString(command.ProjectID) > 256 {
		return Command{}, ErrProjectIDTooLong
	}
	if command.Action != ActionOpenChat && (command.Draft != "" || command.ProjectID != "") {
		return Command{}, ErrChatContextForOther
	}
	if command.Action == ActionOpenRuntime {
		if !runtimeIDPattern.MatchString(command.RuntimeID) {
			return Command{}, ErrInvalidRuntimeID
		}
	} else if command.RuntimeID != "" {
		return Command{}, ErrInvalidRuntimeID
	}
	return command, nil
}

// SetHandler installs the Desktop callback. Passing nil unregisters it.
func SetHandler(fn func(command Command) bool) {
	mu.Lock()
	handler = fn
	mu.Unlock()
}

// Dispatch delivers an action to the Desktop window. It reports whether a
// handler was registered and accepted the action.
func Dispatch(command Command) bool {
	validated, err := Validate(command)
	if err != nil {
		return false
	}
	mu.RLock()
	fn := handler
	mu.RUnlock()
	if fn == nil {
		return false
	}
	return fn(validated)
}
