package nexus

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/memoryrecovery"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	MemoryScopeInstall = "INSTALL"
	MemoryScopeProject = "PROJECT"

	MemorySourceComposer    = "composer"
	MemorySourceDestination = "destination"
	MemorySourceExplicit    = "explicit"
)

// pendingMemoryPrefix marks internal two-observation promotion state in the
// project memories table. Such rows are never durable memories.
const pendingMemoryPrefix = "pending."

// Habit keys that may be promoted to durable memory. Feature-scoped fields
// (acceptance for this ticket, in-scope list) must never become INSTALL habits.
var habitMemoryKeys = map[string]bool{
	"quality.verification":    true,
	"quality.testing":         true,
	"environment.stack":       true,
	"execution.autonomy":      true,
	"composer.preferred_dest": true,
	"composer.prompt_locale":  true,
	"verification":            true,
	"testing":                 true,
}

var secretLike = regexp.MustCompile(`(?i)(api[_-]?key|token|password|secret|credential|bearer\s+[a-z0-9._-]+|/home/[^/\s]+/\.ssh)`)

// MergedIntelligenceMemory is the transport-facing memory row.
type MergedIntelligenceMemory struct {
	ID        string `json:"id"`
	Scope     string `json:"scope"`
	ProjectID string `json:"project_id,omitempty"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	Source    string `json:"source,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type MemoryRecallRequest struct {
	ProjectID string   `json:"project_id,omitempty"`
	Keys      []string `json:"keys,omitempty"`
	Query     string   `json:"query,omitempty"`
	Limit     int      `json:"limit,omitempty"`
}

type RecalledIntelligenceMemory struct {
	Memory MergedIntelligenceMemory `json:"memory"`
	Score  int                      `json:"score"`
	Reason string                   `json:"reason"`
}

type MemoryRecallResult struct {
	ProjectID string                       `json:"project_id,omitempty"`
	Query     string                       `json:"query,omitempty"`
	Limit     int                          `json:"limit"`
	Items     []RecalledIntelligenceMemory `json:"items"`
}

type MemoryConflict struct {
	Key          string `json:"key"`
	InstallValue string `json:"install_value,omitempty"`
	ProjectValue string `json:"project_value,omitempty"`
	Effective    string `json:"effective"`
}

type MemoryReflection struct {
	Mode        string                       `json:"mode"`
	ProjectID   string                       `json:"project_id,omitempty"`
	GeneratedAt time.Time                    `json:"generated_at"`
	Effective   []RecalledIntelligenceMemory `json:"effective"`
	Conflicts   []MemoryConflict             `json:"conflicts,omitempty"`
	Summary     []string                     `json:"summary"`
}

