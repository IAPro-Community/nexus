package codex

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

// sharedItems is what every account keeps in ~/.codex once histories are joined.
// The writer locks must be shared with the sessions: they are what stops two
// accounts from writing to the same conversation.
var sharedItems = []string{
	"sessions", "archived_sessions", "thread-writer-locks", "session_index.jsonl",
	// Codex stores conversation metadata, logs, queued prompts, memories and
	// usage state in SQLite databases. They are account-independent, so one
	// canonical copy lives in the host ~/.codex and each profile links to it.
	"state_5.sqlite", "logs_2.sqlite", "queue_1.sqlite", "memories_1.sqlite",
	"thread_history_1.sqlite", "turn_metadata_1.sqlite", "goals_1.sqlite",
	// Non-session artifacts and history index.
	"history.jsonl", "plugins", "attachments", "agents", "memories", "prompts",
}

// sharedSidecars are WAL/SHM suffixes that can be left beside a profile
// SQLite database. SQLite resolves sidecars relative to the real database
// file, so a profile link never needs its own sidecar and any stale profile
// entry is removed when linking the shared database.
var sharedSidecars = []string{"-wal", "-shm"}

const sharedStoreFile = "codex-shared-store.json"

// sharedStoreState records that histories were joined and how to separate them.
type sharedStoreState struct {
	CreatedAt time.Time `json:"created_at"`
	// Origins keeps the creator of conversations that do not record it, which
	// used to be known only by the folder they were in.
	Origins map[string]string `json:"origins,omitempty"`
	// Backups maps each linked path to where its previous content went.
	Backups map[string]string `json:"backups,omitempty"`
}

func sharedStoreStatePath() (string, error) {
	data, err := config.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(data, sharedStoreFile), nil
}

func readSharedStoreState() (sharedStoreState, bool) {
	var state sharedStoreState
	path, err := sharedStoreStatePath()
	if err != nil {
		return state, false
	}
	raw, err := os.ReadFile(path)
	return state, err == nil && json.Unmarshal(raw, &state) == nil
}

