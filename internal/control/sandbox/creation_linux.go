package sandbox

import (
	"time"

	"golang.org/x/sys/unix"
)

// creationTime is unknown in file systems that do not record it.
func creationTime(path string) (time.Time, bool) {
	var info unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &info); err != nil || info.Mask&unix.STATX_BTIME == 0 {
		return time.Time{}, false
	}
	return time.Unix(info.Btime.Sec, int64(info.Btime.Nsec)), true
}
