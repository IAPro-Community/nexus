package nexus

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus/capacitymonitor"
)

const (
	DefaultLowQuotaThreshold = float64(quota.NearLimitPercent) / 100
	DefaultQuotaStepDelta    = 0.05 // 5% minimum drop to trigger consecutive notification
)

// QuotaNotificationAction represents an emitted alert action for an account.
type QuotaNotificationAction struct {
	Provider                string             `json:"provider"`
	Profile                 string             `json:"profile"`
	DisplayName             string             `json:"display_name"`
	Kind                    string             `json:"kind"` // "QUOTA_LOW" | "QUOTA_EXHAUSTED"
	EpisodeKey              string             `json:"episode_key,omitempty"`
	RemainingPercent        float64            `json:"remaining_percent"`
	Group                   string             `json:"group,omitempty"`
	Window                  string             `json:"window,omitempty"`
	DataStatus              string             `json:"data_status,omitempty"`
	DataAge                 string             `json:"data_age,omitempty"`
	ResetDesc               string             `json:"reset_desc,omitempty"`
	Title                   string             `json:"title"`
	Body                    string             `json:"body"`
	RecommendedProvider     string             `json:"recommended_provider,omitempty"`
	RecommendedProfile      string             `json:"recommended_profile,omitempty"`
	RecommendedDisplayName  string             `json:"recommended_display_name,omitempty"`
	RecommendedQuotaPercent float64            `json:"recommended_quota_percent,omitempty"`
	AffectedRuntimeID       string             `json:"affected_runtime_id,omitempty"`
	DeliveredAt             time.Time          `json:"delivered_at"`
	AccountScope            model.AccountScope `json:"account_scope,omitempty"`
}

// AccountQuotaState tracks the notification lifecycle per provider account.
type AccountQuotaState struct {
	LastNotifiedRatio float64
	Exhausted         bool
	// Blocked means the provider refused the account, whatever its numbers.
	Blocked     bool `json:",omitempty"`
	LastChecked time.Time
	ResetCycle  string
}

// QuotaDropMonitor tracks quota decaimento and emits step-down alerts down to 0%,
// suppressing any further notifications once 0% is reached until quota is renewed.
type QuotaDropMonitor struct {
	mu               sync.Mutex
	states           map[string]*AccountQuotaState
	notifier         notify.Notifier
	eventBus         *events.Bus
	lowThreshold     float64
	stepDelta        float64
	statePath        string
	notifierDegraded bool
	// dispatchGate is the optional single-dispatcher gate shared with the
	// new capacity Monitor (see capacitymonitor.Coordinator). When nil the
	// legacy path announces exactly as before; when set, a condition the
	// new monitor already claimed in this cycle stays silent here.
	dispatchGate *capacitymonitor.Coordinator
}

// SetDispatchGate wires the shared single dispatcher. Composition only: no
// legacy threshold, milestone or failover behavior changes.
func (m *QuotaDropMonitor) SetDispatchGate(gate *capacitymonitor.Coordinator) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dispatchGate = gate
}

var (
	defaultQuotaDropMonitor     *QuotaDropMonitor
	defaultQuotaDropMonitorOnce sync.Once
)

// DefaultQuotaDropMonitor returns the global singleton monitor.
func DefaultQuotaDropMonitor() *QuotaDropMonitor {
	defaultQuotaDropMonitorOnce.Do(func() {
		defaultQuotaDropMonitor = NewPersistentQuotaDropMonitor(notify.Default(), events.DefaultBus(), DefaultLowQuotaThreshold, DefaultQuotaStepDelta)
	})
	return defaultQuotaDropMonitor
}

func NewPersistentQuotaDropMonitor(notifier notify.Notifier, bus *events.Bus, lowThreshold, stepDelta float64) *QuotaDropMonitor {
	m := NewQuotaDropMonitor(notifier, bus, lowThreshold, stepDelta)
	if dir, err := config.StateDir(); err == nil {
		_ = os.MkdirAll(dir, 0700)
		m.statePath = filepath.Join(dir, "quota-monitor-state.json")
		m.loadState()
	}
	return m
}

