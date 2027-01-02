package nexus

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestOnlySessionsOpenedInNexusCauseNotices(t *testing.T) {
	outside := func(id, terminal string) registry.RuntimeSession {
		return registry.RuntimeSession{RuntimeID: id, Labels: map[string]string{
			registry.LabelScope: registry.ScopeProvider, registry.LabelOpenedIn: terminal,
		}}
	}
	withProject := outside("herdr-in-a-known-folder", "")
	withProject.ProjectID = "p1"
	got := OpenedInNexus([]registry.RuntimeSession{
		outside("herdr", ""), withProject, outside("terminal-is-gone", "old"),
		{RuntimeID: "shell", ProjectID: "p1", ProjectName: "Loja"},
		{RuntimeID: "agent", ProjectID: "p1", AgentID: "a"},
		outside("typed-in-shell", "shell"),
	})
	if len(got) != 3 || got[0].RuntimeID != "shell" || got[1].RuntimeID != "agent" || got[2].RuntimeID != "typed-in-shell" {
		t.Fatalf("kept %+v", got)
	}
	if got[2].ProjectID != "p1" || got[2].ProjectName != "Loja" {
		t.Fatalf("an agent typed into a project terminal belongs to that project: %+v", got[2])
	}
}
