// Package steadyread reads small state files that another process may be
// holding for an instant.
package steadyread

import (
	"os"
	"time"
)

// File is os.ReadFile, except that it waits out a file that is momentarily in
// use. On Windows an antivirus, a backup or another Nexus can hold a file for a
// few milliseconds, and callers that decide from its content would take that
// for missing evidence. A missing file is an answer and is never retried. The
// scheduled wait is at most 75 ms.
func File(path string) ([]byte, error) {
	return retry(func() ([]byte, error) { return os.ReadFile(path) }, inUse, time.Sleep)
}

func retry(read func() ([]byte, error), busy func(error) bool, sleep func(time.Duration)) ([]byte, error) {
	data, err := read()
	for delay := 5 * time.Millisecond; err != nil && busy(err) && delay <= 40*time.Millisecond; delay *= 2 {
		sleep(delay)
		data, err = read()
	}
	return data, err
}
