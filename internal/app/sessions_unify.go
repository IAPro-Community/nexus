package app

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// sessionsUnifyCmd joins the Codex histories of every account into ~/.codex.
// Without --apply or --undo it only shows what would happen.
func sessionsUnifyCmd(args []string) error {
	asJSON := hasProviderLaunchFlag(args, "--json")
	apply := hasProviderLaunchFlag(args, "--apply")
	undo := hasProviderLaunchFlag(args, "--undo")
	yes := hasProviderLaunchFlag(args, "--yes")
	if apply && undo {
		return errors.New(localization.T("unify.applyOrUndo"))
	}
	change := apply || undo
	if asJSON && change && !yes {
		return errors.New(localization.T("unify.jsonNeedsYes"))
	}

	report, err := codex.PlanUnify()
	if err != nil {
		return unifyError(report, err)
	}
	if !asJSON && !undo {
		printUnifyReport(report)
	}
	if change {
		if len(report.InUse) > 0 {
			return unifyError(report, codex.ErrTUIBusy)
		}
		if !yes {
			if !IsTerminal() {
				return errors.New(localization.T("storage.confirmNeedsTTY"))
			}
			question := "unify.confirm"
			if undo {
				question = "unify.confirmUndo"
			}
			fmt.Print(localization.T(question) + " ")
			if !confirmed(bufio.NewReader(os.Stdin)) {
				return nil
			}
		}
		run := codex.ApplyUnify
		if undo {
			run = codex.UndoUnify
		}
		if report, err = run(); err != nil {
			return unifyError(report, err)
		}
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"applied": apply, "undone": undo, "report": report})
	}
	switch {
	case undo:
		fmt.Println(localization.T("unify.undone"))
	case apply:
		fmt.Println(localization.T("unify.done", map[string]any{"Store": report.Store}))
		for _, backup := range report.Backups {
			fmt.Println("  " + backup)
		}
	default:
		fmt.Println(localization.T("storage.applyHint", map[string]any{"Command": progName() + " sessions unify --apply"}))
	}
	return nil
}

func printUnifyReport(report codex.UnifyReport) {
	for _, account := range report.Accounts {
		key := "unify.account"
		if account.Linked {
			key = "unify.accountLinked"
		}
		fmt.Println(localization.T(key, map[string]any{
			"Profile": account.Profile, "Added": account.Added, "Updated": account.Updated, "Identical": account.Identical,
		}))
		if account.Goals > 0 {
			fmt.Println("  " + localization.T("unify.goals", map[string]any{"Count": account.Goals}))
		}
	}
	if len(report.Diverged) > 0 {
		fmt.Println(localization.T("unify.diverged", map[string]any{"Count": len(report.Diverged)}))
		for _, path := range report.Diverged {
			fmt.Println("  " + path)
		}
	}
	if len(report.Ignored) > 0 {
		fmt.Println(localization.T("unify.ignored", map[string]any{"Profiles": strings.Join(report.Ignored, ", ")}))
	}
	if len(report.InUse) > 0 {
		fmt.Println(localization.T("unify.inUse", map[string]any{"Homes": strings.Join(report.InUse, ", ")}))
	}
}

func unifyError(report codex.UnifyReport, err error) error {
	switch {
	case errors.Is(err, codex.ErrUnifyUnsupported):
		return errors.New(localization.T("unify.unsupported"))
	case errors.Is(err, codex.ErrTUIBusy):
		return errors.New(localization.T("unify.inUse", map[string]any{"Homes": strings.Join(report.InUse, ", ")}))
	}
	return err
}

func confirmed(in *bufio.Reader) bool {
	answer, _ := in.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes", "s", "sim", "si", "sí":
		return true
	}
	return false
}
