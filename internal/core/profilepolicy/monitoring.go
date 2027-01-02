// Package profilepolicy protects profiles reserved for quota monitoring.
package profilepolicy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

var (
	ErrMonitoringOnly            = errors.New("profile is reserved for monitoring")
	ErrMonitoringPolicyConflict  = errors.New("monitoring policy revision conflict")
	ErrInvalidMonitoringRevision = errors.New("monitoring policy revision must be non-negative")
	ErrInvalidMonitoringActor    = errors.New("monitoring policy actor is required")
)

const monitoringPolicyVersion = 1

type MonitoringPolicyChange struct {
	Revision  int64     `json:"revision"`
	Enabled   bool      `json:"enabled"`
	Actor     string    `json:"actor"`
	ChangedAt time.Time `json:"changed_at"`
}

// MonitoringPolicy is the durable, versioned policy for one profile. The
// history is stored beside the profile and contains only the actor and time
// of policy changes; it never contains credentials or usage data.
type MonitoringPolicy struct {
	Version   int                      `json:"version"`
	Enabled   bool                     `json:"enabled"`
	Revision  int64                    `json:"revision"`
	UpdatedAt time.Time                `json:"updated_at,omitempty"`
	UpdatedBy string                   `json:"updated_by,omitempty"`
	History   []MonitoringPolicyChange `json:"history"`
}

func markerPath(provider, name string) (string, error) {
	if strings.TrimSpace(provider) == "" || strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("provider and profile are required")
	}
	if err := config.ValidateProfileName(provider); err != nil {
		return "", err
	}
	if err := config.ValidateProfileName(name); err != nil {
		return "", err
	}
	root, err := config.ProfileRoot(provider, name)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "monitoring-only"), nil
}

func policyPath(provider, name string) (string, error) {
	marker, err := markerPath(provider, name)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(marker), "monitoring-policy.json"), nil
}

// GetMonitoringPolicy reads the durable policy and legacy marker consistently
// with admission changes. Empty legacy markers remain enabled at revision 0.
// A malformed policy fails closed to callers that use MonitoringOnly.
func GetMonitoringPolicy(provider, name string) (MonitoringPolicy, error) {
	var state MonitoringPolicy
	err := usagegen.WithLock(func() error {
		var readErr error
		state, readErr = readMonitoringPolicy(provider, name)
		return readErr
	})
	return state, err
}

func readMonitoringPolicy(provider, name string) (MonitoringPolicy, error) {
	path, err := policyPath(provider, name)
	if err != nil {
		return MonitoringPolicy{}, err
	}
	info, err := os.Lstat(path)
	if err == nil && !info.Mode().IsRegular() {
		return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, fmt.Errorf("monitoring policy is not a regular file")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, fmt.Errorf("inspect monitoring policy: %w", err)
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		var state MonitoringPolicy
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if decodeErr := decoder.Decode(&state); decodeErr != nil {
			return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, fmt.Errorf("decode monitoring policy: %w", decodeErr)
		}
		if decoder.Decode(new(any)) != io.EOF || state.Version != monitoringPolicyVersion || state.Revision < 0 {
			return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, fmt.Errorf("invalid monitoring policy state")
		}
		if state.History == nil {
			state.History = []MonitoringPolicyChange{}
		}
		return state, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, fmt.Errorf("read monitoring policy: %w", err)
	}

	marker, err := markerPath(provider, name)
	if err != nil {
		return MonitoringPolicy{}, err
	}
	info, err = os.Lstat(marker)
	if errors.Is(err, os.ErrNotExist) {
		return MonitoringPolicy{Version: monitoringPolicyVersion, History: []MonitoringPolicyChange{}}, nil
	}
	if err != nil {
		return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, fmt.Errorf("inspect monitoring marker: %w", err)
	}
	if !info.Mode().IsRegular() {
		return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true}, nil
	}
	return MonitoringPolicy{Version: monitoringPolicyVersion, Enabled: true, History: []MonitoringPolicyChange{}}, nil
}

// MonitoringOnly reports persisted policy. Filesystem errors fail closed.
func MonitoringOnly(provider, name string) (bool, error) {
	state, err := GetMonitoringPolicy(provider, name)
	if err != nil {
		return true, err
	}
	return state.Enabled, nil
}

func CheckExecution(provider, name string) error {
	active, err := MonitoringOnly(provider, name)
	if active {
		if err != nil {
			return fmt.Errorf("%w: %v", ErrMonitoringOnly, err)
		}
		return ErrMonitoringOnly
	}
	if err != nil {
		return fmt.Errorf("check monitoring policy: %w", err)
	}
	if _, err := readAdmissionState(); err != nil {
		// An unreadable admission state cannot prove that no writer is
		// reserved or in flight, so every execution path fails closed.
		return fmt.Errorf("check monitoring policy: %w: %v", ErrAdmissionUnavailable, err)
	}
	return nil
}

// SetMonitoringOnly is the compatibility entrypoint used by local commands
// and existing callers. Web mutations use UpdateMonitoringPolicy so their
// expected revision and authenticated actor are captured in the same record.
func SetMonitoringOnly(provider, name string, enabled bool) error {
	_, _, err := updateMonitoringPolicy(provider, name, enabled, nil, "system", time.Now().UTC())
	return err
}

