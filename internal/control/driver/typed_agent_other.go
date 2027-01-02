//go:build !linux

package driver

import "errors"

// Recognizing a typed agent needs /proc. Elsewhere a shell stays a shell.

func FindTypedAgent(int) (TypedAgent, bool) { return TypedAgent{}, false }

func ShellInForeground(int) bool { return false }

func (a TypedAgent) Running() bool { return false }

func (a TypedAgent) AskToExit() error { return errors.ErrUnsupported }

func (a TypedAgent) SessionID() string { return "" }

func (a TypedAgent) Idle() bool { return false }

func (a TypedAgent) HeldByService() bool { return false }
