package nexus

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// StopDelegatedRuntimes stops the provider process of one delegated turn. It
// returns nil only when no such process is alive, so a caller may tell the
// user that the agent stopped.
//
// runtimeID is the identity recorded when the process was launched. When the
// turn ended before that record existed, agentID and since find the processes
// the specialist started for this turn.
func (n *Nexus) StopDelegatedRuntimes(runtimeID, agentID string, since time.Time) error {
	runtimeID, agentID = strings.TrimSpace(runtimeID), strings.TrimSpace(agentID)
	var targets []registry.RuntimeSession
	switch {
	case runtimeID != "":
		if sess, ok := n.runtimeRegistry().Get(runtimeID); ok {
			targets = append(targets, sess)
		}
	case agentID != "":
		for _, sess := range n.runtimeRegistry().List() {
			if sess.AgentID == agentID && !sess.StartedAt.Before(since) {
				targets = append(targets, sess)
			}
		}
	}
	var failures []error
	for _, sess := range targets {
		if !sess.ProviderLive() && !sess.HostLive() {
			continue
		}
		if err := n.stopRuntime(sess.RuntimeID); err != nil {
			failures = append(failures, fmt.Errorf("stop delegated runtime %s: %w", sess.RuntimeID, err))
			continue
		}
		n.settleDelegatedAgent(sess)
	}
	return errors.Join(failures...)
}

// settleDelegatedAgent records that the specialist is free again. The turn
// that owned it cannot do so when its server process is gone.
func (n *Nexus) settleDelegatedAgent(sess registry.RuntimeSession) {
	if sess.AgentID == "" {
		return
	}
	st, err := n.OpenProject()
	if err != nil {
		return
	}
	gen, err := st.CurrentGeneration(sess.AgentID)
	if err != nil || gen.RuntimeID != sess.RuntimeID {
		return
	}
	_ = st.StopGeneration(gen.ID, time.Now().UTC())
	agent, err := st.GetAgent(sess.AgentID, "")
	if err != nil {
		return
	}
	agent.Status = store.AgentStopped
	_ = st.UpdateAgent(agent)
	n.notifyAgentState(agent.ID, agent.Status)
}
