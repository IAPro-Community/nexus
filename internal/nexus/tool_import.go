package nexus

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/toolimport"
)

// MaxImportedConversations limits how many agents one import can open.
const MaxImportedConversations = 5

const (
	maxImportItems = 500
	// openingTime is how long an agent may take to show that it holds the
	// conversation it was asked to open.
	openingTime       = 2 * time.Minute
	importAccountsAge = 30 * time.Second
)

// Why something cannot be brought, as stable codes.
const (
	ImportFolderMissing       = "FOLDER_MISSING"
	ImportFolderRemote        = "FOLDER_REMOTE"
	ImportFolderBlocked       = "FOLDER_BLOCKED"
	ImportFolderUnknown       = "FOLDER_UNKNOWN"
	ImportOpenElsewhere       = "OPEN_ELSEWHERE"
	ImportOpenUnknown         = "OPEN_UNKNOWN"
	ImportNoAccount           = "NO_ACCOUNT"
	ImportAccountUnavailable  = "ACCOUNT_UNAVAILABLE"
	ImportConversationBound   = "CONVERSATION_BOUND"
	ImportConversationMissing = "CONVERSATION_MISSING"
	ImportTerminalFailed      = "TERMINAL_FAILED"
	ImportStopped             = "STOPPED"
	ImportTooMany             = "TOO_MANY"
	ImportRunning             = "IMPORT_RUNNING"
)

// ToolImportError refuses a whole request.
type ToolImportError struct{ Code string }

func (e ToolImportError) Error() string { return "tool import: " + e.Code }

// ToolFolder is a folder of another tool as Nexus sees it.
type ToolFolder struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Kind is repo, worktree, folder or home.
	Kind       string `json:"kind"`
	WorktreeOf string `json:"worktree_of,omitempty"`
	ProjectID  string `json:"project_id,omitempty"`
	Suggested  bool   `json:"suggested"`
	Blocked    string `json:"blocked,omitempty"`
}

// ToolSource is one tool found on this computer.
type ToolSource struct {
	ID      toolimport.Tool   `json:"id"`
	Status  toolimport.Status `json:"status"`
	Folders []ToolFolder      `json:"folders"`
}

// ToolPreview is what could be brought. Nothing changes by asking for it.
type ToolPreview struct {
	Tools []ToolSource `json:"tools"`
	// Conversations is false where Nexus cannot tell which ones are open.
	Conversations bool `json:"conversations"`
}

// ToolConversation is a conversation of a folder and who can continue it.
type ToolConversation struct {
	Provider  string              `json:"provider"`
	ID        string              `json:"id"`
	Title     string              `json:"title"`
	UpdatedAt time.Time           `json:"updated_at"`
	Accounts  []TypedAgentAccount `json:"accounts"`
	Blocked   string              `json:"blocked,omitempty"`
}

// ToolImportItem is one choice: a folder, or a conversation of a folder.
type ToolImportItem struct {
	Path           string `json:"path"`
	Provider       string `json:"provider"`
	ConversationID string `json:"conversation_id"`
	ProfileID      string `json:"profile_id"`
}

// ToolImportResult is what happened with one choice: added, existing, opened
// or refused, this one with the reason in Code.
type ToolImportResult struct {
	Path           string `json:"path"`
	ConversationID string `json:"conversation_id,omitempty"`
	Result         string `json:"result"`
	Code           string `json:"code,omitempty"`
	ProjectID      string `json:"project_id,omitempty"`
	RuntimeID      string `json:"runtime_id,omitempty"`
}

type importProjects interface {
	List(context.Context) ([]store.Project, error)
	Create(ctx context.Context, name, path string) (store.Project, error)
}

type importAccounts struct {
	at   time.Time
	list []TypedAgentAccount
}

