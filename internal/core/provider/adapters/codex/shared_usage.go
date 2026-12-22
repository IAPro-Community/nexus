package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

const sessionHoldersFile = "codex-session-holders.json"

// sessionHold is the account seen writing a conversation, and since when.
type sessionHold struct {
	AccountID string    `json:"account_id"`
	PID       int       `json:"pid"`
	Since     time.Time `json:"since"`
}

type heldRollout struct {
	path  string
	since time.Time
}

// heldRollouts lists the conversations an account is writing right now in the
// common store. Files there do not say who spent the quota, so a reading counts
// only when the account was already seen holding the conversation. Closed
// conversations are never used: the official reading covers them.
func heldRollouts(accountID string) []heldRollout {
	store := sharedStoreDir()
	data, err := config.DataDir()
	if store == "" || accountID == "" || err != nil {
		return nil
	}
	path := filepath.Join(data, sessionHoldersFile)
	known := map[string]sessionHold{}
	_ = readJSONFile(path, &known)
	current := map[string]sessionHold{}
	changed := false
	var held []heldRollout
	for id, holder := range lockHolders(filepath.Join(store, "thread-writer-locks")) {
		if holder.home == "" {
			continue
		}
		account := readCodexAuthAccountID(filepath.Join(holder.home, "auth.json"))
		if account == "" {
			continue
		}
		hold, ok := known[id]
		if !ok || hold.PID != holder.pid || !strings.EqualFold(hold.AccountID, account) {
			hold = sessionHold{AccountID: account, PID: holder.pid, Since: time.Now().UTC()}
			changed = true
		}
		current[id] = hold
		if !strings.EqualFold(account, accountID) {
			continue
		}
		if files := findRolloutCopies(filepath.Join(store, "sessions"), id); len(files) == 1 && !strings.HasSuffix(files[0], ".zst") {
			held = append(held, heldRollout{path: files[0], since: hold.Since})
		}
	}
	if changed || len(current) != len(known) {
		_ = writeJSONFile(path, current)
	}
	return held
}

// lockHolder is the process writing a conversation and the Codex home it uses, "" if
// unknown.
type lockHolder struct {
	pid  int
	home string
}

func readJSONFile(path string, value any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, value)
}
