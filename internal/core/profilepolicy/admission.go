package profilepolicy

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

var (
	// ErrProfileBusy reports that monitoring activation was refused because the
	// profile has an active session or a live/ambiguous launch reservation.
	ErrProfileBusy = errors.New("profile has an active session or a reserved launch")
	// ErrAdmissionUnavailable reports that the durable admission state cannot be
	// read. Execution must fail closed in that case.
	ErrAdmissionUnavailable = errors.New("monitoring admission state is unavailable")
)

// admissionFileName is the durable cross-process admission state inside the
// Nexus data directory. It lives outside profile roots so a rename cannot
// silently drop a reservation of a process that may still be writing, and a
// delete/recreate cannot erase a reservation of the previous generation.
const admissionFileName = "monitoring-admission.json"

// admissionStateVersion is the current durable admission envelope. Version 2
// dropped the requires_explicit_clear flag of the timeout experiment; version 1
// files written by that build are still readable and their unknown flag is
// discarded on decode, so a stale field can never make the state unreadable.
const admissionStateVersion = 2

// minimumAdmissionStateVersion is the oldest envelope this build can read.
const minimumAdmissionStateVersion = 1

type admissionOwner struct {
	PID        int   `json:"pid"`
	Generation int64 `json:"generation,omitempty"`
}

type admissionProcess struct {
	Role       string `json:"role"`
	PID        int    `json:"pid"`
	Generation int64  `json:"generation,omitempty"`
}

