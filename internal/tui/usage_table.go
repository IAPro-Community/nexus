package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// ExecutionMode defines the operating mode for launched runtimes.
type ExecutionMode int

const (
	ModeSafe ExecutionMode = iota
	ModeYOLO
	ModePlan
)

func (m ExecutionMode) String() string {
	switch m {
	case ModeYOLO:
		return "YOLO"
	case ModePlan:
		return "Plan"
	default:
		return "Safe"
	}
}

func modeFlags(mode ExecutionMode, continueSession bool) []string {
	var flags []string
	switch mode {
	case ModeYOLO:
		flags = append(flags, "--yolo")
	case ModePlan:
		flags = append(flags, "--plan")
	}
	if continueSession {
		flags = append(flags, "--continue")
	}
	return flags
}

// ActiveTab defines which view is displayed in the main table area.
type ActiveTab int

const (
	TabAccounts ActiveTab = iota
	TabSessions
)

// ModalMode defines the overlay modal currently open.
type ModalMode int

const (
	ModalNone ModalMode = iota
	ModalQuotaDetails
	ModalResumeChoice
	ModalAddProfile
	ModalConfirmRemoveAccount
)

// InstalledProviderInfo describes an AI CLI detected on the system.
type InstalledProviderInfo struct {
	ID        string
	Name      string
	Version   string
	Installed bool
	Profiles  int
}

// UsageTableRow is the presentation representation of one model group of an
// account: the identity, the status derived from the read, and the quota
// windows the provider actually reported for that group.
type UsageTableRow struct {
	Provider     string
	Profile      string
	Account      string
	AccountScope model.AccountScope
	Plan         string
	Group        string
	// Windows lists the observed quota windows of this group in provider
	// order. The table derives one column per observed duration from it, so a
	// 90-minute window is presented as a 90-minute window.
	Windows     []UsageWindowCell
	Status      string
	ModelName   string
	LastUpdated string
	// Source is the UsageSource that produced this row (OFFICIAL_API, OBSERVATION, …).
	Source string
	// SnapshotStatus is the raw UsageStatus behind the display label in Status.
	SnapshotStatus string
	// FetchedAt is when the underlying observation was taken.
	FetchedAt      time.Time
	IsUnconfigured bool
	IsDefault      bool
	Projection     quota.QuotaProjection
	HasProjection  bool
	// ResetsSoon marks quota that still has capacity and renews within the hour.
	ResetsSoon bool
}

// UnifiedUsageOptions holds all context needed to run the unified TUI.
type UnifiedUsageOptions struct {
	Rows             []UsageTableRow
	UnconfiguredCLIs []InstalledProviderInfo
	Sessions         []conversation.Conversation
	Accounts         map[string]model.AccountInfo
	Defaults         map[string]string // provider -> default profile
	Workspace        string
	InitialMode      ExecutionMode
	InitialContinue  bool
	// ProfilesToLoad triggers async quota fetch when non-empty.
	ProfilesToLoad []model.Profile
	// ForceLiveRefresh makes the initial async quota load query providers
	// live instead of serving cached snapshots (the --refresh surface). The
	// TUI stays interactive: the existing spinner reports the in-flight load.
	ForceLiveRefresh bool
	// LoadSessionsAsync defers conversation.ListRecent until after the TUI opens.
	LoadSessionsAsync bool
}

// ActionType defines the user's intent upon exiting the TUI.
type ActionType int

const (
	ActionNone ActionType = iota
	ActionRunProfile
	ActionResumeConversation
	ActionSetDefault
	ActionLogin
	ActionAdd
	ActionQuit
)

// SelectionResult is returned when the user chooses an action.
type SelectionResult struct {
	Action         ActionType
	Provider       string
	ProfileName    string
	ConversationID string
	Args           []string
}

type usageTableModel struct {
	options UnifiedUsageOptions

	// State
	activeTab       ActiveTab
	execMode        ExecutionMode
	continueSession bool
	modalMode       ModalMode
	statusMsg       string
	loadingQuotas   bool
	loadingSessions bool
	spinFrame       int
	cachedQuotaView map[string]quotaViewCache
	// refreshing tracks provider:profile keys with an in-flight on-demand refresh.
	refreshing map[string]bool
	// latestReadAt records when the newest read per provider:profile started;
	// results of older reads must not clear the newer spinner.
	latestReadAt map[string]time.Time
	// manualReads records the dispatch time of the interactive refresh still
	// in flight per provider:profile. While one is pending, automatic polls
	// and probes must neither advance the read clock nor deliver rows for the
	// key: the operator's answer is the newest evidence for it and must be
	// able to stop its own spinner.
	manualReads map[string]time.Time
	// rowsAcceptedAt records when the displayed observation per provider:profile
	// was accepted; reads dispatched before that belong to an older generation.
	rowsAcceptedAt  map[string]time.Time
	removedProfiles map[string]bool
	// Scheduled Codex probes continue after the initial cached-first load,
	// including when an interactive TUI releases its profile lock later.
	lastCodexProbe time.Time
	// latestLoadAt records when the newest full quota load started, so an older
	// load cannot clear the global loading indicator of a newer one.
	latestLoadAt time.Time
	// liveQueryAt is the dispatch time of the initial live query whose answer
	// still owns the loading spinner. Only that answer ends it, so a late batch
	// cannot hide a newer query and the spinner never looks idle mid-probe.
	liveQueryAt time.Time

	// Accounts table
	allAccounts      []UsageTableRow
	filteredAccounts []UsageTableRow
	accountTable     table.Model

	// Sessions table
	allSessions      []conversation.Conversation
	filteredSessions []conversation.Conversation
	sessionTable     table.Model

	// Filter input
	filter textinput.Model

	// Add profile modal
	addProfileProvider string
	addProfileInput    textinput.Model
	// removeAccountRow is the configured account awaiting removal confirmation.
	removeAccountRow UsageTableRow
	quotaScroll      int

	// Selection & lifecycle
	chosenResult *SelectionResult
	quitting     bool
	width        int
	height       int
}

type quotaViewCache struct {
	view quota.QuotaView
	acc  model.AccountInfo
}

type quotasLoadedMsg struct {
	rows     []UsageTableRow
	accounts map[string]model.AccountInfo
	silent   bool
	// requestedAt is when the read that produced the rows started. Results from
	// an older read must not clear a newer spinner.
	requestedAt time.Time
	// superseded marks provider:profile keys whose profile was deleted,
	// recreated or renamed while the read was in flight.
	superseded map[string]bool
}

type sessionsLoadedMsg struct {
	sessions []conversation.Conversation
}

type spinnerTickMsg struct{}

type quotaPollTickMsg struct{}

// accountRefreshedMsg carries the result of an on-demand refresh of one account.
type accountRefreshedMsg struct {
	provider string
	profile  string
	rows     []UsageTableRow
	acc      model.AccountInfo
	// probeResult is the classified outcome of the live probe.
	probeResult string
	// requestedAt is when the read started; superseded reports that the profile
	// generation changed while the read was in flight.
	requestedAt time.Time
	superseded  bool
}

// A late response for the same observed account must not replace newer quota.
// If identity or timestamps are unavailable, keep the normal refresh path.
func olderAccountObservation(current, incoming []UsageTableRow) bool {
	if len(incoming) == 0 || !incoming[0].AccountScope.Verifiable() || incoming[0].FetchedAt.IsZero() {
		return false
	}
	next := incoming[0]
	for _, row := range current {
		if row.Provider == next.Provider && row.Profile == next.Profile &&
			row.AccountScope.Verifiable() && row.AccountScope.Key() == next.AccountScope.Key() && !row.FetchedAt.IsZero() &&
			row.FetchedAt.After(next.FetchedAt) {
			return true
		}
	}
	return false
}

// accountsRefreshedMsg carries the result of an on-demand refresh of all accounts.
type accountsRefreshedMsg struct {
	results []accountRefreshedMsg
	// filtered lists the requested keys the batch skipped because the profile
	// no longer exists. They still need a completion so their refresh markers
	// do not hang, but they are not queries.
	filtered []string
	// requestedAt is when the batch was dispatched. It closes the loading
	// spinner of the query it answers and dates the completions of the keys
	// it filtered out; an older batch must not touch a newer request.
	requestedAt time.Time
}

// profileReadGeneration is the durable identity generation captured when a
// read starts. Recomputing it when the read finishes detects a profile that
// was deleted, recreated under the same name or renamed in flight.
type profileReadGeneration struct {
	scope model.AccountScope
	ok    bool
}

func captureProfileGeneration(provider, name string) profileReadGeneration {
	generation := profile.CaptureUsageGeneration(provider, name)
	return profileReadGeneration{scope: generation.Scope, ok: generation.Known}
}

// superseded reports whether the generation captured at the start of the read
// no longer owns the profile root. Legacy roots are anchored by the profile layer
// before dispatch.
func (g profileReadGeneration) superseded(provider, name string) bool {
	return g.usageGeneration().Superseded(provider, name)
}

// usageGeneration hands the captured generation to the profile layer, which
// owns the comparison so every surface applies the same rule.
func (g profileReadGeneration) usageGeneration() profile.UsageGeneration {
	return profile.UsageGeneration{Scope: g.scope, Known: g.ok}
}

// profileKey identifies one configured provider profile inside the table.
func profileKey(provider, profile string) string {
	return provider + ":" + profile
}

func (m usageTableModel) rowsForKey(key string) []UsageTableRow {
	rows := make([]UsageTableRow, 0, 2)
	for _, row := range m.allAccounts {
		if !row.IsUnconfigured && profileKey(row.Provider, row.Profile) == key {
			rows = append(rows, row)
		}
	}
	return rows
}

// profileKnown reports whether the table still tracks provider:profile as a
// configured account. Responses for unknown keys must never append rows, so a
// renamed or removed profile cannot reappear as a ghost.
func (m usageTableModel) profileKnown(key string) bool {
	if len(m.rowsForKey(key)) > 0 {
		return true
	}
	for _, p := range m.options.ProfilesToLoad {
		if profileKey(p.Provider, p.Name) == key {
			return true
		}
	}
	return false
}