// UpdateMonitoringPolicy applies a controller-authorized policy change only
// when expectedRevision matches the durable revision. Activation shares the
// cross-process admission lock and refuses active or reserved work.
func UpdateMonitoringPolicy(provider, name string, enabled bool, expectedRevision int64, actor string, changedAt time.Time) (MonitoringPolicy, bool, error) {
	if expectedRevision < 0 {
		return MonitoringPolicy{}, false, ErrInvalidMonitoringRevision
	}
	actor = strings.TrimSpace(actor)
	if actor == "" || len(actor) > 128 || strings.IndexFunc(actor, unicode.IsControl) >= 0 {
		return MonitoringPolicy{}, false, ErrInvalidMonitoringActor
	}
	return updateMonitoringPolicy(provider, name, enabled, &expectedRevision, actor, changedAt)
}

func updateMonitoringPolicy(provider, name string, enabled bool, expectedRevision *int64, actor string, changedAt time.Time) (MonitoringPolicy, bool, error) {
	path, err := policyPath(provider, name)
	if err != nil {
		return MonitoringPolicy{}, false, err
	}
	var result MonitoringPolicy
	var changed bool
	err = usagegen.WithLock(func() error {
		current, readErr := readMonitoringPolicy(provider, name)
		if readErr != nil {
			return readErr
		}
		result = current
		if expectedRevision != nil && current.Revision != *expectedRevision {
			result = current
			return ErrMonitoringPolicyConflict
		}
		if changedAt.IsZero() {
			changedAt = time.Now().UTC()
		} else {
			changedAt = changedAt.UTC()
		}
		if enabled {
			if busyErr := refuseActivationWhileBusy(provider, name); busyErr != nil {
				return busyErr
			}
		}
		if !enabled && !current.Enabled {
			// An already-disabled versioned policy can coexist with a stale
			// legacy marker left by an interrupted or older writer. A repeated
			// disable is the explicit repair action, so keep the compatibility
			// mirror in sync even when the authoritative value did not change.
			if err := syncLegacyMarker(provider, name, false); err != nil {
				return fmt.Errorf("repair disabled monitoring marker: %w", err)
			}
			result = current
			return nil
		}
		if enabled && current.Enabled {
			// Persist a revision-zero migration for an active legacy marker. This
			// makes later web changes compare against a durable state without
			// inventing an earlier actor or policy change.
			if current.Revision == 0 {
				if err := writeMonitoringPolicy(path, current); err != nil {
					return err
				}
			}
			result = current
			return nil
		}
		current.Version = monitoringPolicyVersion
		current.Enabled = enabled
		current.Revision++
		current.UpdatedAt = changedAt
		current.UpdatedBy = actor
		current.History = append(current.History, MonitoringPolicyChange{
			Revision:  current.Revision,
			Enabled:   enabled,
			Actor:     actor,
			ChangedAt: changedAt,
		})
		if err := writeMonitoringPolicy(path, current); err != nil {
			return err
		}
		// The versioned policy is authoritative. The empty marker remains a
		// compatibility mirror for older builds and tests; a mirror failure
		// cannot weaken the state read by current execution paths.
		_ = syncLegacyMarker(provider, name, enabled)
		result = current
		changed = true
		return nil
	})
	return result, changed, err
}

func syncLegacyMarker(provider, name string, enabled bool) error {
	marker, err := markerPath(provider, name)
	if err != nil {
		return err
	}
	if enabled {
		f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			info, statErr := os.Lstat(marker)
			if statErr != nil {
				return statErr
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("monitoring marker is not a regular file")
			}
			return nil
		}
		if err != nil {
			return err
		}
		return f.Close()
	}
	if err := os.Remove(marker); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func writeMonitoringPolicy(path string, state MonitoringPolicy) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if state.History == nil {
		state.History = []MonitoringPolicyChange{}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "monitoring-policy.tmp.*")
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
	if err := tmp.Sync(); err != nil {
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

// refuseActivationWhileBusy runs inside the admission lock and refuses
// activation when the profile has an active runtime session or any pending
// launch reservation. Read failures fail closed.
func refuseActivationWhileBusy(provider, name string) error {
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
		if strings.EqualFold(rec.Provider, provider) && rec.Profile == name {
			if rec.OpaqueChildren {
				return fmt.Errorf("%w: opaque launch reservation %s for %s:%s stays blocked because descendant absence is unproven; inspect its live verdict with `nexus control admission --list --verify`, and only when that verdict proves the subtree empty, clear it with `nexus control admission --clear %s --confirm`", ErrProfileBusy, rec.ID, provider, name, rec.ID)
			}
			return fmt.Errorf("%w: launch reservation pending for %s:%s", ErrProfileBusy, provider, name)
		}
	}
	active, err := activeSessionExists(provider, name)
	if err != nil {
		return fmt.Errorf("%w: read runtime registry: %v", ErrAdmissionUnavailable, err)
	}
	if active {
		return fmt.Errorf("%w: active session for %s:%s", ErrProfileBusy, provider, name)
	}
	return nil
}
