package keepawake

import (
	"os"
	"os/exec"
	"strconv"
)

// -w ends caffeinate together with Nexus, whatever way Nexus ends.
func acquire(string) (func(), error) {
	return hold(exec.Command("/usr/bin/caffeinate", "-i", "-s", "-w", strconv.Itoa(os.Getpid())))
}
