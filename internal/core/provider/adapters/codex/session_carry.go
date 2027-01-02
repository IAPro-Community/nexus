package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

var sessionIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// IsSessionID reports whether value is a Codex thread id.
func IsSessionID(value string) bool { return sessionIDPattern.MatchString(value) }

// ResumeSessionID returns the thread id a `codex resume <id>` or
// `codex exec resume <id>` command line opens, or "".
func ResumeSessionID(args []string) string {
	resuming := false
	for _, arg := range args {
		if arg == "resume" {
			resuming = true
		} else if resuming && IsSessionID(arg) {
			return arg
		}
	}
	return ""
}

// CarrySession makes the most complete copy of a conversation available to a
// profile, so any account can continue it. A copy is replaced only when the new
// one continues it; when accounts continued it separately, an account without a
// copy gets the latest. A conversation Nexus cannot find is left for Codex to report.
func CarrySession(profileName, sessionID string) error {
	if !IsSessionID(sessionID) {
		return nil
	}
	home, err := config.ProfileHome("codex", profileName)
	if err != nil {
		return err
	}
	shared := usesSharedStore(home)
	if shared {
		// Everything is already there, except what older layouts still keep.
		home = sharedStoreDir()
	}
	own := filepath.Join(home, "sessions")
	copies := findRolloutCopies(own, sessionID)
	local := ""
	if len(copies) > 0 {
		local = copies[0]
	} else if len(findRolloutCopies(filepath.Join(home, "archived_sessions"), sessionID)) > 0 {
		return nil // Archived by this account on purpose: Codex explains it.
	}
	homes, err := codexHomes()
	if err != nil {
		return err
	}
	for _, source := range homes {
		for _, root := range sessionRoots(source.path) {
			if !config.FilesystemPathsEquivalent(root, own) {
				copies = append(copies, findRolloutCopies(root, sessionID)...)
			}
		}
	}
	if len(copies) == 0 {
		return nil
	}
	best, diverged := mostCompleteCopy(copies)
	if diverged && local != "" {
		return nil // The caller chose this account knowing it holds its own copy.
	}
	if best == local || (local != "" && sameContent(best, local)) {
		return nil
	}
	day, err := rolloutDay(filepath.Base(best))
	if err != nil {
		return err
	}
	dst := filepath.Join(own, day, filepath.Base(best))
	if err := replaceWithCopy(best, dst); err != nil {
		return err
	}
	// A compressed file and its plain form are one conversation: keep the new one.
	if local != "" && local != dst {
		if err := os.Remove(local); err != nil {
			return err
		}
	}
	if shared {
		return nil
	}
	source := profileNameFromSessionsPath(best)
	if shouldMarkCrossAccount(home, best, source) {
		if err := recordCrossAccountSession(home, sessionID, source, best); err != nil {
			return fmt.Errorf("record carried session: %w", err)
		}
	}
	for _, source := range homes {
		mergeSessionIndexFromFile(home, sessionID, filepath.Join(source.path, "session_index.jsonl"))
	}
	return nil
}

type codexHome struct {
	path    string
	profile string
	host    bool
}

// codexHomes lists every place a Codex conversation may be kept: Nexus accounts,
// their older layout, the user's own Codex and its legacy account folders.
func codexHomes() ([]codexHome, error) {
	data, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	profiles := filepath.Join(data, "profiles", "codex")
	entries, err := os.ReadDir(profiles)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var homes []codexHome
	for _, entry := range entries {
		if entry.IsDir() {
			root := filepath.Join(profiles, entry.Name())
			homes = append(homes,
				codexHome{path: filepath.Join(root, "home"), profile: entry.Name()},
				// Some older installations kept Codex files at the profile root.
				codexHome{path: root})
		}
	}
	if host := security.FindHostHome(); host != "" {
		homes = append(homes, codexHome{path: filepath.Join(host, ".codex"), host: true})
		legacy := filepath.Join(host, ".codex-accounts")
		entries, _ := os.ReadDir(legacy)
		for _, entry := range entries {
			if entry.IsDir() {
				homes = append(homes, codexHome{path: filepath.Join(legacy, entry.Name())})
			}
		}
	}
	return homes, nil
}

func sessionRoots(home string) []string {
	return []string{
		filepath.Join(home, "sessions"), filepath.Join(home, ".codex", "sessions"),
		filepath.Join(home, "archived_sessions"), filepath.Join(home, ".codex", "archived_sessions"),
	}
}

