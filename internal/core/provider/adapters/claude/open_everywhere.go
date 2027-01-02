package claude

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

// computerLogin is the key of the person's own Claude folder, next to the ones
// of the accounts. No account can have an empty name.
const computerLogin = ""

func everyConfigDir() map[string]string {
	dirs := map[string]string{}
	maps.Copy(dirs, profileConfigDirs())
	if host := security.FindHostHome(); host != "" {
		dirs[computerLogin] = filepath.Join(host, ".claude")
	}
	return dirs
}

// OpenEverywhere returns the conversations some Claude is writing to now, with
// an account of Nexus or the login of this computer, also in the background.
func OpenEverywhere() map[string]bool {
	open := map[string]bool{}
	for _, record := range liveRecords(everyConfigDir()) {
		if record.SessionID != "" {
			open[record.SessionID] = true
		}
	}
	return open
}

// ListFolder returns the conversations of one folder that can be continued,
// from every account and from the login of this computer. ProfileID names the
// account only when no other one has the conversation at hand.
func ListFolder(folder string) []model.Session {
	if real, err := filepath.EvalSymlinks(folder); err == nil {
		folder = real
	}
	name := ProjectDirName(filepath.ToSlash(folder))
	dirs := everyConfigDir()
	stores := map[string][]string{}
	for _, login := range slices.Sorted(maps.Keys(dirs)) {
		if store, err := filepath.EvalSymlinks(filepath.Join(dirs[login], "projects")); err == nil {
			stores[store] = append(stores[store], login)
		}
	}
	found := map[string]model.Session{}
	for _, store := range slices.Sorted(maps.Keys(stores)) {
		owner := computerLogin
		if logins := stores[store]; len(logins) == 1 {
			owner = logins[0]
		}
		for _, s := range folderTranscripts(filepath.Join(store, name), folder) {
			s.ProfileID = owner
			if other, repeated := found[s.ID]; repeated {
				if s.ProfileID == "" {
					s.ProfileID = other.ProfileID
				}
				if other.UpdatedAt.After(s.UpdatedAt) {
					s.UpdatedAt, s.Title = other.UpdatedAt, other.Title
				}
			}
			found[s.ID] = s
		}
	}
	return slices.Collect(maps.Values(found))
}

func folderTranscripts(dir, folder string) []model.Session {
	entries, _ := os.ReadDir(dir)
	var sessions []model.Session
	for _, e := range entries {
		id, isTranscript := strings.CutSuffix(e.Name(), ".jsonl")
		info, err := e.Info()
		if !isTranscript || id == "" || e.IsDir() || err != nil {
			continue
		}
		file := filepath.Join(dir, e.Name())
		meta := readTranscriptMeta(file)
		// Different folders can have the same name here.
		if meta.CWD != "" && !within(folder, meta.CWD) || transcriptEmpty(file) {
			continue
		}
		sessions = append(sessions, model.Session{
			ProviderID: "claude", ID: id, Title: meta.Title, Workspace: folder,
			UpdatedAt: info.ModTime(), ResumeSupported: true, Automation: meta.Automation,
		})
	}
	return sessions
}

func within(folder, path string) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && filepath.IsLocal(rel)
}
