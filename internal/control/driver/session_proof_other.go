//go:build !linux

package driver

// Process-bound proof needs /proc. Elsewhere nothing is proven, so sessions are
// never switched unattended.
func proveClaudeSession(string, int) string { return "" }

func proveCodexSession(string, int) string { return "" }

func claudeTurnIdle(string, int) bool { return false }

func codexTurnIdle(string, int) bool { return false }