// NewQuotaDropMonitor creates a new monitor instance.
func NewQuotaDropMonitor(notifier notify.Notifier, bus *events.Bus, lowThreshold, stepDelta float64) *QuotaDropMonitor {
	if lowThreshold <= 0 || lowThreshold > 1 {
		lowThreshold = DefaultLowQuotaThreshold
	}
	if stepDelta <= 0 || stepDelta > 1 {
		stepDelta = DefaultQuotaStepDelta
	}
	return &QuotaDropMonitor{
		states:       make(map[string]*AccountQuotaState),
		notifier:     notifier,
		eventBus:     bus,
		lowThreshold: lowThreshold,
		stepDelta:    stepDelta,
	}
}

// Reset clears state for testing or system reload.
func (m *QuotaDropMonitor) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states = make(map[string]*AccountQuotaState)
	m.persistLocked()
}

func (m *QuotaDropMonitor) loadState() {
	if m.statePath == "" {
		return
	}
	data, err := os.ReadFile(m.statePath)
	if err != nil {
		return
	}
	var states map[string]*AccountQuotaState
	if json.Unmarshal(data, &states) == nil && states != nil {
		m.states = states
	}
}

func (m *QuotaDropMonitor) persistLocked() {
	if m.statePath == "" {
		return
	}
	data, err := json.Marshal(m.states)
	if err != nil {
		return
	}
	tmp := fmt.Sprintf("%s.tmp.%d", m.statePath, time.Now().UnixNano())
	if err := os.WriteFile(tmp, data, 0600); err == nil {
		_ = os.Rename(tmp, m.statePath)
	}
}

// CheckAccount inspects an account and emits a notification if quota dropped below thresholds.
func (m *QuotaDropMonitor) CheckAccount(acc ProviderAccount) *QuotaNotificationAction {
	return m.CheckAccountWithPool(acc, nil)
}

// CheckAccountWithPool inspects an account with awareness of the broader resource pool
// to suggest the best failover candidate and identify any active runtime.
func (m *QuotaDropMonitor) CheckAccountWithPool(acc ProviderAccount, pool []ProviderAccount) *QuotaNotificationAction {
	// Consumption alerts require a trustworthy observation. Estimated and
	// unknown snapshots are intentionally silent; the resident service owns the
	// separate degraded-capacity event.
	if acc.QuotaView == nil || !isTrustworthyQuotaStatus(acc.QuotaView.Status) {
		return nil
	}
	displayName := acc.DisplayName
	if displayName == "" {
		displayName = fmt.Sprintf("%s (%s)", acc.Provider, acc.Profile)
	}

	// Before the windows, because a warning about one of them ends the reading.
	if !acc.RateLimited {
		m.forgetBlock(acc)
	}
	measured, exhausted := false, false
	for _, group := range acc.QuotaView.ModelGroups {
		for _, window := range group.Windows {
			if window.Kind == "unknown" || window.Kind == "" {
				continue
			}
			measured = true
			exhausted = exhausted || window.Remaining <= 0.1
			if action := m.checkWindow(acc, group.Key, window, displayName, pool); action != nil {
				return action
			}
		}
	}
	// Preserve compatibility with callers that only provide the aggregate
	// account fields, while all real QuotaView windows use independent keys.
	// With windows, it only serves a provider block that no window explains.
	if acc.QuotaTotal > 0 && (!measured || (acc.RateLimited && !exhausted)) {
		remaining := acc.QuotaRemaining / acc.QuotaTotal
		window := quotaWindow{kind: accountWindow, group: accountWindow, remaining: remaining}
		return m.checkWindow(acc, window.group, window.toWindow(), displayName, pool)
	}
	return nil
}

// forgetBlock lets the next provider block warn again once this one has ended. The
// number already warned about is kept, when the account has one.
func (m *QuotaDropMonitor) forgetBlock(acc ProviderAccount) {
	key := fmt.Sprintf("%s:%s:%s", accountKey(acc), accountWindow, accountWindow)
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.states[key]
	if st == nil || !st.Blocked || (acc.QuotaTotal > 0 && acc.QuotaRemaining <= 0) {
		return
	}
	st.Exhausted, st.Blocked, st.LastNotifiedRatio = false, false, 1
	if acc.QuotaTotal > 0 {
		st.LastNotifiedRatio = acc.QuotaRemaining / acc.QuotaTotal
	}
	m.persistLocked()
}

func isTrustworthyQuotaStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "LIVE", "CACHED", "OK", "RATE_LIMITED":
		return true
	default:
		return false
	}
}

// accountWindow names the reading of the account as a whole.
const accountWindow = "account"

type quotaWindow struct {
	kind, group string
	remaining   float64
}

func (w quotaWindow) toWindow() quota.Window {
	return quota.Window{Kind: w.kind, Status: "LIVE", Remaining: w.remaining * 100}
}

func (m *QuotaDropMonitor) checkWindow(acc ProviderAccount, group string, window quota.Window, displayName string, pool []ProviderAccount) *QuotaNotificationAction {
	if (window.ResetTime != nil && !window.ResetTime.After(time.Now())) ||
		math.IsNaN(window.Remaining) || math.IsInf(window.Remaining, 0) ||
		window.Remaining < 0 || window.Remaining > 100 {
		return nil
	}
	ratio := window.Remaining / 100
	// ResetDesc is display text and commonly changes on every refresh (for
	// example, a countdown from "2h 00m" to "1h 59m"). It must not be part of
	// the state identity, otherwise the same low-quota condition bypasses the
	// anti-spam guard on every polling cycle.
	key := fmt.Sprintf("%s:%s:%s", accountKey(acc), group, window.Kind)
	now := time.Now()
	m.mu.Lock()
	st := m.states[key]
	if st == nil {
		st = &AccountQuotaState{LastNotifiedRatio: 1}
		m.states[key] = st
	}
	st.LastChecked = now
	// A blocked account is not an empty window: its windows keep their numbers.
	blocked := acc.RateLimited && group == accountWindow
	if !blocked && (ratio > m.lowThreshold || ratio >= st.LastNotifiedRatio+0.15) {
		st.Exhausted = false
		st.LastNotifiedRatio = ratio
		m.persistLocked()
		m.mu.Unlock()
		return nil
	}
	resetDesc := window.ResetDesc
	pct := math.Round(ratio * 100)
	if ratio <= 0.001 || blocked {
		newlyBlocked := blocked && !st.Blocked
		st.Blocked = st.Blocked || blocked
		if st.Exhausted {
			if newlyBlocked {
				m.persistLocked()
			}
			m.mu.Unlock()
			return nil
		}
		st.Exhausted = true
		st.LastNotifiedRatio = 0
		m.persistLocked()
		m.mu.Unlock()
		action := &QuotaNotificationAction{Provider: acc.Provider, Profile: acc.Profile, AccountScope: acc.Scope, DisplayName: displayName, Group: group, Window: window.Kind, DataStatus: acc.QuotaView.Status, DataAge: quota.FormatFreshness(acc.QuotaView.FetchedAt), Kind: string(events.EventQuotaExhausted), RemainingPercent: 0, ResetDesc: resetDesc, Title: fmt.Sprintf("Nexus · Quota Esgotada: %s", displayName), DeliveredAt: now}
		action.EpisodeKey = quotaNotificationEpisodeKey(acc, group, window, action.Kind, action.RemainingPercent, now)
		if alt := findBestAlternative(acc, pool); alt != nil {
			action.RecommendedProvider = alt.Account.Provider
			action.RecommendedProfile = alt.Account.Profile
			action.RecommendedDisplayName = alt.Account.DisplayName
			if alt.Account.QuotaTotal > 0 {
				action.RecommendedQuotaPercent = math.Round((alt.Account.QuotaRemaining / alt.Account.QuotaTotal) * 100)
			}
		}
		action.AffectedRuntimeID = findActiveRuntime(acc.Provider, acc.Profile, acc.Scope)
		action.Body = fmt.Sprintf("A quota de %s (%s · %s) atingiu 0%%.", displayName, group, window.Kind)
		if blocked && ratio > 0.001 {
			action.Body = fmt.Sprintf("O provedor bloqueou %s por limite de uso.", displayName)
		}
		if action.RecommendedDisplayName != "" {
			action.Body += fmt.Sprintf(" Recomendado continuar com %s.", action.RecommendedDisplayName)
		}
		m.dispatch(action)
		return action
	}
	if ratio <= m.lowThreshold {
		crossed := st.LastNotifiedRatio > m.lowThreshold || ratio <= st.LastNotifiedRatio-m.stepDelta
		for _, milestone := range []float64{0.20, 0.10, 0.05} {
			if st.LastNotifiedRatio > milestone && ratio <= milestone {
				crossed = true
			}
		}
		if crossed {
			st.LastNotifiedRatio = ratio
			st.Exhausted = false
			m.persistLocked()
			m.mu.Unlock()
			action := &QuotaNotificationAction{Provider: acc.Provider, Profile: acc.Profile, AccountScope: acc.Scope, DisplayName: displayName, Group: group, Window: window.Kind, DataStatus: acc.QuotaView.Status, DataAge: quota.FormatFreshness(acc.QuotaView.FetchedAt), Kind: string(events.EventQuotaLow), RemainingPercent: pct, ResetDesc: resetDesc, Title: fmt.Sprintf("Nexus · Quota Baixa: %s", displayName), DeliveredAt: now}
			action.EpisodeKey = quotaNotificationEpisodeKey(acc, group, window, action.Kind, action.RemainingPercent, now)
			action.Body = fmt.Sprintf("A quota de %s (%s · %s) caiu para %.0f%%.", displayName, group, window.Kind, pct)
			m.dispatch(action)
			return action
		}
	}
	m.mu.Unlock()
	return nil
}

