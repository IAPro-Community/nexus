//go:build !linux

package host

// ReadProcessCwd returns "" on platforms without /proc/<pid>/cwd inspection.
func ReadProcessCwd(int) string {
	return ""
}
