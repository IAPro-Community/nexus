//go:build !windows

package web

import (
	"path/filepath"
	"strings"
)

var systemFolders = []string{
	"/etc", "/boot", "/proc", "/sys", "/dev",
	"/root", "/var/run", "/run",
	"/usr", "/bin", "/sbin", "/lib", "/lib64", "/opt",
}

// systemFolderOf returns the system folder that is or contains the canonical
// path, or "".
func systemFolderOf(candidate string) string {
	for _, folder := range systemFolders {
		// The candidate has its links resolved, so compare with the resolved
		// folder too: on macOS /etc is a link to /private/etc.
		forms := []string{folder}
		if resolved, err := filepath.EvalSymlinks(folder); err == nil && resolved != folder {
			forms = append(forms, resolved)
		}
		for _, form := range forms {
			if candidate == form || strings.HasPrefix(candidate, form+"/") {
				return folder
			}
		}
	}
	return ""
}
