//go:build windows

package desktop

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// MoveFileEx can return either error while the HUD briefly has the old theme
// open. Retry just the rename, with at most 75 ms of scheduled backoff.
func replaceThemePreferences(tmp, path string) error {
	err := os.Rename(tmp, path)
	for delay := 5 * time.Millisecond; delay <= 40*time.Millisecond; delay *= 2 {
		if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			break
		}
		time.Sleep(delay)
		err = os.Rename(tmp, path)
	}
	return err
}
