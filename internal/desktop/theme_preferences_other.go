//go:build !windows

package desktop

import "os"

func replaceThemePreferences(tmp, path string) error {
	return os.Rename(tmp, path)
}
