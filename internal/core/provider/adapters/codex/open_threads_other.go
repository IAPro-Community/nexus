//go:build !linux

package codex

// OpenThreads needs /proc to tell which conversations are open.
func OpenThreads() (open map[string]bool, known bool) { return nil, false }
