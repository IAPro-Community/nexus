//go:build windows

package profilepolicy

import (
	"errors"
	"os"
	"os/exec"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// launchClockMargin absorbs the coarser clock of file timestamps.
const launchClockMargin = 2 * time.Second

func createLaunchIntent(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
}

// inheritLaunchIntent has nothing to pass on: ConPTY starts providers without
// inheriting handles, and Windows keeps the parent PID of every process.
func inheritLaunchIntent(*exec.Cmd, *os.File) {}

// launchIntentProvesNoProvider looks for a live child of the dead owner that
// was created after the intent. Windows never reassigns the parent PID, so an
// orphaned provider still names the owner. Another recent child, or one of a
// process that reused the PID, keeps the profile blocked until it exits.
func launchIntentProvesNoProvider(path string, owner admissionOwner) bool {
	info, err := os.Stat(path)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	oldest := info.ModTime().Add(-launchClockMargin).UnixNano()
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if int(entry.ParentProcessID) != owner.PID || entry.ProcessID == 0 {
			continue
		}
		pid := int(entry.ProcessID)
		if alive, aliveErr := processAlive(pid); aliveErr == nil && !alive {
			continue
		}
		if created, createdErr := ProcessStartGeneration(pid); createdErr == nil && created < oldest {
			continue
		}
		return false
	}
	return errors.Is(err, windows.ERROR_NO_MORE_FILES)
}