// ToolImportService brings folders and conversations from other tools.
type ToolImportService struct {
	projects  importProjects
	home      func() string
	read      func(ctx context.Context, home string) []toolimport.Source
	inFolder  func(ctx context.Context, folder string) ([]conversation.FolderConversation, error)
	open      func() (map[string]bool, bool)
	start     func(ctx context.Context, projectID, title, command string) (runtimeID string, err error)
	forbidden func(path string) error
	now       func() time.Time

	running  sync.Mutex
	mu       sync.Mutex
	opening  map[string]time.Time
	accounts map[string]importAccounts
}

// NewToolImportService uses forbidden to refuse folders that can never be a
// project, such as the ones of the system.
func NewToolImportService(n *Nexus, projects *ProjectApplicationService, forbidden func(path string) error) *ToolImportService {
	return &ToolImportService{
		projects: projects, home: security.FindHostHome, read: toolimport.Read,
		inFolder: conversation.InFolder, open: conversation.Open, forbidden: forbidden, now: time.Now,
		start: func(ctx context.Context, projectID, title, command string) (string, error) {
			// Without a slot the command belongs to this terminal only: nothing
			// repeats it when the workspace is restored.
			sess, _, err := n.StartProjectShellWithOptions(ctx, projectID, ProjectShellOptions{Title: title, StartupCommand: command})
			if err != nil {
				return "", err
			}
			return sess.RuntimeID, nil
		},
	}
}

