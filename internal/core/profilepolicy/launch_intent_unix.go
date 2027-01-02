//go:build !windows

package profilepolicy

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// createLaunchIntent creates the intent and locks it. The lock belongs to the
// open file, so it lasts until this process and every process that inherited
// the descriptor are gone.
func createLaunchIntent(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockLaunchIntent(file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

func inheritLaunchIntent(cmd *exec.Cmd, file *os.File) {
	cmd.ExtraFiles = append(cmd.ExtraFiles, file)
}

// launchIntentProvesNoProvider takes the lock the provider would have
// inherited. Taking it proves that the provider never started or is gone; a
// descendant that still holds the descriptor keeps the profile blocked.
func launchIntentProvesNoProvider(path string, _ admissionOwner) bool {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	defer file.Close()
	return lockLaunchIntent(file) == nil
}

func lockLaunchIntent(file *os.File) error {
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