func writeJSONFile(path string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".nexus-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(append(raw, '\n'))
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func sharedStoreDir() string {
	host := security.FindHostHome()
	if host == "" {
		return ""
	}
	return filepath.Join(host, ".codex")
}

func isolationAllowsSharing() bool {
	cfg, err := config.LoadConfig()
	return err == nil && cfg.IsolationPreset != model.IsolationStrict
}

// usesSharedStore reports whether this account's conversations live in the
// common store.
func usesSharedStore(home string) bool { return spec.CodexSharedHome(home) != "" }

// joinSharedStore links an account to the common store once histories were
// joined: new accounts, and links Codex replaced with a file of its own.
func joinSharedStore(home string) (bool, error) {
	if !isolationAllowsSharing() {
		return false, nil
	}
	state, joined := readSharedStoreState()
	if !joined {
		return false, nil
	}
	store := sharedStoreDir()
	if store == "" {
		return false, nil
	}
	if err := linkAccount(home, store, &state, &UnifyReport{}); err != nil {
		return false, err
	}
	return true, nil
}

// UnifyAccount is what joining one account involves.
type UnifyAccount struct {
	Profile string `json:"profile"`
	// Added conversations exist only in this account; Updated ones continue
	// the version the store already has.
	Added     int  `json:"added"`
	Updated   int  `json:"updated"`
	Identical int  `json:"identical"`
	Goals     int  `json:"goals"` // /goal records only this account has, or has newer
	Linked    bool `json:"already_linked"`
}

// UnifyReport previews or describes joining the accounts' histories.
type UnifyReport struct {
	Store    string         `json:"store"`
	Accounts []UnifyAccount `json:"accounts"`
	// Diverged lists conversations continued separately: the latest version
	// goes to the store and the others stay in the backups.
	Diverged []string `json:"diverged"`
	Ignored  []string `json:"ignored_profiles"`
	Backups  []string `json:"backups"`
	// InUse blocks the change: these Codex homes have a running process.
	InUse []string `json:"in_use"`
}

// ErrUnifyUnsupported means this system cannot share histories safely.
var ErrUnifyUnsupported = errors.New("sharing Codex histories needs Linux and an isolation preset other than strict")

func unifiableAccounts() (homes map[string]string, names, ignored []string, err error) {
	all, err := codexHomes()
	if err != nil {
		return nil, nil, nil, err
	}
	homes = map[string]string{}
	for _, home := range all {
		if home.profile == "" {
			continue
		}
		var p model.Profile
		raw, readErr := os.ReadFile(filepath.Join(filepath.Dir(home.path), "profile.json"))
		if readErr != nil || json.Unmarshal(raw, &p) != nil || p.Name != home.profile || strings.HasPrefix(home.profile, "-") {
			ignored = append(ignored, home.profile)
			continue
		}
		homes[home.profile] = home.path
		names = append(names, home.profile)
	}
	sort.Strings(names)
	return homes, names, ignored, nil
}

// PlanUnify previews joining every account's history without changing anything.
func PlanUnify() (UnifyReport, error) {
	report := UnifyReport{Store: sharedStoreDir(), Diverged: []string{}, Backups: []string{}}
	if runtime.GOOS != "linux" || report.Store == "" || !isolationAllowsSharing() {
		return report, ErrUnifyUnsupported
	}
	homes, names, ignored, err := unifiableAccounts()
	if err != nil {
		return report, err
	}
	report.Ignored = ignored
	report.InUse = runningCodexHomes()
	chosen := map[string]string{} // what the store would hold, by conversation
	for _, name := range names {
		account := UnifyAccount{Profile: name, Linked: usesSharedStore(homes[name])}
		if err := forEachOwnRollout(homes[name], func(path, id string) error {
			current, ok := chosen[id]
			if !ok {
				if stored := findRolloutCopies(filepath.Join(report.Store, "sessions"), id); len(stored) > 0 {
					current, ok = stored[0], true
				}
			}
			switch kind := compareCopies(path, current, ok); kind {
			case copyNew:
				account.Added++
				chosen[id] = path
			case copyContinues:
				account.Updated++
				chosen[id] = path
			case copyDiverged:
				report.Diverged = append(report.Diverged, path)
				if modTime(path).After(modTime(current)) {
					chosen[id] = path
				}
			default:
				account.Identical++
			}
			return nil
		}); err != nil {
			return report, err
		}
		if !account.Linked {
			if account.Goals, err = countGoals(homes[name], report.Store); err != nil {
				return report, fmt.Errorf("%s: %w", name, err)
			}
		}
		report.Accounts = append(report.Accounts, account)
	}
	return report, nil
}

type copyKind int

const (
	copyContained copyKind = iota // the store already has everything in it
	copyNew
	copyContinues
	copyDiverged
)

func compareCopies(path, current string, exists bool) copyKind {
	switch {
	case !exists:
		return copyNew
	case continues(current, path):
		return copyContained
	case continues(path, current):
		return copyContinues
	default:
		return copyDiverged
	}
}

// forEachOwnRollout visits the active conversations an account keeps outside
// the common store, including its older folder layout.
func forEachOwnRollout(home string, visit func(path, id string) error) error {
	for _, root := range []string{filepath.Join(home, "sessions"), filepath.Join(home, ".codex", "sessions")} {
		if info, err := os.Lstat(root); err != nil || !info.IsDir() {
			continue
		}
		if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.Type().IsRegular() || !isRolloutName(entry.Name()) {
				return nil
			}
			id := rolloutSessionID(entry.Name())
			if id == "" {
				return nil
			}
			return visit(path, id)
		}); err != nil {
			return err
		}
	}
	return nil
}

