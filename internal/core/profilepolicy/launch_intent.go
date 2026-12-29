package profilepolicy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

// launchIntentDirName holds one file per direct launch whose provider PID is
// not in its reservation yet. The files live beside the admission state, not
// inside it: older builds decode that state strictly and would fail closed on
// an unknown field.
const launchIntentDirName = "monitoring-launch"

// ActiveLaunch closes the window between starting a provider and recording its
// PID. The intent is durable before the process can exist, so a Nexus killed in
// that window leaves something to check instead of a reservation that looks
// idle. See launchIntentProvesNoProvider for the check on each platform.
type ActiveLaunch struct {
	mu      sync.Mutex
	intents []activeLaunchIntent
}

type activeLaunchIntent struct {
	admission *Admission
	path      string
	file      *os.File
}

// BeginActiveLaunch declares that cmd is about to start for the reservations
// this process holds on the profile. Without a reservation (logins, probes) it
// does nothing. Call it right before Start, then Started with the real PID, and
// Finish once the process was waited for or never started.
func BeginActiveLaunch(provider, name string, cmd *exec.Cmd) (*ActiveLaunch, error) {
	launch := &ActiveLaunch{}
	for _, admission := range ActiveAdmissions(provider, name) {
		intent, err := beginLaunchIntent(admission)
		if err != nil {
			launch.Finish()
			return nil, fmt.Errorf("record provider launch: %w", err)
		}
		if intent == nil {
			continue
		}
		launch.intents = append(launch.intents, *intent)
		inheritLaunchIntent(cmd, intent.file)
	}
	return launch, nil
}

func beginLaunchIntent(admission *Admission) (*activeLaunchIntent, error) {
	dir, err := launchIntentDir()
	if err != nil {
		return nil, err
	}
	nonce, err := randomAdmissionID()
	if err != nil {
		return nil, err
	}
	var intent *activeLaunchIntent
	err = usagegen.WithLock(func() error {
		st, err := readAdmissionState()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAdmissionUnavailable, err)
		}
		for _, rec := range st.Admissions {
			if rec.ID != admission.id || rec.HandedOff {
				continue
			}
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			path := filepath.Join(dir, rec.ID+"."+nonce)
			file, err := createLaunchIntent(path)
			if err != nil {
				_ = os.Remove(path)
				return err
			}
			intent = &activeLaunchIntent{admission: admission, path: path, file: file}
			return nil
		}
		return nil
	})
	return intent, err
}

// Started records the provider PID and then drops the intent it replaces. When
// recording fails the intent stays, so the reservation remains checkable.
func (l *ActiveLaunch) Started(pid int) {
	if l == nil || pid <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	kept := l.intents[:0]
	for _, intent := range l.intents {
		if err := intent.admission.RecordExecutionProcess(pid); err != nil {
			kept = append(kept, intent)
			continue
		}
		intent.drop()
	}
	l.intents = kept
}

// Finish drops every remaining intent. It is idempotent.
func (l *ActiveLaunch) Finish() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, intent := range l.intents {
		intent.drop()
	}
	l.intents = nil
}

// drop only closes this process's descriptor. An explicit unlock would also
// release the lock a running provider inherited.
func (i activeLaunchIntent) drop() {
	_ = i.file.Close()
	_ = os.Remove(i.path)
}

func launchIntentDir() (string, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dataDir, launchIntentDirName), nil
}

// launchIntentPaths lists the intents of one reservation.
func launchIntentPaths(admissionID string) ([]string, error) {
	dir, err := launchIntentDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), admissionID+".") {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return paths, nil
}

// launchMayHaveProvider reports whether a provider may exist that the
// reservation never recorded. While the owner lives it is still between
// declaring the launch and recording the PID. Unreadable evidence counts as a
// possible provider.
func launchMayHaveProvider(rec admissionRecord) bool {
	paths, err := launchIntentPaths(rec.ID)
	if err != nil {
		return true
	}
	if len(paths) == 0 {
		return false
	}
	if !processGone(rec.Owner.PID, rec.Owner.Generation) {
		return true
	}
	for _, path := range paths {
		if !launchIntentProvesNoProvider(path, rec.Owner) {
			return true
		}
	}
	return false
}

// removeLaunchIntents deletes the intents of reservations that were already
// removed from the durable state.
func removeLaunchIntents(released []admissionRecord) {
	for _, rec := range released {
		paths, err := launchIntentPaths(rec.ID)
		if err != nil {
			continue
		}
		for _, path := range paths {
			_ = os.Remove(path)
		}
	}
}
