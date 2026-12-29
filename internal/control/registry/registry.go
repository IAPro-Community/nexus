package registry

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// Registry manages in-memory and persistent state of AI Control runtimes.
type Registry struct {
	mu           sync.RWMutex
	filePath     string
	sessions     map[string]RuntimeSession
	lastModified time.Time
	lastSize     int64
	lastDigest   [sha256.Size]byte
}

var (
	singletonMu     sync.RWMutex
	defaultRegistry *Registry
	regOnce         sync.Once
)

// DefaultRegistry returns the singleton registry instance.
func DefaultRegistry() *Registry {
	singletonMu.RLock()
	reg := defaultRegistry
	singletonMu.RUnlock()
	if reg != nil {
		return reg
	}

	singletonMu.Lock()
	defer singletonMu.Unlock()

	if defaultRegistry == nil {
		regOnce.Do(func() {
			dataDir, err := config.DataDir()
			if err != nil {
				dataDir = filepath.Join(os.TempDir(), "ai-control")
			}
			path := filepath.Join(dataDir, "runtimes.json")
			defaultRegistry = NewRegistry(path)
		})
	}
	return defaultRegistry
}

// ResetDefaultRegistryForTest resets the singleton registry for isolated testing.
func ResetDefaultRegistryForTest() {
	singletonMu.Lock()
	defer singletonMu.Unlock()
	regOnce = sync.Once{}
	defaultRegistry = nil
}

// NewRegistry initializes a Registry storing state at the given file path.
func NewRegistry(filePath string) *Registry {
	r := &Registry{
		filePath: filePath,
		sessions: make(map[string]RuntimeSession),
	}
	_ = r.load()
	return r
}

func loadFromDisk(filePath string) (map[string]RuntimeSession, error) {
	sessions := make(map[string]RuntimeSession)
	if filePath == "" {
		return sessions, nil
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return sessions, nil
		}
		return nil, err
	}
	var list []RuntimeSession
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	for _, s := range list {
		sessions[s.RuntimeID] = s
	}
	return sessions, nil
}

func (r *Registry) load() error {
	if r.filePath == "" {
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(r.filePath), 0700)
	unlock, err := acquireFileLock(r.filePath)
	if err != nil {
		return err
	}
	defer unlock()

	m, err := loadFromDisk(r.filePath)
	if err != nil {
		return err
	}
	r.sessions = m
	if fi, err := os.Stat(r.filePath); err == nil {
		r.lastModified = fi.ModTime()
		r.lastSize = fi.Size()
	}
	if digest, err := registryFileDigest(r.filePath); err == nil {
		r.lastDigest = digest
	}
	return nil
}

func (r *Registry) syncIfNeededLocked() {
	if r.filePath == "" {
		return
	}
	fi, err := os.Stat(r.filePath)
	if err != nil {
		return
	}
	digest, err := registryFileDigest(r.filePath)
	if err != nil {
		return
	}
	if fi.ModTime().After(r.lastModified) || fi.Size() != r.lastSize || digest != r.lastDigest {
		_ = r.load()
	}
}

func registryFileDigest(filePath string) ([sha256.Size]byte, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(data), nil
}

func (r *Registry) saveLocked(mutators ...func(map[string]RuntimeSession)) error {
	if r.filePath == "" {
		if len(mutators) > 0 {
			for _, fn := range mutators {
				if fn != nil {
					fn(r.sessions)
				}
			}
		}
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(r.filePath), 0700)

	unlock, err := acquireFileLock(r.filePath)
	if err != nil {
		return err
	}
	defer unlock()

	// 1. Under cross-process flock, reload runtimes.json from disk into fresh map
	freshMap, err := loadFromDisk(r.filePath)
	if err != nil {
		return fmt.Errorf("failed to reload runtimes from disk: %w", err)
	}

	// 2. Merge/apply the mutation onto that fresh map
	if len(mutators) > 0 {
		for _, fn := range mutators {
			if fn != nil {
				fn(freshMap)
			}
		}
	} else {
		for k, v := range r.sessions {
			freshMap[k] = v
		}
	}

	// 3. Write updated state atomically
	list := make([]RuntimeSession, 0, len(freshMap))
	for _, s := range freshMap {
		// Launch-only metadata must never be persisted: Env may contain
		// API keys/tokens from the parent environment and Args may embed
		// prompts or session IDs. The in-memory map keeps them; disk gets none.
		p := s
		p.Env = nil
		p.Args = nil
		p.Binary = ""
		list = append(list, p)
	}

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}

	tmp := fmt.Sprintf("%s.tmp.%d", r.filePath, time.Now().UnixNano())
	if err := os.WriteFile(tmp, append(data, '\n'), 0600); err != nil {
		return err
	}

	if err := os.Rename(tmp, r.filePath); err != nil {
		// A failed rename must not leave a snapshot fragment behind; leftovers
		// otherwise accumulate as runtimes.json.tmp.* on repeated failures.
		_ = os.Remove(tmp)
		return err
	}
	// Opportunistic cleanup of temp files orphaned by an interrupted writer
	// (crash between WriteFile and Rename). Still under the cross-process
	// flock, so no live writer can own an old temp file.
	pruneLeakedRegistryTemps(r.filePath)

	// 4. Update in-memory cache and timestamp
	r.sessions = freshMap
	if fi, err := os.Stat(r.filePath); err == nil {
		r.lastModified = fi.ModTime()
		r.lastSize = fi.Size()
	}
	if digest, err := registryFileDigest(r.filePath); err == nil {
		r.lastDigest = digest
	}
	return nil
}

