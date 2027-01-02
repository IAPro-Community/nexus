package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/resets"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/charmbracelet/lipgloss"
)

func resetArgs(args []string) (resets.Request, bool, error) {
	req := resets.Request{Operation: "list"}
	asJSON := slices.Contains(args, "--json")
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--json" })
	if len(args) == 0 {
		return req, asJSON, nil
	}
	req.Operation = args[0]
	rest := args[1:]
	switch req.Operation {
	case "history", "list":
		if len(rest) != 0 {
			return req, false, resets.ErrInvalid
		}
		return req, asJSON, nil
	case "redeem":
		if len(rest) == 2 && rest[0] == "--apply" && rest[1] != "" {
			req.Operation = "apply"
			req.Token = rest[1]
			return req, asJSON, nil
		}
		if !slices.Contains(rest, "--dry-run") {
			return req, false, resets.ErrInvalid
		}
		rest = slices.DeleteFunc(rest, func(a string) bool { return a == "--dry-run" })
		req.Operation = "preview"
		if slices.Contains(rest, "--allow-claude-once") {
			req.AllowClaudeOnce = true
			rest = slices.DeleteFunc(rest, func(arg string) bool { return arg == "--allow-claude-once" })
			if len(rest) == 0 || slices.ContainsFunc(rest, func(arg string) bool { return !strings.HasPrefix(arg, "claude:") }) {
				return req, false, resets.ErrInvalid
			}
			req.Accounts = rest
			return req, asJSON, nil
		}
	case "refresh", "cancel":
	default:
		return req, false, resets.ErrInvalid
	}
	if len(rest) == 1 && rest[0] == "--all" && req.Operation != "cancel" {
		req.All = true
		return req, asJSON, nil
	}
	if len(rest) != 1 || !strings.Contains(rest[0], ":") {
		return req, false, resets.ErrInvalid
	}
	req.Accounts = rest
	return req, asJSON, nil
}

func resetsCmd(args []string) error {
	req, asJSON, err := resetArgs(args)
	if err != nil {
		return err
	}
	st, err := nexus.OpenStore()
	if err != nil {
		return err
	}
	defer st.Close()
	v, err := resets.New(st).Run(context.Background(), req)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(v)
	}
	fmt.Println(lipgloss.NewStyle().Bold(true).Render(localization.T("resets.title")))
	if req.Operation == "history" {
		for _, e := range v.Events {
			fmt.Printf("%s  %s  %s\n", time.Unix(e.At, 0).Format(time.RFC3339), e.Account, localization.T("resets."+e.Kind))
		}
		return nil
	}
	for _, r := range v.Rows {
		status := r.Status
		if v.Results[r.Account] != "" {
			status = v.Results[r.Account]
		}
		if r.Blocked {
			status = "uncertain"
		}
		count := "—"
		if r.Status == "ready" || r.Status == "partial" {
			count = fmt.Sprint(r.Count)
		}
		fmt.Printf("%-26s %4s  %-14s", r.Account, count, status)
		if slices.Contains(v.Preview, r.Account) {
			fmt.Print(" ✓")
		}
		if r.Due > 0 {
			fmt.Printf("  ⏱ %s", time.Unix(r.Due, 0).Format(time.RFC3339))
		}
		fmt.Println()
		for _, g := range r.Grants {
			fmt.Printf("  %s ×%d", g.Program, g.Count)
			if g.Expires > 0 {
				fmt.Printf("  %s", time.Unix(g.Expires, 0).Format(time.RFC3339))
			}
			for _, w := range g.Windows {
				fmt.Printf("  %s %.1f%%", w.Kind, w.Used)
			}
			fmt.Println()
		}
	}
	if v.Token != "" {
		fmt.Printf("\n%s\n%s resets redeem --apply %s\n", strings.Join(v.Preview, ", "), progName(), v.Token)
	}
	return nil
}

func resetBlocked(ctx context.Context, scope model.AccountScope) bool {
	st := nexus.Default().Store()
	return st != nil && resets.New(st).Blocked(ctx, scope)
}

func resetBeforeLaunch(explicit string, profiles []model.Profile, accounts map[string]model.AccountInfo) {
	// An explicit launch, or a pool with no other capacity, is actual demand.
	var blocked *model.Profile
	for _, p := range profiles {
		if p.MonitoringOnly || p.Disabled || explicit != "" && p.Name != explicit {
			continue
		}
		a := accounts[p.Name]
		view := quota.BuildQuotaView(a.Usage, a.Email, a.Plan)
		if view.IsAvailable() {
			return
		}
		if blocked == nil && len(view.AvailReasons.ExhaustedWindows) > 0 && a.Usage.AccountScope == p.AccountScope {
			blocked = &p
		}
	}
	if blocked != nil && resetBlocked(context.Background(), blocked.AccountScope) {
		a := accounts[blocked.Name]
		a.Usage = profile.PeekUsageSnapshot(blocked.Provider, blocked.Name)
		accounts[blocked.Name] = a
	}
}