// Preview lists the folders of the other tools.
func (s *ToolImportService) Preview(ctx context.Context) (ToolPreview, error) {
	preview := ToolPreview{Tools: []ToolSource{}}
	_, preview.Conversations = s.open()
	projects, err := s.projects.List(ctx)
	if err != nil {
		return preview, err
	}
	known := map[string]string{}
	for _, p := range projects {
		known[resolvedPath(p.CanonicalPath)] = p.ID
	}
	home := resolvedPath(s.home())
	for _, source := range s.read(ctx, s.home()) {
		tool := ToolSource{ID: source.Tool, Status: source.Status, Folders: []ToolFolder{}}
		seen := map[string]bool{}
		for _, f := range source.Folders {
			folder := ToolFolder{Name: f.Name, Path: resolvedPath(f.Path), Kind: "folder"}
			key := folder.Path
			if f.Remote {
				key = "remote:" + key
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			s.describe(&folder, f.Remote, home, known)
			tool.Folders = append(tool.Folders, folder)
		}
		preview.Tools = append(preview.Tools, tool)
	}
	return preview, nil
}

func (s *ToolImportService) describe(folder *ToolFolder, remote bool, home string, known map[string]string) {
	if remote {
		folder.Blocked = ImportFolderRemote
		return
	}
	if info, err := os.Stat(folder.Path); err != nil || !info.IsDir() {
		folder.Blocked = ImportFolderMissing
		return
	}
	folder.Kind, folder.WorktreeOf = folderKind(folder.Path)
	if folder.Path == home {
		folder.Kind, folder.WorktreeOf = "home", ""
	}
	folder.ProjectID = known[folder.Path]
	if s.forbidden(folder.Path) != nil {
		folder.Blocked = ImportFolderBlocked
		return
	}
	folder.Suggested = folder.Kind == "repo" && folder.ProjectID == ""
}

// folderKind tells a repository from a worktree, whose .git is a file that
// points into the repository it came from.
func folderKind(path string) (kind, worktreeOf string) {
	dotGit := filepath.Join(path, ".git")
	info, err := os.Stat(dotGit)
	switch {
	case err != nil:
		return "folder", ""
	case info.IsDir() || info.Size() > 4096:
		return "repo", ""
	}
	raw, _ := os.ReadFile(dotGit)
	target, _ := strings.CutPrefix(strings.TrimSpace(string(raw)), "gitdir:")
	origin, _, isWorktree := strings.Cut(filepath.ToSlash(strings.TrimSpace(target)), "/worktrees/")
	if !isWorktree {
		return "repo", ""
	}
	return "worktree", strings.TrimSuffix(filepath.Base(strings.TrimSuffix(origin, "/.git")), ".git")
}

func resolvedPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

// folder finds a folder the preview offers. Any other path is refused, or this
// would read the titles of conversations of any folder.
func (p ToolPreview) folder(path string) (ToolFolder, string) {
	var blocked string
	for _, tool := range p.Tools {
		for _, f := range tool.Folders {
			if f.Path != path {
				continue
			}
			if f.Blocked == "" {
				return f, ""
			}
			blocked = f.Blocked
		}
	}
	if blocked == "" {
		blocked = ImportFolderUnknown
	}
	return ToolFolder{}, blocked
}

// Conversations lists what was talked about in a folder of the preview.
func (s *ToolImportService) Conversations(ctx context.Context, path string) ([]ToolConversation, error) {
	preview, err := s.Preview(ctx)
	if err != nil {
		return nil, err
	}
	folder, code := preview.folder(path)
	if code != "" {
		return nil, ToolImportError{code}
	}
	found, err := s.inFolder(ctx, folder.Path)
	if err != nil {
		return nil, err
	}
	open, known := s.open()
	needsCreator := sync.OnceValue(func() bool { return codexNeedsCreator(ctx) })
	list := []ToolConversation{}
	for _, c := range found {
		accounts, err := s.accountsFor(ctx, c, needsCreator)
		if err != nil {
			return nil, err
		}
		item := ToolConversation{Provider: c.Provider, ID: c.ID, Title: toolimport.PlainName(c.Title), UpdatedAt: c.UpdatedAt, Accounts: accounts.able}
		switch {
		case !known:
			item.Blocked = ImportOpenUnknown
		case open[conversation.Key(c.Provider, c.ID)] || s.isOpening(c.Provider, c.ID):
			item.Blocked = ImportOpenElsewhere
		case accounts.connected == 0:
			item.Blocked = ImportNoAccount
		case len(accounts.able) == 0:
			item.Blocked = ImportConversationBound
		}
		list = append(list, item)
	}
	return list, nil
}

type ableAccounts struct {
	connected int
	able      []TypedAgentAccount
}

// accountsFor lists who can continue a conversation. The suggestion is its own
// account, then the one this computer uses, then the default one.
func (s *ToolImportService) accountsFor(ctx context.Context, c conversation.FolderConversation, needsCreator func() bool) (ableAccounts, error) {
	connected, err := s.connected(ctx, c.Provider)
	if err != nil {
		return ableAccounts{}, err
	}
	out := ableAccounts{connected: len(connected), able: []TypedAgentAccount{}}
	for _, a := range connected {
		if c.Codex == nil || codexCarries(*c.Codex, a.ProfileID, needsCreator) {
			out.able = append(out.able, a)
		}
	}
	if len(out.able) == 0 {
		return out, nil
	}
	chosen, _ := config.GetDefaultProfile(c.Provider)
	suggested := 0
	for _, fits := range []func(TypedAgentAccount) bool{
		func(a TypedAgentAccount) bool { return a.ProfileID == c.Profile },
		func(a TypedAgentAccount) bool { return c.Profile == "" && a.SameAsComputer },
		func(a TypedAgentAccount) bool { return a.ProfileID == chosen },
	} {
		if at := slices.IndexFunc(out.able, fits); at >= 0 {
			suggested = at
			break
		}
	}
	out.able[suggested].Suggested = true
	return out, nil
}

// connected asks for the accounts once for the many folders of one screen.
func (s *ToolImportService) connected(ctx context.Context, provider string) ([]TypedAgentAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if kept, ok := s.accounts[provider]; ok && s.now().Sub(kept.at) < importAccountsAge {
		return kept.list, nil
	}
	list, err := connectedAccounts(ctx, provider)
	if err != nil {
		return nil, err
	}
	if s.accounts == nil {
		s.accounts = map[string]importAccounts{}
	}
	s.accounts[provider] = importAccounts{at: s.now(), list: list}
	return list, nil
}

func (s *ToolImportService) isOpening(provider, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.opening[conversation.Key(provider, id)]
	return ok && s.now().Sub(at) < openingTime
}

func (s *ToolImportService) setOpening(provider, id string, opening bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.opening == nil {
		s.opening = map[string]time.Time{}
	}
	if opening {
		s.opening[conversation.Key(provider, id)] = s.now()
	} else {
		delete(s.opening, conversation.Key(provider, id))
	}
}

// Bring does what the person chose, one thing at a time. If they leave, what
// already started ends and the rest does not begin.
func (s *ToolImportService) Bring(ctx context.Context, items []ToolImportItem) ([]ToolImportResult, error) {
	conversations := 0
	for _, item := range items {
		if item.ConversationID != "" {
			conversations++
		}
	}
	if conversations > MaxImportedConversations || len(items) > maxImportItems {
		return nil, ToolImportError{ImportTooMany}
	}
	if !s.running.TryLock() {
		return nil, ToolImportError{ImportRunning}
	}
	defer s.running.Unlock()
	preview, err := s.Preview(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]ToolImportResult, 0, len(items))
	created := map[string]string{}
	for _, item := range items {
		result := ToolImportResult{Path: item.Path, ConversationID: item.ConversationID, Result: "refused", Code: ImportStopped}
		if ctx.Err() == nil {
			s.bringOne(context.WithoutCancel(ctx), preview, created, item, &result)
		}
		results = append(results, result)
	}
	return results, nil
}

