//go:build linux

package profilepolicy

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ProcessStartGeneration returns a stable identity token for a live process:
// boot time plus the process start time from /proc/<pid>/stat. A recycled PID
// has a different start time, so comparing the token proves whether the
// recorded process identity is still the same process.
func ProcessStartGeneration(pid int) (int64, error) {
	if pid <= 0 {
		return 0, fmt.Errorf("invalid pid %d", pid)
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	text := string(stat)
	closeIdx := strings.LastIndex(text, ")")
	if closeIdx < 0 {
		return 0, fmt.Errorf("malformed /proc/%d/stat", pid)
	}
	fields := strings.Fields(text[closeIdx+1:])
	// Field 22 (starttime) is index 19 after the closing parenthesis.
	if len(fields) < 20 {
		return 0, fmt.Errorf("incomplete /proc/%d/stat", pid)
	}
	ticks, err := strconv.ParseInt(fields[19], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse start time: %w", err)
	}
	var bootTime int64
	if raw, err := os.ReadFile("/proc/stat"); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "btime ") {
				if fields := strings.Fields(line); len(fields) >= 2 {
					bootTime, _ = strconv.ParseInt(fields[1], 10, 64)
				}
				break
			}
		}
	}
	if bootTime <= 0 {
		return 0, fmt.Errorf("system boot time unavailable")
	}
	// USER_HZ is 100 on Linux: ticks are 10ms units.
	return bootTime*1_000_000_000 + ticks*10_000_000, nil
}
