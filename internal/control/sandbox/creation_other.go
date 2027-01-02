//go:build !linux

package sandbox

import "time"

// creationTime only serves the isolation of Linux.
func creationTime(string) (time.Time, bool) { return time.Time{}, false }
