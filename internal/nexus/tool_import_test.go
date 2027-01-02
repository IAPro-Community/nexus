package nexus

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/toolimport"
)

const importConversation = "0199aaaa-1111-7222-8333-444455556666"

type toolImportFixture struct {
	service  *ToolImportService
	home     string
	folders  map[toolimport.Tool][]toolimport.Folder
	projects []store.Project
	talks    map[string][]conversation.FolderConversation
	open     map[string]bool
	known    bool
	started  []string
	titles   []string
	onStart  func()
	startErr error
}

func (f *toolImportFixture) List(context.Context) ([]store.Project, error) { return f.projects, nil }

func (f *toolImportFixture) Create(_ context.Context, name, path string) (store.Project, error) {
	for _, p := range f.projects {
		if p.CanonicalPath == path {
			return p, nil
		}
	}
	p := store.Project{ID: fmt.Sprintf("p%d", len(f.projects)+1), Name: name, CanonicalPath: path}
	f.projects = append(f.projects, p)
	return p, nil
}

func newToolImportFixture(t *testing.T) *toolImportFixture {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &toolImportFixture{
		home: home, known: true, open: map[string]bool{},
		folders: map[toolimport.Tool][]toolimport.Folder{}, talks: map[string][]conversation.FolderConversation{},
	}
	f.service = &ToolImportService{
		projects:  f,
		home:      func() string { return home },
		forbidden: func(path string) error { return nil },
		read: func(context.Context, string) []toolimport.Source {
			var out []toolimport.Source
			for _, tool := range []toolimport.Tool{toolimport.Herdr, toolimport.Orca} {
				if list, ok := f.folders[tool]; ok {
					out = append(out, toolimport.Source{Tool: tool, Status: toolimport.Ready, Folders: list})
				}
			}
			return out
		},
		inFolder: func(_ context.Context, folder string) ([]conversation.FolderConversation, error) {
			return f.talks[folder], nil
		},
		open: func() (map[string]bool, bool) { return f.open, f.known },
		start: func(_ context.Context, projectID, title, command string) (string, error) {
			if f.onStart != nil {
				f.onStart()
			}
			if f.startErr != nil {
				return "", f.startErr
			}
			f.started = append(f.started, projectID+" "+command)
			f.titles = append(f.titles, title)
			return fmt.Sprintf("shell-%d", len(f.started)), nil
		},
		now: time.Now,
	}
	accounts, carries, creator := connectedAccounts, carriesConversation, codexNeedsCreator
	connectedAccounts = func(context.Context, string) ([]TypedAgentAccount, error) {
		return []TypedAgentAccount{{ProfileID: "ia1"}, {ProfileID: "ia2"}, {ProfileID: "ia7", SameAsComputer: true}}, nil
	}
	carriesConversation = func(context.Context, string, string, string) string { return "" }
	codexNeedsCreator = func(context.Context) bool { return true }
	t.Cleanup(func() { connectedAccounts, carriesConversation, codexNeedsCreator = accounts, carries, creator })
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	return f
}