// Register adds or updates a runtime session.
func (r *Registry) Register(s RuntimeSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if s.RuntimeID == "" {
		return errors.New("runtime ID cannot be empty")
	}
	s = cloneRuntimeSession(s)
	now := time.Now()
	if s.StartedAt.IsZero() {
		s.StartedAt = now
	}
	s.UpdatedAt = now

	return r.saveLocked(func(fresh map[string]RuntimeSession) {
		fresh[s.RuntimeID] = s
	})
}

// Get retrieves a runtime session by ID.
func (r *Registry) Get(runtimeID string) (RuntimeSession, bool) {
	r.mu.Lock()
	r.syncIfNeededLocked()
	defer r.mu.Unlock()

	s, ok := r.sessions[runtimeID]
	return cloneRuntimeSession(s), ok
}

// UpdateState updates the lifecycle state of a runtime.
func (r *Registry) UpdateState(runtimeID string, state RuntimeState) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.State = state
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// RecoverStaleLiveRuntime restores a STALE row to the operational state
// reported by its live SessionHost after the caller verified the host's
// process identity over IPC. It only applies when the row is still STALE and
// still carries the exact recorded process identity, so a concurrent
// transition or replacement generation is never overwritten.
func (r *Registry) RecoverStaleLiveRuntime(runtimeID string, expected RuntimeSession, state RuntimeState) (bool, error) {
	if !state.IsActive() {
		return false, fmt.Errorf("runtime state %s is not active", state)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	recovered := false
	notFound := false
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		if s.State != StateStale ||
			s.PID != expected.PID ||
			s.ProviderGeneration != expected.ProviderGeneration ||
			s.HostPID != expected.HostPID ||
			s.HostGeneration != expected.HostGeneration {
			return
		}
		s.State = state
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
		recovered = true
	})
	if err != nil {
		return false, err
	}
	if notFound {
		return false, fmt.Errorf("runtime %q not found", runtimeID)
	}
	return recovered, nil
}

// MarkStaleIfProcessIdentity marks an active row STALE only while it still
// carries the exact recorded process identity. A concurrent replacement or
// transition is never overwritten, and terminal states are left untouched.
func (r *Registry) MarkStaleIfProcessIdentity(runtimeID string, expected RuntimeSession) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	marked := false
	notFound := false
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		if !s.IsActive() ||
			s.PID != expected.PID ||
			s.ProviderGeneration != expected.ProviderGeneration ||
			s.HostPID != expected.HostPID ||
			s.HostGeneration != expected.HostGeneration {
			return
		}
		s.State = StateStale
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
		marked = true
	})
	if err != nil {
		return false, err
	}
	if notFound {
		return false, fmt.Errorf("runtime %q not found", runtimeID)
	}
	return marked, nil
}