// ApplyUnify joins the histories. Every account must be closed. Previous folders
// are renamed, never deleted, and an interrupted run can simply be repeated.
func ApplyUnify() (UnifyReport, error) {
	report := UnifyReport{Store: sharedStoreDir(), Diverged: []string{}, Backups: []string{}}
	if runtime.GOOS != "linux" || report.Store == "" || !isolationAllowsSharing() {
		return report, ErrUnifyUnsupported
	}
	homes, names, ignored, err := unifiableAccounts()
	if err != nil {
		return report, err
	}
	report.Ignored = ignored
	release, err := closeAccounts(homes, &report)
	if err != nil {
		return report, err
	}
	defer release()

	state, _ := readSharedStoreState()
	if state.CreatedAt.IsZero() {
		state.CreatedAt = time.Now().UTC()
	}
	for _, name := range names {
		if err := linkAccount(homes[name], report.Store, &state, &report); err != nil {
			return report, fmt.Errorf("%s: %w", name, err)
		}
	}
	return report, nil
}

// closeAccounts makes sure no Codex runs and keeps Nexus from starting one.
func closeAccounts(homes map[string]string, report *UnifyReport) (func(), error) {
	var locks []*TUILock
	release := func() {
		for _, lock := range locks {
			_ = lock.Release()
		}
	}
	for name, home := range homes {
		lock, ok, err := TryAcquireMaintenanceLock(home)
		if err != nil {
			release()
			return nil, err
		}
		if !ok {
			report.InUse = append(report.InUse, name)
			continue
		}
		locks = append(locks, lock)
	}
	if len(report.InUse) == 0 {
		report.InUse = runningCodexHomes()
	}
	if len(report.InUse) > 0 {
		release()
		return nil, ErrTUIBusy
	}
	return release, nil
}

// linkAccount moves one account's conversations to the store and links to it.
func linkAccount(home, store string, state *sharedStoreState, report *UnifyReport) error {
	pending := false
	for _, item := range sharedItems {
		pending = pending || !isLinkTo(filepath.Join(home, item), filepath.Join(store, item))
	}
	if !pending {
		for _, item := range sharedSQLiteItems() {
			removeProfileSQLiteSidecars(home, item)
		}
		return nil
	}
	if state.Origins == nil {
		state.Origins = map[string]string{}
	}
	if state.Backups == nil {
		state.Backups = map[string]string{}
	}
	stamp := time.Now().UTC().Format("20060102T150405.000000000")
	account := UnifyAccount{Profile: filepath.Base(filepath.Dir(home))}
	accountID := readCodexAuthAccountID(filepath.Join(home, "auth.json"))
	imported := readCrossAccountSessionIDs(home)
	sessions := filepath.Join(store, "sessions")
	for _, item := range sharedItems {
		if !isSharedDirectory(item) {
			continue
		}
		if err := os.MkdirAll(filepath.Join(store, item), 0700); err != nil {
			return err
		}
	}
	if err := forEachOwnRollout(home, func(path, id string) error {
		if accountID != "" && !imported[id] && state.Origins[id] == "" && readRolloutMeta(path).CreatorID == "" {
			state.Origins[id] = accountID
		}
		stored := ""
		if found := findRolloutCopies(sessions, id); len(found) > 0 {
			stored = found[0]
		}
		switch compareCopies(path, stored, stored != "") {
		case copyContained:
			account.Identical++
			return nil
		case copyNew:
			account.Added++
		case copyContinues:
			account.Updated++
		case copyDiverged:
			report.Diverged = append(report.Diverged, path)
			if !modTime(path).After(modTime(stored)) {
				return nil
			}
		}
		day, err := rolloutDay(filepath.Base(path))
		if err != nil {
			return err
		}
		if stored != "" {
			// Keep the replaced version: when it diverged nobody else has it.
			replaced := filepath.Join(store, "nexus-replaced-"+stamp, filepath.Base(stored))
			if err := moveFile(stored, replaced); err != nil {
				return err
			}
			report.Backups = append(report.Backups, replaced)
		}
		return linkOrCopy(path, filepath.Join(sessions, day, filepath.Base(path)))
	}); err != nil {
		return err
	}
	if err := addMissingArchived(home, store); err != nil {
		return err
	}
	if err := mergeIndexIntoStore(home, store); err != nil {
		return err
	}
	if err := mergeHistoryIntoStore(home, store); err != nil {
		return err
	}
	for _, item := range mergeableSQLiteItems() {
		if _, err := mergeSQLiteIntoStore(home, store, item); err != nil {
			return err
		}
	}
	for _, item := range sharedArtifactDirs() {
		if err := mergeDirIntoStore(home, store, item); err != nil {
			return err
		}
	}
	// Goals have their own timestamp-aware merge and backup. Once a goal
	// database is linked to the store, the store is canonical so a goal removed
	// there never comes back from a stale profile copy.
	if !allGoalsLinked(home, store) {
		goals, backups, err := mergeGoals(home, store, filepath.Join(store, "nexus-replaced-"+stamp))
		report.Backups = append(report.Backups, backups...)
		if err != nil {
			return err
		}
		account.Goals = goals
	}
	statePath, err := sharedStoreStatePath()
	if err != nil {
		return err
	}
	for _, item := range sharedItems {
		path, target := filepath.Join(home, item), filepath.Join(store, item)
		if isLinkTo(path, target) {
			continue
		}
		if _, err := os.Lstat(path); err == nil {
			backup := path + ".nexus-before-join-" + stamp
			// Recorded before the rename so an interrupted run can be undone.
			if state.Backups[path] == "" {
				state.Backups[path] = backup
			}
			if err := writeJSONFile(statePath, state); err != nil {
				return err
			}
			if err := os.Rename(path, backup); err != nil {
				return err
			}
			report.Backups = append(report.Backups, backup)
		}
		if err := os.Symlink(target, path); err != nil {
			return err
		}
	}
	for _, item := range sharedSQLiteItems() {
		removeProfileSQLiteSidecars(home, item)
	}
	report.Accounts = append(report.Accounts, account)
	return writeJSONFile(statePath, state)
}

