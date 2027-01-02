//go:build !windows

package steadyread

// Other systems do not refuse a read because another process has the file open.
func inUse(error) bool { return false }