// rolloutDay is the year/month/day folder Codex files a conversation under.
func rolloutDay(name string) (string, error) {
	day := strings.TrimPrefix(name, "rollout-")
	if len(day) < len("2006-01-02") {
		return "", fmt.Errorf("session file without a date: %s", name)
	}
	at, err := time.Parse("2006-01-02", day[:len("2006-01-02")])
	if err != nil {
		return "", fmt.Errorf("session file without a date: %w", err)
	}
	return filepath.Join(at.Format("2006"), at.Format("01"), at.Format("02")), nil
}

func isRolloutName(name string) bool {
	return strings.HasPrefix(name, "rollout-") &&
		(strings.HasSuffix(name, ".jsonl") || strings.HasSuffix(name, ".jsonl.zst"))
}

func rolloutSessionID(name string) string {
	return extractSessionIDFromRolloutName(strings.TrimSuffix(name, ".zst"))
}

// findRolloutCopies lists the files holding a conversation under root.
func findRolloutCopies(root, sessionID string) []string {
	var found []string
	for _, pattern := range []string{"rollout-*" + sessionID + ".jsonl", "rollout-*" + sessionID + ".jsonl.zst"} {
		for _, dir := range []string{root, filepath.Join(root, "*", "*", "*")} {
			matches, _ := filepath.Glob(filepath.Join(dir, pattern))
			for _, path := range matches {
				if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
					found = append(found, path)
				}
			}
		}
	}
	return found
}

// mostCompleteCopy picks the copy that contains all the others. When there is
// none it returns the latest one and reports the divergence.
func mostCompleteCopy(paths []string) (string, bool) {
	best := paths[0]
	diverged := false
	for _, path := range paths[1:] {
		switch {
		case continues(path, best):
			best = path
		case continues(best, path):
		default:
			diverged = true
			if modTime(path).After(modTime(best)) {
				best = path
			}
		}
	}
	return best, diverged
}

// continues reports whether file a holds everything in b. A compressed file is
// compared by the size it records and by time: equal sizes are the same
// conversation, and the longer one must also be the most recent.
func continues(a, b string) bool {
	zstA, zstB := strings.HasSuffix(a, ".zst"), strings.HasSuffix(b, ".zst")
	if !zstA && !zstB {
		return hasPrefixOf(a, b)
	}
	if zstA && zstB && sameContent(a, b) {
		return true
	}
	sizeA, okA := contentSize(a)
	sizeB, okB := contentSize(b)
	if okA && okB {
		return sizeA == sizeB || (sizeA > sizeB && !modTime(a).Before(modTime(b)))
	}
	// Codex compresses only idle conversations, so the plain file went on.
	return !zstA && !modTime(a).Before(modTime(b))
}