func isSharedDirectory(item string) bool {
	switch item {
	case "sessions", "archived_sessions", "thread-writer-locks", "plugins", "attachments", "agents", "memories", "prompts":
		return true
	}
	return false
}

// sharedArtifactDirs returns the shared tree items that are merged entry by
// entry before the account switches to a symlink.
func sharedArtifactDirs() []string {
	out := make([]string, 0, len(sharedItems))
	for _, item := range sharedItems {
		if isSharedDirectory(item) && item != "sessions" && item != "archived_sessions" && item != "thread-writer-locks" {
			out = append(out, item)
		}
	}
	return out
}

// mergeDirIntoStore copies a profile's artifact directory into the host store
// without replacing host entries. Missing files and nested directories are
// added, and exact duplicates are skipped so repeated joins stay cheap.
func mergeDirIntoStore(home, store, item string) error {
	src := filepath.Join(home, item)
	dst := filepath.Join(store, item)
	info, err := os.Lstat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil || rel == "." {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.Type()&os.ModeSymlink != 0 {
			if _, statErr := os.Lstat(target); statErr == nil {
				return nil
			}
			link, readErr := os.Readlink(path)
			if readErr != nil {
				return nil
			}
			return os.Symlink(link, target)
		}
		if entry.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if _, statErr := os.Lstat(target); statErr == nil {
			return nil
		}
		return linkOrCopy(path, target)
	})
}

// sharedSQLiteItems returns the database names whose primary file is a shared
// SQLite target. The sidecars are managed explicitly so stale profile WAL/SHM
// files never shadow the host database.
func sharedSQLiteItems() []string {
	var out []string
	for _, item := range sharedItems {
		if strings.HasSuffix(item, ".sqlite") {
			out = append(out, item)
		}
	}
	return out
}

// mergeableSQLiteItems excludes goals_*.sqlite, which mergeGoals handles with
// its own timestamp rules and backup of the replaced database.
func mergeableSQLiteItems() []string {
	var out []string
	for _, item := range sharedSQLiteItems() {
		if strings.HasPrefix(item, "goals_") {
			continue
		}
		out = append(out, item)
	}
	return out
}

