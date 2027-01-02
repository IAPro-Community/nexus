package app

import (
	"encoding/json"
	"fmt"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	auditVerifyUsage = "Usage: nexus audit verify [--json]"
	auditListUsage   = "Usage: nexus audit list [--limit N] [--json]"
)

// auditCmd is the read-only entry point of `nexus audit`. The ledger is
// written by the code paths that take decisions; the CLI only verifies and
// lists, so auditing never becomes a way to append a decision.
func auditCmd(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(auditVerifyUsage)
		fmt.Println(auditListUsage)
		return nil
	}
	switch args[0] {
	case "verify":
		return auditVerifyCmd(args[1:])
	case "list":
		return auditListCmd(args[1:])
	default:
		return fmt.Errorf("unknown audit subcommand %q; %s", args[0], auditVerifyUsage)
	}
}

// auditStore opens the product store the same way every other command does.
// A nil store is an error here: silently reporting an empty chain would be
// indistinguishable from a valid one.
func auditStore() (*store.Store, error) {
	st := nexus.Default().Store()
	if st == nil {
		return nil, fmt.Errorf("nexus store is unavailable; run `nexus doctor`")
	}
	return st, nil
}

func auditVerifyCmd(args []string) error {
	isJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			isJSON = true
		default:
			return fmt.Errorf("unknown flag %q; %s", arg, auditVerifyUsage)
		}
	}

	st, err := auditStore()
	if err != nil {
		return err
	}
	report, verifyErr := st.VerifyAuditChain()

	if isJSON {
		payload := struct {
			OK     bool                   `json:"ok"`
			Report store.AuditChainReport `json:"report"`
			Error  string                 `json:"error,omitempty"`
		}{OK: verifyErr == nil, Report: report}
		if verifyErr != nil {
			payload.Error = verifyErr.Error()
		}
		b, marshalErr := json.MarshalIndent(payload, "", "  ")
		if marshalErr != nil {
			return marshalErr
		}
		fmt.Println(string(b))
		if verifyErr != nil {
			return verifyErr
		}
		return nil
	}

	if verifyErr != nil {
		if report.BrokenSequence > 0 {
			fmt.Printf("audit chain BROKEN at sequence %d (entries=%d)\n", report.BrokenSequence, report.Entries)
		}
		return verifyErr
	}
	fmt.Printf("audit chain OK: %d entries, head %s\n", report.Entries, shortHash(report.HeadHash))
	return nil
}

func auditListCmd(args []string) error {
	isJSON := false
	limit := 50
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			isJSON = true
		case "--limit":
			i++
			if i >= len(args) {
				return fmt.Errorf("--limit requires a value; %s", auditListUsage)
			}
			if _, err := fmt.Sscanf(args[i], "%d", &limit); err != nil || limit <= 0 {
				return fmt.Errorf("--limit must be a positive integer; %s", auditListUsage)
			}
		default:
			return fmt.Errorf("unknown flag %q; %s", arg, auditListUsage)
		}
	}

	st, err := auditStore()
	if err != nil {
		return err
	}
	entries, err := st.ListAuditEntries(limit)
	if err != nil {
		return err
	}
	if isJSON {
		b, marshalErr := json.MarshalIndent(entries, "", "  ")
		if marshalErr != nil {
			return marshalErr
		}
		fmt.Println(string(b))
		return nil
	}
	if len(entries) == 0 {
		fmt.Println("audit chain is empty")
		return nil
	}
	for _, entry := range entries {
		reason := entry.Reason
		if reason != "" {
			reason = " — " + reason
		}
		fmt.Printf("%d  %s  %s %s → %s%s\n", entry.Sequence,
			entry.RecordedAt.Format("2006-01-02T15:04:05Z"),
			entry.Actor, entry.Action, entry.Decision, reason)
	}
	return nil
}

func shortHash(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}
