//go:build windows

package web

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Windows may be installed on any drive, so it is asked where these are.
var systemFolders = []*windows.KNOWNFOLDERID{
	windows.FOLDERID_Windows,
	windows.FOLDERID_ProgramFiles,
	windows.FOLDERID_ProgramFilesX86,
	windows.FOLDERID_ProgramData,
}

// systemFolderOf returns the system folder that is or contains the path, or "".
// It compares the folders on disk, not their names: one folder answers to many
// names (upper case, short names, \\?\C:\, a junction).
func systemFolderOf(candidate string) string {
	for _, id := range systemFolders {
		folder, err := windows.KnownFolderPath(id, windows.KF_FLAG_DONT_VERIFY)
		if err != nil {
			continue
		}
		system, err := os.Stat(folder)
		if err != nil {
			continue
		}
		for dir := candidate; ; dir = filepath.Dir(dir) {
			if info, err := os.Stat(dir); err == nil && os.SameFile(system, info) {
				return folder
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}
	return ""
}
