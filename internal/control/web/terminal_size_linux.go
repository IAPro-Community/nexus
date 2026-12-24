package web

import (
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

// processTerminalSize reads the grid of the terminal a process is attached to.
func processTerminalSize(pid int) ([2]int, bool) {
	if pid <= 0 {
		return [2]int{}, false
	}
	tty, err := os.OpenFile("/proc/"+strconv.Itoa(pid)+"/fd/0", os.O_RDONLY|unix.O_NOCTTY|unix.O_NONBLOCK, 0)
	if err != nil {
		return [2]int{}, false
	}
	defer func() { _ = tty.Close() }()
	size, err := unix.IoctlGetWinsize(int(tty.Fd()), unix.TIOCGWINSZ)
	if err != nil || size.Row == 0 || size.Col == 0 {
		return [2]int{}, false
	}
	return [2]int{int(size.Row), int(size.Col)}, true
}
