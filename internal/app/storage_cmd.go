package app

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/storage"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// storageCmd shows what account profiles use on disk and reclaims duplicated
// tool data. Nothing is removed without --apply and a confirmation.
func storageCmd(args []string) error {
	asJSON := hasProviderLaunchFlag(args, "--json")
	apply := hasProviderLaunchFlag(args, "--apply")
	yes := hasProviderLaunchFlag(args, "--yes")
	clean := len(args) > 0 && args[0] == "clean"

	dataDir, err := config.DataDir()
	if err != nil {
		return err
	}
	root := filepath.Join(dataDir, "profiles")
	if !clean {
		return printStorageUsage(root, asJSON)
	}
	report, err := storage.Plan(root, profileHomeInUse(root))
	if err != nil {
		return err
	}
	if asJSON {
		if apply && !yes {
			return errors.New(localization.T("storage.jsonNeedsYes"))
		}
	} else {
		for _, item := range report.Items {
			if item.Bytes > 0 {
				fmt.Printf("%10s  %s\n", humanBytes(item.Bytes), item.Path)
			}
		}
		for _, link := range report.Links {
			fmt.Printf("%10s  %s → %s\n", humanBytes(link.Bytes), link.Path, link.Target)
		}
		if len(report.Skipped) > 0 {
			fmt.Println(localization.T("storage.skippedInUse", map[string]any{"Profiles": strings.Join(report.Skipped, ", ")}))
		}
		fmt.Println(localization.T("storage.reclaimable", map[string]any{"Size": humanBytes(report.ReclaimableBytes)}))
	}
	if apply {
		if !yes {
			if !IsTerminal() {
				return errors.New(localization.T("storage.confirmNeedsTTY"))
			}
			fmt.Print(localization.T("storage.confirm") + " ")
			answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "s" && a != "yes" && a != "sim" && a != "sí" {
				return nil
			}
		}
		if err := storage.Apply(report); err != nil {
			return err
		}
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"applied": apply, "report": report})
	}
	if apply {
		fmt.Println(localization.T("storage.cleaned", map[string]any{"Size": humanBytes(report.ReclaimableBytes)}))
	} else {
		fmt.Println(localization.T("storage.applyHint", map[string]any{"Command": progName() + " storage clean --apply"}))
	}
	return nil
}

func printStorageUsage(root string, asJSON bool) error {
	homes, err := filepath.Glob(filepath.Join(root, "*", "*"))
	if err != nil {
		return err
	}
	type usage struct {
		Profile string `json:"profile"`
		Bytes   int64  `json:"bytes"`
	}
	rows := []usage{}
	for _, dir := range homes {
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return err
		}
		rows = append(rows, usage{Profile: filepath.ToSlash(rel), Bytes: storage.Size(dir)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Bytes > rows[j].Bytes })
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	for _, row := range rows {
		fmt.Printf("%10s  %s\n", humanBytes(row.Bytes), row.Profile)
	}
	fmt.Println(localization.T("storage.cleanHint", map[string]any{"Command": progName() + " storage clean"}))
	return nil
}

// profileHomeInUse combines the runtime registry with the processes actually
// running from a profile home, including ones Nexus did not start.
func profileHomeInUse(root string) func(string) bool {
	busy := map[string]bool{}
	for key := range registry.DefaultRegistry().SessionLoad() {
		if provider, name, ok := strings.Cut(key, ":"); ok {
			busy[filepath.Join(root, provider, name, "home")] = true
		}
	}
	environments, _ := filepath.Glob("/proc/[0-9]*/environ")
	for _, path := range environments {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, entry := range strings.Split(string(raw), "\x00") {
			if home, ok := strings.CutPrefix(entry, "HOME="); ok {
				busy[filepath.Clean(home)] = true
			}
		}
	}
	return func(home string) bool { return busy[filepath.Clean(home)] }
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value, exp := float64(n)/unit, 0
	for value >= unit && exp < 3 {
		value /= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", value, "KMGT"[exp])
}
