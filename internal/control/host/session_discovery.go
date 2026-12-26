package host

import (
	"context"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

// Session discovery pacing. The poll interval must stay well below a quota
// monitor tick so continuity preflight can rely on a discovered session id,
// while remaining cheap enough to run for the whole session lifetime.
var (
	sessionDiscoveryPollInterval = 2 * time.Second
	sessionDiscoveryProbeTimeout = 5 * time.Second
	// sessionProofInterval paces re-proving once a binding is confirmed.
	sessionProofInterval = 5 * time.Second
)

// SessionIDDiscovererFunc probes the provider's own session store for the live
// provider session id of this runtime. Implementations must be read-only
// observers: no PTY writes, no profile mutations, and no contention with the
// interactive TUI. An empty id means "not observed yet"; the host keeps
// polling until the id appears or the host lifecycle ends.
type SessionIDDiscovererFunc func(ctx context.Context, session registry.RuntimeSession, startedAt time.Time) (string, error)

// SessionIDProverFunc returns the session id proven to belong to the runtime's
// process, or an empty id when nothing can be proven yet.
type SessionIDProverFunc func(ctx context.Context, session registry.RuntimeSession) (string, error)

// discoverProviderSessionID keeps the provider session id of a PTY runtime.
// Structured backends learn the id from the provider protocol and set it
// themselves. A proof bound to the process is followed for the whole session; a
// filesystem guess only fills the gap until then. It never touches the input
// path and never writes to the provider PTY.
func (sh *SessionHost) discoverProviderSessionID(startedAt time.Time) {
	proven := ""
	for {
		select {
		case <-sh.stopChan:
			return
		case <-sh.doneChan:
			return
		default:
		}

		sh.mu.RLock()
		session := sh.session
		sh.mu.RUnlock()

		if sh.cfg.SessionIDProver != nil {
			id, alive := sh.probeSessionID(func(ctx context.Context) (string, error) {
				return sh.cfg.SessionIDProver(ctx, session)
			})
			if !alive {
				return
			}
			if id != "" && id != proven && sh.bindSessionID(id, "process", "confirmed") {
				proven = id
			}
		}

		sh.mu.RLock()
		known := strings.TrimSpace(sh.session.ProviderSessionID) != ""
		sh.mu.RUnlock()
		if !known && sh.cfg.SessionIDDiscoverer != nil {
			id, alive := sh.probeSessionID(func(ctx context.Context) (string, error) {
				return sh.cfg.SessionIDDiscoverer(ctx, session, startedAt)
			})
			if !alive {
				return
			}
			// A filesystem scan guessed this id: inferred, never enough to
			// authorize an unattended account switch.
			if id != "" {
				known = sh.bindSessionID(id, "filesystem", "inferred")
			}
		}
		if known && sh.cfg.SessionIDProver == nil {
			// A structured backend or an earlier discovery already owns it.
			return
		}

		wait := sessionDiscoveryPollInterval
		if proven != "" {
			wait = sessionProofInterval
		}
		select {
		case <-sh.stopChan:
			return
		case <-sh.doneChan:
			return
		case <-time.After(wait):
		}
	}
}

// probeSessionID runs one read-only probe tied to the host lifecycle: a session
// store walk must never outlive a stopped host. It reports false when the host
// ended; the abandoned probe finishes on its own.
func (sh *SessionHost) probeSessionID(probe func(context.Context) (string, error)) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), sessionDiscoveryProbeTimeout)
	defer cancel()
	probeDone := make(chan struct{})
	var id string
	var err error
	go func() {
		defer close(probeDone)
		id, err = probe(ctx)
	}()
	select {
	case <-probeDone:
	case <-sh.stopChan:
		return "", false
	case <-sh.doneChan:
		return "", false
	}
	if err != nil {
		return "", true
	}
	return strings.TrimSpace(id), true
}

// bindSessionID persists the id with how it was learned. A guess never replaces
// a known id; a proof does.
func (sh *SessionHost) bindSessionID(id, via, confidence string) bool {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if confidence != "confirmed" && strings.TrimSpace(sh.session.ProviderSessionID) != "" {
		return true
	}
	if err := sh.registry.UpdateProviderSessionBinding(sh.session.RuntimeID, id, via, confidence); err != nil {
		return false
	}
	labels := make(map[string]string, len(sh.session.Labels)+2)
	for key, value := range sh.session.Labels {
		labels[key] = value
	}
	labels["nexus.session_binding"] = confidence
	labels["nexus.session_binding_source"] = via
	sh.session.Labels = labels
	sh.session.ProviderSessionID = id
	nexusruntime.TraceTerminalBytes(sh.session.RuntimeID, "host.session_discovered", []byte(id))
	return true
}
