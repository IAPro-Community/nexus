//go:build !linux

package codex

// Naming the process behind a lock needs /proc, so histories stay per account.
func lockHolders(string) map[string]lockHolder { return nil }

var runningCodexHomes = func() []string { return nil }
