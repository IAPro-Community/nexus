//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetConsoleProcessList = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")

// ownsConsoleWindow reports whether this process is the only one attached to
// its console, which is what happens when nexus.exe is started from Explorer,
// the Start Menu or a shortcut instead of from an existing terminal.
func ownsConsoleWindow() bool {
	if procGetConsoleProcessList.Find() != nil {
		return false
	}
	var pids [2]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}

// pauseBeforeExitOnError keeps the console open after a failure when Windows
// created the console just for this process. Otherwise the window closes the
// instant the error is printed and the user only sees a flash.
func pauseBeforeExitOnError() {
	if !ownsConsoleWindow() {
		return
	}
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Press Enter to close this window.")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
