package profilepolicy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

// AdmissionEntry is the operator-facing view of one durable launch reservation,
// including the verdict of re-checking its containment evidence against the live
// system. Reason explains why the reservation is blocked or releasable.
type AdmissionEntry struct {
	ID             string             `json:"id"`
	Provider       string             `json:"provider"`
	Profile        string             `json:"profile"`
	OpaqueChildren bool               `json:"opaque_children"`
	HandedOff      bool               `json:"handed_off"`
	OwnerPID       int                `json:"owner_pid"`
	Processes      []admissionProcess `json:"processes,omitempty"`
	Containment    *containment.Token `json:"containment,omitempty"`
	ProvenEmpty    bool               `json:"proven_empty"`
	Reason         string             `json:"reason"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// PrepareContainmentRun allocates the durable paths and nonce of one contained
// run inside the Nexus data directory. The caller admits the reservation with
// the returned token before starting the supervisor, so the evidence is durable
// before any provider can exist.
func PrepareContainmentRun() (containment.Token, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return containment.Token{}, err
	}
	runID, err := containment.NewRunID()
	if err != nil {
		return containment.Token{}, err
	}
	startedPath, proofPath := containment.RunPaths(dataDir, runID)
	if err := os.MkdirAll(filepath.Dir(startedPath), 0700); err != nil {
		return containment.Token{}, err
	}
	return containment.Token{
		Kind:        containment.Subreaper,
		StartedPath: startedPath,
		ProofPath:   proofPath,
		Nonce:       runID,
	}, nil
}

// AdmissionVerdict re-checks one reservation against the live system and
// explains whether it may be released. It never mutates durable state.
func admissionVerdict(rec admissionRecord) (bool, string) {
	switch {
	case rec.OpaqueChildren:
		if rec.Containment == nil {
			return false, "opaque reservation has no containment evidence; descendant absence is unproven"
		}
		verdict := containment.Verify(rec.Containment)
		if verdict.Empty {
			return true, "containment evidence proves the subtree empty"
		}
		if containmentNeverStartedAfterOwnerExit(rec) {
			return true, "the owner is gone and the exact containment token proves the provider never started"
		}
		if verdict.Reason == "" {
			verdict.Reason = "containment evidence does not prove emptiness"
		}
		return false, verdict.Reason
	case rec.HandedOff:
		if recordedProcessesGone(rec) {
			return true, "every recorded process identity is proven gone"
		}
		return false, "a recorded process identity is alive or ambiguous"
	default:
		if launchMayHaveProvider(rec) {
			return false, "a launch was declared and its provider may still be running"
		}
		if len(rec.Processes) > 0 {
			if recordedProcessesGone(rec) {
				return true, "every recorded process identity is proven gone"
			}
			return false, "a recorded process identity is alive or ambiguous"
		}
		if recordProvablyGone(rec) {
			return true, "the owning process is proven gone"
		}
		return false, "the owning process is alive or its absence is ambiguous"
	}
}

// AdmissionVerdict re-checks one durable reservation by id and explains whether
// it may be released. It never mutates state.
func AdmissionVerdict(id string) (bool, string, error) {
	st, err := readAdmissionState()
	if err != nil {
		return false, "", fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	for _, rec := range st.Admissions {
		if rec.ID == id {
			proven, reason := admissionVerdict(rec)
			return proven, reason, nil
		}
	}
	return false, "", fmt.Errorf("admission %s not found", id)
}

// ListAdmissions returns every durable reservation with its live verdict. A
// malformed or unreadable state fails closed instead of reporting an empty list.
func ListAdmissions() ([]AdmissionEntry, error) {
	st, err := readAdmissionState()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
	}
	entries := make([]AdmissionEntry, 0, len(st.Admissions))
	for _, rec := range st.Admissions {
		proven, reason := admissionVerdict(rec)
		entries = append(entries, AdmissionEntry{
			ID:             rec.ID,
			Provider:       rec.Provider,
			Profile:        rec.Profile,
			OpaqueChildren: rec.OpaqueChildren,
			HandedOff:      rec.HandedOff,
			OwnerPID:       rec.Owner.PID,
			Processes:      append([]admissionProcess(nil), rec.Processes...),
			Containment:    rec.Containment,
			ProvenEmpty:    proven,
			Reason:         reason,
			CreatedAt:      rec.CreatedAt,
			UpdatedAt:      rec.UpdatedAt,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Provider != entries[j].Provider {
			return entries[i].Provider < entries[j].Provider
		}
		if entries[i].Profile != entries[j].Profile {
			return entries[i].Profile < entries[j].Profile
		}
		return entries[i].ID < entries[j].ID
	})
	return entries, nil
}

// AdmissionClearPreview reports what clearing one reservation would do right
// now. It carries the same refusal an explicit clear would produce, including an
// active runtime still owning the profile, so a dry-run never disagrees with the
// confirmed command.
type AdmissionClearPreview struct {
	ID            string `json:"id"`
	Provider      string `json:"provider"`
	Profile       string `json:"profile"`
	ProvenEmpty   bool   `json:"proven_empty"`
	ActiveRuntime bool   `json:"active_runtime"`
	Clearable     bool   `json:"clearable"`
	Reason        string `json:"reason"`
}

// admissionClearVerdict is the single rule shared by the dry-run and the
// confirmed clear: proof first, then the runtime rows of the profile, then
// clearing.
func admissionClearVerdict(rec admissionRecord, runtimeBlocked bool, runtimeReason string) (proven, clearable bool, reason string) {
	proven, reason = admissionVerdict(rec)
	if !proven {
		return false, false, reason
	}
	if runtimeBlocked {
		return true, false, runtimeReason
	}
	return true, true, "reservation evidence verifies and no runtime of the profile retains an unproven process"
}

// runtimeRowsBlockClear refuses clearing while any runtime row of the profile
// cannot prove the absence of its processes. It reuses the same fail-closed
// session verdict as admission: active rows block, and every recorded PID must
// be present and proven dead. The registry's ProviderGeneration/HostGeneration
// are logical tokens owned by the SessionHost, never comparable with the real
// /proc start time, so this path never compares them; it only uses them
// through HostLive for the SessionHost identity check.
func runtimeRowsBlockClear(provider, profile string) (bool, string, error) {
	sessions, err := readRuntimeSessions()
	if err != nil {
		return true, "runtime registry is unreadable; runtime absence is unproven", err
	}
	for _, session := range sessions {
		if !strings.EqualFold(session.ProviderID, provider) || session.ProfileID != profile {
			continue
		}
		if session.IsActive() {
			return true, "an active runtime still owns " + provider + ":" + profile, nil
		}
		if session.HostLive() {
			return true, "runtime " + session.RuntimeID + " still has a live SessionHost", nil
		}
		if sessionBlocksProfile(session) {
			return true, "runtime " + session.RuntimeID + " still has a live or ambiguous process", nil
		}
	}
	return false, "", nil
}

// PreviewClearAdmission re-checks one reservation under the admission lock
// without changing durable state. It is the dry-run of ClearAdmission.
func PreviewClearAdmission(id string) (AdmissionClearPreview, error) {
	if strings.TrimSpace(id) == "" {
		return AdmissionClearPreview{}, errors.New("admission id is required")
	}
	var preview AdmissionClearPreview
	err := usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for _, rec := range st.Admissions {
			if rec.ID != id {
				continue
			}
			blocked, blockReason, blockErr := runtimeRowsBlockClear(rec.Provider, rec.Profile)
			if blockErr != nil {
				return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, blockErr)
			}
			proven, clearable, reason := admissionClearVerdict(rec, blocked, blockReason)
			preview = AdmissionClearPreview{
				ID:            rec.ID,
				Provider:      rec.Provider,
				Profile:       rec.Profile,
				ProvenEmpty:   proven,
				ActiveRuntime: blocked,
				Clearable:     clearable,
				Reason:        reason,
			}
			return nil
		}
		return fmt.Errorf("admission %s not found", id)
	})
	return preview, err
}

// ClearAdmission removes one reservation only with verified proof and explicit
// confirmation. A blocked reservation is refused with its reason; it is never
// cleared because a caller asked or because time passed. Releasing writes only
// when a proof verified under the lock.
func ClearAdmission(id string, confirm bool) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("admission id is required")
	}
	if !confirm {
		return errors.New("clearing a reservation requires explicit confirmation (--confirm)")
	}
	return usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		idx := -1
		for i := range st.Admissions {
			if st.Admissions[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("admission %s not found", id)
		}
		rec := st.Admissions[idx]
		blocked, blockReason, blockErr := runtimeRowsBlockClear(rec.Provider, rec.Profile)
		if blockErr != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, blockErr)
		}
		if _, clearable, reason := admissionClearVerdict(rec, blocked, blockReason); !clearable {
			return fmt.Errorf("admission %s stays blocked: %s", id, reason)
		}
		st.Admissions = append(st.Admissions[:idx], st.Admissions[idx+1:]...)
		if err := writeAdmissionState(st); err != nil {
			return err
		}
		cleanupReleasedContainment([]admissionRecord{rec}, st.Admissions)
		return nil
	})
}
