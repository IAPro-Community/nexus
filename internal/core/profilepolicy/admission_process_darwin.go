//go:build darwin

package profilepolicy

import (
	"fmt"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// ProcessStartGeneration returns a stable identity token for a live process:
// its start time as the kernel records it. A recycled PID has a different start
// time, so comparing the token proves whether the recorded process identity is
// still the same process.
func ProcessStartGeneration(pid int) (int64, error) {
	start, ok := registry.ProcessStartNanos(pid)
	if !ok {
		return 0, fmt.Errorf("start time of process %d is unavailable", pid)
	}
	return start, nil
}
