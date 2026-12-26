package codex

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// resumeIndexEntry adds what only the Codex database knows about a thread. It is
// the only readable source for conversations Codex already compressed.
type resumeIndexEntry struct {
	sessionIndexEntry
	creatorID  string
	automation bool
}

// Codex also keeps titles in state_N.sqlite. An immutable read avoids creating
// WAL/shared-memory files while the user is only browsing or canceling.
func readResumeSQLiteIndex(ctx context.Context, home string) map[string]resumeIndexEntry {
	result := make(map[string]resumeIndexEntry)
	for _, dir := range []string{home, filepath.Join(home, ".codex")} {
		paths, _ := filepath.Glob(filepath.Join(dir, "state_*.sqlite"))
		for _, path := range paths {
			// Windows paths need a leading slash so the URI keeps the drive
			// letter as part of the absolute path instead of becoming opaque.
			uriPath := filepath.ToSlash(path)
			if !strings.HasPrefix(uriPath, "/") {
				uriPath = "/" + uriPath
			}
			uri := (&url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=ro&immutable=1"}).String()
			db, err := sql.Open("sqlite", uri)
			if err != nil {
				continue
			}
			readThreads(ctx, db, result)
			_ = db.Close()
		}
	}
	return result
}

func readThreads(ctx context.Context, db *sql.DB, result map[string]resumeIndexEntry) {
	rows, err := db.QueryContext(ctx, `SELECT id, title, cwd, updated_at, source, thread_source, creator_account_id FROM threads`)
	if err != nil {
		// Databases from before Codex 0.168 do not record the creator.
		rows, err = db.QueryContext(ctx, `SELECT id, title, cwd, updated_at, NULL, NULL, NULL FROM threads`)
		if err != nil {
			return
		}
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var title, cwd, source, threadSource, creator sql.NullString
		var updated sql.NullInt64
		if rows.Scan(&id, &title, &cwd, &updated, &source, &threadSource, &creator) != nil || id == "" {
			continue
		}
		entry := resumeIndexEntry{
			sessionIndexEntry: sessionIndexEntry{ID: id, ThreadName: title.String, CWD: cwd.String},
			creatorID:         creator.String,
			automation:        isAutomationSource(source.String, threadSource.String),
		}
		if updated.Valid && updated.Int64 > 0 {
			entry.UpdatedAt = time.Unix(updated.Int64, 0).UTC().Format(time.RFC3339Nano)
		}
		if previous, ok := result[id]; !ok || indexEntryNewer(entry.sessionIndexEntry, previous.sessionIndexEntry) {
			result[id] = entry
		}
	}
}