func quotaNotificationEpisodeKey(acc ProviderAccount, group string, window quota.Window, kind string, remaining float64, now time.Time) string {
	resetCycle := now.UTC().Format(time.RFC3339Nano)
	if window.ResetTime != nil {
		resetCycle = window.ResetTime.UTC().Format(time.RFC3339Nano)
	}
	return fmt.Sprintf("quota:%s:%s:%s:%s:%s:%s:%.0f", acc.Provider, acc.Profile,
		group, window.Kind, kind, resetCycle, remaining)
}

// CheckAccounts processes a slice of accounts and returns all triggered actions.
func (m *QuotaDropMonitor) CheckAccounts(accounts []ProviderAccount) []QuotaNotificationAction {
	var actions []QuotaNotificationAction
	for _, acc := range accounts {
		if act := m.CheckAccountWithPool(acc, accounts); act != nil {
			actions = append(actions, *act)
		}
	}
	return actions
}

func accountKey(acc ProviderAccount) string {
	if acc.Scope.Verifiable() {
		return acc.Scope.Key()
	}
	return fmt.Sprintf("legacy/%s/%s", acc.Provider, acc.Profile)
}

// dispatch delivers the notification through the OS notifier and the internal event bus.
// Single dispatcher: when the new capacity Monitor already claimed this
// condition in the current cycle, the legacy loop stays silent (no duplicate
// native notification, no duplicate bus event). The gate check is the only
// addition; milestone/step-down decisions above are untouched.
func (m *QuotaDropMonitor) dispatch(action *QuotaNotificationAction) {
	class := capacitymonitor.DispatchLow
	if action.Kind == string(events.EventQuotaExhausted) {
		class = capacitymonitor.DispatchExhausted
	}
	m.mu.Lock()
	gate := m.dispatchGate
	m.mu.Unlock()
	// The legacy loop has no reminder-interval preference of its own; the
	// claim TTL mirrors its milestone granularity (one step-down cycle).
	// The gate never suppresses this loop's own milestone sequence: claims
	// are owner-tagged, so only the new monitor's claims can silence a cycle
	// here, never this loop's previous milestones.
	if !gate.Claim(capacitymonitor.OwnerLegacyQuota, capacitymonitor.DispatchKey{
		Provider: action.Provider, Profile: action.Profile,
		Group: action.Group, Window: action.Window,
		Class: class,
	}, time.Hour) {
		return
	}
	if m.notifier != nil {
		category := notify.CategoryQuotaLow
		if action.Kind == string(events.EventQuotaExhausted) {
			category = notify.CategoryQuotaExhausted
		}
		episode := action.EpisodeKey
		if episode == "" {
			episode = fmt.Sprintf("quota:%s:%s:%s:%s:%s:%.0f", action.Provider, action.Profile,
				action.Group, action.Window, action.Kind, action.RemainingPercent)
		}
		if err := m.notifier.Notify(notify.Payload{
			Title:      action.Title,
			Body:       action.Body,
			Tag:        episode,
			Category:   category,
			EpisodeKey: episode,
		}); err != nil {
			log.Printf("nexus quota native notification unavailable: %v", err)
			m.mu.Lock()
			firstFailure := !m.notifierDegraded
			m.notifierDegraded = true
			m.mu.Unlock()
			if firstFailure && m.eventBus != nil {
				m.eventBus.Publish(events.NewEvent("", action.Provider, action.Profile, events.EventQuotaMonitorDegraded, "native notifications unavailable", map[string]any{"reason": err.Error()}))
			}
		} else {
			m.mu.Lock()
			m.notifierDegraded = false
			m.mu.Unlock()
		}
	}

	if m.eventBus != nil {
		eventType := events.EventQuotaLow
		if action.Kind == string(events.EventQuotaExhausted) {
			eventType = events.EventQuotaExhausted
		}
		data := map[string]any{
			"provider":          action.Provider,
			"profile":           action.Profile,
			"display_name":      action.DisplayName,
			"remaining_percent": action.RemainingPercent,
			"reset_desc":        action.ResetDesc,
			"title":             action.Title,
			"group":             action.Group,
			"window":            action.Window,
			"data_status":       action.DataStatus,
			"data_age":          action.DataAge,
		}
		if action.AccountScope.Verifiable() {
			data["account_scope"] = action.AccountScope
		}
		if action.RecommendedProvider != "" {
			data["recommended_provider"] = action.RecommendedProvider
			data["recommended_profile"] = action.RecommendedProfile
			data["recommended_display_name"] = action.RecommendedDisplayName
			data["recommended_quota_percent"] = action.RecommendedQuotaPercent
		}
		if action.AffectedRuntimeID != "" {
			data["affected_runtime_id"] = action.AffectedRuntimeID
		}

		event := events.NewEvent(
			action.AffectedRuntimeID, // attaches runtimeID if an active runtime is affected
			action.Provider,
			action.Profile,
			eventType,
			action.Body,
			data,
		)
		m.eventBus.Publish(event.WithAccountScope(action.AccountScope))
	}
}