// observedGeneration returns the durable identity generation behind the rows
// currently displayed for key, when one is known.
func (m usageTableModel) observedGeneration(key string) string {
	if rows := m.rowsForKey(key); len(rows) > 0 && rows[0].AccountScope.Verifiable() {
		return rows[0].AccountScope.Key()
	}
	if acc, ok := m.options.Accounts[key]; ok && acc.AccountScope.Verifiable() {
		return acc.AccountScope.Key()
	}
	return ""
}

// observedFetchedAt returns the observation time currently displayed for key.
func (m usageTableModel) observedFetchedAt(key string) time.Time {
	for _, row := range m.rowsForKey(key) {
		return row.FetchedAt
	}
	return time.Time{}
}

// readIsCurrent reports whether requestedAt is at least as new as the newest
// read dispatched for key. Messages without request metadata keep the legacy
// behavior so existing producers remain valid.
func (m usageTableModel) readIsCurrent(key string, requestedAt time.Time) bool {
	if requestedAt.IsZero() {
		return true
	}
	latest := m.latestReadAt[key]
	return latest.IsZero() || !requestedAt.Before(latest)
}

// acceptObservation rejects observations that belong to a different identity
// generation than the one displayed. A read dispatched after the displayed
// rows were accepted is a newer generation the table has not caught up with
// (a login or a recreation), so it is applied; otherwise only a strictly newer
// observation time can supersede the displayed generation.
func (m usageTableModel) acceptObservation(key string, incoming UsageTableRow, requestedAt time.Time) bool {
	displayed := m.observedGeneration(key)
	if displayed == "" || !incoming.AccountScope.Verifiable() {
		return true
	}
	if incoming.AccountScope.Key() == displayed {
		return !olderAccountObservation(m.rowsForKey(key), []UsageTableRow{incoming})
	}
	if !requestedAt.IsZero() {
		accepted := m.rowsAcceptedAt[key]
		return accepted.IsZero() || !requestedAt.Before(accepted)
	}
	return incoming.FetchedAt.After(m.observedFetchedAt(key))
}

// markAccepted records that key now displays the accepted observation.
func (m *usageTableModel) markAccepted(key string) {
	if m.rowsAcceptedAt == nil {
		m.rowsAcceptedAt = map[string]time.Time{}
	}
	m.rowsAcceptedAt[key] = time.Now()
}

// manualRefreshInFlight reports whether an interactive refresh still owns key.
// Automatic reads must not claim the key while that answer is pending.
func (m usageTableModel) manualRefreshInFlight(key string) bool {
	return !m.manualReads[key].IsZero()
}

// claimManualRead records the dispatch of an interactive refresh for key.
func (m *usageTableModel) claimManualRead(key string, at time.Time) {
	if m.manualReads == nil {
		m.manualReads = map[string]time.Time{}
	}
	m.manualReads[key] = at
}

// releaseManualRead clears the in-flight marker when requestedAt answers the
// interactive refresh currently recorded for key, and reports whether it did.
func (m *usageTableModel) releaseManualRead(key string, requestedAt time.Time) bool {
	pending := m.manualReads[key]
	if pending.IsZero() || !requestedAt.Equal(pending) {
		return false
	}
	delete(m.manualReads, key)
	return true
}

// profilesWithoutManualRead drops the profiles whose interactive refresh is
// still in flight, so automatic reads leave their keys to the pending answer.
func (m usageTableModel) profilesWithoutManualRead(profiles []model.Profile) []model.Profile {
	out := make([]model.Profile, 0, len(profiles))
	for _, p := range profiles {
		if m.manualRefreshInFlight(profileKey(p.Provider, p.Name)) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// finalizeFilteredReads finishes the requests of keys the batch filtered out
// because their profile no longer exists. Those keys are not queries, so they
// never reach the summary, but their markers must not hang. A key that a newer
// read owns keeps its own markers.
func (m *usageTableModel) finalizeFilteredReads(keys []string, requestedAt time.Time) {
	for _, key := range keys {
		if !m.readIsCurrent(key, requestedAt) {
			continue
		}
		delete(m.refreshing, key)
		if pending := m.manualReads[key]; !pending.IsZero() && !pending.After(requestedAt) {
			delete(m.manualReads, key)
		}
	}
}

const quotaPollInterval = 60 * time.Second

// staleQuotaAge is the threshold after which a cached quota reading is
// considered stale and an age suffix is appended to the STATUS column.
const staleQuotaAge = 45 * time.Minute

// Recover a current quota off the input loop. Avoid hammering the Codex
// app-server when a CLI session is active or the provider is unavailable.
const codexAutoRefreshInterval = 5 * time.Minute

var codexAutoRefreshState = struct {
	sync.Mutex
	attempted map[string]time.Time
}{attempted: make(map[string]time.Time)}

func codexNeedsAutoRefresh(snap model.UsageSnapshot, now time.Time) bool {
	if snap.FetchedAt.IsZero() {
		return true
	}
	age := now.Sub(snap.FetchedAt)
	if age < -time.Minute || age > quota.DefaultTTL {
		return true
	}
	switch snap.Status {
	case model.UsageLive, model.UsageCached, model.UsageRateLimited:
		return false
	default:
		return true
	}
}

func claimCodexAutoRefresh(provider, name string, now time.Time) bool {
	if provider != "codex" {
		return false
	}
	key := provider + ":" + name
	codexAutoRefreshState.Lock()
	defer codexAutoRefreshState.Unlock()
	if last := codexAutoRefreshState.attempted[key]; !last.IsZero() && now.Sub(last) < codexAutoRefreshInterval {
		return false
	}
	codexAutoRefreshState.attempted[key] = now
	return true
}

func quotaPollTick() tea.Cmd {
	return tea.Tick(quotaPollInterval, func(time.Time) tea.Msg {
		return quotaPollTickMsg{}
	})
}

func loadQuotasCmdOpts(profiles []model.Profile, defaults map[string]string, silent bool, requestedAt time.Time) tea.Cmd {
	return func() tea.Msg {
		type result struct {
			rows      []UsageTableRow
			accs      map[string]model.AccountInfo
			supersede map[string]bool
		}
		out := result{accs: make(map[string]model.AccountInfo), supersede: make(map[string]bool)}
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 4)
		for _, p := range profiles {
			wg.Add(1)
			go func(p model.Profile) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				// Capture the durable identity generation at the start of the
				// read so a profile removed, recreated, renamed or
				// re-authenticated mid-flight cannot adopt the answer.
				start := captureProfileGeneration(p.Provider, p.Name)
				// This load is cache-only: it renders what is already known so
				// the table appears immediately. The single live query for the
				// eligible profiles is refreshAllCmd, which runs off the input
				// loop and bounds concurrency in waves.
				acc := profile.GetAccountInfo(p.Provider, p.Name)
				qv := profile.GetQuotaView(p.Provider, p.Name, acc.Plan, acc.Email)
				rows := buildUsageRows(p.Provider, p.Name, qv, acc, defaults)
				mu.Lock()
				if start.superseded(p.Provider, p.Name) {
					out.supersede[p.Provider+":"+p.Name] = true
				} else {
					out.accs[p.Provider+":"+p.Name] = acc
					out.rows = append(out.rows, rows...)
				}
				mu.Unlock()
			}(p)
		}
		wg.Wait()
		return quotasLoadedMsg{rows: out.rows, accounts: out.accs, silent: silent, requestedAt: requestedAt, superseded: out.supersede}
	}
}

// refreshAccountCmd re-reads one account's quota off the Bubble Tea loop so the
// UI stays responsive while the provider is queried.
func refreshAccountCmd(provider, profileName string, defaults map[string]string, requestedAt time.Time) tea.Cmd {
	return func() tea.Msg {
		start := captureProfileGeneration(provider, profileName)
		profile.RefreshUsageSnapshotForGeneration(context.Background(), provider, profileName, start.usageGeneration())
		acc := profile.GetAccountInfo(provider, profileName)
		qv := profile.GetQuotaView(provider, profileName, acc.Plan, acc.Email)
		return accountRefreshedMsg{
			provider:    provider,
			profile:     profileName,
			rows:        buildUsageRows(provider, profileName, qv, acc, defaults),
			acc:         acc,
			requestedAt: requestedAt,
			superseded:  start.superseded(provider, profileName),
		}
	}
}

// refreshAllCmd forces a live refresh of every configured profile concurrently.
// A profile removed before the batch starts is filtered out here — it never
// receives a probe and never contributes to the summary — but its key is
// reported back so the caller can finish the request it marked in flight.
//
// The durable generation of every eligible profile is captured here, when the
// request is dispatched, and handed to the batch: a profile recreated while it
// waits for a wave slot is refused before any probe reads the new credentials.
func refreshAllCmd(profiles []model.Profile, defaults map[string]string, requestedAt time.Time) tea.Cmd {
	return func() tea.Msg {
		startedAt := time.Now()
		eligible := make([]model.Profile, 0, len(profiles))
		generations := make(map[string]profile.UsageGeneration, len(profiles))
		filtered := make([]string, 0)
		for _, p := range profiles {
			key := profileKey(p.Provider, p.Name)
			if !profile.Exists(p.Provider, p.Name) {
				filtered = append(filtered, key)
				continue
			}
			eligible = append(eligible, p)
			generations[key] = captureProfileGeneration(p.Provider, p.Name).usageGeneration()
		}
		outcomes := profile.RefreshUsageBatchFrom(context.Background(), eligible, generations, sdkproviders.BatchOptions{
			MaxConcurrency:  4,
			PerProbeTimeout: 8 * time.Second,
		})
		outcomeByProfile := make(map[string]sdkproviders.ProbeOutcome, len(outcomes))
		for _, outcome := range outcomes {
			outcomeByProfile[outcome.Account.Scope.ProviderID+":"+outcome.Account.Scope.ProfileID] = outcome
		}
		results := make([]accountRefreshedMsg, 0, len(eligible))
		for _, p := range eligible {
			key := profileKey(p.Provider, p.Name)
			outcome, found := outcomeByProfile[key]
			acc := profile.GetAccountInfo(p.Provider, p.Name)
			qv := profile.GetQuotaView(p.Provider, p.Name, acc.Plan, acc.Email)
			results = append(results, accountRefreshedMsg{
				provider:    p.Provider,
				profile:     p.Name,
				rows:        buildUsageRows(p.Provider, p.Name, qv, acc, defaults),
				acc:         acc,
				probeResult: classifyRefreshOutcome(outcome, found, startedAt),
				requestedAt: requestedAt,
				superseded:  generations[key].Superseded(p.Provider, p.Name),
			})
		}
		return accountsRefreshedMsg{results: results, filtered: filtered, requestedAt: requestedAt}
	}
}

