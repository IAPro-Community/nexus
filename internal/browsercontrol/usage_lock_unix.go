//go:build !windows

package browsercontrol

import (
	"os"
	"syscall"
)

func tryUsageLock(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
