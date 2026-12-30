package keepawake

import (
	"os"
	"os/exec"
	"strings"
)

// GNOME suspends an idle computer by its own session rules, so it is asked
// first. Elsewhere logind is asked, which on those desktops also makes a manual
// suspend ask for confirmation.
func acquire(why string) (func(), error) {
	if strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "GNOME") {
		release, err := hold(exec.Command("gnome-session-inhibit", "--app-id", "nexus", "--reason", why, "--inhibit", "suspend", "cat"))
		if err == nil {
			return release, nil
		}
	}
	return hold(exec.Command("systemd-inhibit", "--what=idle:sleep", "--who=Nexus", "--why="+why, "--mode=block", "cat"))
}
