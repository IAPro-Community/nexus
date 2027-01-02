//go:build windows

package web

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// volumeBookmarks lists the drives a user would see in Explorer, so the
// folder browser can reach projects outside C:\Users. CD/DVD drives and
// unknown types are skipped, and so are removable drives without media.
func volumeBookmarks() []FSBookmark {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var bookmarks []FSBookmark
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		letter := string(rune('A' + i))
		root := letter + `:\`
		rootPtr, err := windows.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		label := ""
		switch windows.GetDriveType(rootPtr) {
		case windows.DRIVE_FIXED, windows.DRIVE_RAMDISK:
			label, _ = volumeLabel(rootPtr)
		case windows.DRIVE_REMOVABLE:
			var ok bool
			if label, ok = volumeLabel(rootPtr); !ok {
				continue // no media
			}
		case windows.DRIVE_REMOTE:
			// Querying a disconnected network share can block for seconds;
			// show the mapping without asking the server for its label.
		default:
			continue
		}
		bookmarks = append(bookmarks, FSBookmark{
			Label: driveBookmarkLabel(letter, label),
			Path:  root,
			Icon:  "drive",
		})
	}
	return bookmarks
}

func volumeLabel(rootPtr *uint16) (string, bool) {
	name := make([]uint16, windows.MAX_PATH+1)
	if err := windows.GetVolumeInformation(rootPtr, &name[0], uint32(len(name)), nil, nil, nil, nil, 0); err != nil {
		return "", false
	}
	return windows.UTF16ToString(name), true
}

// driveBookmarkLabel follows Explorer's "Label (C:)" form.
func driveBookmarkLabel(letter, label string) string {
	if label == "" {
		return letter + `:\`
	}
	return fmt.Sprintf("%s (%s:)", label, letter)
}
