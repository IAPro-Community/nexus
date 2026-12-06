//go:build !windows

package main

// pauseBeforeExitOnError is a no-op outside Windows: terminals there keep the
// output visible after the process exits.
func pauseBeforeExitOnError() {}