// contentSize is the size of a conversation once expanded.
func contentSize(path string) (uint64, bool) {
	if !strings.HasSuffix(path, ".zst") {
		info, err := os.Stat(path)
		if err != nil {
			return 0, false
		}
		return uint64(max(info.Size(), 0)), true
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	header := make([]byte, 18)
	n, _ := io.ReadFull(f, header)
	return zstdContentSize(header[:n])
}

// zstdContentSize reads the optional content size of a Zstandard frame header
// (RFC 8878, section 3.1.1.1).
func zstdContentSize(header []byte) (uint64, bool) {
	if len(header) < 6 || !bytes.Equal(header[:4], []byte{0x28, 0xB5, 0x2F, 0xFD}) {
		return 0, false
	}
	descriptor := header[4]
	singleSegment := descriptor&0x20 != 0
	at := 5 + []int{0, 1, 2, 4}[descriptor&3]
	if !singleSegment {
		at++
	}
	width := []int{0, 2, 4, 8}[descriptor>>6]
	if width == 0 && singleSegment {
		width = 1
	}
	if width == 0 || len(header) < at+width {
		return 0, false
	}
	var size uint64
	for i := width - 1; i >= 0; i-- {
		size = size<<8 | uint64(header[at+i])
	}
	if width == 2 {
		size += 256
	}
	return size, true
}

func modTime(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

func sameContent(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	if errA != nil || errB != nil || infoA.Size() != infoB.Size() {
		return false
	}
	return os.SameFile(infoA, infoB) || hasPrefixOf(a, b)
}

// hasPrefixOf reports whether file a starts with the whole content of b.
func hasPrefixOf(a, b string) bool {
	fa, err := os.Open(a)
	if err != nil {
		return false
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false
	}
	defer fb.Close()
	infoA, errA := fa.Stat()
	infoB, errB := fb.Stat()
	if errA != nil || errB != nil || infoA.Size() < infoB.Size() {
		return false
	}
	// Copies made by Nexus keep the original time, so equal size and time settle it.
	if infoA.Size() == infoB.Size() && infoA.ModTime().Equal(infoB.ModTime()) {
		return true
	}
	bufA, bufB := make([]byte, 1<<16), make([]byte, 1<<16)
	for left := infoB.Size(); left > 0; {
		n := min(left, int64(len(bufB)))
		if _, err := io.ReadFull(fb, bufB[:n]); err != nil {
			return false
		}
		if _, err := io.ReadFull(fa, bufA[:n]); err != nil || !bytes.Equal(bufA[:n], bufB[:n]) {
			return false
		}
		left -= n
	}
	return true
}

func replaceWithCopy(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".nexus-carry-*.tmp")
	if err != nil {
		return err
	}
	_ = tmp.Close()
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := copyFile(src, tmp.Name()); err != nil {
		return err
	}
	if err := os.Chtimes(tmp.Name(), info.ModTime(), info.ModTime()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// SessionHolder finds where a conversation is open right now, through the writer
// lock Codex keeps for it. open is false when nobody holds it; profile is empty
// when the holder is Codex running outside Nexus.
func SessionHolder(sessionID string) (profile string, open bool) {
	if !IsSessionID(sessionID) {
		return "", false
	}
	if data, err := config.DataDir(); err == nil {
		// In the common store the lock file does not tell the accounts apart.
		if holder, ok := lockHolders(filepath.Join(sharedStoreDir(), "thread-writer-locks"))[sessionID]; ok {
			root := filepath.Join(data, "profiles", "codex")
			if rel, err := filepath.Rel(root, holder.home); holder.home != "" && err == nil && !strings.HasPrefix(rel, "..") {
				return strings.Split(filepath.ToSlash(rel), "/")[0], true
			}
			return "", true
		}
	}
	held := func(home string) bool {
		f, err := os.Open(filepath.Join(home, "thread-writer-locks", sessionID+".lock"))
		if err != nil {
			return false
		}
		defer f.Close()
		if err := flockShared(f, false); err != nil {
			return isLockBusy(err)
		}
		_ = flockUnlock(f)
		return false
	}
	if data, err := config.DataDir(); err == nil {
		root := filepath.Join(data, "profiles", "codex")
		entries, _ := os.ReadDir(root)
		for _, entry := range entries {
			home := filepath.Join(root, entry.Name(), "home")
			if !usesSharedStore(home) && held(home) {
				return entry.Name(), true
			}
		}
	}
	if host := security.FindHostHome(); host != "" && held(filepath.Join(host, ".codex")) {
		return "", true
	}
	return "", false
}

// ResumeNeedsCreator reports whether this Codex refuses to resume a conversation
// with an account other than the one that created it.
func ResumeNeedsCreator(ctx context.Context) bool {
	bin, err := spec.MustGet("codex").ResolveBinary()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "features", "list").Output()
	return err == nil && accountCheckEnabled(string(out))
}

func accountCheckEnabled(features string) bool {
	for _, line := range strings.Split(features, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 1 && fields[0] == "cli_resume_account_check" {
			return fields[len(fields)-1] == "true"
		}
	}
	return false
}

// rolloutMeta is the part of a conversation header Nexus shows or filters by.
type rolloutMeta struct {
	CWD       string
	CreatorID string
	// Automation marks threads no person drives: scripted runs and subagents.
	Automation bool
}

func readRolloutMeta(path string) rolloutMeta {
	var meta rolloutMeta
	if strings.HasSuffix(path, ".zst") {
		return meta
	}
	_ = forEachJSONLFile(path, 1, func(line []byte) error {
		var event struct {
			Payload struct {
				CWD          string          `json:"cwd"`
				CreatorID    string          `json:"creator_account_id"`
				Source       json.RawMessage `json:"source"`
				ThreadSource string          `json:"thread_source"`
			} `json:"payload"`
		}
		if json.Unmarshal(line, &event) == nil {
			p := event.Payload
			meta = rolloutMeta{CWD: p.CWD, CreatorID: p.CreatorID, Automation: isAutomationSource(string(p.Source), p.ThreadSource)}
		}
		return nil
	})
	return meta
}

// isAutomationSource reads the session source as Codex stores it: a plain name
// for exec runs, an object for subagents.
func isAutomationSource(source, threadSource string) bool {
	source = strings.Trim(strings.TrimSpace(source), `"`)
	return threadSource == "subagent" || source == "exec" || strings.HasPrefix(source, "{")
}