type admissionRecord struct {
	Maintenance     bool               `json:"maintenance,omitempty"`
	ID              string             `json:"id"`
	Provider        string             `json:"provider"`
	Profile         string             `json:"profile"`
	AccountID       string             `json:"account_id,omitempty"`
	IdentityVersion string             `json:"identity_version,omitempty"`
	RuntimeID       string             `json:"runtime_id,omitempty"`
	Owner           admissionOwner     `json:"owner"`
	Processes       []admissionProcess `json:"processes,omitempty"`
	// OpaqueChildren marks a reservation whose execution declared that it can
	// spawn descendants this layer cannot enumerate. No recorded identity and no
	// elapsed time proves such descendants ended, so the reservation is released
	// only when its containment token proves the subtree empty (see Containment).
	// Without that proof it stays blocked until an operator clears it explicitly.
	OpaqueChildren bool `json:"opaque_children,omitempty"`
	// Containment is the durable, re-checkable evidence that the reservation's
	// whole process subtree is owned by a platform primitive (subreaper, pid
	// namespace, job object). It is the only path that frees an opaque
	// reservation automatically.
	Containment *containment.Token `json:"containment,omitempty"`
	// HandedOff marks a reservation transferred to a traceable runtime row.
	HandedOff bool      `json:"handed_off,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type admissionState struct {
	Version    int               `json:"version"`
	Admissions []admissionRecord `json:"admissions"`
}

type AdmissionOptions struct {
	// Maintenance requires an idle profile and excludes concurrent launches.
	Maintenance bool
	// OpaqueChildren is set by execution paths that cannot observe every child
	// process they start (an opaque callback, a wrapped sandbox command). No
	// recorded identity and no elapsed time proves such descendants ended, so
	// the reservation is released only when Containment proves the subtree
	// empty. Without that proof it stays blocked for explicit recovery.
	OpaqueChildren bool
	// Containment is the durable token of the platform primitive that owns the
	// execution's whole subtree. Callers that start a supervisor pass it at admit
	// time; callers that learn it after the spawn use RecordContainment. An
	// opaque reservation without containment evidence is never auto-released.
	Containment *containment.Token
}

// Admission is the opaque reservation returned to a caller that is about to
// start work on a profile. Release is idempotent and never erases evidence of
// work that may still be running: a reservation whose recorded process
// identities are alive or ambiguous, or whose descendants were never
// observable, stays pending for reconciliation. A reservation already handed
// off to a traceable runtime is owned by the runtime record; Release is a
// no-op.
type Admission struct {
	id              string
	provider        string
	profile         string
	accountID       string
	identityVersion string
	containmentMu   sync.RWMutex
	containment     *containment.Token
}

type admissionContextKey struct{}

// WithAdmission binds the exact direct-execution reservation to the provider
// context. Runtimes use it to attach containment evidence to the reservation
// that owns that command, even when another command for the same profile is
// running concurrently in this process.
func WithAdmission(ctx context.Context, admission *Admission) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, admissionContextKey{}, admission)
}

// AdmissionFromContext returns the reservation bound to a provider command.
func AdmissionFromContext(ctx context.Context) *Admission {
	if ctx == nil {
		return nil
	}
	admission, _ := ctx.Value(admissionContextKey{}).(*Admission)
	return admission
}

// ContainmentToken returns a copy of this reservation's platform evidence, if
// containment was prepared for the current direct command.
func (a *Admission) ContainmentToken() (containment.Token, bool) {
	if a == nil {
		return containment.Token{}, false
	}
	a.containmentMu.RLock()
	defer a.containmentMu.RUnlock()
	if a.containment == nil {
		return containment.Token{}, false
	}
	return *a.containment, true
}

// ID returns the durable identifier of the reservation.
func (a *Admission) ID() string {
	if a == nil {
		return ""
	}
	return a.id
}

// Matches reports whether this reservation was admitted for the given
// provider/profile pair. Launch callers that adopt a reservation must verify it
// instead of assuming the arguments describe the reserved work.
func (a *Admission) Matches(provider, name string) bool {
	if a == nil || a.id == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(a.provider), strings.TrimSpace(provider)) && a.profile == name
}

// CapturedScope returns the account generation captured under the admission
// lock. Callers must use it when they hand the reservation to a runtime,
// instead of an optional caller-supplied scope that may be empty.
func (a *Admission) CapturedScope() (model.AccountScope, bool) {
	if a == nil || a.id == "" {
		return model.AccountScope{}, false
	}
	if strings.TrimSpace(a.accountID) == "" && strings.TrimSpace(a.identityVersion) == "" {
		return model.AccountScope{}, false
	}
	return model.AccountScope{AccountID: a.accountID, IdentityVersion: a.identityVersion}, true
}

// Pending reports whether the reservation still exists in durable state. A
// reservation that was already handed off, reconciled or released reports
// false, so a caller cannot adopt it twice.
func (a *Admission) Pending() (bool, error) {
	if a == nil || a.id == "" {
		return false, nil
	}
	st, err := readAdmissionState()
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	for _, rec := range st.Admissions {
		if rec.ID == a.id {
			return true, nil
		}
	}
	return false, nil
}

func admissionFilePath() (string, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dataDir, admissionFileName), nil
}

func validateAdmissionRecord(rec admissionRecord) error {
	if strings.TrimSpace(rec.ID) == "" {
		return fmt.Errorf("admission record is missing id")
	}
	if strings.TrimSpace(rec.Provider) == "" || strings.TrimSpace(rec.Profile) == "" {
		return fmt.Errorf("admission record %q is missing provider/profile", rec.ID)
	}
	if rec.Owner.PID <= 0 {
		return fmt.Errorf("admission record %q is missing owner pid", rec.ID)
	}
	for _, proc := range rec.Processes {
		if strings.TrimSpace(proc.Role) == "" || proc.PID <= 0 {
			return fmt.Errorf("admission record %q has an incomplete process entry", rec.ID)
		}
	}
	return nil
}

// stripLegacyAdmissionFields removes the requires_explicit_clear field from
// version 1 records so they stay readable without weakening strict decoding of
// every other field. A malformed document is returned unchanged so the strict
// decoder reports the error.
func stripLegacyAdmissionFields(raw []byte) ([]byte, error) {
	var env map[string]json.RawMessage
	if err := json.Unmarshal(raw, &env); err != nil {
		return raw, nil
	}
	admissionsRaw, ok := env["admissions"]
	if !ok || len(bytes.TrimSpace(admissionsRaw)) == 0 || bytes.Equal(bytes.TrimSpace(admissionsRaw), []byte("null")) {
		return raw, nil
	}
	var records []map[string]json.RawMessage
	if err := json.Unmarshal(admissionsRaw, &records); err != nil {
		return raw, nil
	}
	changed := false
	for _, rec := range records {
		if _, present := rec["requires_explicit_clear"]; present {
			delete(rec, "requires_explicit_clear")
			changed = true
		}
	}
	if !changed {
		return raw, nil
	}
	sanitized, err := json.Marshal(records)
	if err != nil {
		return nil, err
	}
	env["admissions"] = sanitized
	return json.Marshal(env)
}

func readAdmissionState() (admissionState, error) {
	path, err := admissionFilePath()
	if err != nil {
		return admissionState{}, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return admissionState{Version: admissionStateVersion, Admissions: []admissionRecord{}}, nil
	}
	if err != nil {
		return admissionState{}, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return admissionState{}, fmt.Errorf("admission state file is empty")
	}
	// Version 1 files written by the short-lived timeout experiment may carry
	// requires_explicit_clear. It is the only field this build tolerates and
	// discards; every other unknown field still fails closed.
	raw, err = stripLegacyAdmissionFields(raw)
	if err != nil {
		return admissionState{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var st admissionState
	if err := decoder.Decode(&st); err != nil {
		return admissionState{}, err
	}
	if st.Version != admissionStateVersion && st.Version != minimumAdmissionStateVersion {
		return admissionState{}, fmt.Errorf("unsupported admission state version %d", st.Version)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return admissionState{}, fmt.Errorf("admission state has trailing data")
		}
		return admissionState{}, err
	}
	if st.Admissions == nil {
		return admissionState{}, fmt.Errorf("admission state is missing admissions")
	}
	for _, rec := range st.Admissions {
		if err := validateAdmissionRecord(rec); err != nil {
			return admissionState{}, err
		}
	}
	return st, nil
}

func writeAdmissionState(st admissionState) error {
	path, err := admissionFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	st.Version = admissionStateVersion
	if st.Admissions == nil {
		st.Admissions = []admissionRecord{}
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "monitoring-admission.tmp.*")
	if err != nil {
		return err
	}
	tempPath := tmp.Name()
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

// runtimeRegistryPath is the on-disk runtime registry shared by every Nexus
// process using this data directory.
func runtimeRegistryPath(dataDir string) string {
	return filepath.Join(dataDir, "runtimes.json")
}

// capturedScope reports the account generation stored in the reservation.
func capturedScope(rec admissionRecord) (model.AccountScope, bool) {
	if strings.TrimSpace(rec.AccountID) == "" && strings.TrimSpace(rec.IdentityVersion) == "" {
		return model.AccountScope{}, false
	}
	return model.AccountScope{AccountID: rec.AccountID, IdentityVersion: rec.IdentityVersion}, true
}

// validRuntimeState reports whether the persisted state is one this build can
// interpret. An unknown or missing state is not evidence of absence.
func validRuntimeState(state registry.RuntimeState) bool {
	switch state {
	case registry.StateStarting, registry.StateRunning, registry.StateWaiting,
		registry.StateApproval, registry.StateDetached, registry.StateHandoff,
		registry.StateStopping, registry.StateStopped, registry.StateFailed,
		registry.StateStale:
		return true
	default:
		return false
	}
}

// readRuntimeSessions loads the runtime registry snapshot. A missing registry
// means no session exists; any other read/parse/validation failure fails
// closed. A syntactically valid document with an invalid envelope or an
// incomplete entry cannot prove that no runtime owns a profile, so it is
// rejected instead of being read as an empty or inactive registry. It never
// reads through registry.DefaultRegistry because opening that singleton would
// create the data directory and an empty runtimes.json on a pure read path.
func readRuntimeSessions() ([]registry.RuntimeSession, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(dataDir, "runtimes.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, fmt.Errorf("runtime registry file is empty")
	}
	var sessions []registry.RuntimeSession
	if err := json.Unmarshal(raw, &sessions); err != nil {
		return nil, err
	}
	if sessions == nil {
		return nil, fmt.Errorf("runtime registry is not an array")
	}
	for i, session := range sessions {
		if strings.TrimSpace(session.RuntimeID) == "" {
			return nil, fmt.Errorf("runtime registry entry %d is missing runtime_id", i)
		}
		if strings.TrimSpace(session.ProviderID) == "" || strings.TrimSpace(session.ProfileID) == "" {
			return nil, fmt.Errorf("runtime registry entry %q is missing provider/profile", session.RuntimeID)
		}
		if !validRuntimeState(session.State) {
			return nil, fmt.Errorf("runtime registry entry %q has unsupported state %q", session.RuntimeID, session.State)
		}
	}
	return sessions, nil
}

// sessionProcessPresent reports whether any process recorded by the session
// is alive or cannot be proven dead. An empty identity is ambiguous and stays
// present. Logical generation tokens from the registry are never compared with
// real process start generations here.
func sessionProcessPresent(session registry.RuntimeSession) bool {
	seen := false
	for _, pid := range []int{session.PID, session.HostPID} {
		if pid <= 0 {
			continue
		}
		seen = true
		alive, err := processAlive(pid)
		if err != nil || alive {
			return true
		}
	}
	return !seen
}

// sessionBlocksProfile reports whether a runtime row still owns the profile.
// Active rows always block. Every other state is a claim written by some other
// component, not proof that the process tree ended: the attention detector
// writes FAILED while the provider still runs, and cleanup writes STOPPED or
// STALE after proving only that the SessionHost is gone. Any recorded process
// identity that is alive, unreadable or missing therefore keeps the profile
// reserved.
func sessionBlocksProfile(session registry.RuntimeSession) bool {
	if session.IsActive() {
		return true
	}
	return sessionProcessPresent(session)
}

// HasActiveSession reports whether a registered runtime still owns the profile,
// including one that is stopping but whose process is alive.
func HasActiveSession(provider, profile string) (bool, error) {
	return activeSessionExists(provider, profile)
}

func activeSessionExists(provider, profile string) (bool, error) {
	sessions, err := readRuntimeSessions()
	if err != nil {
		return false, err
	}
	for _, session := range sessions {
		if strings.EqualFold(session.ProviderID, provider) && session.ProfileID == profile && sessionBlocksProfile(session) {
			return true, nil
		}
	}
	return false, nil
}

// activeRuntimeGenerationConflict reports whether an active (or stopping)
// runtime of the same provider/profile cannot be proven to share the current
// account generation. Unknown scopes stay blocked because a handed-off runtime
// of a deleted profile must not allow a new writer of a recreated generation.
func activeRuntimeGenerationConflict(provider, profile, accountID, identityVersion string, found bool) (bool, string, error) {
	sessions, err := readRuntimeSessions()
	if err != nil {
		return false, "", err
	}
	currentHas := found && (strings.TrimSpace(accountID) != "" || strings.TrimSpace(identityVersion) != "")
	for _, session := range sessions {
		if !strings.EqualFold(session.ProviderID, provider) || session.ProfileID != profile {
			continue
		}
		if !sessionBlocksProfile(session) {
			continue
		}
		scope := session.AccountScope
		sessionHas := strings.TrimSpace(scope.AccountID) != "" || strings.TrimSpace(scope.IdentityVersion) != ""
		if !sessionHas && !currentHas {
			continue
		}
		if !sessionHas && legacyRuntimeSharesCurrentGeneration(provider, profile, session.StartedAt) {
			// Older runtime records did not persist AccountScope. If the durable
			// profile generation was already present before that runtime started,
			// the existing profile generation proves this is a same-generation
			// legacy runtime. A recreated or re-identified profile has a scope
			// record written after the runtime and stays blocked.
			continue
		}
		if scope.AccountID == accountID && scope.IdentityVersion == identityVersion {
			continue
		}
		switch {
		case !sessionHas:
			return true, "has an active runtime with unknown account generation", nil
		case !currentHas:
			return true, "has an active runtime, but the current account generation is unknown", nil
		default:
			return true, "has an active runtime from another account generation", nil
		}
	}
	return false, "", nil
}

func legacyRuntimeSharesCurrentGeneration(provider, profile string, startedAt time.Time) bool {
	if startedAt.IsZero() {
		return false
	}
	root, err := config.ProfileRoot(provider, profile)
	if err != nil {
		return false
	}
	info, err := os.Stat(filepath.Join(root, "account-scope.json"))
	if err != nil {
		return false
	}
	return !info.ModTime().After(startedAt)
}

func runtimeTraceable(session registry.RuntimeSession) bool {
	if !session.IsActive() {
		return false
	}
	if session.PID > 0 && session.ProviderGeneration > 0 {
		return true
	}
	return session.HostPID > 0 && session.HostGeneration > 0
}

func randomAdmissionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// realProcessGeneration returns the real birth identity of the process. The
// logical generation tokens passed by launch handshakes are never stored as
// process identities: a token mismatch would falsely prove PID recycling.
func realProcessGeneration(pid int) int64 {
	if pid <= 0 {
		return 0
	}
	generation, err := ProcessStartGeneration(pid)
	if err != nil {
		return 0
	}
	return generation
}

// recordedProcessesGone reports whether every process identity stored in the
// reservation is proven dead and no declared launch may have left an unrecorded
// provider. It intentionally ignores the owner: a handed-off
// reservation no longer belongs to the admitting process, and a caller that
// deliberately releases its own reservation is still alive by definition.
func recordedProcessesGone(rec admissionRecord) bool {
	for _, proc := range rec.Processes {
		if proc.PID > 0 && !processGone(proc.PID, proc.Generation) {
			return false
		}
	}
	return !launchMayHaveProvider(rec)
}

// recordProvablyGone reports whether the reservation's owner and every recorded
// process identity are proven gone. It never trusts elapsed time, a process
// group observation or the report of the admitting path.
func recordProvablyGone(rec admissionRecord) bool {
	return !recordStillOwned(rec)
}

// autoReconcilable reports whether a production entrypoint (admission,
// activation, rename) may drop this reservation without the explicit
// ReconcileAdmissions path.
//
// A handed-off reservation is released when its recorded identities are proven
// gone, even if the admitting process still lives: the runtime row owned the
// work. A launch reservation that recorded process identities is released only
// by reconciliation, which re-proves each identity, so a caller cannot silently
// erase evidence of work it never observed. A reservation that never registered
// an execution process is fully attributable to its admitting process. An opaque
// reservation is released only when its containment token proves the whole
// subtree empty; without that proof it is never dropped here. Nothing depends on
// elapsed time.
func autoReconcilable(rec admissionRecord) bool {
	if rec.OpaqueChildren {
		return containmentProvedEmpty(rec) || containmentNeverStartedAfterOwnerExit(rec)
	}
	if rec.HandedOff {
		return recordedProcessesGone(rec)
	}
	if len(rec.Processes) > 0 {
		return false
	}
	return recordProvablyGone(rec)
}

// cleanupReleasedContainment removes the durable evidence files of the
// containment runs whose reservations were just removed from durable state. It
// must be called with the usagegen lock held and only after writeAdmissionState
// succeeded, so a failed write never strips the proof a still stored
// reservation depends on. Runs that were not released keep their files.
func cleanupReleasedContainment(released, remaining []admissionRecord) {
	removeLaunchIntents(released)
	referenced := make(map[string]bool, len(remaining))
	for _, rec := range remaining {
		if rec.Containment == nil {
			continue
		}
		referenced[rec.Containment.StartedPath] = true
		referenced[rec.Containment.ProofPath] = true
	}
	for _, rec := range released {
		if rec.Containment == nil {
			continue
		}
		if referenced[rec.Containment.StartedPath] || referenced[rec.Containment.ProofPath] {
			continue
		}
		containment.CleanRun(rec.Containment.StartedPath, rec.Containment.ProofPath)
	}
}

// containmentProvedEmpty re-checks the reservation's containment evidence
// against the live system. It is the only way an opaque reservation becomes
// automatically releasable: the token names a platform primitive that owned the
// whole subtree, and verification proves that subtree holds no live process. A
// missing, unverifiable or ambiguous token is not emptiness.
func containmentProvedEmpty(rec admissionRecord) bool {
	if rec.Containment == nil {
		return false
	}
	return containment.Verify(rec.Containment).Empty
}

// containmentNeverStartedAfterOwnerExit is the crash-recovery path for a
// durable reservation written before the supervisor was able to publish its
// started marker. It requires the original owner to be proven gone as well as
// containment's exact-token pre-start proof; a live owner may still be between
// admission and Start, so its reservation must remain untouched.
//
// A published started marker is the boundary that separates "provider may have
// started" from "provider cannot exist": with the marker present, only the
// supervisor's drained attestation (containment.Verify) proves emptiness, and
// an owner death alone never releases the reservation. A marker whose presence
// is ambiguous is treated as published, so the pre-start boundary is never
// claimed on unreadable evidence.
func containmentNeverStartedAfterOwnerExit(rec admissionRecord) bool {
	if rec.Containment == nil || rec.Owner.PID <= 0 || !processGone(rec.Owner.PID, rec.Owner.Generation) {
		return false
	}
	if containmentStartedMarkerPublished(rec.Containment) {
		return containment.Verify(rec.Containment).Empty
	}
	return containment.ProveNeverStarted(rec.Containment).Empty
}

// containmentStartedMarkerPublished reports whether the supervisor crossed the
// pre-provider boundary of this run. Only a provably absent marker (ENOENT) is
// the pre-start window; every other read error keeps the reservation on the
// verified-attestation path.
func containmentStartedMarkerPublished(token *containment.Token) bool {
	if token == nil || strings.TrimSpace(token.StartedPath) == "" {
		return false
	}
	if _, err := os.Lstat(token.StartedPath); err == nil {
		return true
	} else if !errors.Is(err, os.ErrNotExist) {
		return true
	}
	return false
}

// reconcileAdmissionsLocked removes reservations the caller is allowed to
// drop. explicit selects the reconciliation scope: true frees every reservation
// whose evidence is provably gone, false only owner-only reservations. It must
// be called with the usagegen lock already held.
// An opaque reservation is released only when its containment token re-verifies
// as empty, or when the owner is gone and the exact token proves the supervisor
// never reached provider start. A record with a started supervisor but no drain
// attestation stays durable; no timeout or generation change drops it. Recovery
// requires a containment proof or the verified pre-start boundary.
// reconcileAdmissionsLockedReleased is reconcileAdmissionsLocked returning the
// released records so the caller can remove their containment evidence only
// after the durable state write succeeded, and only for the runs it released.
func reconcileAdmissionsLockedReleased(st *admissionState, explicit bool) (bool, []admissionRecord, error) {
	if st == nil || len(st.Admissions) == 0 {
		return false, nil, nil
	}
	kept := make([]admissionRecord, 0, len(st.Admissions))
	var released []admissionRecord
	changed := false
	for _, rec := range st.Admissions {
		var release bool
		switch {
		case rec.OpaqueChildren:
			release = containmentProvedEmpty(rec) || containmentNeverStartedAfterOwnerExit(rec)
		case explicit && rec.HandedOff:
			// The runtime borrowed the reservation; only proven absence of its
			// recorded processes frees the profile again, never the owner's
			// liveness.
			release = recordedProcessesGone(rec)
		case explicit:
			// Explicit reconciliation re-proves the recorded work. When process
			// identities were recorded, their death is all the evidence this
			// layer can re-collect; the admitting process may still be alive
			// (its turn ended), and its liveness is not descendant evidence.
			if len(rec.Processes) > 0 {
				release = recordedProcessesGone(rec)
			} else {
				release = recordProvablyGone(rec)
			}
		default:
			release = autoReconcilable(rec)
		}
		if !release {
			kept = append(kept, rec)
			continue
		}
		active, err := activeSessionExists(rec.Provider, rec.Profile)
		if err != nil {
			return false, nil, err
		}
		if active {
			kept = append(kept, rec)
			continue
		}
		released = append(released, rec)
		changed = true
	}
	if changed {
		st.Admissions = kept
	}
	return changed, released, nil
}

// AdmitExecution serializes admission with monitoring policy changes under the
// shared cross-process lock. It revalidates the marker, refuses a reservation
// of a previous profile generation while it may still write, and records the
// reservation for the current process. Concurrent admissions of the same
// generation remain allowed.
func AdmitExecution(provider, name string) (*Admission, error) {
	return AdmitExecutionWithOptions(provider, name, AdmissionOptions{})
}

// AdmitExecutionWithOptions is AdmitExecution with explicit ownership
// semantics for execution paths that cannot observe their children.
func AdmitExecutionWithOptions(provider, name string, opts AdmissionOptions) (*Admission, error) {
	path, err := markerPath(provider, name)
	if err != nil {
		return nil, err
	}
	var admission *Admission
	err = usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		changed, released, err := reconcileAdmissionsLockedReleased(&st, false)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		if changed {
			if err := writeAdmissionState(st); err != nil {
				return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
			}
			cleanupReleasedContainment(released, st.Admissions)
		}
		if _, err := os.Lstat(path); err == nil {
			return ErrMonitoringOnly
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("check monitoring policy: %w", err)
		}
		scope, found := usagegen.ReadGenerationWithin(provider, name)
		accountID, identityVersion := "", ""
		if found {
			accountID, identityVersion = scope.AccountID, scope.IdentityVersion
		}
		for _, rec := range st.Admissions {
			if !strings.EqualFold(rec.Provider, provider) || rec.Profile != name {
				continue
			}
			if rec.Maintenance || opts.Maintenance {
				return ErrProfileBusy
			}
			if rec.AccountID == accountID && rec.IdentityVersion == identityVersion {
				continue
			}
			return fmt.Errorf("%w: profile %s:%s has a reservation from a previous generation", ErrProfileBusy, provider, name)
		}
		if opts.Maintenance {
			policy, policyErr := readMonitoringPolicy(provider, name)
			if policyErr != nil || policy.Enabled {
				return ErrMonitoringOnly
			}
			active, activeErr := activeSessionExists(provider, name)
			if activeErr != nil || active {
				return ErrProfileBusy
			}
		}
		conflict, conflictReason, err := activeRuntimeGenerationConflict(provider, name, accountID, identityVersion, found)
		if err != nil {
			return fmt.Errorf("%w: read runtime registry: %v", ErrAdmissionUnavailable, err)
		}
		if conflict {
			return fmt.Errorf("%w: profile %s:%s %s", ErrProfileBusy, provider, name, conflictReason)
		}
		id, err := randomAdmissionID()
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		rec := admissionRecord{
			ID:              id,
			Provider:        provider,
			Profile:         name,
			AccountID:       accountID,
			IdentityVersion: identityVersion,
			Owner:           admissionOwner{PID: os.Getpid(), Generation: realProcessGeneration(os.Getpid())},
			OpaqueChildren:  opts.OpaqueChildren,
			Maintenance:     opts.Maintenance,
			Containment:     opts.Containment,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		st.Admissions = append(st.Admissions, rec)
		if err := writeAdmissionState(st); err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}

		admission = &Admission{
			id:              id,
			provider:        provider,
			profile:         name,
			accountID:       accountID,
			identityVersion: identityVersion,
		}
		if opts.Containment != nil {
			copied := *opts.Containment
			admission.containment = &copied
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Bind the reservation to this process so a direct execution path without a
	// caller-supplied context (adapter runs, sandbox capture) can record the
	// real child identity through RecordActiveProcess. Without this binding the
	// reservation could never prove the provider ended, and the profile would
	// stay blocked for the rest of the process life. The binding is published
	// after the lock is released to keep the lock order one-directional.
	registerActiveAdmission(admission, provider, name)
	return admission, nil
}

// PendingAdmission reports whether a reservation record exists for the
// profile. A crashed reservation keeps reporting true until reconciliation
// proves the owner is gone.
func PendingAdmission(provider, name string) (bool, error) {
	st, err := readAdmissionState()
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	for _, rec := range st.Admissions {
		if strings.EqualFold(rec.Provider, provider) && rec.Profile == name {
			return true, nil
		}
	}
	return false, nil
}

func (a *Admission) RecordProcess(runtimeID string, hostPID int, _ int64, providerPID int, _ int64) error {
	if a == nil || a.id == "" {
		return errors.New("admission is required")
	}
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for i := range st.Admissions {
			rec := &st.Admissions[i]
			if rec.ID != a.id {
				continue
			}
			if runtimeID != "" {
				rec.RuntimeID = runtimeID
			}
			if hostPID > 0 {
				appendAdmissionProcess(rec, "host", hostPID)
			}
			if providerPID > 0 {
				// Recording one identity never proves the caller spawned
				// nothing else: the opaque flag survives every recorded
				// identity, including a runtime handoff, because a
				// supervised host/provider pair does not enumerate their
				// descendants either.
				appendAdmissionProcess(rec, "provider", providerPID)
			}
			rec.UpdatedAt = time.Now().UTC()
			return writeAdmissionState(st)
		}
		return fmt.Errorf("admission %s not found", a.id)
	})
}

// appendAdmissionProcess adds a real process identity once: repeated handshakes
// and launcher handoff both record the same host/provider PIDs and must not
// duplicate entries or lose the earlier identity. A zero PID is not an identity
// and is ignored so the durable state stays readable.
func appendAdmissionProcess(rec *admissionRecord, role string, pid int) {
	if pid <= 0 {
		return
	}
	for _, proc := range rec.Processes {
		if proc.PID == pid && proc.Role == role {
			return
		}
	}
	rec.Processes = append(rec.Processes, admissionProcess{Role: role, PID: pid, Generation: realProcessGeneration(pid)})
}

// RecordExecutionProcess records a real child process identity for this
// reservation. The identity makes the reservation attributable to a process
// whose death can be proven, instead of to the admitting process alone. It does
// not clear OpaqueChildren: one observed child says nothing about descendants
// the caller cannot observe, so crash reconciliation stays conservative.
func (a *Admission) RecordExecutionProcess(pid int) error {
	if a == nil || a.id == "" {
		return errors.New("admission is required")
	}
	if pid <= 0 {
		return fmt.Errorf("invalid execution pid %d", pid)
	}
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for i := range st.Admissions {
			rec := &st.Admissions[i]
			if rec.ID != a.id {
				continue
			}
			appendAdmissionProcess(rec, "provider", pid)
			rec.UpdatedAt = time.Now().UTC()
			return writeAdmissionState(st)
		}
		return fmt.Errorf("admission %s not found", a.id)
	})
}

// RecordExecutionProcessIfPending records a real child identity only while the
// reservation still exists and still owns its turn. It is the late-write path
// for identities published by a supervisor: a reservation already released,
// reconciled or handed off to a runtime is a no-op instead of an error, and a
// stale identity can never recreate a record that was already removed.
func (a *Admission) RecordExecutionProcessIfPending(pid int) error {
	if a == nil || a.id == "" || pid <= 0 {
		return nil
	}
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for i := range st.Admissions {
			rec := &st.Admissions[i]
			if rec.ID != a.id {
				continue
			}
			if rec.HandedOff {
				// The runtime row owns the reservation now; an identity learned
				// after handoff describes a turn this caller no longer owns.
				return nil
			}
			appendAdmissionProcess(rec, "provider", pid)
			rec.UpdatedAt = time.Now().UTC()
			return writeAdmissionState(st)
		}
		return nil
	})
}

// RecordContainment persists the durable containment token of this reservation.
// Callers that learn the platform identity after admission (a supervisor that
// publishes its started record) use it so the token names the primitive that
// owns the whole subtree. Verification still re-checks the evidence against the
// live system; storing a token never proves emptiness by itself.
func (a *Admission) RecordContainment(token containment.Token) error {
	if a == nil || a.id == "" {
		return errors.New("admission is required")
	}
	if strings.TrimSpace(string(token.Kind)) == "" {
		return errors.New("containment token kind is required")
	}
	if err := usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for i := range st.Admissions {
			rec := &st.Admissions[i]
			if rec.ID != a.id {
				continue
			}
			copied := token
			rec.Containment = &copied
			rec.UpdatedAt = time.Now().UTC()
			return writeAdmissionState(st)
		}
		return fmt.Errorf("admission %s not found", a.id)
	}); err != nil {
		return err
	}
	a.containmentMu.Lock()
	copied := token
	a.containment = &copied
	a.containmentMu.Unlock()
	return nil
}

// BeginContainment atomically makes this reservation opaque and attaches the
// durable token before a supervisor can start. The supervisor then publishes
// its started identity before launching the provider.
func (a *Admission) BeginContainment(token containment.Token) error {
	if a == nil || a.id == "" {
		return errors.New("admission is required")
	}
	if !containment.Supported() {
		return errors.New("verified containment is unavailable on this platform")
	}
	if token.Kind != containment.Subreaper || strings.TrimSpace(token.StartedPath) == "" || strings.TrimSpace(token.ProofPath) == "" || strings.TrimSpace(token.Nonce) == "" {
		return errors.New("complete subreaper containment token is required")
	}
	if err := usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for i := range st.Admissions {
			rec := &st.Admissions[i]
			if rec.ID != a.id {
				continue
			}
			if rec.HandedOff || rec.OpaqueChildren || rec.Containment != nil || len(rec.Processes) > 0 {
				return fmt.Errorf("%w: admission %s already owns process evidence", ErrProfileBusy, a.id)
			}
			copied := token
			rec.OpaqueChildren = true
			rec.Containment = &copied
			rec.UpdatedAt = time.Now().UTC()
			return writeAdmissionState(st)
		}
		return fmt.Errorf("admission %s not found", a.id)
	}); err != nil {
		return err
	}
	a.containmentMu.Lock()
	copied := token
	a.containment = &copied
	a.containmentMu.Unlock()
	return nil
}

// AbortContainmentBeforeStart undoes BeginContainment only when no process was
// recorded and ProveNeverStarted verifies the exact token: the started marker
// is absent and no matching helper remains. It is for a known no-start path,
// never for a timeout or missing attestation after provider execution.
func (a *Admission) AbortContainmentBeforeStart() error {
	if a == nil || a.id == "" {
		return errors.New("admission is required")
	}
	var removed *containment.Token
	if err := usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for i := range st.Admissions {
			rec := &st.Admissions[i]
			if rec.ID != a.id {
				continue
			}
			if !rec.OpaqueChildren || rec.Containment == nil || rec.HandedOff || len(rec.Processes) > 0 {
				return fmt.Errorf("admission %s cannot abort containment after execution may have started", a.id)
			}
			if verdict := containment.ProveNeverStarted(rec.Containment); !verdict.Empty {
				return fmt.Errorf("admission %s cannot prove supervisor was never started: %s", a.id, verdict.Reason)
			}
			removed = rec.Containment
			rec.OpaqueChildren = false
			rec.Containment = nil
			rec.UpdatedAt = time.Now().UTC()
			return writeAdmissionState(st)
		}
		return fmt.Errorf("admission %s not found", a.id)
	}); err != nil {
		return err
	}
	a.containmentMu.Lock()
	a.containment = nil
	a.containmentMu.Unlock()
	if removed != nil {
		containment.CleanRun(removed.StartedPath, removed.ProofPath)
	}
	return nil
}

// HandOffToRuntime transfers the reservation to a traceable runtime. The
// runtime must already be registered, active and carry a process identity.
// The reservation is not deleted: a SessionHost crash lets cleanup purge the
// runtime row on host death alone while the provider child survives, so this
// durable record is the last evidence that the profile is still being written.
// A non-opaque handed-off record disappears once every recorded identity is
// proven dead. An opaque record keeps its OpaqueChildren flag and stays
// blocked under reconciliation: a traceable host/provider pair does not prove
// that descendants the admitting path could not enumerate ended.
func (a *Admission) HandOffToRuntime(runtimeID string) error {
	if a == nil || a.id == "" {
		return errors.New("admission is required")
	}
	if strings.TrimSpace(runtimeID) == "" {
		return errors.New("runtime ID is required")
	}
	// The reservation becomes the runtime's responsibility; this process must
	// stop binding newly started children to it.
	defer unregisterActiveAdmission(a)
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		idx := -1
		for i := range st.Admissions {
			if st.Admissions[i].ID == a.id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil
		}
		rec := st.Admissions[idx]
		sessions, err := readRuntimeSessions()
		if err != nil {
			return fmt.Errorf("%w: read runtime registry: %v", ErrAdmissionUnavailable, err)
		}
		var session registry.RuntimeSession
		found := false
		for _, candidate := range sessions {
			if candidate.RuntimeID == runtimeID {
				session = candidate
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("runtime %s is not registered", runtimeID)
		}
		if !strings.EqualFold(session.ProviderID, rec.Provider) || session.ProfileID != rec.Profile {
			return fmt.Errorf("runtime %s does not match reservation profile %s:%s", runtimeID, rec.Provider, rec.Profile)
		}
		if !runtimeTraceable(session) {
			return fmt.Errorf("runtime %s has no traceable process identity", runtimeID)
		}
		// Carry the generation captured under the admission lock into the
		// runtime row. Real callers leave LaunchOptions.AccountScope empty, and
		// a row without a scope would look like a foreign generation to the next
		// admission of the very same profile, blocking legitimate parallel work.
		// The reservation captured the generation it was admitted under. A
		// profile deleted and recreated in the meantime is a different
		// incarnation: transferring the old writer to it would let the new
		// generation run beside the previous one.
		if captured, ok := capturedScope(rec); ok {
			current, found := usagegen.ReadGenerationWithin(rec.Provider, rec.Profile)
			if !found {
				// The reserved generation no longer exists on disk. Handing the
				// reservation to a runtime row would detach it from any
				// attributable incarnation, and a later recreation of the name
				// would be indistinguishable from the generation this writer
				// still belongs to.
				return fmt.Errorf("%w: profile %s:%s generation disappeared while reserved", ErrProfileBusy, rec.Provider, rec.Profile)
			}
			if current.AccountID != captured.AccountID || current.IdentityVersion != captured.IdentityVersion {
				return fmt.Errorf("%w: profile %s:%s generation changed while reserved", ErrProfileBusy, rec.Provider, rec.Profile)
			}
		}
		if scope, ok := capturedScope(rec); ok && session.AccountScope != scope {
			dataDir, err := config.DataDir()
			if err != nil {
				return fmt.Errorf("resolve data directory for runtime %s: %w", runtimeID, err)
			}
			reg := registry.NewRegistry(runtimeRegistryPath(dataDir))
			if err := reg.UpdateAccountScope(runtimeID, scope); err != nil {
				return fmt.Errorf("persist runtime %s account generation: %w", runtimeID, err)
			}
			session.AccountScope = scope
		}
		rec.RuntimeID = runtimeID
		rec.HandedOff = true
		// OpaqueChildren is deliberately NOT cleared here. A supervised runtime
		// makes the provider identity traceable, but it does not prove that
		// descendants the admitting path could not enumerate have ended: the
		// host's own process tree can hold children that outlive the provider.
		// Clearing the flag on handoff would turn the handoff into a claim of
		// descendant absence that this layer cannot re-check.
		appendAdmissionProcess(&rec, "host", session.HostPID)
		appendAdmissionProcess(&rec, "provider", session.PID)
		rec.UpdatedAt = time.Now().UTC()
		st.Admissions[idx] = rec
		return writeAdmissionState(st)
	})
}

// Release ends the caller's reservation after a synchronous execution. The
// caller attests that its own turn is over; recorded identities decide from
// there on. A reservation with a live or ambiguous recorded process stays
// pending, and a reservation already handed off belongs to the runtime.
//
// An opaque reservation (OpaqueChildren) is never released here, even after
// every recorded identity is proven dead: the caller declared descendants this
// layer cannot enumerate, and neither a clean return, a process-group
// observation nor the death of the recorded child proves that set ended. The
// record stays as durable evidence until an operator verifies no provider
// process of the profile is writing and clears the reservation with
// `nexus control admission --clear <id> --confirm` after its verdict proves it
// empty.
func (a *Admission) Release() error {
	if a == nil || a.id == "" {
		return nil
	}
	defer unregisterActiveAdmission(a)
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		idx := -1
		for i := range st.Admissions {
			if st.Admissions[i].ID == a.id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil
		}
		rec := st.Admissions[idx]
		if rec.HandedOff {
			return nil
		}
		if rec.OpaqueChildren {
			// The caller declared children this layer cannot enumerate, so a
			// clean return and the death of a recorded child prove nothing. The
			// only releasable shape is a containment token that re-verifies as
			// empty (a subreaper that drained to ECHILD, a destroyed pid
			// namespace, a closed job). Anything else keeps the record as
			// durable evidence; recovery is the explicit operator command.
			if !containmentProvedEmpty(rec) {
				return nil
			}
			st.Admissions = append(st.Admissions[:idx], st.Admissions[idx+1:]...)
			if err := writeAdmissionState(st); err != nil {
				return err
			}
			cleanupReleasedContainment([]admissionRecord{rec}, st.Admissions)
			return nil
		}
		if !recordedProcessesGone(rec) {
			// A recorded child is alive or its absence is ambiguous. Keeping the
			// record protects a callback that dispatched work and returned
			// before it finished.
			return nil
		}
		st.Admissions = append(st.Admissions[:idx], st.Admissions[idx+1:]...)
		if err := writeAdmissionState(st); err != nil {
			return err
		}
		removeLaunchIntents([]admissionRecord{rec})
		return nil
	})
}

// processGone reports whether the recorded process identity is provably gone.
// An alive PID with no generation, a permission-denied liveness probe, or a
// start-generation read failure is ambiguous and must keep the reservation
// blocked.
func processGone(pid int, generation int64) bool {
	if pid <= 0 {
		return true
	}
	alive, err := processAlive(pid)
	if err != nil {
		return false
	}
	if !alive {
		return true
	}
	if generation <= 0 {
		return false
	}
	current, err := ProcessStartGeneration(pid)
	if err != nil {
		return false
	}
	if current == generation {
		return false
	}
	// The PID now belongs to a different process: the recorded identity is gone.
	return true
}

func recordStillOwned(rec admissionRecord) bool {
	if rec.OpaqueChildren {
		// Descendants may exist and cannot be observed; absence is unproven.
		return true
	}
	if rec.Owner.PID <= 0 && len(rec.Processes) == 0 {
		// No recorded identity: absence cannot be proven.
		return true
	}
	if rec.Owner.PID > 0 && !processGone(rec.Owner.PID, rec.Owner.Generation) {
		return true
	}
	for _, proc := range rec.Processes {
		if proc.PID > 0 && !processGone(proc.PID, proc.Generation) {
			return true
		}
	}
	return launchMayHaveProvider(rec)
}

// ReconcileAdmissions removes reservations whose owner and recorded processes
// are provably gone and no active runtime still owns the profile. It never
// releases by timeout, generation change, opaque descendants or an unreadable
// state.
func ReconcileAdmissions() error {
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		changed, released, err := reconcileAdmissionsLockedReleased(&st, true)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		if !changed {
			return nil
		}
		if err := writeAdmissionState(st); err != nil {
			return err
		}
		cleanupReleasedContainment(released, st.Admissions)
		return nil
	})
}

// DeleteAllowedWithin protects files currently being changed by maintenance.
// The caller holds the usagegen lock, which also serializes new admissions.
func DeleteAllowedWithin(provider, name string) error {
	st, err := readAdmissionState()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	for _, rec := range st.Admissions {
		if rec.Maintenance && strings.EqualFold(rec.Provider, provider) && rec.Profile == name && !recordProvablyGone(rec) {
			return ErrProfileBusy
		}
	}
	return nil
}

// RenameAllowedWithin refuses a rename while the profile has an active
// (including stopping) runtime or a pending launch reservation. The reservation
// must not be silently carried to a new name or detached from the profile: the
// source, destination and policy markers stay intact and the caller may retry
// once the work ends. It must be called with the usagegen lock already held.
func RenameAllowedWithin(provider, oldName string) error {
	st, err := readAdmissionState()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	changed, released, err := reconcileAdmissionsLockedReleased(&st, false)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	if changed {
		if err := writeAdmissionState(st); err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		cleanupReleasedContainment(released, st.Admissions)
	}
	for _, rec := range st.Admissions {
		if strings.EqualFold(rec.Provider, provider) && rec.Profile == oldName {
			return fmt.Errorf("%w: profile %s:%s has a pending launch reservation", ErrProfileBusy, provider, oldName)
		}
	}
	active, err := activeSessionExists(provider, oldName)
	if err != nil {
		return fmt.Errorf("%w: read runtime registry: %v", ErrAdmissionUnavailable, err)
	}
	if active {
		return fmt.Errorf("%w: profile %s:%s has an active session", ErrProfileBusy, provider, oldName)
	}
	return nil
}

// activeAdmissions maps a provider/profile pair to the reservations this
// process is currently executing. Direct provider runs and sandboxed capturers
// have no caller-supplied context, so this process-local binding lets them
// report the real child PID without threading a new argument through every
// adapter signature. Several executions of one profile may run at the same time
// in one process, and a child cannot be attributed to one of them from here;
// recording the identity in each is the conservative choice, because every
// record then stays blocked until its own identities are proven dead.
var activeAdmissions = struct {
	mu        sync.Mutex
	byProfile map[string][]*Admission
}{byProfile: make(map[string][]*Admission)}

func admissionProfileKey(provider, name string) string {
	return strings.ToLower(strings.TrimSpace(provider)) + "\x00" + strings.TrimSpace(name)
}

func registerActiveAdmission(a *Admission, provider, name string) {
	if a == nil {
		return
	}
	key := admissionProfileKey(provider, name)
	activeAdmissions.mu.Lock()
	activeAdmissions.byProfile[key] = append(activeAdmissions.byProfile[key], a)
	activeAdmissions.mu.Unlock()
}

func unregisterActiveAdmission(a *Admission) {
	if a == nil {
		return
	}
	activeAdmissions.mu.Lock()
	defer activeAdmissions.mu.Unlock()
	for key, candidates := range activeAdmissions.byProfile {
		kept := candidates[:0]
		for _, candidate := range candidates {
			if candidate != a {
				kept = append(kept, candidate)
			}
		}
		if len(kept) == 0 {
			delete(activeAdmissions.byProfile, key)
			continue
		}
		activeAdmissions.byProfile[key] = kept
	}
}

// ActiveAdmissions returns the reservations this process is currently
// executing for the profile, if any.
func ActiveAdmissions(provider, name string) []*Admission {
	activeAdmissions.mu.Lock()
	defer activeAdmissions.mu.Unlock()
	candidates := activeAdmissions.byProfile[admissionProfileKey(provider, name)]
	out := make([]*Admission, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate != nil {
			out = append(out, candidate)
		}
	}
	return out
}

// RecordActiveProcess records the real child PID in the process-local
// reservations of the profile. It is a no-op for logins and probes that never
// acquired admission, so it cannot create state by itself. A launch without
// containment must use BeginActiveLaunch, which also covers a crash before the
// PID is recorded.
func RecordActiveProcess(provider, name string, pid int) {
	if pid <= 0 {
		return
	}
	for _, admission := range ActiveAdmissions(provider, name) {
		_ = admission.RecordExecutionProcess(pid)
	}
}