// allGoalsLinked reports whether every profile-local goals database is either
// absent or already a link to the store. A dangling link still counts: the
// store is canonical and the profile only needs the link re-established later.
func allGoalsLinked(home, store string) bool {
	paths, err := filepath.Glob(filepath.Join(home, "goals_*.sqlite"))
	if err != nil {
		return false
	}
	for _, path := range paths {
		if _, err := os.Lstat(path); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return false
		}
		if !isLinkTo(path, filepath.Join(store, filepath.Base(path))) {
			return false
		}
	}
	return true
}

// removeProfileSQLiteSidecars removes stale WAL/SHM entries beside a profile
// database symlink. SQLite resolves sidecars relative to the real database
// file, so an explicit profile sidecar symlink is never used and is unsafe to
// leave as shared machine state.
func removeProfileSQLiteSidecars(home, name string) {
	for _, suffix := range sharedSidecars {
		local := filepath.Join(home, name+suffix)
		fi, err := os.Lstat(local)
		if err != nil {
			continue
		}
		if fi.Mode()&os.ModeSymlink != 0 || fi.Mode().IsRegular() {
			_ = os.Remove(local)
		}
	}
}

func addMissingArchived(home, store string) error {
	own := filepath.Join(home, "archived_sessions")
	if info, err := os.Lstat(own); err != nil || !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(own)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		dst := filepath.Join(store, "archived_sessions", entry.Name())
		if _, err := os.Lstat(dst); err == nil || !entry.Type().IsRegular() {
			continue
		}
		if err := linkOrCopy(filepath.Join(own, entry.Name()), dst); err != nil {
			return err
		}
	}
	return nil
}

func mergeIndexIntoStore(home, store string) error {
	target := filepath.Join(store, "session_index.jsonl")
	if isLinkTo(filepath.Join(home, "session_index.jsonl"), target) {
		return nil
	}
	merged, err := readSessionIndexMap(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	own, err := readSessionIndexMap(filepath.Join(home, "session_index.jsonl"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for id, entry := range own {
		if previous, ok := merged[id]; !ok || indexEntryNewer(entry, previous) {
			merged[id] = entry
		}
	}
	return writeSessionIndexMap(target, merged)
}

// UndoUnify gives each account its own folders back. The common store keeps
// everything, so conversations created meanwhile are still listed by Nexus.
func UndoUnify() (UnifyReport, error) {
	report := UnifyReport{Store: sharedStoreDir(), Diverged: []string{}, Backups: []string{}}
	state, joined := readSharedStoreState()
	if !joined {
		return report, nil
	}
	homes, names, ignored, err := unifiableAccounts()
	if err != nil {
		return report, err
	}
	report.Ignored = ignored
	release, err := closeAccounts(homes, &report)
	if err != nil {
		return report, err
	}
	defer release()
	for _, name := range names {
		for _, item := range sharedItems {
			path := filepath.Join(homes[name], item)
			if !isLinkTo(path, filepath.Join(report.Store, item)) {
				continue
			}
			if err := os.Remove(path); err != nil {
				return report, err
			}
			if backup := state.Backups[path]; backup != "" {
				// Shared file contents would let two accounts write to one file.
				if err := ownFiles(backup); err != nil {
					return report, err
				}
				if err := os.Rename(backup, path); err != nil {
					return report, err
				}
			}
		}
		report.Accounts = append(report.Accounts, UnifyAccount{Profile: name})
	}
	path, err := sharedStoreStatePath()
	if err != nil {
		return report, err
	}
	return report, os.Remove(path)
}

func isLinkTo(path, target string) bool {
	got, err := os.Readlink(path)
	return err == nil && filepath.Clean(got) == filepath.Clean(target)
}

func moveFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

// linkOrCopy adds src to the store without using disk twice when possible.
func linkOrCopy(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	if os.Link(src, dst) == nil {
		return nil
	}
	return replaceWithCopy(src, dst)
}

// ownFiles replaces hard links under root with independent copies.
func ownFiles(root string) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		return replaceWithCopy(path, path)
	})
}
