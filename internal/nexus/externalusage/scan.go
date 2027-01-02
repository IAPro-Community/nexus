// Package externalusage reads token counters from the local transcripts of
// Claude Code and Codex. It never keeps message text, prompts, credentials or
// paths, and never writes to the transcripts.
package externalusage

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	// Retention bounds both the files worth opening and the stored events.
	Retention = 90 * 24 * time.Hour

	maxWalkEntries  = 50000
	maxBytesPerFile = 8 << 20
	maxBytesPerScan = 48 << 20
	maxLineBytes    = 2 << 20
	headerBytes     = 256
)

// ScanReport describes one bounded pass. HasMore means that data already on
// disk was left for the next pass.
type ScanReport struct {
	Files    int   `json:"files"`
	Messages int   `json:"messages"`
	Bytes    int64 `json:"bytes"`
	HasMore  bool  `json:"has_more"`
}

// Source is one transcript directory. Dir must come from the local user's own
// provider configuration, never from a request.
type Source struct {
	Provider string
	Dir      string
}

// parser reads one line. It may update the cursor context that later lines of
// the same file depend on.
type parser func(line []byte, context *store.LocalUsageCursor) (store.LocalUsageEvent, bool)

var parsers = map[string]parser{"claude": parseClaudeLine, "codex": parseCodexLine}

// Digest is the one-way identifier stored in place of session and message IDs.
func Digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// projectName keeps only the folder name, and hides the user name when the
// session ran in the home directory itself.
func projectName(cwd string) string {
	cwd = strings.ReplaceAll(strings.TrimSpace(cwd), "\\", "/")
	if cwd == "" {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && filepath.Clean(cwd) == filepath.Clean(strings.ReplaceAll(home, "\\", "/")) {
		return "~"
	}
	name := cwd[strings.LastIndex(strings.TrimRight(cwd, "/"), "/")+1:]
	name = strings.TrimRight(name, "/")
	if len(name) > 128 {
		return ""
	}
	return name
}

// plausibleTime rejects unreadable timestamps and impossible dates.
func plausibleTime(raw string) (time.Time, bool) {
	when, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil || when.After(time.Now().Add(time.Hour)) || when.Year() < 2000 {
		return time.Time{}, false
	}
	return when.UTC(), true
}

type transcript struct {
	path     string
	modified time.Time
}

// listTranscripts returns the files changed within the retention, newest
// first. Links are never followed, so a pass stays inside the directory.
func listTranscripts(ctx context.Context, dir string) ([]transcript, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("transcript source is not a directory")
	}
	files, visited := []transcript{}, 0
	oldest := time.Now().Add(-Retention)
	err = filepath.WalkDir(dir, func(path string, item fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return nil // unreadable or just removed: the rest still counts
		}
		if visited++; visited > maxWalkEntries {
			return errors.New("too many transcript directory entries")
		}
		if !item.Type().IsRegular() || !strings.HasSuffix(item.Name(), ".jsonl") {
			return nil
		}
		if info, err := item.Info(); err == nil && info.ModTime().After(oldest) {
			files = append(files, transcript{path, info.ModTime()})
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].modified.After(files[j].modified) })
	return files, err
}

// Scan reads what is new in the source, within the limits of one pass.
func Scan(ctx context.Context, db *store.Store, source Source) (ScanReport, error) {
	var report ScanReport
	parse, ok := parsers[source.Provider]
	if db == nil || !ok {
		return report, errors.New("local usage source unavailable")
	}
	files, err := listTranscripts(ctx, source.Dir)
	if err != nil {
		return report, err
	}
	for _, file := range files {
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		if report.Bytes >= maxBytesPerScan {
			report.HasMore = true
			break
		}
		if err := scanFile(ctx, db, source.Provider, file.path, parse, &report); err != nil {
			return report, err
		}
	}
	return report, nil
}

func scanFile(ctx context.Context, db *store.Store, provider, path string, parse parser, report *ScanReport) error {
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() {
		return nil // removed or replaced since the listing
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !os.SameFile(before, info) {
		return nil
	}
	// The cursor belongs to a file generation: its path plus a stable prefix.
	// Without a complete first record the prefix could still change.
	header := make([]byte, headerBytes)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	prefix := header[:n]
	if newline := bytes.IndexByte(prefix, '\n'); newline >= 0 {
		prefix = prefix[:newline+1]
	} else if n < headerBytes {
		return nil
	}
	hash := Digest(path + ":" + Digest(string(prefix)))
	cursor, err := db.LocalUsageCursor(ctx, provider, hash)
	if err != nil {
		return err
	}
	if cursor.Offset > info.Size() {
		cursor = store.LocalUsageCursor{}
	}
	start := cursor.Offset
	allow := min(info.Size()-start, maxBytesPerFile, maxBytesPerScan-report.Bytes)
	if allow <= 0 {
		return nil
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return err
	}
	reader := bufio.NewReaderSize(io.LimitReader(file, allow), 64<<10)
	events := make([]store.LocalUsageEvent, 0, 64)
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			break // incomplete line: read again when it is finished
		}
		if err != nil {
			return err
		}
		cursor.Offset += int64(len(line))
		if len(line) > maxLineBytes {
			continue
		}
		if event, ok := parse(line, &cursor); ok {
			events = append(events, event)
		}
	}
	if cursor.Offset == start {
		if allow < maxBytesPerFile {
			// Either an unfinished last line, or the budget of this pass
			// ended inside a line that the next one will read whole.
			report.HasMore = report.HasMore || start+allow < info.Size()
			return nil
		}
		// One line larger than a whole pass carries no counters: step over
		// it, and the remainder is discarded as an invalid record.
		cursor.Offset += allow
	}
	if err := db.SaveLocalUsage(ctx, provider, hash, cursor, events); err != nil {
		return err
	}
	report.Files++
	report.Messages += len(events)
	report.Bytes += cursor.Offset - start
	report.HasMore = report.HasMore || start+allow < info.Size()
	return nil
}
