package nexus

import "github.com/IAPro-Community/nexus/internal/control/registry"

// OpenedInNexus keeps the sessions notices are about: the ones started from
// Nexus, and agents typed into a terminal that Nexus opened. An agent started
// with "nexus claude" in any other terminal, or by another program, belongs to
// whoever opened it and stays silent.
func OpenedInNexus(sessions []registry.RuntimeSession) []registry.RuntimeSession {
	byID := make(map[string]registry.RuntimeSession, len(sessions))
	for _, sess := range sessions {
		byID[sess.RuntimeID] = sess
	}
	kept := make([]registry.RuntimeSession, 0, len(sessions))
	for _, sess := range sessions {
		if sess.Labels[registry.LabelScope] == registry.ScopeProvider {
			terminal, ok := byID[sess.Labels[registry.LabelOpenedIn]]
			if !ok || terminal.ProjectID == "" {
				continue
			}
			sess.ProjectID, sess.ProjectName = terminal.ProjectID, terminal.ProjectName
		}
		kept = append(kept, sess)
	}
	return kept
}
