package app

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/service"
)

func serviceCmd(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Printf(`Usage: %s service <command> [flags]

Commands:
  install     Install and enable background supervision (systemd --user / launchd / Task Scheduler)
  status      Show background service status
  restart     Restart the installed background service
  uninstall   Stop, disable, and remove the background service

Flags:
  --listen        Bind address for install (default: 127.0.0.1)
  --port          HTTP port for install (default: 13000)
  --enable-remote Enable RemoteAutoConnect in config during install
  --json          Output machine-readable JSON
`, progName())
		return nil
	}

	sub := args[0]
	fs := flag.NewFlagSet("service "+sub, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	jsonOut := fs.Bool("json", false, "output JSON")
	listen := fs.String("listen", service.DefaultListen, "listen address")
	port := fs.Int("port", service.DefaultPort, "HTTP port")
	enableRemote := fs.Bool("enable-remote", false, "enable RemoteAutoConnect")
	if err := fs.Parse(args[1:]); err != nil {
		return fmt.Errorf("invalid service flag: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	switch sub {
	case "status":
		st := service.GetStatus(ctx)
		dataDir, _ := config.DataDir()
		sealed := dataDir != "" && security.HasSealedHeadlessRemoteIdentity(dataDir)
		if *jsonOut {
			return writeServiceJSON(os.Stdout, struct {
				service.Status
				HeadlessVaultSealed bool `json:"headless_vault_sealed"`
			}{Status: st, HeadlessVaultSealed: sealed})
		}
		printServiceStatus(os.Stdout, st, sealed)
		return nil
	case "install":
		if *enableRemote {
			cfg, err := config.LoadConfig()
			if err != nil {
				return fmt.Errorf("remote access was not enabled: %w", err)
			}
			cfg.RemoteAutoConnect = true
			if err := config.SaveConfig(cfg); err != nil {
				return fmt.Errorf("save RemoteAutoConnect config: %w", err)
			}
		}
		dataDir, _ := config.DataDir()
		st, err := service.Install(ctx, service.Config{
			DataDir: dataDir,
			Listen:  strings.TrimSpace(*listen),
			Port:    *port,
		})
		if err != nil {
			return err
		}
		sealed := dataDir != "" && security.HasSealedHeadlessRemoteIdentity(dataDir)
		if *jsonOut {
			return writeServiceJSON(os.Stdout, struct {
				service.Status
				HeadlessVaultSealed bool `json:"headless_vault_sealed"`
			}{Status: st, HeadlessVaultSealed: sealed})
		}
		fmt.Println("✓ Background service installed.")
		printServiceStatus(os.Stdout, st, sealed)
		return nil
	case "restart":
		if err := service.Restart(ctx); err != nil {
			return err
		}
		if *jsonOut {
			return writeServiceJSON(os.Stdout, map[string]any{"status": "restarted"})
		}
		fmt.Println("✓ Background service restarted.")
		return nil
	case "uninstall":
		if err := service.Uninstall(ctx); err != nil {
			return err
		}
		if *jsonOut {
			return writeServiceJSON(os.Stdout, map[string]any{"status": "uninstalled"})
		}
		fmt.Println("✓ Background service uninstalled.")
		return nil
	default:
		return fmt.Errorf("unknown service command %q; run '%s service --help'", sub, progName())
	}
}

func writeServiceJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func printServiceStatus(w io.Writer, st service.Status, sealed bool) {
	fmt.Fprintf(w, "Platform:   %s (%s)\n", st.Platform, st.Manager)
	fmt.Fprintf(w, "Installed:  %v\n", st.Installed)
	fmt.Fprintf(w, "Enabled:    %v\n", st.Enabled)
	fmt.Fprintf(w, "Running:    %v\n", st.Running)
	if st.LingerEnabled != nil {
		fmt.Fprintf(w, "Linger:     %v\n", *st.LingerEnabled)
	}
	fmt.Fprintf(w, "Headless:   sealed=%v\n", sealed)
	if st.UnitPath != "" {
		fmt.Fprintf(w, "Unit:       %s\n", st.UnitPath)
	}
	if st.LogPath != "" {
		fmt.Fprintf(w, "Logs:       %s\n", st.LogPath)
	}
	for _, warn := range st.Warnings {
		fmt.Fprintf(w, "⚠  %s\n", warn)
	}
}
