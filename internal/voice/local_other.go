//go:build !linux

package voice

import "os/exec"

func dieWithNexus(*exec.Cmd) {}
