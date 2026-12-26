package runtime

import (
	"os"
	"os/exec"
	"strings"
)

// MaestroCommands gives discovery and Bridge requests the same explicit
// override and alias order. Never substitute another CLI for a missing pin.
func MaestroCommands() []string {
	names := []string{"maestro", "orquestrador-maestro", "orquestrador"}
	if explicit := strings.TrimSpace(os.Getenv("NEXUS_MAESTRO_BIN")); explicit != "" {
		names = []string{explicit}
	}
	var commands []string
	for _, name := range names {
		if bin, err := LookPath(name); err == nil && bin != "" {
			commands = append(commands, bin)
		}
	}
	return commands
}

// MaestroBridgeExecutable picks once. A failed RPC must never be reissued
// against a different installation.
func MaestroBridgeExecutable() (string, error) {
	if bins := MaestroCommands(); len(bins) != 0 {
		return bins[0], nil
	}
	return "", exec.ErrNotFound
}