// folder creates home/name; git is the content of .git, or "dir".
func (f *toolImportFixture) folder(t *testing.T, name, git string) string {
	t.Helper()
	path := filepath.Join(f.home, name)
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	var err error
	switch git {
	case "":
	case "dir":
		err = os.MkdirAll(filepath.Join(path, ".git"), 0o700)
	default:
		err = os.WriteFile(filepath.Join(path, ".git"), []byte(git), 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func (f *toolImportFixture) herdr(paths ...string) {
	for _, path := range paths {
		f.folders[toolimport.Herdr] = append(f.folders[toolimport.Herdr], toolimport.Folder{Name: filepath.Base(path), Path: path})
	}
}

func talk(provider, id, profile string) conversation.FolderConversation {
	c := conversation.FolderConversation{Provider: provider, ID: id, Title: "Corrigir login", Profile: profile, UpdatedAt: time.Now()}
	if provider == "codex" {
		c.Codex = &codex.UnifiedResumeSession{ID: id, Profile: profile}
	}
	return c
}

func (f *toolImportFixture) bring(t *testing.T, items ...ToolImportItem) []ToolImportResult {
	t.Helper()
	results, err := f.service.Bring(context.Background(), items)
	if err != nil || len(results) != len(items) {
		t.Fatalf("results=%+v err=%v", results, err)
	}
	return results
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var refused ToolImportError
	if !errors.As(err, &refused) || refused.Code != code {
		t.Fatalf("got %v, want %s", err, code)
	}
}

func TestToolPreviewMarksOnlyNewRepositories(t *testing.T) {
	f := newToolImportFixture(t)
	repo, known := f.folder(t, "loja", "dir"), f.folder(t, "api", "dir")
	plain, system := f.folder(t, "notas", ""), f.folder(t, "sistema", "dir")
	tree := f.folder(t, "loja-fix", "gitdir: "+filepath.Join(repo, ".git", "worktrees", "fix")+"\n")
	sub := f.folder(t, "parte", "gitdir: ../loja/.git/modules/parte\n")
	f.projects = []store.Project{{ID: "p1", CanonicalPath: known}}
	f.service.forbidden = func(path string) error {
		if path == system {
			return errors.New("system")
		}
		return nil
	}
	f.herdr(repo, known, plain, system, tree, sub, f.home, filepath.Join(f.home, "sumiu"))
	f.folders[toolimport.Herdr] = append(f.folders[toolimport.Herdr], toolimport.Folder{Name: "longe", Path: repo, Remote: true})
	preview, err := f.service.Preview(context.Background())
	if err != nil || len(preview.Tools) != 1 || !preview.Conversations {
		t.Fatalf("preview=%+v err=%v", preview, err)
	}
	var got []string
	for _, x := range preview.Tools[0].Folders {
		got = append(got, strings.Join([]string{x.Name, x.Kind, x.WorktreeOf, x.ProjectID, fmt.Sprint(x.Suggested), x.Blocked}, "|"))
	}
	want := []string{
		"loja|repo|||true|", "api|repo||p1|false|", "notas|folder|||false|", "sistema|repo|||false|FOLDER_BLOCKED",
		"loja-fix|worktree|loja||false|", "parte|repo|||true|", filepath.Base(f.home) + "|home|||false|",
		"sumiu|folder|||false|FOLDER_MISSING", "longe|folder|||false|FOLDER_REMOTE",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestToolConversationsSuggestTheOwningAccount(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	bound := talk("codex", "bound", "ia2")
	bound.Codex.Diverged = true
	gone := talk("codex", "gone", "antiga")
	gone.Codex.AccountID = "acc"
	f.talks[path] = []conversation.FolderConversation{
		talk("claude", "owned", "ia2"), talk("claude", "computer", ""), bound, gone, talk("claude", "busy", "ia1"),
	}
	f.open["claude:busy"] = true
	list, err := f.service.Conversations(context.Background(), path)
	if err != nil || len(list) != 5 {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	var got []string
	for _, c := range list {
		line := c.ID + " " + c.Blocked
		for _, a := range c.Accounts {
			line += " " + a.ProfileID
			if a.Suggested {
				line += "*"
			}
		}
		got = append(got, line)
	}
	want := "owned  ia1 ia2* ia7\ncomputer  ia1 ia2 ia7*\nbound  ia2*\ngone CONVERSATION_BOUND\nbusy OPEN_ELSEWHERE ia1* ia2 ia7"
	if strings.Join(got, "\n") != want {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), want)
	}
	connectedAccounts = func(context.Context, string) ([]TypedAgentAccount, error) { return nil, nil }
	f.service.accounts = map[string]importAccounts{}
	list, _ = f.service.Conversations(context.Background(), path)
	if list[0].Blocked != "NO_ACCOUNT" || list[0].Accounts == nil {
		t.Fatalf("got %+v", list[0])
	}
	f.known = false
	if list, _ = f.service.Conversations(context.Background(), path); list[0].Blocked != "OPEN_UNKNOWN" {
		t.Fatalf("got %+v", list[0])
	}
	if preview, _ := f.service.Preview(context.Background()); preview.Conversations {
		t.Fatal("conversations were offered without knowing which ones are open")
	}
}

func TestToolImportTypesTheCommandOnce(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	other := strings.Replace(importConversation, "0199", "0198", 1)
	f.talks[path] = []conversation.FolderConversation{talk("claude", importConversation, "ia1"), talk("codex", other, "ia1")}
	got := f.bring(t,
		ToolImportItem{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "ia1"},
		ToolImportItem{Path: path, Provider: "codex", ConversationID: other, ProfileID: "ia1"})
	want := []string{"p1 nexus claude:ia1 --resume " + importConversation, "p1 nexus codex:ia1 resume " + other}
	if fmt.Sprint(f.started) != fmt.Sprint(want) {
		t.Fatalf("started %v", f.started)
	}
	if want := f.talks[path][0].Title; want == "" || f.titles[0] != want {
		t.Fatalf("the terminal is called %q, want the name of the conversation %q", f.titles[0], want)
	}
	if got[0].Result != "opened" || got[0].ProjectID != "p1" || got[0].RuntimeID != "shell-1" || got[1].Result != "opened" {
		t.Fatalf("got %+v", got)
	}
}

func TestToolImportRefusesWhatOpenedMeanwhile(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	f.talks[path] = []conversation.FolderConversation{talk("claude", importConversation, "ia1")}
	// It opens while the account is being prepared, the slowest check.
	carriesConversation = func(context.Context, string, string, string) string {
		f.open["claude:"+importConversation] = true
		return ""
	}
	got := f.bring(t, ToolImportItem{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "ia1"})
	if got[0].Result != "refused" || got[0].Code != "OPEN_ELSEWHERE" || len(f.started) != 0 || len(f.projects) != 0 {
		t.Fatalf("got %+v, started %v, projects %v", got, f.started, f.projects)
	}
}

func TestToolImportRefusesTheSameConversationTwice(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	f.talks[path] = []conversation.FolderConversation{talk("claude", importConversation, "ia1")}
	item := ToolImportItem{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "ia1"}
	f.onStart = func() {
		_, err := f.service.Bring(context.Background(), []ToolImportItem{item})
		wantCode(t, err, "IMPORT_RUNNING")
	}
	if got := f.bring(t, item, item); got[0].Result != "opened" || got[1].Code != "OPEN_ELSEWHERE" {
		t.Fatalf("got %+v", got)
	}
	f.onStart = nil
	if got := f.bring(t, item); got[0].Code != "OPEN_ELSEWHERE" {
		t.Fatalf("got %+v", got)
	}
	if list, _ := f.service.Conversations(context.Background(), path); list[0].Blocked != "OPEN_ELSEWHERE" {
		t.Fatalf("got %+v", list)
	}
	// By then the agent has registered itself, or never opened.
	f.service.now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	if got := f.bring(t, item); got[0].Result != "opened" {
		t.Fatalf("got %+v", got)
	}
}

func TestToolImportAcceptsOnlyWhatThePreviewShows(t *testing.T) {
	f := newToolImportFixture(t)
	path, hidden := f.folder(t, "loja", "dir"), f.folder(t, "segredo", "dir")
	f.herdr(path)
	f.talks[hidden] = []conversation.FolderConversation{talk("claude", importConversation, "ia1")}
	got := f.bring(t,
		ToolImportItem{Path: hidden},
		ToolImportItem{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "ia1"})
	if got[0].Code != "FOLDER_UNKNOWN" || got[1].Code != "CONVERSATION_MISSING" || len(f.projects) != 0 {
		t.Fatalf("got %+v projects %v", got, f.projects)
	}
	_, err := f.service.Conversations(context.Background(), hidden)
	wantCode(t, err, "FOLDER_UNKNOWN")
	f.talks[path] = f.talks[hidden]
	got = f.bring(t, ToolImportItem{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "outra"})
	if got[0].Code != "ACCOUNT_UNAVAILABLE" {
		t.Fatalf("got %+v", got)
	}
}

func TestToolImportKeepsGoingAfterARefusal(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	ids := []string{"a", "b", "c"}
	var items []ToolImportItem
	for _, id := range ids {
		f.talks[path] = append(f.talks[path], talk("claude", id+importConversation[1:], "ia1"))
		items = append(items, ToolImportItem{Path: path, Provider: "claude", ConversationID: id + importConversation[1:], ProfileID: "ia1"})
	}
	calls := 0
	carriesConversation = func(context.Context, string, string, string) string {
		if calls++; calls == 2 {
			return protocol.TypedAgentBound
		}
		return ""
	}
	got := f.bring(t, items...)
	if got[0].Result != "opened" || got[1].Code != "CONVERSATION_BOUND" || got[2].Result != "opened" || got[1].ConversationID != items[1].ConversationID {
		t.Fatalf("got %+v", got)
	}
	f.startErr = errors.New("no terminal in " + path)
	f.service.now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	if got = f.bring(t, items[0]); got[0].Code != "TERMINAL_FAILED" {
		t.Fatalf("got %+v", got)
	}
	f.startErr = nil
	if got = f.bring(t, items[0]); got[0].Result != "opened" {
		t.Fatalf("a terminal that did not open must not block the next try: %+v", got)
	}
}

func TestToolImportStopsWhenThePersonLeaves(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	second := strings.Replace(importConversation, "0199", "0198", 1)
	f.talks[path] = []conversation.FolderConversation{talk("claude", importConversation, "ia1"), talk("claude", second, "ia1")}
	ctx, leave := context.WithCancel(context.Background())
	f.onStart = leave
	got, err := f.service.Bring(ctx, []ToolImportItem{
		{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "ia1"},
		{Path: path, Provider: "claude", ConversationID: second, ProfileID: "ia1"},
	})
	if err != nil || got[0].Result != "opened" || got[1].Code != "STOPPED" || len(f.started) != 1 {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestToolImportTwiceKeepsOneProject(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	link := filepath.Join(f.home, "atalho")
	if err := os.Symlink(path, link); err != nil {
		t.Skip("links are not available")
	}
	f.herdr(path, link)
	f.folders[toolimport.Orca] = []toolimport.Folder{{Name: "Loja", Path: path}}
	preview, _ := f.service.Preview(context.Background())
	if len(preview.Tools[0].Folders) != 1 || len(preview.Tools[1].Folders) != 1 {
		t.Fatalf("preview %+v", preview.Tools)
	}
	got := f.bring(t, ToolImportItem{Path: path}, ToolImportItem{Path: path})
	again := f.bring(t, ToolImportItem{Path: path})
	if got[0].Result != "added" || got[1].Result != "existing" || again[0].Result != "existing" || len(f.projects) != 1 || again[0].ProjectID != "p1" {
		t.Fatalf("got %+v %+v projects %v", got, again, f.projects)
	}
}

func TestToolImportLimitsConversations(t *testing.T) {
	f := newToolImportFixture(t)
	path := f.folder(t, "loja", "dir")
	f.herdr(path)
	items := []ToolImportItem{{Path: path}}
	for range MaxImportedConversations + 1 {
		items = append(items, ToolImportItem{Path: path, Provider: "claude", ConversationID: importConversation, ProfileID: "ia1"})
	}
	_, err := f.service.Bring(context.Background(), items)
	wantCode(t, err, "TOO_MANY")
	if len(f.projects) != 0 {
		t.Fatal("a refused request changed something")
	}
}
