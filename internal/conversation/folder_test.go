package conversation

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

func folderFixture(t *testing.T, claudeList []model.Session, codexList []codex.UnifiedResumeSession) *int {
	t.Helper()
	reads := 0
	oldClaude, oldCodex, oldNow := listClaudeFolder, listCodexSessions, now
	listClaudeFolder = func(string) []model.Session { return claudeList }
	listCodexSessions = func(context.Context) ([]codex.UnifiedResumeSession, error) { reads++; return codexList, nil }
	codexSessions = codexCache{}
	t.Cleanup(func() {
		listClaudeFolder, listCodexSessions, now = oldClaude, oldCodex, oldNow
		codexSessions = codexCache{}
	})
	return &reads
}

func TestInFolderListsOnlyPeople(t *testing.T) {
	work, _ := filepath.EvalSymlinks(t.TempDir())
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(work, link); err != nil {
		t.Skip("links are not available")
	}
	at := time.Now()
	var fromClaude []model.Session
	for range 30 {
		fromClaude = append(fromClaude, model.Session{ID: "auto", Automation: true, UpdatedAt: at})
	}
	fromClaude = append(fromClaude, model.Session{ID: "c1", ProfileID: "ia1", Title: "Corrigir login", UpdatedAt: at.Add(-time.Hour)})
	folderFixture(t, fromClaude, []codex.UnifiedResumeSession{
		{ID: "x1", Workspace: link, Profile: "ia2", Title: "Testes", UpdatedAt: at},
		{ID: "x2", Workspace: work, Automation: true},
		{ID: "x3", Workspace: work, UnavailableReason: "no account"},
		{ID: "x4", Workspace: filepath.Dir(work)},
		{ID: "x5", Workspace: ""},
	})
	for _, folder := range []string{work, link} {
		got, err := InFolder(context.Background(), folder)
		if err != nil || len(got) != 2 {
			t.Fatalf("got %+v %v", got, err)
		}
		if got[0].Provider != "codex" || got[0].ID != "x1" || got[0].Codex == nil || got[0].Profile != "ia2" {
			t.Fatalf("newest first, got %+v", got[0])
		}
		if got[1].Provider != "claude" || got[1].ID != "c1" || got[1].Profile != "ia1" || got[1].Title != "Corrigir login" {
			t.Fatalf("got %+v", got[1])
		}
	}
}

func TestInFolderReadsCodexOnce(t *testing.T) {
	reads := folderFixture(t, nil, nil)
	at := time.Now()
	now = func() time.Time { return at }
	folder := t.TempDir()
	for range 10 {
		if _, err := InFolder(context.Background(), folder); err != nil {
			t.Fatal(err)
		}
	}
	if *reads != 1 {
		t.Fatalf("read %d times", *reads)
	}
	at = at.Add(31 * time.Second)
	_, _ = InFolder(context.Background(), folder)
	if *reads != 2 {
		t.Fatalf("read %d times after it got old", *reads)
	}
}
