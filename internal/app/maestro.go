package app

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// maestroCmd is deliberately separate from updateCmd. Nexus updates are
// handled by the shared Update Service; Maestro is optional and may only be
// inspected or changed through this explicit namespace.
func maestroCmd(args []string) error {
	if len(args) > 0 && args[0] == "memory-recovery-status" {
		return maestroMemoryRecoveryStatusCmd(args[1:])
	}
	if len(args) > 0 && args[0] == "memory-migrate" {
		return maestroMemoryMigrateCmd(args[1:])
	}
	subcmd := "status"
	asJSON := false
	for _, arg := range args {
		switch {
		case arg == "--json":
			asJSON = true
		case !strings.HasPrefix(arg, "-") && subcmd == "status":
			subcmd = arg
		}
	}

	if subcmd != "status" && subcmd != "doctor" && subcmd != "update" {
		return fmt.Errorf("unknown maestro command %q; use status, doctor, or update", subcmd)
	}

	if subcmd == "update" {
		result := PerformSystemUpdate()
		if asJSON {
			encoded, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(encoded))
			return nil
		}
		switch {
		case result.MaestroError != "":
			return fmt.Errorf("maestro update failed (%s): %s", result.MaestroError, result.MaestroErrorDetail)
		case result.MaestroUpdated:
			fmt.Printf("Maestro %s installed. Personal CLAUDE.md, AGENTS.md and skills were not changed.\n", result.MaestroVersion)
		default:
			fmt.Printf("Maestro %s is already the newest release this Nexus supports.\n", result.MaestroVersion)
		}
		return nil
	}

	status := nexus.NewMaestroClient().Status()
	if asJSON {
		encoded, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(encoded))
		return nil
	}

	if status.Available {
		version := "unknown"
		if status.Capabilities != nil && status.Capabilities.Version != "" {
			version = status.Capabilities.Version
		}
		fmt.Printf("Maestro: available (v%s)\n", version)
		fmt.Printf("Mode: %s\n", status.Mode)
		return nil
	}

	fmt.Println("Maestro: unavailable (Nexus remains operational in degraded mode)")
	if status.Error != "" {
		fmt.Printf("Reason: %s\n", status.Error)
	}
	return nil
}
