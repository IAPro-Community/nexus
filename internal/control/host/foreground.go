package host

import (
	"bytes"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// foregroundInterval paces the look at what runs in front of a shell.
var foregroundInterval = 2 * time.Second

// foregroundWatch follows the agent a person typed into a project shell. Its
// lock comes before the detector's and the host's, never after them.
type foregroundWatch struct {
	mu       sync.Mutex
	find     func(shellPID int) (driver.TypedAgent, bool)
	agent    driver.TypedAgent
	present  bool
	known    registry.ForegroundAgent
	provenAt time.Time
	unsaved  bool               // the last change did not reach the registry
	registry *registry.Registry // replaced in tests
}

// watchesForeground is true only for shells of a project: notices are about
// what was opened in Nexus.
func (sh *SessionHost) watchesForeground() bool {
	return isShellProvider(sh.session.ProviderID) && strings.TrimSpace(sh.session.ProjectID) != ""
}

func (sh *SessionHost) runForegroundLoop() {
	ticker := time.NewTicker(foregroundInterval)
	defer ticker.Stop()
	for {
		select {
		case <-sh.doneChan:
			return
		case <-sh.stopChan:
			return
		case <-ticker.C:
			sh.refreshForeground()
		}
	}
}

// refreshForeground looks at the terminal now and records what changed. It only
// reads the process table; nothing is written to the terminal.
func (sh *SessionHost) refreshForeground() {
	sh.mu.RLock()
	watches, pid := sh.watchesForeground(), sh.session.PID
	sh.mu.RUnlock()
	if !watches || pid <= 0 {
		return
	}
	w := &sh.foreground
	w.mu.Lock()
	defer w.mu.Unlock()
	find := w.find
	if find == nil {
		find = driver.FindTypedAgent
	}
	agent, present := find(pid)
	same := present && w.present && agent.PID == w.agent.PID && agent.Start == w.agent.Start
	if !present && !w.present {
		if w.unsaved {
			sh.recordForeground(nil)
		}
		return
	}
	if !same {
		w.agent, w.present, w.provenAt = agent, present, time.Time{}
		w.known = registry.ForegroundAgent{ProviderID: agent.ProviderID, StartedAt: agent.StartedAt, Login: agent.Login}
		if sh.detector != nil {
			// Before the record changes: a question never outlives its agent.
			sh.detector.SetForeground(agent.ProviderID)
		}
		if !present {
			sh.recordForeground(nil)
			return
		}
	}
	id := w.known.ProviderSessionID
	if id == "" || time.Since(w.provenAt) >= sessionProofInterval {
		if proven := agent.SessionID(); proven != "" {
			id, w.provenAt = proven, time.Now()
		}
	}
	if !same || w.unsaved || id != w.known.ProviderSessionID {
		w.known.ProviderSessionID = id
		known := w.known
		sh.recordForeground(&known)
	}
}

func (sh *SessionHost) hasForegroundAgent() bool {
	sh.foreground.mu.Lock()
	defer sh.foreground.mu.Unlock()
	return sh.foreground.present
}

// recordForeground runs with foreground.mu held. A write that fails is tried
// again at the next look, or the terminal would show a gone agent for good.
func (sh *SessionHost) recordForeground(agent *registry.ForegroundAgent) {
	target := sh.foreground.registry
	if target == nil {
		target = sh.registry
	}
	sh.foreground.unsaved = target.SetForegroundAgent(sh.session.RuntimeID, agent) != nil
}

var osc7501Prefix = []byte("\x1b]7501;")

// observeForeground looks at the terminal before a status message is read, so
// that the message is credited to who wrote it.
func (sh *SessionHost) observeForeground(chunk []byte) {
	if sh.watchesForeground() {
		sh.screen.follow(chunk)
	}
	if bytes.Contains(chunk, osc7501Prefix) {
		sh.refreshForeground()
	}
}
