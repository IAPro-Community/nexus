package registry

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// LabelForegroundAgent holds the agent a person typed into a shell. It is a
// label because terminals opened by an earlier Nexus rewrite the whole registry
// and drop the fields they do not know; labels survive.
const LabelForegroundAgent = "nexus.foreground_agent"

const (
	LoginComputer = "computer" // the login the person already had
	LoginNexus    = "nexus"    // one of the accounts of Nexus
)

// ForegroundAgent is the agent running in front of a project shell. It never
// carries its folder, environment or arguments.
type ForegroundAgent struct {
	ProviderID        string    `json:"provider_id"`
	ProviderSessionID string    `json:"provider_session_id,omitempty"`
	StartedAt         time.Time `json:"started_at"`
	Login             string    `json:"login"`
}

// Foreground returns the agent typed into this terminal, if one is running.
func (s RuntimeSession) Foreground() (ForegroundAgent, bool) {
	label := s.Labels[LabelForegroundAgent]
	if label == "" || !s.IsActive() {
		return ForegroundAgent{}, false
	}
	var agent ForegroundAgent
	if json.Unmarshal([]byte(label), &agent) != nil || strings.TrimSpace(agent.ProviderID) == "" {
		return ForegroundAgent{}, false
	}
	return agent, true
}

// AgentProvider names who works in this session: the agent typed into the
// terminal when there is one, otherwise what the session was started with.
func (s RuntimeSession) AgentProvider() string {
	if agent, ok := s.Foreground(); ok {
		return agent.ProviderID
	}
	return s.ProviderID
}

// SetForegroundAgent records the agent in front of a shell; nil removes it.
func (r *Registry) SetForegroundAgent(runtimeID string, agent *ForegroundAgent) error {
	value := ""
	if agent != nil {
		raw, err := json.Marshal(agent)
		if err != nil {
			return err
		}
		value = string(raw)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	found := false
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		s, ok := fresh[runtimeID]
		if !ok {
			return
		}
		found = true
		labels := make(map[string]string, len(s.Labels)+1)
		for key, current := range s.Labels {
			labels[key] = current
		}
		delete(labels, LabelForegroundAgent)
		if value != "" {
			labels[LabelForegroundAgent] = value
		}
		s.Labels = labels
		s.UpdatedAt = time.Now()
		fresh[runtimeID] = s
	})
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("runtime %q not found", runtimeID)
	}
	return nil
}
