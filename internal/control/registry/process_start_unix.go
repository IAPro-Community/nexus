//go:build !windows && !darwin

package registry

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// getBootTime returns system boot time in seconds since epoch.
func getBootTime() int64 {
	data, err := os.ReadFile("/proc/stat")
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "btime ") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if bt, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
						return bt
					}
				}
			}
		}
	}
	return 0
}

// ProcessStartNanos returns when the process started, with one second of
// precision, from field 22 of /proc/<pid>/stat.
func ProcessStartNanos(pid int) (int64, bool) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, false
	}
	text := string(data)
	closeIdx := strings.LastIndex(text, ")")
	if closeIdx < 0 {
		return 0, false
	}
	// Field 2 ends at ')', so the start time (field 22) is index 19 after it.
	fields := strings.Fields(text[closeIdx+1:])
	if len(fields) < 20 {
		return 0, false
	}
	ticks, err := strconv.ParseInt(fields[19], 10, 64)
	if err != nil {
		return 0, false
	}
	boot := getBootTime()
	if boot <= 0 {
		return 0, false
	}
	// USER_HZ is 100 on Linux.
	return (boot + ticks/100) * 1_000_000_000, true
}
