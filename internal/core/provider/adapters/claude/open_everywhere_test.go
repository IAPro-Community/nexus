//go:build !windows

package claude

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestOpenEverywhereIncludesTheComputerLogin(t *testing.T) {
	backgroundFixture(t, os.Getpid())
	host := t.TempDir()
	t.Setenv("NEXUS_REAL_HOME", host)
	pid := strconv.Itoa(os.Getpid())
	sessions := filepath.Join(host, ".claude", "sessions")
	writeFixture(t, filepath.Join(sessions, "1.json"), `{"pid":`+pid+`,"sessionId":"computer"}`)
	writeFixture(t, filepath.Join(sessions, "2.json"), `{"pid":`+pid+`,"procStart":"1","sessionId":"host-reused"}`)
	open := OpenEverywhere()
	// "new" runs in the background: it writes to the conversation all the same.
	for _, id := range []string{"computer", "terminal", "new"} {
		if !open[id] {
			t.Errorf("%s is open and was not reported: %v", id, open)
		}
	}
	if _, err := os.Stat("/proc/self/stat"); err == nil && open["host-reused"] {
		t.Error("a reused PID counted as an open conversation")
	}
}

func byID(list []model.Session) map[string]model.Session {
	out := map[string]model.Session{}
	for _, s := range list {
		out[s.ID] = s
	}
	return out
}

func TestListFolderJoinsAccountsAndTheComputer(t *testing.T) {
	data := t.TempDir()
	host := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("NEXUS_REAL_HOME", host)
	work := filepath.Join(t.TempDir(), "my-shop")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(work, link); err != nil {
		t.Fatal(err)
	}
	work, _ = filepath.EvalSymlinks(work)
	said := func(cwd string) string {
		return `{"type":"user","cwd":"` + cwd + `","message":{"role":"user","content":"Corrigir login"}}` + "\n"
	}
	account := filepath.Join(data, "profiles", "claude", "ia1", "home", ".claude", "projects", ProjectDirName(work))
	computer := filepath.Join(host, ".claude", "projects", ProjectDirName(work))
	writeFixture(t, filepath.Join(account, "both.jsonl"), said(work))
	writeFixture(t, filepath.Join(account, "empty.jsonl"), `{"type":"ai-title"}`+"\n")
	writeFixture(t, filepath.Join(computer, "both.jsonl"), said(work))
	writeFixture(t, filepath.Join(computer, "computer.jsonl"), said(work))
	// Claude gives "my-shop" and "my/shop" the same folder name.
	writeFixture(t, filepath.Join(computer, "sibling.jsonl"), said(filepath.Join(filepath.Dir(work), "my", "shop")))
	later := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(computer, "both.jsonl"), later, later); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{work, link} {
		got := byID(ListFolder(folder))
		if len(got) != 2 || got["both"].ProfileID != "ia1" || got["computer"].ProfileID != "" {
			t.Fatalf("%s: got %+v", folder, got)
		}
		if !got["both"].UpdatedAt.Equal(later) || got["both"].Title == "" {
			t.Fatalf("got %+v", got["both"])
		}
	}
	if got := ListFolder(t.TempDir()); len(got) != 0 {
		t.Fatalf("another folder listed %+v", got)
	}
}

func TestListFolderNamesNoAccountForASharedHistory(t *testing.T) {
	data := backgroundFixture(t, 0)
	t.Setenv("NEXUS_REAL_HOME", t.TempDir())
	shared, _ := filepath.EvalSymlinks(filepath.Join(data, "profiles", "claude", "owner", "home", ".claude", "projects"))
	work, _ := filepath.EvalSymlinks(t.TempDir())
	writeFixture(t, filepath.Join(shared, ProjectDirName(work), "a.jsonl"), `{"type":"user","message":{"content":"oi"}}`+"\n")
	if got := ListFolder(work); len(got) != 1 || got[0].ProfileID != "" {
		t.Fatalf("got %+v", got)
	}
}