// ListIntelligenceMemories returns install + project memories for Settings/Composer chips.
func (n *Nexus) ListIntelligenceMemories(ctx context.Context, projectID string) ([]MergedIntelligenceMemory, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := []MergedIntelligenceMemory{}
	cfg, err := coreconfig.LoadConfig()
	if err != nil {
		return nil, err
	}
	for _, m := range cfg.IntelligenceMemories {
		out = append(out, MergedIntelligenceMemory{
			ID: m.ID, Scope: MemoryScopeInstall, Key: m.Key, Value: m.Value,
			Source: m.Source, UpdatedAt: m.UpdatedAt,
		})
	}
	if strings.TrimSpace(projectID) == "" {
		return out, nil
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	projectRows, err := st.ListIntelligenceMemories(projectID)
	if err != nil {
		return nil, err
	}
	for _, m := range projectRows {
		// Pending promotion markers are internal two-observation state,
		// not durable memories: keep them out of chips and facts.
		if strings.HasPrefix(m.Key, pendingMemoryPrefix) {
			continue
		}
		out = append(out, MergedIntelligenceMemory{
			ID: m.ID, Scope: MemoryScopeProject, ProjectID: m.ProjectID,
			Key: m.Key, Value: m.Value, Source: m.Source,
			UpdatedAt: m.UpdatedAt.Format(time.RFC3339Nano),
		})
	}
	return out, nil
}

// decidingMemories are the local memories that may inform a prompt or a plan.
// After the move to Maestro there are none: Nexus is not a second memory, and
// what stayed here is only listed as history.
func (n *Nexus) decidingMemories(ctx context.Context, projectID string) ([]MergedIntelligenceMemory, error) {
	dataDir, err := coreconfig.DataDir()
	if err != nil {
		return nil, err
	}
	migrated, err := memoryrecovery.LegacyMemoryWritesDisabled(dataDir)
	if err != nil {
		return nil, err
	}
	if migrated {
		return nil, nil
	}
	return n.ListIntelligenceMemories(ctx, projectID)
}

// ensureLegacyMemoryWritesAllowed fails closed once the Maestro canonical
// memory migration latched the fail-closed gate. It covers the INSTALL
// config.json path; the PROJECT SQLite path is gated inside the store.
func ensureLegacyMemoryWritesAllowed() error {
	dataDir, err := coreconfig.DataDir()
	if err != nil {
		return err
	}
	disabled, err := memoryrecovery.LegacyMemoryWritesDisabled(dataDir)
	if err != nil {
		return err
	}
	if disabled {
		return memoryrecovery.ErrLegacyMemoryWritesDisabled
	}
	return nil
}

// UpsertIntelligenceMemory writes a habit memory. Scope INSTALL goes to config.json;
// PROJECT goes to the project SQLite store.
func (n *Nexus) UpsertIntelligenceMemory(ctx context.Context, scope, projectID, key, value, source string) (*MergedIntelligenceMemory, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := ensureLegacyMemoryWritesAllowed(); err != nil {
		return nil, err
	}
	key = normalizeMemoryKey(key)
	value = strings.TrimSpace(value)
	if key == "" || value == "" {
		return nil, fmt.Errorf("memory key and value are required")
	}
	if !IsHabitMemoryKey(key) {
		return nil, fmt.Errorf("memory key %q is not a promotable habit", key)
	}
	if LooksLikeSecret(value) {
		return nil, fmt.Errorf("refusing to store secret-like memory value")
	}
	if source == "" {
		source = MemorySourceExplicit
	}
	switch strings.ToUpper(scope) {
	case MemoryScopeInstall, "":
		return n.upsertInstallMemory(key, value, source)
	case MemoryScopeProject:
		if projectID == "" {
			return nil, fmt.Errorf("project_id is required for PROJECT memories")
		}
		return n.upsertProjectMemory(projectID, key, value, source)
	default:
		return nil, fmt.Errorf("unknown memory scope %q", scope)
	}
}

// DeleteIntelligenceMemory removes one memory by scope + id.
func (n *Nexus) DeleteIntelligenceMemory(ctx context.Context, scope, projectID, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ensureLegacyMemoryWritesAllowed(); err != nil {
		return err
	}
	switch strings.ToUpper(scope) {
	case MemoryScopeInstall, "":
		cfg, err := coreconfig.LoadConfig()
		if err != nil {
			return err
		}
		next := make([]coreconfig.IntelligenceMemory, 0, len(cfg.IntelligenceMemories))
		found := false
		for _, m := range cfg.IntelligenceMemories {
			if m.ID == id {
				found = true
				continue
			}
			next = append(next, m)
		}
		if !found {
			return fmt.Errorf("memory not found")
		}
		cfg.IntelligenceMemories = next
		return coreconfig.SaveConfig(cfg)
	case MemoryScopeProject:
		st, err := n.OpenProject()
		if err != nil {
			return err
		}
		return st.DeleteIntelligenceMemory(projectID, id)
	default:
		return fmt.Errorf("unknown memory scope %q", scope)
	}
}

// RecallIntelligenceMemories performs a bounded deterministic recall over the
// existing INSTALL/PROJECT memory stores. It never invokes a model and never
// persists new memory. PROJECT rows receive higher precedence than INSTALL.
func (n *Nexus) RecallIntelligenceMemories(ctx context.Context, req MemoryRecallRequest) (MemoryRecallResult, error) {
	if err := ctx.Err(); err != nil {
		return MemoryRecallResult{}, err
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}
	rows, err := n.decidingMemories(ctx, strings.TrimSpace(req.ProjectID))
	if err != nil {
		return MemoryRecallResult{}, err
	}
	wanted := map[string]struct{}{}
	for _, key := range req.Keys {
		key = normalizeMemoryKey(key)
		if key != "" {
			wanted[key] = struct{}{}
		}
	}
	query := strings.ToLower(strings.TrimSpace(req.Query))
	tokens := strings.Fields(query)
	items := make([]RecalledIntelligenceMemory, 0, len(rows))
	for _, row := range rows {
		key := normalizeMemoryKey(row.Key)
		if len(wanted) > 0 {
			if _, ok := wanted[key]; !ok {
				continue
			}
		}
		score := 0
		reasons := []string{}
		if row.Scope == MemoryScopeProject {
			score += 20
			reasons = append(reasons, "PROJECT scope overrides INSTALL")
		}
		if _, ok := wanted[key]; ok {
			score += 100
			reasons = append(reasons, "explicit key match")
		}
		matchedQuery := len(tokens) == 0
		hayKey := strings.ToLower(row.Key)
		hayValue := strings.ToLower(row.Value)
		haySource := strings.ToLower(row.Source)
		for _, token := range tokens {
			if strings.Contains(hayKey, token) {
				score += 15
				matchedQuery = true
			} else if strings.Contains(hayValue, token) {
				score += 5
				matchedQuery = true
			} else if strings.Contains(haySource, token) {
				score += 2
				matchedQuery = true
			}
		}
		if !matchedQuery {
			continue
		}
		if len(reasons) == 0 {
			reasons = append(reasons, "bounded deterministic recall")
		} else if len(tokens) > 0 {
			reasons = append(reasons, "query match")
		}
		items = append(items, RecalledIntelligenceMemory{
			Memory: row,
			Score:  score,
			Reason: strings.Join(reasons, "; "),
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		if items[i].Memory.Key != items[j].Memory.Key {
			return items[i].Memory.Key < items[j].Memory.Key
		}
		return items[i].Memory.Scope == MemoryScopeProject && items[j].Memory.Scope != MemoryScopeProject
	})
	if len(items) > limit {
		items = items[:limit]
	}
	return MemoryRecallResult{
		ProjectID: strings.TrimSpace(req.ProjectID),
		Query:     strings.TrimSpace(req.Query),
		Limit:     limit,
		Items:     items,
	}, nil
}

// ReflectIntelligenceMemories is an explicit, read-only reflection over recalled
// facts. The 1.0 implementation is deterministic by design: no hidden LLM cost,
// no automatic writes and no new memory engine. Project scope wins conflicts.
func (n *Nexus) ReflectIntelligenceMemories(ctx context.Context, req MemoryRecallRequest) (MemoryReflection, error) {
	recallReq := req
	if recallReq.Limit <= 0 || recallReq.Limit > 20 {
		recallReq.Limit = 20
	}
	recall, err := n.RecallIntelligenceMemories(ctx, recallReq)
	if err != nil {
		return MemoryReflection{}, err
	}
	byKey := map[string][]RecalledIntelligenceMemory{}
	for _, item := range recall.Items {
		byKey[item.Memory.Key] = append(byKey[item.Memory.Key], item)
	}
	keys := make([]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	reflection := MemoryReflection{
		Mode:        "DETERMINISTIC",
		ProjectID:   recall.ProjectID,
		GeneratedAt: time.Now().UTC(),
		Effective:   []RecalledIntelligenceMemory{},
		Summary:     []string{},
	}
	for _, key := range keys {
		items := byKey[key]
		effective := items[0]
		for _, item := range items {
			if item.Memory.Scope == MemoryScopeProject {
				effective = item
				break
			}
		}
		reflection.Effective = append(reflection.Effective, effective)
		reflection.Summary = append(reflection.Summary, fmt.Sprintf(
			"%s=%s (%s)", effective.Memory.Key, effective.Memory.Value, effective.Memory.Scope,
		))
		var installValue, projectValue string
		for _, item := range items {
			switch item.Memory.Scope {
			case MemoryScopeInstall:
				installValue = item.Memory.Value
			case MemoryScopeProject:
				projectValue = item.Memory.Value
			}
		}
		if installValue != "" && projectValue != "" && installValue != projectValue {
			reflection.Conflicts = append(reflection.Conflicts, MemoryConflict{
				Key:          key,
				InstallValue: installValue,
				ProjectValue: projectValue,
				Effective:    MemoryScopeProject,
			})
		}
	}
	return reflection, nil
}

// MemoryFactsMap flattens install+project memories for Intelligence contextData
// and StructuredFacts. Project wins over install on the same key.
func (n *Nexus) MemoryFactsMap(ctx context.Context, projectID string) (map[string]string, error) {
	rows, err := n.decidingMemories(ctx, projectID)
	if err != nil {
		return nil, err
	}
	facts := map[string]string{}
	for _, m := range rows {
		if m.Scope == MemoryScopeInstall {
			facts["memory.install."+m.Key] = m.Value
			if _, exists := facts[m.Key]; !exists {
				facts[m.Key] = m.Value
			}
		}
	}
	for _, m := range rows {
		if m.Scope == MemoryScopeProject {
			facts["memory.project."+m.Key] = m.Value
			facts[m.Key] = m.Value
		}
	}
	return facts, nil
}

// PromoteHabitMemory records a habit answer. After two identical values (or
// when forced), the memory becomes durable. Feature-scoped keys are ignored.
func (n *Nexus) PromoteHabitMemory(ctx context.Context, projectID, key, value, source string, force bool) error {
	key = normalizeMemoryKey(key)
	value = strings.TrimSpace(value)
	if !IsHabitMemoryKey(key) || value == "" || LooksLikeSecret(value) {
		return nil
	}
	if source == "" {
		source = MemorySourceComposer
	}
	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	existing, err := st.GetIntelligenceMemoryByKey(projectID, key)
	if err == nil && existing != nil {
		if existing.Value == value || force {
			_, err := n.UpsertIntelligenceMemory(ctx, MemoryScopeProject, projectID, key, value, source)
			return err
		}
	}
	// First observation: store as project memory immediately when forced, else
	// store a pending marker so the second identical answer promotes.
	pendingKey := pendingMemoryPrefix + key
	pending, _ := st.GetIntelligenceMemoryByKey(projectID, pendingKey)
	if force {
		_, err := n.UpsertIntelligenceMemory(ctx, MemoryScopeProject, projectID, key, value, source)
		_ = st.DeleteIntelligenceMemoryByKey(projectID, pendingKey)
		return err
	}
	if pending != nil && pending.Value == value {
		_, err := n.UpsertIntelligenceMemory(ctx, MemoryScopeProject, projectID, key, value, source)
		_ = st.DeleteIntelligenceMemoryByKey(projectID, pendingKey)
		return err
	}
	_, err = st.UpsertIntelligenceMemory(store.IntelligenceMemory{
		ProjectID: projectID, Key: pendingKey, Value: value, Source: source,
	})
	return err
}

func (n *Nexus) upsertInstallMemory(key, value, source string) (*MergedIntelligenceMemory, error) {
	cfg, err := coreconfig.LoadConfig()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	id := ""
	next := make([]coreconfig.IntelligenceMemory, 0, len(cfg.IntelligenceMemories)+1)
	replaced := false
	for _, m := range cfg.IntelligenceMemories {
		if m.Key == key {
			m.Value = value
			m.Source = source
			m.UpdatedAt = now
			if m.ID == "" {
				m.ID = "imem_" + ids.NewRuntimeID()
			}
			id = m.ID
			next = append(next, m)
			replaced = true
			continue
		}
		next = append(next, m)
	}
	if !replaced {
		id = "imem_" + ids.NewRuntimeID()
		next = append(next, coreconfig.IntelligenceMemory{
			ID: id, Key: key, Value: value, Source: source, UpdatedAt: now,
		})
	}
	cfg.IntelligenceMemories = next
	if err := coreconfig.SaveConfig(cfg); err != nil {
		return nil, err
	}
	return &MergedIntelligenceMemory{
		ID: id, Scope: MemoryScopeInstall, Key: key, Value: value, Source: source, UpdatedAt: now,
	}, nil
}

func (n *Nexus) upsertProjectMemory(projectID, key, value, source string) (*MergedIntelligenceMemory, error) {
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	row, err := st.UpsertIntelligenceMemory(store.IntelligenceMemory{
		ProjectID: projectID, Key: key, Value: value, Source: source,
	})
	if err != nil {
		return nil, err
	}
	return &MergedIntelligenceMemory{
		ID: row.ID, Scope: MemoryScopeProject, ProjectID: row.ProjectID,
		Key: row.Key, Value: row.Value, Source: row.Source,
		UpdatedAt: row.UpdatedAt.Format(time.RFC3339Nano),
	}, nil
}

func IsHabitMemoryKey(key string) bool {
	key = normalizeMemoryKey(key)
	if habitMemoryKeys[key] {
		return true
	}
	// Allow nested habit prefixes used by brief fields.
	for allowed := range habitMemoryKeys {
		if strings.HasPrefix(key, allowed+".") || strings.HasSuffix(key, "."+allowed) {
			return true
		}
	}
	return false
}

func LooksLikeSecret(value string) bool {
	return secretLike.MatchString(value)
}

func normalizeMemoryKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}

// ApplyMemoriesToBrief marks habit fields covered by memory as inferred so the
// Composer refinery does not re-ask them. It reuses MemoryFactsMap/LivingBrief
// and never overwrites the current request: when the brief already carries a
// value for a habit field (user goal/turn), memory does not append a second
// competing value — the current request wins the conflict.
func ApplyMemoriesToBrief(brief *LivingBrief, facts map[string]string) {
	if brief == nil || len(facts) == 0 {
		return
	}
	if v := firstMemoryValue(facts, "quality.verification", "verification"); v != "" {
		if len(brief.Quality.Verification) == 0 {
			brief.Quality.Verification = appendUnique(brief.Quality.Verification, v)
		}
	}
	if v := firstMemoryValue(facts, "quality.testing", "testing"); v != "" {
		if len(brief.Quality.Testing) == 0 {
			brief.Quality.Testing = appendUnique(brief.Quality.Testing, v)
		}
	}
	if v := firstMemoryValue(facts, "environment.stack"); v != "" {
		if len(brief.Environment.Stack) == 0 {
			brief.Environment.Stack = appendUnique(brief.Environment.Stack, v)
		}
	}
	if v := firstMemoryValue(facts, "execution.autonomy"); v != "" {
		brief.Execution.Autonomy = firstNonEmpty(brief.Execution.Autonomy, v)
	}
}

// MarkMemoryCoveredUnknowns tags unknowns whose valid preference already
// exists in durable memory so Composer does not repeat the question. It must
// run after refreshComposerBrief. Resolved user answers are preserved: only
// OPEN/INFERRED unknowns whose brief value equals the memory value are marked
// INFERRED with Source MEMORY. When the current request already supplied a
// different value, ApplyMemoriesToBrief skipped memory, the brief value differs
// from memory, and this function leaves the USER answer untouched.
func MarkMemoryCoveredUnknowns(brief *LivingBrief, facts map[string]string) {
	if brief == nil || len(facts) == 0 || len(brief.Unknowns) == 0 {
		return
	}
	memoryForField := map[string]string{
		"quality.verification": firstMemoryValue(facts, "quality.verification", "verification"),
		"quality.testing":      firstMemoryValue(facts, "quality.testing", "testing"),
		"environment.stack":    firstMemoryValue(facts, "environment.stack"),
	}
	for i := range brief.Unknowns {
		u := &brief.Unknowns[i]
		// Answered/Confirmed/Dismissed unknowns fall through to the equality
		// check below on purpose: an explicit conflicting USER answer never
		// matches memory and is skipped, while a memory-coincidence still
		// gets MEMORY provenance. Never overwrite a conflicting value here.
		memVal := memoryForField[u.Field]
		if memVal == "" {
			continue
		}
		summary, _, _ := evaluateBriefField(*brief, u.Field)
		if summary == "" || summary != memVal {
			// Current request wins the conflict: brief carries a different
			// (user) value, so do not retag as MEMORY.
			continue
		}
		if u.Status == PromptUnknownAnswered || u.Status == PromptUnknownConfirmed || u.Status == PromptUnknownDismissed {
			// Value matches memory exactly: retag provenance to MEMORY without
			// reopening the question.
			if u.Source == "USER" && u.Answer != "" && u.Answer != memVal {
				continue
			}
		}
		u.Status = PromptUnknownInferred
		u.Answer = ""
		u.InferredValue = memVal
		u.Confidence = "HIGH"
		u.Source = "MEMORY"
	}
}

func firstMemoryValue(facts map[string]string, keys ...string) string {
	for _, key := range keys {
		if v := strings.TrimSpace(facts[key]); v != "" {
			return v
		}
		if v := strings.TrimSpace(facts["memory.project."+key]); v != "" {
			return v
		}
		if v := strings.TrimSpace(facts["memory.install."+key]); v != "" {
			return v
		}
	}
	return ""
}
