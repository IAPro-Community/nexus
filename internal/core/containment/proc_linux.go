//go:build linux

package containment

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// processStartGeneration returns the boot-relative start time identity of a
// process. A recycled PID has a different start time, so comparing the token
// proves whether the recorded identity is still the same process.
func processStartGeneration(pid int) (int64, error) {
	if pid <= 0 {
		return 0, fmt.Errorf("invalid pid %d", pid)
	}
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	text := string(raw)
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
		return 0, fmt.Errorf("parse start time of %d: %w", pid, err)
	}
	btime, err := bootTime()
	if err != nil {
		return 0, err
	}
	// USER_HZ is 100 on Linux: ticks are 10ms units.
	return btime*1_000_000_000 + ticks*10_000_000, nil
}

func bootTime() (int64, error) {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "btime ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			break
		}
		value, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || value <= 0 {
			break
		}
		return value, nil
	}
	return 0, errors.New("system boot time unavailable")
}

// processAlive reports whether the PID is currently running. A permission error
// is evidence of existence, not of death, so it reports alive.
func processAlive(pid int) (bool, error) {
	if pid <= 0 {
		return false, nil
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		if errors.Is(err, os.ErrProcessDone) {
			return false, nil
		}
		return false, err
	}
	err = proc.Signal(syscall.Signal(0))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, syscall.EPERM):
		return true, nil
	case errors.Is(err, syscall.ESRCH), errors.Is(err, os.ErrProcessDone):
		return false, nil
	default:
		return false, err
	}
}

// processGone reports whether the recorded identity is provably gone. An alive
// PID with no generation, a failed probe or an unreadable start time is
// ambiguous and therefore not gone.
func processGone(pid int, generation int64) bool {
	if pid <= 0 {
		return true
	}
	alive, err := processAlive(pid)
	if err != nil {
		return false
	}
	if !alive {
		return true
	}
	if generation <= 0 {
		return false
	}
	current, err := processStartGeneration(pid)
	if err != nil {
		return false
	}
	return current != generation
}