func findBestAlternative(source ProviderAccount, pool []ProviderAccount) *ResourceCandidate {
	candidates := make([]ProviderAccount, 0, len(pool))
	for _, a := range pool {
		if strings.EqualFold(a.Provider, source.Provider) && strings.EqualFold(a.Profile, source.Profile) {
			continue
		}
		if a.RateLimited {
			continue
		}
		if a.QuotaTotal > 0 && a.QuotaRemaining <= 0 {
			continue
		}
		candidates = append(candidates, a)
	}
	if len(candidates) == 0 {
		return nil
	}
	rec := RecommendResources(candidates, TaskRequirements{TaskKind: "coding"}, PolicyBalanced)
	return rec.Recommended
}

func findActiveRuntime(provider, profile string, scope model.AccountScope) string {
	reg := registry.DefaultRegistry()
	if reg == nil {
		return ""
	}
	sessions := reg.List()
	var latestID string
	var latestTime time.Time
	for _, s := range sessions {
		if strings.EqualFold(s.ProviderID, provider) && strings.EqualFold(s.ProfileID, profile) {
			if scope.Verifiable() && s.AccountScope != scope {
				continue
			}
			if s.State == registry.StateRunning || s.State == registry.StateWaiting || s.State == registry.StateStarting {
				if s.StartedAt.After(latestTime) {
					latestTime = s.StartedAt
					latestID = s.RuntimeID
				}
			}
		}
	}
	return latestID
}

func activeRuntimeIDs(sessions []registry.RuntimeSession, provider, profile string, scope model.AccountScope) []string {
	var ids []string
	for _, session := range sessions {
		if !strings.EqualFold(session.ProviderID, provider) || !strings.EqualFold(session.ProfileID, profile) {
			continue
		}
		if scope.Verifiable() && session.AccountScope != scope {
			continue
		}
		switch session.State {
		case registry.StateRunning, registry.StateWaiting, registry.StateStarting, registry.StateDetached:
			ids = append(ids, session.RuntimeID)
		}
	}
	return ids
}
