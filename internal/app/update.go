package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/update"
)

// UpdateResult summarizes explicit Maestro maintenance; `nexus update` uses
// the shared Update Service and does not call this operation.
type UpdateResult = nexus.UpdateResult

func updateCmd(args []string) error {
	subcmd := ""
	asJSON := false
	channel := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "--channel="):
			channel = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(a, "--channel=")))
		case a == "--channel":
			if i+1 >= len(args) {
				return fmt.Errorf("--channel requires beta or stable")
			}
			channel = strings.ToLower(strings.TrimSpace(args[i+1]))
			i++
		case strings.HasPrefix(a, "-"):
			return fmt.Errorf("unknown update option %q", a)
		case subcmd == "":
			subcmd = strings.ToLower(strings.TrimSpace(a))
		default:
			return fmt.Errorf("unexpected update argument %q", a)
		}
	}
	if channel != "" && channel != "beta" && channel != "stable" {
		return fmt.Errorf("invalid update channel %q; use beta or stable", channel)
	}
	if subcmd != "" && subcmd != "check" && subcmd != "rollback" {
		return fmt.Errorf("unknown update subcommand %q; use check, rollback or omit it to apply", subcmd)
	}

	execP, _ := os.Executable()
	svc := update.NewService(update.ServiceConfig{
		CurrentVer: buildinfo.Version,
		Channel:    channel,
		ExecPath:   execP,
	})

	if subcmd == "rollback" {
		return rollbackUpdate(svc, asJSON)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if subcmd == "check" {
		res, err := svc.Check(ctx)
		if err != nil {
			if errors.Is(err, update.ErrManifestNotPublished) {
				if asJSON {
					b, _ := json.MarshalIndent(map[string]any{
						"current_version":     res.CurrentVersion,
						"channel":             res.Channel,
						"installation_method": res.InstallationMethod,
						"update_available":    false,
						"status":              "channel_not_published",
						"release_url":         "https://github.com/IAPro-Community/nexus/releases",
					}, "", "  ")
					fmt.Println(string(b))
					return nil
				}
				fmt.Println("=== IAPro Nexus Update Check ===")
				fmt.Printf("Installed:           %s\n", res.CurrentVersion)
				fmt.Printf("Channel:             %s\n", res.Channel)
				fmt.Printf("Installation Method: %s\n", res.InstallationMethod)
				fmt.Printf("Status:              No signed release published for channel %q yet.\n", res.Channel)
				return nil
			}
			return fmt.Errorf("update check failed: %w", err)
		}
		if asJSON {
			b, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		fmt.Println("=== IAPro Nexus Update Check ===")
		fmt.Printf("Installed:           %s\n", res.CurrentVersion)
		fmt.Printf("Latest:              %s\n", res.LatestVersion)
		fmt.Printf("Channel:             %s\n", res.Channel)
		fmt.Printf("Installation Method: %s\n", res.InstallationMethod)
		if res.UpdateAvailable {
			fmt.Printf("Update Available:    YES\n")
			if !res.AllowsSelfUpdate {
				fmt.Printf("Upgrade Action:      %s\n", res.Instruction)
			} else if channel != "" {
				fmt.Printf("Run 'nexus update --channel=%s' to download and apply.\n", channel)
			} else {
				fmt.Println("Run 'nexus update' to download and apply.")
			}
		} else {
			fmt.Println("Status:              Up to date.")
		}
		return nil
	}

	check, err := svc.Check(ctx)
	if err != nil {
		// The apply path (no explicit subcommand) must fail closed with the
		// apply contract even when the failure happens during the pre-check.
		return fmt.Errorf("update could not be applied: update check failed: %w", err)
	}
	if !check.UpdateAvailable {
		if asJSON {
			b, _ := json.MarshalIndent(check, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Printf("Nexus %s is already up to date on the %s channel.\n", check.CurrentVersion, check.Channel)
		}
		return nil
	}
	if !check.AllowsSelfUpdate {
		if asJSON {
			b, _ := json.MarshalIndent(check, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		fmt.Println("=== IAPro Nexus Updater ===")
		fmt.Printf("Installed:           %s\n", check.CurrentVersion)
		fmt.Printf("Latest:              %s\n", check.LatestVersion)
		fmt.Printf("Installation Method: %s\n", check.InstallationMethod)
		fmt.Printf("\nDirect self-update is disabled for package-managed installations.\n")
		fmt.Printf("Please upgrade using your package manager:\n  %s\n", check.Instruction)
		return nil
	}

	if !asJSON {
		fmt.Println("=== IAPro Nexus Updater ===")
		fmt.Println("Downloading and applying the update. This can take a few minutes...")
	}

	// The 30 seconds above are for the check. The download has its own limit.
	receipt, err := svc.Apply(context.Background())
	if err != nil {
		return fmt.Errorf("update could not be applied: %w", err)
	}

	if asJSON {
		b, _ := json.MarshalIndent(receipt, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	fmt.Printf("\n✓ Successfully updated to Nexus %s!\n", receipt.AppliedVersion)
	printAfterUpdate(svc)
	fmt.Println("To return to the previous version: nexus update rollback")
	return nil
}

func rollbackUpdate(svc *update.Service, asJSON bool) error {
	receipt, err := svc.Rollback()
	if receipt == nil {
		return fmt.Errorf("rollback failed: %w", err)
	}
	if err != nil {
		// The versions were already swapped; running it again would undo that.
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
	}
	if asJSON {
		b, _ := json.MarshalIndent(receipt, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	fmt.Println("✓ The previous version is back. Run 'nexus version' to see it.")
	printAfterUpdate(svc)
	return nil
}

// printAfterUpdate says what the replaced command line does not cover.
func printAfterUpdate(svc *update.Service) {
	if companions := svc.OutdatedCompanions(); len(companions) > 0 {
		fmt.Printf("\nOnly the command line changed. Still on the other version: %s.\n", strings.Join(companions, ", "))
		fmt.Println("Run the installer of the same version to change them too:")
		fmt.Println("  https://github.com/IAPro-Community/nexus/releases")
	}
	fmt.Println("If the background service is installed, restart it: nexus service restart")
}

// PerformSystemUpdate updates the Maestro library. The Nexus binary is not replaced.
func PerformSystemUpdate() UpdateResult {
	return nexus.PerformSystemUpdate()
}