func (s *ToolImportService) bringOne(ctx context.Context, preview ToolPreview, created map[string]string, item ToolImportItem, result *ToolImportResult) {
	folder, code := preview.folder(item.Path)
	if result.Code = code; code != "" {
		return
	}
	var title, command string
	if item.ConversationID != "" {
		if title, command, result.Code = s.resumeCommand(ctx, folder, item); result.Code != "" {
			return
		}
	}
	projectID, outcome := folder.ProjectID, "existing"
	if projectID == "" {
		projectID = created[folder.Path]
	}
	if projectID == "" {
		project, err := s.projects.Create(ctx, folder.Name, folder.Path)
		if err != nil {
			result.Code = ImportFolderBlocked
			return
		}
		projectID, outcome = project.ID, "added"
		created[folder.Path] = projectID
	}
	result.ProjectID = projectID
	if command == "" {
		result.Result = outcome
		return
	}
	s.setOpening(item.Provider, item.ConversationID, true)
	runtimeID, err := s.start(ctx, projectID, title, command)
	if err != nil {
		s.setOpening(item.Provider, item.ConversationID, false)
		result.Code = ImportTerminalFailed
		return
	}
	result.Result, result.RuntimeID = "opened", runtimeID
}

// resumeCommand checks everything again, because the preview may be old. What
// is open is asked last, as the other checks take time.
func (s *ToolImportService) resumeCommand(ctx context.Context, folder ToolFolder, item ToolImportItem) (title, command, code string) {
	found, err := s.inFolder(ctx, folder.Path)
	at := slices.IndexFunc(found, func(c conversation.FolderConversation) bool {
		return c.Provider == item.Provider && c.ID == item.ConversationID
	})
	if err != nil || at < 0 {
		return "", "", ImportConversationMissing
	}
	accounts, err := s.connected(ctx, item.Provider)
	if err != nil || !slices.ContainsFunc(accounts, func(a TypedAgentAccount) bool { return a.ProfileID == item.ProfileID }) {
		return "", "", ImportAccountUnavailable
	}
	switch carriesConversation(ctx, item.Provider, item.ProfileID, item.ConversationID) {
	case "":
	case protocol.TypedAgentBound:
		return "", "", ImportConversationBound
	case protocol.TypedAgentAccount:
		return "", "", ImportAccountUnavailable
	default:
		return "", "", ImportConversationMissing
	}
	command, err = driver.ResumeCommand(item.Provider, item.ProfileID, item.ConversationID, nil)
	if err != nil {
		return "", "", ImportConversationMissing
	}
	open, known := s.open()
	switch {
	case !known:
		return "", "", ImportOpenUnknown
	case open[conversation.Key(item.Provider, item.ConversationID)] || s.isOpening(item.Provider, item.ConversationID):
		return "", "", ImportOpenElsewhere
	}
	return toolimport.PlainName(found[at].Title), command, ""
}