func classifyRefreshOutcome(outcome sdkproviders.ProbeOutcome, found bool, startedAt time.Time) string {
	if !found {
		return "failed"
	}
	switch outcome.Code {
	case sdkproviders.ProbeRateLimited:
		return "limited"
	case sdkproviders.ProbeAuthExpired:
		return "auth"
	case sdkproviders.ProbeUnsupported:
		return "unsupported"
	case sdkproviders.ProbeOK:
		if outcome.Err != nil {
			return "failed"
		}
		switch outcome.Snapshot.Status {
		case model.UsageLive:
			if outcome.Snapshot.FetchedAt.IsZero() || outcome.Snapshot.FetchedAt.Before(startedAt) {
				return "cached"
			}
			return "updated"
		case model.UsageCached, model.UsageEstimated:
			return "cached"
		case model.UsageRateLimited:
			return "limited"
		case model.UsageUnsupported:
			return "unsupported"
		}
	}
	return "failed"
}

// buildUsageRows renders one presentation row per model group of a quota view.
// BuildUsageRowsForTest exposes buildUsageRows for cross-surface parity tests.
func BuildUsageRowsForTest(provider, profileName string, qv quota.QuotaView, acc model.AccountInfo, defaults map[string]string) []UsageTableRow {
	return buildUsageRows(provider, profileName, qv, acc, defaults)
}

func buildUsageRows(provider, profileName string, qv quota.QuotaView, acc model.AccountInfo, defaults map[string]string) []UsageTableRow {
	now := time.Now()
	isDefault := defaults[provider] == profileName
	proj := qv.ProjectionAt(now, quota.DefaultTTL, acc.Authenticated, string(acc.Health))
	authExpired := qv.AvailReasons.AuthRequired || strings.EqualFold(strings.TrimSpace(qv.DiagnosticCode), "AUTH_REQUIRED")
	if len(qv.ModelGroups) == 0 {
		status := "SEM DADOS"
		if !acc.Authenticated {
			// Distinguish "not logged in yet" from "logged in but the provider
			// returned no quota": the first has an actionable next step.
			status = "SEM LOGIN"
		} else if authExpired {
			status = "LOGIN EXP."
		}
		return []UsageTableRow{{
			Provider: provider, Profile: profileName, Account: acc.Email, AccountScope: acc.AccountScope, Plan: acc.Plan,
			Status: status, ModelName: "—",
			Source: qv.Source, SnapshotStatus: qv.Status, FetchedAt: qv.FetchedAt,
			IsDefault: isDefault, Projection: proj, HasProjection: true,
		}}
	}
	rows := make([]UsageTableRow, 0, len(qv.ModelGroups))
	for _, group := range qv.ModelGroups {
		modelName := qv.ModelGroups[0].Name
		if len(qv.ModelGroups) > 1 {
			modelName = group.Name
		}
		lastUpdated := ""
		if !qv.FetchedAt.IsZero() {
			lastUpdated = quota.FormatFreshness(qv.FetchedAt)
		}
		windows := make([]UsageWindowCell, 0, len(group.Windows))
		for _, window := range group.Windows {
			windows = append(windows, newWindowCell(window, qv.Status, now))
		}
		rows = append(rows, UsageTableRow{
			Provider: provider, Profile: profileName, Account: acc.Email, AccountScope: acc.AccountScope, Plan: acc.Plan,
			Group: group.Name, Windows: windows,
			Status: formatGroupStatus(group, qv.Status), ModelName: modelName,
			LastUpdated: lastUpdated, Source: qv.Source, SnapshotStatus: qv.Status,
			FetchedAt: qv.FetchedAt, IsDefault: isDefault, Projection: proj, HasProjection: true,
			ResetsSoon: groupResetsSoon(group.Windows, now),
		})
	}
	if !acc.Authenticated {
		// A profile without a credential cannot have a quota window; label it
		// with the actionable cause instead of the generic "no data" status.
		for i := range rows {
			if rows[i].Status == "SEM DADOS" {
				rows[i].Status = "SEM LOGIN"
			}
		}
	} else if authExpired {
		for i := range rows {
			if rows[i].Status == "SEM DADOS" {
				rows[i].Status = "LOGIN EXP."
			}
		}
	}
	return rows
}

func loadSessionsCmd(workspace string) tea.Cmd {
	return func() tea.Msg {
		return sessionsLoadedMsg{sessions: conversation.ListRecent(30, workspace)}
	}
}

func spinnerTick() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg { return spinnerTickMsg{} })
}

// sourceLabel names the origin of a quota reading for the operator.
func sourceLabel(source string) string {
	switch model.UsageSource(source) {
	case model.SourceOfficialAPI:
		return localization.T("tui.usage.sourceOfficial")
	case model.SourceObservation:
		return localization.T("tui.usage.sourceRollout")
	case model.SourceCLIOutput:
		return localization.T("tui.usage.sourceCLI")
	case model.SourceLocalFiles:
		return localization.T("tui.usage.sourceLocalFiles")
	case model.SourceResponseHeader:
		return localization.T("tui.usage.sourceHeaders")
	default:
		return localization.T("tui.usage.sourceNone")
	}
}

// statusLabelLong is the operator-facing name of a snapshot status.
func statusLabelLong(status string) string {
	switch model.UsageStatus(status) {
	case model.UsageLive:
		return localization.T("tui.usage.statusLive")
	case model.UsageCached:
		return localization.T("tui.usage.statusCached")
	case model.UsageEstimated:
		return localization.T("tui.usage.statusEstimated")
	case model.UsageRateLimited:
		return localization.T("tui.usage.statusBlocked")
	case model.UsageError:
		return localization.T("tui.usage.statusError")
	case model.UsageUnsupported:
		return localization.T("tui.usage.statusUnsupported")
	default:
		return localization.T("tui.usage.statusNoDataLong")
	}
}

// compactAge renders the age of an observation in the UI language.
func compactAge(at time.Time) string {
	if at.IsZero() {
		return localization.T("tui.usage.never")
	}
	d := time.Since(at)
	if d < 0 {
		d = 0
	}
	switch {
	case d < 15*time.Second:
		return localization.T("tui.usage.now")
	case d < time.Minute:
		return localization.T("tui.usage.agoSeconds", map[string]any{"Count": int(d.Seconds())})
	case d < time.Hour:
		return localization.T("tui.usage.agoMinutes", map[string]any{"Count": int(d.Minutes())})
	case d < 24*time.Hour:
		return localization.T("tui.usage.agoHours", map[string]any{"Count": int(d.Hours())})
	default:
		return localization.T("tui.usage.agoDays", map[string]any{"Count": int(d.Hours() / 24)})
	}
}

// freshnessLine summarizes status, origin and age in a single operator-readable line.
func freshnessLine(status, source string, at time.Time) string {
	return fmt.Sprintf("%s · %s · %s", statusLabelLong(status), sourceLabel(source), compactAge(at))
}

func compactResetDesc(reset string) string {
	return compactResetDescAt(reset, time.Now())
}

// compactResetDescAt is compactResetDesc with an explicit clock. Some providers
// (Claude) report the reset as a raw RFC 3339 timestamp, which is unreadable and
// gets truncated in the table; show the time left instead, in the same
// "4h 42m" shape the AGY descriptions use.
func compactResetDescAt(reset string, now time.Time) string {
	reset = strings.TrimSpace(reset)
	if reset == "" {
		return "?"
	}
	if at, err := time.Parse(time.RFC3339, reset); err == nil {
		return compactUntil(at, now)
	}
	if strings.EqualFold(reset, "Quota available") {
		return localization.T("tui.usage.available")
	}
	// AGY emits a complete English sentence; keep only the duration so the
	// Portuguese "Reset em" prefix in the detail modal does not double-speak.
	lower := strings.ToLower(reset)
	if strings.HasPrefix(lower, "refreshes in ") {
		return strings.TrimSpace(reset[len("Refreshes in "):])
	}
	reset = strings.TrimPrefix(reset, "resets ")
	reset = strings.TrimPrefix(reset, "Resets ")
	reset = strings.ReplaceAll(reset, " on ", " ")
	return reset
}

