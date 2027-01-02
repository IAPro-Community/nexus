package toolimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"

	_ "modernc.org/sqlite"
)

// orcaVersion is the version of the two documents read here.
const orcaVersion = 1

// readOrca takes the name and the folder of each repository and folder
// workspace. The same database keeps settings and sessions: the query names the
// two documents it wants, so the others are never loaded.
func readOrca(ctx context.Context, file string) ([]Folder, error) {
	address, err := orcaAddress(file)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", address)
	if err != nil {
		return nil, errFormat
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	rows, err := db.QueryContext(ctx, `SELECT domain, domain_version, length(payload),
		CASE WHEN length(payload) <= ? THEN payload ELSE '' END
		FROM profile_state_documents WHERE domain IN ('repos','folderWorkspaces') ORDER BY domain DESC`, maxDocument)
	if err != nil {
		return nil, errFormat
	}
	defer rows.Close()
	var folders []Folder
	hasRepos := false
	for rows.Next() {
		var domain string
		var version, size int
		var payload []byte
		if rows.Scan(&domain, &version, &size, &payload) != nil || version != orcaVersion || size > maxDocument {
			return nil, errFormat
		}
		var items []struct {
			Path         string  `json:"path"`
			DisplayName  string  `json:"displayName"`
			FolderPath   string  `json:"folderPath"`
			Name         string  `json:"name"`
			ConnectionID *string `json:"connectionId"`
			IsArchived   bool    `json:"isArchived"`
		}
		if json.Unmarshal(payload, &items) != nil {
			return nil, errFormat
		}
		hasRepos = hasRepos || domain == "repos"
		for _, item := range items {
			folder := Folder{Name: item.DisplayName, Path: item.Path, Remote: item.ConnectionID != nil && *item.ConnectionID != ""}
			if domain == "folderWorkspaces" {
				folder.Name, folder.Path = item.Name, item.FolderPath
			}
			if !item.IsArchived {
				folders = append(folders, folder)
			}
		}
	}
	if rows.Err() != nil || !hasRepos {
		return nil, errFormat
	}
	return folders, nil
}

// orcaAddress opens the database without creating or changing any file next to
// it. SQLite needs its -shm file to see changes still in the -wal.
func orcaAddress(file string) (string, error) {
	query := "mode=ro"
	switch {
	case fileSize(file+"-wal") <= 0:
		if fileSize(file+"-journal") > 0 {
			return "", errOpenOnce
		}
		query += "&immutable=1"
	case fileSize(file+"-shm") < 0:
		return "", errOpenOnce
	default:
		query += "&readonly_shm=1"
	}
	return (&url.URL{Scheme: "file", Path: file, RawQuery: query}).String(), nil
}
