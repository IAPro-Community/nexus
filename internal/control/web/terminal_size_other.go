//go:build !linux

package web

func processTerminalSize(int) ([2]int, bool) { return [2]int{}, false }