// compactUntil renders the time left until at as "Xh Ym" (hours are not folded
// into days so weekly windows read like the other providers').
func compactUntil(at, now time.Time) string {
	left := at.Sub(now)
	if left <= 0 {
		return localization.T("tui.usage.now")
	}
	minutes := int(left.Round(time.Minute) / time.Minute)
	if minutes < 1 {
		return "<1m"
	}
	hours, mins := minutes/60, minutes%60
	switch {
	case hours == 0:
		return fmt.Sprintf("%dm", mins)
	case mins == 0:
		return fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
}

// formatResetLine renders a provider reset description for the detail modal.
func formatResetLine(reset string) string {
	compact := compactResetDesc(reset)
	if compact == "?" {
		return ""
	}
	if compact == localization.T("tui.usage.available") {
		return localization.T("tui.usage.quotaAvailable")
	}
	return localization.T("tui.usage.resetIn") + " " + compact
}

func miniQuotaBar(remaining float64, width int) string {
	if width < 4 {
		width = 4
	}
	filled := int((remaining/100.0)*float64(width) + 0.5)
	if remaining > 0 && filled == 0 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	if remaining <= 0 {
		filled = 0
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func formatGroupStatus(group quota.ModelGroup, snapshotStatus string) string {
	switch snapshotStatus {
	case string(model.UsageUnknown), string(model.UsageError), string(model.UsageUnsupported), "":
		return "SEM DADOS"
	case string(model.UsageEstimated):
		return "ESTIMADA"
	case string(model.UsageRateLimited):
		return "RATE LTD"
	}
	knownWindows := 0
	anyExhausted := false
	anyUnlimited := false
	for _, window := range group.Windows {
		kind := strings.ToLower(strings.TrimSpace(window.Kind))
		if kind == "unknown" {
			// The unknown kind carries no measurement and stays out of the
			// verdict.
			continue
		}
		if kind == "unlimited" || strings.EqualFold(strings.TrimSpace(window.Status), "UNLIMITED") {
			// An explicit unlimited window is capacity, not exhaustion and not
			// an absent reading.
			anyUnlimited = true
			continue
		}
		if window.ResetTime != nil && window.ResetTime.Before(time.Now()) {
			continue
		}
		knownWindows++
		if window.Remaining <= 0 {
			anyExhausted = true
		}
	}
	if knownWindows == 0 {
		if anyUnlimited {
			return "OK"
		}
		return "SEM DADOS"
	}
	if anyExhausted {
		return "ESGOTADA"
	}
	return "OK"
}

// RunUnifiedUsage launches the modern, unified Quotas & Runtimes TUI.
func RunUnifiedUsage(opts UnifiedUsageOptions) (*SelectionResult, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		if len(opts.ProfilesToLoad) > 0 {
			msg := loadQuotasCmdOpts(opts.ProfilesToLoad, opts.Defaults, false, time.Now())()
			if loaded, ok := msg.(quotasLoadedMsg); ok {
				opts.Rows = loaded.rows
				for k, v := range loaded.accounts {
					if opts.Accounts == nil {
						opts.Accounts = map[string]model.AccountInfo{}
					}
					opts.Accounts[k] = v
				}
			}
			// The cached load above never probes. Run the single live query for
			// the eligible profiles and render its accepted answers, so the
			// non-interactive surface obeys the same one-probe-per-profile rule.
			refreshed := refreshAllCmd(opts.ProfilesToLoad, opts.Defaults, time.Now())()
			if batch, ok := refreshed.(accountsRefreshedMsg); ok {
				replaced := make(map[string][]UsageTableRow, len(batch.results))
				order := make([]string, 0, len(batch.results))
				for _, sub := range batch.results {
					if sub.superseded {
						continue
					}
					key := profileKey(sub.provider, sub.profile)
					if _, seen := replaced[key]; !seen {
						order = append(order, key)
					}
					replaced[key] = sub.rows
					if opts.Accounts == nil {
						opts.Accounts = map[string]model.AccountInfo{}
					}
					opts.Accounts[key] = sub.acc
				}
				// A replaced profile may render fewer model groups than the
				// cached rows. Emit its fresh rows where its first old row was
				// and drop the remaining old groups, so a group the probe no
				// longer reports cannot survive the merge.
				merged := make([]UsageTableRow, 0, len(opts.Rows))
				emitted := make(map[string]bool, len(replaced))
				for _, row := range opts.Rows {
					key := profileKey(row.Provider, row.Profile)
					rows, replacedProfile := replaced[key]
					if !replacedProfile {
						merged = append(merged, row)
						continue
					}
					if !emitted[key] {
						merged = append(merged, rows...)
						emitted[key] = true
					}
				}
				for _, key := range order {
					if !emitted[key] {
						merged = append(merged, replaced[key]...)
					}
				}
				opts.Rows = merged
			}
		}
		printUsageTable(opts.Rows, opts.UnconfiguredCLIs)
		return nil, nil
	}
	p := tea.NewProgram(newUnifiedUsageModel(opts), tea.WithAltScreen())
	m, err := p.Run()
	if err != nil {
		return nil, err
	}
	if res, ok := m.(usageTableModel); ok {
		return res.chosenResult, nil
	}
	return nil, nil
}

// RunUsageTable is a backward-compatible adapter that wraps RunUnifiedUsage.
func RunUsageTable(rows []UsageTableRow) (*UsageTableRow, error) {
	opts := UnifiedUsageOptions{
		Rows:        rows,
		InitialMode: ModeSafe,
	}
	res, err := RunUnifiedUsage(opts)
	if err != nil {
		return nil, err
	}
	if res != nil && res.Action == ActionRunProfile && res.ProfileName != "" {
		for _, r := range rows {
			if r.Provider == res.Provider && r.Profile == res.ProfileName {
				return &r, nil
			}
		}
		return &UsageTableRow{Provider: res.Provider, Profile: res.ProfileName}, nil
	}
	return nil, nil
}

// printUsageTable renders the non-interactive quota table. Installed CLIs
// without a profile are listed as informational rows so the output still
// answers "what is installed on this machine?" when no account is configured;
// previously the table stopped after the header, which looked like a failure.
func printUsageTable(rows []UsageTableRow, unconfigured []InstalledProviderInfo) {
	// Profiles with several model groups (e.g. AGY: Gemini vs Claude & GPT)
	// print one row per group; without a MODELO column those rows look like
	// duplicates.
	groupsPerProfile := map[string]int{}
	for _, row := range rows {
		groupsPerProfile[row.Provider+"/"+row.Profile]++
	}
	showGroup := false
	for _, n := range groupsPerProfile {
		if n > 1 {
			showGroup = true
			break
		}
	}
	// The quota columns are the durations the rows really reported: a provider
	// with a 90-minute pool gets a 90-minute column instead of an empty 5h one.
	kinds := observedWindowKinds(rows)
	if len(kinds) == 0 {
		// No evidence at all still names the canonical durations so the header
		// answers "what would be shown here".
		kinds = []string{"5h", "weekly"}
	}
	// ACCOUNT uses 21 columns: "Cursor CLI 2026.08.11" is the longest
	// installed-CLI label on record and used to lose its version to the
	// ellipsis at 20.
	widths := []int{10, 20, 21, 14}
	headers := []any{
		localization.T("tui.usage.col_provider"), localization.T("tui.usage.col_profile"),
		localization.T("tui.usage.col_account"), localization.T("tui.usage.col_plan"),
	}
	if showGroup {
		widths = append(widths, 16)
		headers = append(headers, localization.T("tui.usage.col_models"))
	}
	for _, kind := range kinds {
		widths = append(widths, 30)
		headers = append(headers, windowHeaderToken(kind))
	}
	widths = append(widths, 10)
	headers = append(headers, localization.T("tui.usage.col_status"))
	layout := ""
	for _, w := range widths {
		layout += fmt.Sprintf("%%-%d.%ds ", w, w)
	}
	layout += "\n"
	rowCells := func(provider, profile, account, plan, group string, windows []UsageWindowCell, status string) []any {
		cells := []any{provider, truncateMiddle(profile, 20), truncateMiddle(account, 21), truncateMiddle(plan, 14)}
		if showGroup {
			cells = append(cells, truncateMiddle(group, 16))
		}
		for _, kind := range kinds {
			value := "—"
			if cell, ok := observedWindowCell(UsageTableRow{Windows: windows}, kind); ok {
				value = cell.Value
			}
			cells = append(cells, truncateMiddle(value, 30))
		}
		cells = append(cells, localizedStatus(status))
		return cells
	}
	fmt.Println(localization.T("tui.usage.title"))
	fmt.Printf(layout, headers...)
	for _, row := range rows {
		group := ""
		if showGroup && groupsPerProfile[row.Provider+"/"+row.Profile] > 1 {
			group = strings.TrimSuffix(row.Group, " Models")
		}
		fmt.Printf(layout, rowCells(row.Provider, row.Profile, row.Account, row.Plan, group, row.Windows, row.Status)...)
	}
	configured := len(rows)
	for _, cli := range unconfigured {
		if !cli.Installed {
			continue
		}
		fmt.Printf(layout, rowCells(cli.ID, localization.T("tui.usage.no_profile"), installedCLILabel(cli.Name, cli.Version), "—", "", nil, "OFF")...)
	}
	if configured == 0 {
		fmt.Println()
		if len(rows) == 0 && len(unconfigured) == 0 {
			fmt.Println(localization.T("tui.usage.empty_no_providers"))
		} else {
			fmt.Println(localization.T("tui.usage.empty_no_profiles"))
		}
	}
	needsLogin := false
	for _, row := range rows {
		if row.Status == "SEM LOGIN" {
			needsLogin = true
			break
		}
	}
	if needsLogin {
		fmt.Println()
		fmt.Println(localization.T("tui.usage.login_hint"))
	}
}

// statusLabel translates the internal status markers for display only: the
// data values keep their current spelling because sorting and tests rely on it.
func localizedStatus(status string) string {
	switch status {
	case "SEM DADOS":
		return localization.T("tui.usage.status_no_data")
	case "SEM LOGIN":
		return localization.T("tui.usage.status_no_login")
	case "LOGIN EXP.":
		return localization.T("tui.usage.status_login_expired")
	case "ESGOTADA":
		return localization.T("tui.usage.status_exhausted")
	default:
		return status
	}
}

// versionToken keeps just the version number: detection reports strings such as
// "codex-cli 0.177.4" or "2.1.10 (Claude Code)", and the tool name is already
// the first column. Concatenating name + raw detection overflowed the 20-column
// ACCOUNT cell and the middle ellipsis cut the version in half
// ("Claude Co…aude Code)"), hiding exactly the useful part.
var versionToken = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?`)

func installedCLILabel(name, version string) string {
	label := strings.TrimSpace(name)
	if v := versionToken.FindString(version); v != "" {
		return label + " " + v
	}
	return label
}

func newUnifiedUsageModel(opts UnifiedUsageOptions) usageTableModel {
	// Combine configured account rows with installed but unconfigured CLIs
	allRows := make([]UsageTableRow, 0, len(opts.Rows)+len(opts.UnconfiguredCLIs))
	allRows = append(allRows, opts.Rows...)

	// Mark default accounts
	for i := range allRows {
		if opts.Defaults[allRows[i].Provider] == allRows[i].Profile {
			allRows[i].IsDefault = true
		}
	}

	// Add unconfigured installed CLIs as informative rows
	for _, cli := range opts.UnconfiguredCLIs {
		if cli.Installed && cli.Profiles == 0 {
			allRows = append(allRows, UsageTableRow{
				Provider:       cli.ID,
				Profile:        localization.T("tui.usage.no_profile"),
				Account:        installedCLILabel(cli.Name, cli.Version),
				Plan:           "—",
				Group:          "—",
				Status:         "OFF",
				ModelName:      "—",
				IsUnconfigured: true,
			})
		}
	}

	filter := textinput.New()
	filter.Placeholder = localization.T("tui.usage.filterPlaceholder")
	filter.Prompt = "/ "
	filter.CharLimit = 100

	addInput := textinput.New()
	addInput.Placeholder = localization.T("tui.usage.addPlaceholder")
	addInput.Prompt = "> "
	addInput.CharLimit = 50

	styles := table.DefaultStyles()
	styles.Header = styles.Header.Bold(true).Foreground(lipgloss.Color("39")).BorderStyle(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240")).BorderBottom(true)
	styles.Selected = styles.Selected.Foreground(lipgloss.Color("15")).Background(lipgloss.Color("57")).Bold(true)

	initW, initH := 120, 30
	if tw, th, err := term.GetSize(int(os.Stdout.Fd())); err == nil && tw > 0 && th > 0 {
		initW, initH = tw, th
	}

	// Accounts table setup (bubbles kept for cursor/keys; View is custom-rendered).
	sortUsageRows(allRows)
	filteredAccounts := make([]UsageTableRow, len(allRows))
	copy(filteredAccounts, allRows)
	accountRows := tableBodyHeight(initH)
	accTable := table.New(table.WithColumns(usageColumnsFor(initW, filteredAccounts)), table.WithRows(toUsageTableRowsForWidth(filteredAccounts, initW)), table.WithFocused(true), table.WithHeight(accountRows))
	accTable.SetStyles(styles)

	// Sessions table setup
	allSess := opts.Sessions
	filteredSess := make([]conversation.Conversation, len(allSess))
	copy(filteredSess, allSess)
	sessTable := table.New(table.WithColumns(sessionColumns(initW)), table.WithRows(toSessionTableRowsForWidth(filteredSess, initW)), table.WithFocused(false), table.WithHeight(accountRows+tableHeaderLines))
	sessTable.SetStyles(styles)
	loadRequestAt := time.Time{}
	if len(opts.ProfilesToLoad) > 0 {
		loadRequestAt = time.Now()
	}

	return usageTableModel{
		options:          opts,
		activeTab:        TabAccounts,
		execMode:         opts.InitialMode,
		continueSession:  opts.InitialContinue,
		modalMode:        ModalNone,
		loadingQuotas:    len(opts.ProfilesToLoad) > 0,
		latestLoadAt:     loadRequestAt,
		loadingSessions:  opts.LoadSessionsAsync,
		cachedQuotaView:  map[string]quotaViewCache{},
		refreshing:       map[string]bool{},
		latestReadAt:     map[string]time.Time{},
		manualReads:      map[string]time.Time{},
		rowsAcceptedAt:   map[string]time.Time{},
		allAccounts:      allRows,
		filteredAccounts: filteredAccounts,
		accountTable:     accTable,
		allSessions:      allSess,
		filteredSessions: filteredSess,
		sessionTable:     sessTable,
		filter:           filter,
		addProfileInput:  addInput,
		width:            initW,
		height:           initH,
	}
}

func (m usageTableModel) Init() tea.Cmd {
	var cmds []tea.Cmd
	if m.loadingQuotas {
		now := m.latestLoadAt
		if now.IsZero() {
			now = time.Now()
		}
		if m.latestReadAt == nil {
			m.latestReadAt = map[string]time.Time{}
		}
		for _, p := range m.options.ProfilesToLoad {
			m.latestReadAt[profileKey(p.Provider, p.Name)] = now
		}
		cmds = append(cmds, loadQuotasCmdOpts(m.options.ProfilesToLoad, m.options.Defaults, false, now), spinnerTick())
	}
	if m.loadingSessions {
		cmds = append(cmds, loadSessionsCmd(m.options.Workspace))
	}
	// Keep the TUI in sync with QuotaMonitor writes without blocking keystrokes.
	cmds = append(cmds, quotaPollTick())
	return tea.Batch(cmds...)
}

func (m usageTableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case quotasLoadedMsg:
		// A load dispatched before the newest one must not stop the newer
		// spinner; messages without request metadata keep the legacy behavior.
		if msg.requestedAt.IsZero() || !msg.requestedAt.Before(m.latestLoadAt) {
			m.loadingQuotas = false
		}
		// Group the delivered rows per profile: one profile may render several
		// model-group rows that must be replaced together.
		groups := make(map[string][]UsageTableRow, len(msg.rows))
		order := make([]string, 0, len(msg.rows))
		for _, row := range msg.rows {
			key := profileKey(row.Provider, row.Profile)
			if _, seen := groups[key]; !seen {
				order = append(order, key)
			}
			groups[key] = append(groups[key], row)
		}
		kept := make([]UsageTableRow, 0, len(m.allAccounts)+len(msg.rows))
		replaced := make(map[string]bool, len(groups))
		// acceptedKeys collects the profiles whose rows were really applied;
		// account metadata follows the same decision, so a read whose rows
		// were rejected cannot leak its AccountInfo into the options map.
		acceptedKeys := make(map[string]bool, len(groups))
		for _, row := range m.allAccounts {
			if row.IsUnconfigured {
				kept = append(kept, row)
				continue
			}
			key := profileKey(row.Provider, row.Profile)
			if replaced[key] {
				continue
			}
			rows, delivered := groups[key]
			if !delivered {
				// Partial batch: keep the displayed observation while the
				// profile is still configured.
				if m.profileKnown(key) {
					kept = append(kept, row)
				}
				continue
			}
			// An interactive refresh owns its key until it answers: a cache
			// poll must not replace the displayed observation with older
			// evidence nor leave the operator's spinner hanging.
			if m.manualRefreshInFlight(key) || m.removedProfiles[key] || msg.superseded[key] || !m.readIsCurrent(key, msg.requestedAt) || !m.acceptObservation(key, rows[0], msg.requestedAt) {
				kept = append(kept, row)
				continue
			}
			kept = append(kept, rows...)
			replaced[key] = true
			m.markAccepted(key)
			acceptedKeys[key] = true
		}
		// Profiles configured by this load but not yet displayed.
		for _, key := range order {
			if replaced[key] || len(m.rowsForKey(key)) > 0 {
				continue
			}
			rows := groups[key]
			if m.manualRefreshInFlight(key) || m.removedProfiles[key] || msg.superseded[key] || !m.profileKnown(key) || !m.readIsCurrent(key, msg.requestedAt) {
				continue
			}
			kept = append(kept, rows...)
			m.markAccepted(key)
			acceptedKeys[key] = true
		}
		for i := range kept {
			if m.options.Defaults[kept[i].Provider] == kept[i].Profile {
				kept[i].IsDefault = true
			}
		}
		m.allAccounts = kept
		m.refreshFilteredAccounts()
		if msg.accounts != nil {
			if m.options.Accounts == nil {
				m.options.Accounts = map[string]model.AccountInfo{}
			}
			for k, v := range msg.accounts {
				// Metadata moves with the rows: a read whose rows were
				// rejected must not update the account either.
				if acceptedKeys[k] {
					m.options.Accounts[k] = v
				}
			}
		}
		if !msg.silent {
			// Render cached rows immediately, then run the single live query
			// for the eligible profiles off the Bubble Tea event loop. The
			// initial load never probes on its own, so each eligible profile is
			// queried exactly once whether or not --refresh was requested.
			// The loading spinner belongs to that query and only ends when the
			// batch answers.
			m.statusMsg = localization.T("tui.usage.loadingBackground")
			pending := m.profilesWithoutManualRead(m.options.ProfilesToLoad)
			if len(pending) > 0 {
				now := time.Now()
				if m.latestReadAt == nil {
					m.latestReadAt = map[string]time.Time{}
				}
				for _, p := range pending {
					m.latestReadAt[profileKey(p.Provider, p.Name)] = now
				}
				m.lastCodexProbe = now
				m.liveQueryAt = now
				m.loadingQuotas = true
				return m, refreshAllCmd(pending, m.options.Defaults, now)
			}
		}
		return m, nil

	case quotaPollTickMsg:
		next := quotaPollTick()
		if m.loadingQuotas || m.modalMode != ModalNone || len(m.options.ProfilesToLoad) == 0 {
			return m, next
		}
		// An interactive refresh owns its key until it answers: polling it
		// would make that answer look stale — stranding its spinner — and
		// would read cache evidence older than the requested probe.
		profiles := m.profilesWithoutManualRead(m.options.ProfilesToLoad)
		if len(profiles) == 0 {
			return m, next
		}
		now := time.Now()
		if m.latestReadAt == nil {
			m.latestReadAt = map[string]time.Time{}
		}
		for _, p := range profiles {
			m.latestReadAt[profileKey(p.Provider, p.Name)] = now
		}
		cacheUpdate := loadQuotasCmdOpts(profiles, m.options.Defaults, true, now)
		if time.Since(m.lastCodexProbe) >= 5*time.Minute {
			var codexProfiles []model.Profile
			for _, p := range profiles {
				if p.Provider == "codex" && !p.Disabled {
					codexProfiles = append(codexProfiles, p)
				}
			}
			if len(codexProfiles) > 0 {
				m.lastCodexProbe = now
				return m, tea.Batch(cacheUpdate, refreshAllCmd(codexProfiles, m.options.Defaults, now), next)
			}
		}
		return m, tea.Batch(cacheUpdate, next)

	case sessionsLoadedMsg:
		m.loadingSessions = false
		m.allSessions = msg.sessions
		m.filteredSessions = filterSessionRows(m.allSessions, m.filter.Value())
		m.sessionTable.SetRows(toSessionTableRowsForWidth(m.filteredSessions, m.width))
		return m, nil

	case accountRefreshedMsg:
		key := profileKey(msg.provider, msg.profile)
		if !m.releaseManualRead(key, msg.requestedAt) && m.manualRefreshInFlight(key) {
			// An automatic read must not answer for a key an interactive
			// refresh owns: its rows are older evidence and its answer would
			// stop the operator's spinner before the requested read finished.
			return m, nil
		}
		current := m.readIsCurrent(key, msg.requestedAt)
		if current {
			delete(m.refreshing, key)
		}
		// A read that observed a generation change, an older read or an
		// unknown profile must not touch the table nor the newest spinner.
		if m.removedProfiles[key] || msg.superseded || !current || !m.profileKnown(key) {
			return m, nil
		}
		if len(msg.rows) > 0 && !m.acceptObservation(key, msg.rows[0], msg.requestedAt) {
			return m, nil
		}
		// Swap this account's rows in place; other accounts keep their state.
		kept := make([]UsageTableRow, 0, len(m.allAccounts)+len(msg.rows))
		inserted := false
		for _, row := range m.allAccounts {
			if row.Provider == msg.provider && row.Profile == msg.profile && !row.IsUnconfigured {
				if !inserted {
					kept = append(kept, msg.rows...)
					inserted = true
				}
				continue
			}
			kept = append(kept, row)
		}
		if !inserted {
			kept = append(kept, msg.rows...)
		}
		for i := range kept {
			if m.options.Defaults[kept[i].Provider] == kept[i].Profile {
				kept[i].IsDefault = true
			}
		}
		m.allAccounts = kept
		m.refreshFilteredAccounts()
		if m.options.Accounts == nil {
			m.options.Accounts = map[string]model.AccountInfo{}
		}
		m.options.Accounts[key] = msg.acc
		// The modal must not serve the pre-refresh view.
		delete(m.cachedQuotaView, key)
		m.markAccepted(key)
		if len(msg.rows) > 0 {
			m.statusMsg = fmt.Sprintf("%s:%s → %s", msg.provider, msg.profile,
				freshnessLine(msg.rows[0].SnapshotStatus, msg.rows[0].Source, msg.rows[0].FetchedAt))
		} else {
			m.statusMsg = localization.T("tui.usage.quotaNoData", map[string]any{"Key": msg.provider + ":" + msg.profile})
		}
		return m, nil

	case accountsRefreshedMsg:
		// The answer of the initial live query ends the loading spinner; an
		// older batch must not hide a newer query.
		if !m.liveQueryAt.IsZero() && !msg.requestedAt.Before(m.liveQueryAt) {
			m.loadingQuotas = false
			m.liveQueryAt = time.Time{}
		}
		// Profiles the batch filtered out are not queries, but the requests
		// dispatched for them must finish instead of leaving markers behind.
		m.finalizeFilteredReads(msg.filtered, msg.requestedAt)
		// Merge every still-current account into allAccounts; superseded or
		// older results are skipped without clearing a newer spinner.
		accepted := make(map[string]bool, len(msg.results))
		var observedAt time.Time
		for _, sub := range msg.results {
			key := profileKey(sub.provider, sub.profile)
			if !m.releaseManualRead(key, sub.requestedAt) && m.manualRefreshInFlight(key) {
				continue
			}
			current := m.readIsCurrent(key, sub.requestedAt)
			if current {
				delete(m.refreshing, key)
			}
			if m.removedProfiles[key] || sub.superseded || !current || !m.profileKnown(key) {
				continue
			}
			if len(sub.rows) > 0 && !m.acceptObservation(key, sub.rows[0], sub.requestedAt) {
				continue
			}
			kept := make([]UsageTableRow, 0, len(m.allAccounts)+len(sub.rows))
			inserted := false
			for _, row := range m.allAccounts {
				if row.Provider == sub.provider && row.Profile == sub.profile && !row.IsUnconfigured {
					if !inserted {
						kept = append(kept, sub.rows...)
						inserted = true
					}
					continue
				}
				kept = append(kept, row)
			}
			if !inserted {
				kept = append(kept, sub.rows...)
			}
			for i := range kept {
				if m.options.Defaults[kept[i].Provider] == kept[i].Profile {
					kept[i].IsDefault = true
				}
			}
			m.allAccounts = kept
			if m.options.Accounts == nil {
				m.options.Accounts = map[string]model.AccountInfo{}
			}
			m.options.Accounts[key] = sub.acc
			delete(m.cachedQuotaView, key)
			m.markAccepted(key)
			accepted[key] = true
			// The summary reports when quota was observed, so it only counts
			// the observations that were really applied.
			if len(sub.rows) > 0 && sub.rows[0].FetchedAt.After(observedAt) {
				observedAt = sub.rows[0].FetchedAt
			}
		}
		m.refreshFilteredAccounts()
		// Count the accepted results for the status message.
		counts := map[string]int{}
		for _, sub := range msg.results {
			if !accepted[profileKey(sub.provider, sub.profile)] {
				continue
			}
			result := sub.probeResult
			if result == "" {
				result = "failed"
				if len(sub.rows) > 0 {
					switch sub.rows[0].SnapshotStatus {
					case string(model.UsageLive):
						result = "updated"
					case string(model.UsageCached), string(model.UsageEstimated):
						result = "cached"
					case string(model.UsageRateLimited):
						result = "limited"
					case string(model.UsageUnsupported):
						result = "unsupported"
					}
				}
			}
			counts[result]++
		}
		summaryData := map[string]any{
			"Updated": counts["updated"], "Cached": counts["cached"], "Limited": counts["limited"],
			"Auth": counts["auth"], "Unsupported": counts["unsupported"], "Failed": counts["failed"],
		}
		if observedAt.IsZero() {
			// A read that measured nothing has no observation hour; inventing
			// one would claim evidence the summary never received.
			m.statusMsg = localization.T("tui.usage.refreshSummaryNoObservation", summaryData)
		} else {
			summaryData["Observed"] = observedAt.Local().Format("15:04")
			m.statusMsg = localization.T("tui.usage.refreshSummary", summaryData)
		}
		return m, nil

	case spinnerTickMsg:
		if m.loadingQuotas || m.loadingSessions || len(m.refreshing) > 0 {
			m.spinFrame = (m.spinFrame + 1) % 4
			return m, spinnerTick()
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeTables()
		return m, nil

	case tea.KeyMsg:
		k := msg.String()

		// Global quit: ctrl+c always exits immediately
		if k == "ctrl+c" {
			m.quitting = true
			m.chosenResult = &SelectionResult{Action: ActionQuit}
			return m, tea.Quit
		}

		// Handle active modal
		if m.modalMode == ModalAddProfile {
			switch k {
			case "esc":
				m.modalMode = ModalNone
				m.addProfileInput.Blur()
				m.resizeTables()
				return m, nil
			case "enter":
				profileName := strings.TrimSpace(m.addProfileInput.Value())
				if profileName == "" {
					profileName = "default"
				}
				m.modalMode = ModalNone
				m.addProfileInput.Blur()
				m.quitting = true
				m.chosenResult = &SelectionResult{
					Action:      ActionAdd,
					Provider:    m.addProfileProvider,
					ProfileName: profileName,
				}
				return m, tea.Quit
			default:
				var cmd tea.Cmd
				m.addProfileInput, cmd = m.addProfileInput.Update(msg)
				return m, cmd
			}
		}
		if m.modalMode == ModalConfirmRemoveAccount {
			m.modalMode = ModalNone
			if k == "y" || k == "Y" {
				m.removeAccount(m.removeAccountRow)
			}
			m.resizeTables()
			return m, nil
		}
		if m.modalMode == ModalQuotaDetails {
			switch k {
			case "up", "k":
				if m.quotaScroll > 0 {
					m.quotaScroll--
				}
				return m, nil
			case "down", "j":
				_, limit := m.renderQuotaModal(m.width)
				if m.quotaScroll < limit {
					m.quotaScroll++
				}
				return m, nil
			}
		}
		if m.modalMode != ModalNone {
			if k == "esc" || k == "q" || k == "Q" || k == "enter" || k == " " {
				m.modalMode = ModalNone
				m.resizeTables()
				return m, nil
			}
			return m, nil
		}

		// Handle search/filter focus
		if m.filter.Focused() {
			if k == "esc" {
				m.filter.Blur()
				return m, nil
			}
			if k == "enter" {
				m.filter.Blur()
			} else {
				var cmd tea.Cmd
				m.filter, cmd = m.filter.Update(msg)
				q := m.filter.Value()
				if m.activeTab == TabAccounts {
					m.refreshFilteredAccounts()
					if len(m.filteredAccounts) > 0 && m.accountTable.Cursor() < 0 {
						m.accountTable.SetCursor(0)
					}
				} else {
					m.filteredSessions = filterSessionRows(m.allSessions, q)
					m.sessionTable.SetRows(toSessionTableRowsForWidth(m.filteredSessions, m.width))
					if len(m.filteredSessions) > 0 && m.sessionTable.Cursor() < 0 {
						m.sessionTable.SetCursor(0)
					}
				}
				return m, cmd
			}
		}

		// Main screen keys: esc or q exits immediately!
		if k == "esc" || k == "q" || k == "Q" {
			m.quitting = true
			m.chosenResult = &SelectionResult{Action: ActionQuit}
			return m, tea.Quit
		}

		// Tab switching between Accounts and Sessions
		if k == "tab" || k == "shift+tab" {
			if m.activeTab == TabAccounts {
				m.activeTab = TabSessions
				m.accountTable.Blur()
				m.sessionTable.Focus()
			} else {
				m.activeTab = TabAccounts
				m.sessionTable.Blur()
				m.accountTable.Focus()
			}
			return m, nil
		}

		// Mode switching keys
		switch k {
		case "1":
			m.execMode = ModeSafe
			m.statusMsg = localization.T("tui.usage.modeSafe")
			return m, nil
		case "2", "y", "Y":
			m.execMode = ModeYOLO
			m.statusMsg = localization.T("tui.usage.modeYolo")
			return m, nil
		case "3", "p", "P":
			m.execMode = ModePlan
			m.statusMsg = localization.T("tui.usage.modePlan")
			return m, nil
		case "m", "M":
			m.execMode = (m.execMode + 1) % 3
			m.statusMsg = localization.T("tui.usage.modeChanged", map[string]any{"Mode": m.execMode.String()})
			return m, nil
		case "c", "C":
			m.continueSession = !m.continueSession
			if m.continueSession {
				m.statusMsg = localization.T("tui.usage.continueOn")
			} else {
				m.statusMsg = localization.T("tui.usage.continueOff")
			}
			return m, nil
		case "/":
			m.filter.Focus()
			return m, textinput.Blink
		case "s", "S":
			// Open Quota Details modal for highlighted account
			if m.activeTab == TabAccounts && len(m.filteredAccounts) > 0 {
				m.modalMode = ModalQuotaDetails
				m.quotaScroll = 0
				m.ensureQuotaModalCached()
			}
			return m, nil
		case "d", "D":
			// Set as default profile
			if m.activeTab == TabAccounts && len(m.filteredAccounts) > 0 {
				idx := m.accountTable.Cursor()
				if idx >= 0 && idx < len(m.filteredAccounts) {
					row := m.filteredAccounts[idx]
					if !row.IsUnconfigured {
						_ = config.SetDefaultProfile(row.Provider, row.Profile)
						for i := range m.allAccounts {
							if m.allAccounts[i].Provider == row.Provider {
								m.allAccounts[i].IsDefault = (m.allAccounts[i].Profile == row.Profile)
							}
						}
						for i := range m.filteredAccounts {
							if m.filteredAccounts[i].Provider == row.Provider {
								m.filteredAccounts[i].IsDefault = (m.filteredAccounts[i].Profile == row.Profile)
							}
						}
						m.setAccountRows()
						m.statusMsg = localization.T("tui.usage.defaultProfileSet", map[string]any{
							"Provider": row.Provider, "Profile": row.Profile,
						})
					}
				}
			}
			return m, nil
		case "x", "X":
			// Ask before removing the highlighted configured account.
			if m.activeTab == TabAccounts && len(m.filteredAccounts) > 0 {
				idx := m.accountTable.Cursor()
				if idx >= 0 && idx < len(m.filteredAccounts) && !m.filteredAccounts[idx].IsUnconfigured {
					m.removeAccountRow = m.filteredAccounts[idx]
					m.modalMode = ModalConfirmRemoveAccount
				}
			}
			return m, nil
		case "r":
			// Re-read quota for the highlighted account without blocking the UI.
			if m.activeTab == TabAccounts && len(m.filteredAccounts) > 0 {
				idx := m.accountTable.Cursor()
				if idx >= 0 && idx < len(m.filteredAccounts) {
					row := m.filteredAccounts[idx]
					if row.IsUnconfigured {
						m.statusMsg = localization.T("tui.usage.providerNotConfigured", map[string]any{"Provider": row.Provider})
						return m, nil
					}
					key := profileKey(row.Provider, row.Profile)
					if m.refreshing[key] {
						return m, nil
					}
					if m.refreshing == nil {
						m.refreshing = map[string]bool{}
					}
					if m.latestReadAt == nil {
						m.latestReadAt = map[string]time.Time{}
					}
					now := time.Now()
					m.claimManualRead(key, now)
					m.refreshing[key] = true
					m.latestReadAt[key] = now
					m.statusMsg = localization.T("tui.usage.refreshingAccount", map[string]any{"Key": key})
					return m, tea.Batch(
						refreshAccountCmd(row.Provider, row.Profile, m.options.Defaults, now),
						spinnerTick(),
					)
				}
			}
			return m, nil
		case "R":
			// Force a live refresh of all configured accounts.
			if m.activeTab == TabAccounts && len(m.options.ProfilesToLoad) > 0 {
				if m.refreshing == nil {
					m.refreshing = map[string]bool{}
				}
				if m.latestReadAt == nil {
					m.latestReadAt = map[string]time.Time{}
				}
				now := time.Now()
				for _, p := range m.options.ProfilesToLoad {
					m.refreshing[profileKey(p.Provider, p.Name)] = true
					m.claimManualRead(profileKey(p.Provider, p.Name), now)
					m.latestReadAt[profileKey(p.Provider, p.Name)] = now
				}
				m.statusMsg = localization.T("tui.usage.refreshingAll")
				return m, tea.Batch(
					refreshAllCmd(m.options.ProfilesToLoad, m.options.Defaults, now),
					spinnerTick(),
				)
			}
			return m, nil
		case "l", "L":
			// Trigger login
			switch m.activeTab {
			case TabAccounts:
				if len(m.filteredAccounts) > 0 {
					idx := m.accountTable.Cursor()
					if idx >= 0 && idx < len(m.filteredAccounts) {
						row := m.filteredAccounts[idx]
						if !row.IsUnconfigured {
							m.quitting = true
							m.chosenResult = &SelectionResult{
								Action:      ActionLogin,
								Provider:    row.Provider,
								ProfileName: row.Profile,
							}
							return m, tea.Quit
						}
					}
				}
			}
			return m, nil
		case "a", "A":
			// Open Add Profile modal for highlighted provider
			switch m.activeTab {
			case TabAccounts:
				if len(m.filteredAccounts) > 0 {
					idx := m.accountTable.Cursor()
					if idx >= 0 && idx < len(m.filteredAccounts) {
						row := m.filteredAccounts[idx]
						m.modalMode = ModalAddProfile
						m.addProfileProvider = row.Provider
						m.addProfileInput.Reset()
						m.addProfileInput.Focus()
						return m, textinput.Blink
					}
				}
			}
			return m, nil
		case "enter":
			switch m.activeTab {
			case TabAccounts:
				idx := m.accountTable.Cursor()
				if idx >= 0 && idx < len(m.filteredAccounts) {
					row := m.filteredAccounts[idx]
					if row.IsUnconfigured {
						m.modalMode = ModalAddProfile
						m.addProfileProvider = row.Provider
						m.addProfileInput.Reset()
						m.addProfileInput.Focus()
						return m, textinput.Blink
					}
					flags := modeFlags(m.execMode, m.continueSession)
					m.quitting = true
					m.chosenResult = &SelectionResult{
						Action:      ActionRunProfile,
						Provider:    row.Provider,
						ProfileName: row.Profile,
						Args:        flags,
					}
					return m, tea.Quit
				}
			case TabSessions:
				idx := m.sessionTable.Cursor()
				if idx >= 0 && idx < len(m.filteredSessions) {
					sess := m.filteredSessions[idx]
					flags := modeFlags(m.execMode, false)
					m.quitting = true
					m.chosenResult = &SelectionResult{
						Action:         ActionResumeConversation,
						Provider:       sess.Provider,
						ProfileName:    sess.Profile,
						ConversationID: sess.ID,
						Args:           flags,
					}
					return m, tea.Quit
				}
			}
			return m, nil
		}
	}

	// Update table models
	var cmd tea.Cmd
	if m.activeTab == TabAccounts {
		m.accountTable, cmd = m.accountTable.Update(msg)
	} else {
		m.sessionTable, cmd = m.sessionTable.Update(msg)
	}
	return m, cmd
}

func (m *usageTableModel) resizeTables() {
	w := m.width
	if w < 40 {
		w = 40
	}
	// Custom account render uses data-row count; bubbles SetHeight includes its header.
	accountRows := tableBodyHeight(m.height)
	sessionTotal := accountRows + tableHeaderLines
	replaceTableContents(&m.accountTable, usageColumnsFor(m.width, m.filteredAccounts), toUsageTableRowsForWidth(m.filteredAccounts, m.width), w, accountRows)
	replaceTableContents(&m.sessionTable, sessionColumns(m.width), toSessionTableRowsForWidth(m.filteredSessions, m.width), w, sessionTotal)
}

func replaceTableContents(t *table.Model, cols []table.Column, rows []table.Row, w, h int) {
	// bubbles table re-renders immediately on SetColumns/SetRows. Mixing a new
	// column count with stale cells panics (index out of range).
	cursor := t.Cursor()
	t.SetRows(nil)
	t.SetColumns(cols)
	t.SetWidth(w)
	t.SetHeight(h)
	t.SetRows(rows)
	if len(rows) == 0 {
		return
	}
	if cursor < 0 {
		cursor = 0
	}
	t.SetCursor(cursor)
}

func (m *usageTableModel) refreshFilteredAccounts() {
	selected := m.selectedAccountKey()
	sortUsageRows(m.allAccounts)
	m.filteredAccounts = filterUsageRows(m.allAccounts, m.filter.Value())
	m.setAccountRows()
	m.restoreAccountCursor(selected)
}

func (m *usageTableModel) selectedAccountKey() string {
	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		return ""
	}
	row := m.filteredAccounts[idx]
	return row.Provider + ":" + row.Profile
}

func (m *usageTableModel) restoreAccountCursor(key string) {
	if key == "" || len(m.filteredAccounts) == 0 {
		return
	}
	for i, row := range m.filteredAccounts {
		if row.Provider+":"+row.Profile == key {
			m.accountTable.SetCursor(i)
			return
		}
	}
	if m.accountTable.Cursor() >= len(m.filteredAccounts) {
		m.accountTable.SetCursor(len(m.filteredAccounts) - 1)
	}
}

// setAccountRows re-renders the account rows. The window columns are derived
// from the observed windows, so a refresh that reveals a new duration changes
// the column set; rows and columns must be replaced together, otherwise
// bubbles indexes a column that no longer exists and panics.
func (m *usageTableModel) setAccountRows() {
	w := m.width
	if w < 40 {
		w = 40
	}
	replaceTableContents(&m.accountTable,
		usageColumnsFor(m.width, m.filteredAccounts),
		toUsageTableRowsForWidth(m.filteredAccounts, m.width),
		w, tableBodyHeight(m.height))
}

// usageChromeLines is the chrome around the accounts/sessions table:
// header, tabs, preview, help.
const usageChromeLines = 4

// tableHeaderLines is title + bottom border for the accounts/sessions grid.
const tableHeaderLines = 2

// tableColPad is bubbles table DefaultStyles Padding(0, 1) on header and cell.
const tableColPad = 2

func tableBodyHeight(termHeight int) int {
	h := termHeight - usageChromeLines - tableHeaderLines
	if h < 6 {
		return 6
	}
	return h
}

type colSpec struct {
	// id is the stable identity used by fitTableColumns; title is the
	// localized header shown to the user.
	id        string
	title     string
	min       int
	pref      int
	flexible  bool
	growQuota bool
	maxFlex   int
}

// usageColumnsFor fits the identity/status columns plus one column per window
// duration the rows actually reported. A provider that only exposes a
// 90-minute window therefore gets a 90-minute column instead of an empty 5h
// cell, and a provider without any window keeps just the identity columns.
func usageColumnsFor(width int, rows []UsageTableRow) []table.Column {
	return fitTableColumns(width, usageColumnSpecsFor(width, rows))
}

func usageColumnSpecsFor(width int, rows []UsageTableRow) []colSpec {
	if width < 40 {
		width = 40
	}
	col := func(id, title string, minW, pref int, extra string) colSpec {
		spec := colSpec{id: id, title: title, min: minW, pref: pref}
		switch extra {
		case "flex":
			spec.flexible = true
		case "quota":
			spec.growQuota = true
		}
		return spec
	}
	specs := []colSpec{
		col("num", localization.T("tui.usage.colNumber"), 3, 3, ""),
		col("prov", localization.T("tui.usage.colProv"), 6, 7, ""),
	}
	accountPref := 24
	if width >= 108 {
		accountPref = 32
	} else if width >= 84 {
		accountPref = 28
	}
	specs = append(specs, col("account", localization.T("tui.usage.colAccount"), 12, accountPref, "flex"))
	// One column per observed duration, capped so identity and status survive.
	for _, kind := range visibleWindowKinds(width, observedWindowKinds(rows)) {
		specs = append(specs, col("win:"+kind, windowHeaderToken(kind), 14, 22, "quota"))
	}
	specs = append(specs, col("status", localization.T("tui.usage.colStatus"), 10, 10, ""))
	return specs
}

func sessionColumns(width int) []table.Column {
	return fitTableColumns(width, sessionColumnSpecs(width))
}

func sessionColumnSpecs(width int) []colSpec {
	if width < 40 {
		width = 40
	}
	col := func(id, titleKey string, minW, pref, maxFlex int, flex bool) colSpec {
		return colSpec{id: id, title: localization.T(titleKey), min: minW, pref: pref, flexible: flex, maxFlex: maxFlex}
	}
	switch {
	case width < 70:
		return []colSpec{
			col("prov", "tui.usage.colProv", 6, 7, 0, false),
			col("session", "tui.usage.colSession", 6, 8, 0, false),
			col("title", "tui.usage.colTitle", 10, 16, 48, true),
		}
	case width < 110:
		return []colSpec{
			col("prov", "tui.usage.colProvider", 8, 10, 0, false),
			col("session", "tui.usage.colSession", 8, 10, 0, false),
			col("modified", "tui.usage.colModified", 10, 12, 0, false),
			col("title", "tui.usage.colTitle", 12, 18, 40, true),
			col("workspace", "tui.usage.colWorkspace", 10, 14, 0, false),
		}
	default:
		return []colSpec{
			col("prov", "tui.usage.colProvider", 8, 11, 0, false),
			col("session", "tui.usage.colSession", 8, 14, 0, false),
			col("modified", "tui.usage.colModified", 10, 16, 0, false),
			col("title", "tui.usage.colTitle", 14, 24, 48, true),
			col("workspace", "tui.usage.colWorkspace", 10, 22, 0, false),
		}
	}
}

func fitTableColumns(termWidth int, specs []colSpec) []table.Column {
	n := len(specs)
	budget := termWidth - n*tableColPad
	if budget < n {
		budget = n
	}
	widths := make([]int, n)
	used := 0
	flexIdx := -1
	quotaIdxs := make([]int, 0, 2)
	for i, spec := range specs {
		widths[i] = spec.pref
		used += spec.pref
		if spec.flexible {
			flexIdx = i
		}
		if spec.growQuota {
			quotaIdxs = append(quotaIdxs, i)
		}
	}
	if used > budget {
		overflow := used - budget
		for i := 0; i < n && overflow > 0; i++ {
			if specs[i].id == "status" || specs[i].id == "prov" || specs[i].id == "num" {
				continue
			}
			reducible := widths[i] - specs[i].min
			if reducible <= 0 {
				continue
			}
			take := min(reducible, overflow)
			widths[i] -= take
			overflow -= take
		}
		for i := n - 1; i >= 0 && overflow > 0; i-- {
			reducible := widths[i] - specs[i].min
			if reducible <= 0 {
				continue
			}
			take := min(reducible, overflow)
			widths[i] -= take
			overflow -= take
		}
	} else if leftover := budget - used; leftover > 0 {
		// Fill the terminal: CONTA first, then quota columns, never leave a void.
		if flexIdx >= 0 {
			add := leftover
			if specs[flexIdx].maxFlex > 0 {
				capAdd := specs[flexIdx].maxFlex - widths[flexIdx]
				if capAdd < 0 {
					capAdd = 0
				}
				if add > capAdd {
					add = capAdd
				}
			} else if len(quotaIdxs) > 0 && widths[flexIdx]+leftover > 72 {
				// Keep CONTA readable but hand surplus to bars on very wide terminals.
				capAdd := 72 - widths[flexIdx]
				if capAdd < 0 {
					capAdd = 0
				}
				if add > capAdd {
					add = capAdd
				}
			}
			widths[flexIdx] += add
			leftover -= add
		}
		if leftover > 0 && len(quotaIdxs) > 0 {
			share := leftover / len(quotaIdxs)
			for i, idx := range quotaIdxs {
				extra := share
				if i == len(quotaIdxs)-1 {
					extra = leftover - share*(len(quotaIdxs)-1)
				}
				widths[idx] += extra
			}
		} else if leftover > 0 && flexIdx >= 0 {
			widths[flexIdx] += leftover
		}
	}
	cols := make([]table.Column, n)
	for i, spec := range specs {
		cols[i] = table.Column{Title: spec.title, Width: widths[i]}
	}
	return cols
}

func renderedTableWidth(cols []table.Column) int {
	sum := 0
	for _, c := range cols {
		sum += c.Width + tableColPad
	}
	return sum
}

func toUsageTableRowsForWidth(rows []UsageTableRow, width int) []table.Row {
	// Match columns by stable id and take widths from the fitted layout: the
	// localized titles ("WEEK"/"SEMANA") must never decide which cells exist.
	cols := usageColumnsFor(width, rows)
	specs := usageColumnSpecsFor(width, rows)
	accountWidth := 24
	for i, spec := range specs {
		if spec.id == "account" && i < len(cols) {
			accountWidth = cols[i].Width
		}
	}

	result := make([]table.Row, 0, len(rows))
	for i, row := range rows {
		provBadge := formatProviderBadge(row.Provider)
		star := ""
		if row.IsDefault {
			star = "★"
		}

		identity := formatAccountIdentity(row, accountWidth, star)

		cells := make([]string, 0, len(specs))
		for _, spec := range specs {
			switch spec.id {
			case "num":
				cells = append(cells, strconv.Itoa(i+1))
			case "prov":
				cells = append(cells, provBadge)
			case "account":
				cells = append(cells, identity)
			case "status":
				cells = append(cells, row.Status)
			default:
				// Only the observed kinds have columns; a row that did not
				// report this duration states its absence instead of showing
				// a bar for a window it never had.
				if cell, ok := observedWindowCell(row, windowColumnKind(spec.id)); ok {
					cells = append(cells, cell.Value)
				} else {
					cells = append(cells, "—")
				}
			}
		}
		result = append(result, table.Row(cells))
	}
	return result
}

func formatAccountIdentity(row UsageTableRow, width int, star string) string {
	if row.IsUnconfigured {
		return truncateMiddle(row.Account, width)
	}
	profile := row.Profile + star
	group := shortGroupLabel(row.Group)
	account := row.Account
	base := profile
	if group != "" {
		base = profile + " · " + group
	}
	if account != "" {
		combined := base + " · " + account
		if lipgloss.Width(combined) <= width {
			return combined
		}
		// Prefer keeping profile; truncate email.
		remain := width - lipgloss.Width(base) - 3
		if remain > 6 {
			return base + " · " + truncateMiddle(account, remain)
		}
		return truncateMiddle(base, width)
	}
	return truncateMiddle(base, width)
}

func shortGroupLabel(group string) string {
	g := strings.TrimSpace(group)
	if g == "" || g == "—" {
		return ""
	}
	lower := strings.ToLower(g)
	switch {
	case strings.Contains(lower, "gemini"):
		return "Gemini"
	case strings.Contains(lower, "claude"):
		return "Claude"
	case strings.Contains(lower, "gpt"):
		return "GPT"
	default:
		if len(g) > 10 {
			return g[:10]
		}
		return g
	}
}

func truncateMiddle(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width <= 3 {
		return s[:min(len(s), width)]
	}
	keep := width - 1
	left := keep / 2
	right := keep - left
	runes := []rune(s)
	if len(runes) <= width {
		return s
	}
	if left+right >= len(runes) {
		return string(runes[:width])
	}
	return string(runes[:left]) + "…" + string(runes[len(runes)-right:])
}

func toSessionTableRowsForWidth(sess []conversation.Conversation, width int) []table.Row {
	// Same rule as the accounts table: match by stable id, not by the
	// localized header text.
	cols := sessionColumns(width)
	specs := sessionColumnSpecs(width)
	showModified := false
	showWorkspace := false
	titleW, sessW := 24, 10
	for i, spec := range specs {
		switch spec.id {
		case "modified":
			showModified = true
		case "workspace":
			showWorkspace = true
		case "title":
			if i < len(cols) {
				titleW = cols[i].Width
			}
		case "session":
			if i < len(cols) {
				sessW = cols[i].Width
			}
		}
	}
	result := make([]table.Row, 0, len(sess))
	for _, s := range sess {
		provBadge := formatProviderBadge(s.Provider)
		sID := s.ID
		if len(sID) > sessW {
			if sessW <= 2 {
				sID = sID[:sessW]
			} else {
				sID = sID[:sessW-2] + ".."
			}
		}
		title := truncateRunes(s.Title, titleW)
		wsShort := filepath.Base(s.Workspace)
		if wsShort == "" || wsShort == "." {
			wsShort = "~"
		}
		wsShort = "~/" + wsShort
		row := table.Row{provBadge, sID}
		if showModified {
			row = append(row, formatTimeAgo(s.LastModified))
		}
		row = append(row, title)
		if showWorkspace {
			row = append(row, truncateRunes(wsShort, 22))
		}
		result = append(result, row)
	}
	return result
}

func truncateRunes(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxWidth {
		return s
	}
	if maxWidth <= 2 {
		return string(runes[:maxWidth])
	}
	return string(runes[:maxWidth-2]) + ".."
}
