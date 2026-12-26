package scheduler

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// reservationTTL covers the gap between choosing an account and the session
// showing up in the runtime registry.
const reservationTTL = 30 * time.Second

var reservationNow = time.Now

type launchReservation struct {
	Key      string    `json:"key"`
	Launcher int       `json:"launcher"`
	Until    time.Time `json:"until"`
}

// SelectReserved runs a selection that is about to launch. Claims of other
// launchers count as open sessions and the winner is claimed before any other
// launcher can choose, so simultaneous launches spread. A state failure only
// loses that spreading: the selection still runs.
func (s *Selector) SelectReserved(provider string, choose func() (*SelectionResult, error)) (*SelectionResult, error) {
	stateDir, err := config.StateDir()
	if err != nil || os.MkdirAll(stateDir, 0o700) != nil {
		return choose()
	}
	path := filepath.Join(stateDir, "launch-reservations.json")
	unlock, err := acquireRotationLock(path + ".lock")
	if err != nil {
		return choose()
	}
	defer func() { _ = unlock() }()

	launcher := s.launcherID
	if launcher == 0 {
		launcher = os.Getpid()
	}
	var stored, live []launchReservation
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &stored)
	}
	base := s.load
	load := maps.Clone(base)
	if load == nil {
		load = map[string]int{}
	}
	for _, r := range stored {
		if r.Launcher != launcher && r.Until.After(reservationNow()) {
			live = append(live, r)
			load[r.Key]++
		}
	}
	s.load = load
	result, err := choose()
	s.load = base
	if err == nil && result != nil && result.SelectedProfile != nil {
		live = append(live, launchReservation{
			Key:      provider + ":" + result.SelectedProfile.Name,
			Launcher: launcher,
			Until:    reservationNow().Add(reservationTTL),
		})
		if raw, marshalErr := json.Marshal(live); marshalErr == nil {
			_ = os.WriteFile(path, raw, 0o600)
		}
	}
	return result, err
}