// TransitionState applies the runtime lifecycle contract. UpdateState remains
// available for backward-compatible administrative reconciliation, while new
// application paths should use this method to reject invalid jumps.
func (r *Registry) TransitionState(runtimeID string, state RuntimeState) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var transitionErr error
	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		if !CanTransition(s.State, state) {
			transitionErr = fmt.Errorf("invalid runtime state transition %s -> %s", s.State, state)
			return
		}
		s.State = state
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if transitionErr != nil {
		return transitionErr
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// UpdateStartupStage records the observable startup stage without changing
// the backward-compatible operational RuntimeState field.
func (r *Registry) UpdateStartupStage(runtimeID string, stage StartupStage, fault StartupFault) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.StartupStage = stage
		s.StageChangedAt = time.Now()
		s.LastFault = fault
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// UpdateProviderSessionID updates the underlying provider session ID.
func (r *Registry) UpdateProviderSessionID(runtimeID, providerSessionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.ProviderSessionID = providerSessionID
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// UpdateProviderSessionBinding records the provider session id together with
// how it was learned. A session id reported by the provider protocol is
// confirmed; one reconstructed by scanning the provider's files is inferred
// and must never authorize an unattended account switch.
func (r *Registry) UpdateProviderSessionBinding(runtimeID, providerSessionID, discoveredVia, confidence string) error {
	confidence = strings.ToLower(strings.TrimSpace(confidence))
	if confidence != "confirmed" && confidence != "inferred" {
		return fmt.Errorf("unsupported session binding confidence %q", confidence)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.ProviderSessionID = providerSessionID
		labels := make(map[string]string, len(s.Labels)+2)
		for key, value := range s.Labels {
			labels[key] = value
		}
		labels["nexus.session_binding"] = confidence
		if via := strings.TrimSpace(discoveredVia); via != "" {
			labels["nexus.session_binding_source"] = via
		}
		s.Labels = labels
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// LabelInputDraft marks a runtime whose user typed text and has not sent it.
const LabelInputDraft = "nexus.input_draft"

// SetLabel atomically changes one label of a persisted runtime row.
func (r *Registry) SetLabel(runtimeID, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		labels := make(map[string]string, len(s.Labels)+1)
		for name, current := range s.Labels {
			labels[name] = current
		}
		labels[key] = value
		s.Labels = labels
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// UpdateAccountScope stamps the account generation of a runtime row after the
// admitting process resolved it under the admission lock. It is an atomic
// mutation of the persisted row: re-registering a whole session snapshot could
// replace concurrent updates written by the SessionHost.
func (r *Registry) UpdateAccountScope(runtimeID string, scope model.AccountScope) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.AccountScope = scope
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// UpdateInteractiveLeadBinding persists the project and Lead Agent identity
// after a supervised runtime has completed its provider handshake. Keeping
// this as an atomic registry mutation avoids mutating a detached RuntimeSession
// pointer that is no longer the registry's authoritative value.
func (r *Registry) UpdateInteractiveLeadBinding(runtimeID, agentID, projectID, projectName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.AgentID = agentID
		s.ProjectID = projectID
		s.ProjectName = projectName
		labels := make(map[string]string, len(s.Labels)+1)
		for key, value := range s.Labels {
			labels[key] = value
		}
		labels["nexus.interactive_lead"] = fmt.Sprintf("%t", strings.TrimSpace(agentID) != "")
		if strings.TrimSpace(projectID) != "" {
			labels[LabelScope] = ScopeProject
		}
		s.Labels = labels
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// UpdateTitle updates the human-friendly title of a runtime session.
func (r *Registry) UpdateTitle(runtimeID, title string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		s.Title = title
		s.DynamicTitle = title
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}

// AttentionUpdate carries fail-closed attention metadata for a runtime.
type AttentionUpdate struct {
	State         RuntimeState
	Reason        string
	Context       string
	PromptKind    string
	Kind          string
	Fingerprint   string
	Source        string
	InteractionID string
	Options       []AttentionOption
	Generation    string // exact decimal HostGeneration:ProviderGeneration of the producing host
	ProjectID     string
	ProjectName   string
	TaskSummary   string
	DynamicTitle  string
}

// UpdateAttention updates the attention metadata and dynamic title of a runtime session.
func (r *Registry) UpdateAttention(runtimeID string, state RuntimeState, reason, context, projectName, taskSummary, dynamicTitle string) error {
	return r.UpdateAttentionMeta(runtimeID, AttentionUpdate{
		State:        state,
		Reason:       reason,
		Context:      context,
		ProjectName:  projectName,
		TaskSummary:  taskSummary,
		DynamicTitle: dynamicTitle,
	})
}

// UpdateAttentionMeta updates attention metadata including prompt kind and fingerprint.
func (r *Registry) UpdateAttentionMeta(runtimeID string, update AttentionUpdate) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var notFound, staleGeneration bool
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			notFound = true
			return
		}
		// A delayed callback from a prior SessionHost must never mutate a
		// re-registered runtime with the same identifier.
		if update.Generation != "" &&
			update.Generation != fmt.Sprintf("%d:%d", s.HostGeneration, s.ProviderGeneration) {
			staleGeneration = true
			return
		}
		// A late PTY chunk/OSC event must not resurrect a terminal runtime.
		// The owning host may still finalize STOPPING with STOPPED or FAILED.
		if s.State == StateStopping || s.State == StateStopped ||
			s.State == StateFailed || s.State == StateStale {
			if update.State != StateStopped && update.State != StateFailed {
				return
			}
		}
		previousKind := s.AttentionKind
		if update.State != "" {
			s.State = update.State
		}
		s.AttentionReason = update.Reason
		s.AttentionContext = update.Context
		s.PromptKind = update.PromptKind
		s.AttentionKind = update.Kind
		// A new actionable episode receives a new durable revision even if the
		// provider repeats identical text. Polls of the same episode do not.
		if update.Kind == "needs_user" && update.Fingerprint != "" &&
			(previousKind != "needs_user" || s.AttentionFingerprint != update.Fingerprint ||
				s.AttentionInteractionID != update.InteractionID) {
			s.AttentionRevision++
		}
		s.AttentionFingerprint = update.Fingerprint
		s.AttentionSource = update.Source
		s.AttentionInteractionID = update.InteractionID
		s.AttentionOptions = append([]AttentionOption(nil), update.Options...)
		if update.ProjectID != "" {
			s.ProjectID = update.ProjectID
		}
		if update.ProjectName != "" {
			s.ProjectName = update.ProjectName
		}
		if update.TaskSummary != "" {
			s.LastTaskSummary = update.TaskSummary
		}
		if update.DynamicTitle != "" {
			s.DynamicTitle = update.DynamicTitle
			s.Title = update.DynamicTitle
		}
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if notFound {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	if staleGeneration {
		return fmt.Errorf("%w: runtime generation changed", ErrAttentionConflict)
	}
	return nil
}

// List returns all registered runtime sessions.
func (r *Registry) List() []RuntimeSession {
	r.mu.Lock()
	r.syncIfNeededLocked()
	defer r.mu.Unlock()

	result := make([]RuntimeSession, 0, len(r.sessions))
	for _, s := range r.sessions {
		result = append(result, cloneRuntimeSession(s))
	}
	return result
}

// SessionLoad counts live sessions per "provider:profile".
func (r *Registry) SessionLoad() map[string]int {
	load := map[string]int{}
	for _, s := range r.ListActive() {
		// A row that is still starting has no process yet but is already a
		// launch on that account.
		starting := s.State == StateStarting && time.Since(s.UpdatedAt) < time.Minute
		if s.ProfileID != "" && (starting || s.ProviderLive()) {
			load[s.ProviderID+":"+s.ProfileID]++
		}
	}
	return load
}

// ListActive returns all active (running, starting, detached) sessions.
func (r *Registry) ListActive() []RuntimeSession {
	r.mu.Lock()
	r.syncIfNeededLocked()
	defer r.mu.Unlock()

	result := []RuntimeSession{}
	for _, s := range r.sessions {
		if s.IsActive() {
			result = append(result, cloneRuntimeSession(s))
		}
	}
	return result
}

func cloneRuntimeSession(s RuntimeSession) RuntimeSession {
	s.AttentionOptions = append([]AttentionOption(nil), s.AttentionOptions...)
	if s.AttentionSubmission != nil {
		submission := *s.AttentionSubmission
		s.AttentionSubmission = &submission
	}
	return s
}

// Delete removes a runtime from the registry.
func (r *Registry) Delete(runtimeID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var deleteErr error
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		if session, ok := fresh[runtimeID]; ok && hasUnresolvedContinuity(session) {
			deleteErr = fmt.Errorf("cannot delete runtime %s while continuity recovery is unresolved: %w", runtimeID, ErrContinuityRecoveryRequired)
			return
		}
		delete(fresh, runtimeID)
	})
	if err != nil {
		return err
	}
	return deleteErr
}

// Reload explicitly reloads the registry state from disk.
func (r *Registry) Reload() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.load()
}

// registryTempMaxAge bounds how long a `.tmp.*` snapshot may live after its
// writer vanished (crash between WriteFile and Rename). Callers must hold the
// registry flock: an older temp file cannot belong to a live writer.
const registryTempMaxAge = time.Hour

// pruneLeakedRegistryTemps removes stale `runtimes.json.tmp.*` siblings. It is
// best-effort housekeeping: failures never break the write path.
func pruneLeakedRegistryTemps(filePath string) {
	entries, err := os.ReadDir(filepath.Dir(filePath))
	if err != nil {
		return
	}
	prefix := strings.TrimSpace(filepath.Base(filePath)) + ".tmp."
	cutoff := time.Now().Add(-registryTempMaxAge)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		full := filepath.Join(filepath.Dir(filePath), entry.Name())
		info, statErr := os.Lstat(full)
		if statErr != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if info.ModTime().After(cutoff) {
			continue
		}
		_ = os.Remove(full)
	}
}
