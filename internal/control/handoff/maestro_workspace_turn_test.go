package handoff

import (
	"strings"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
)

func TestMaestroCompactRouteProjection(t *testing.T) {
	request := maestro.TurnRequest{SchemaVersion: 1, TurnID: "turn", SessionID: "chat", Provider: "opencode", CWD: t.TempDir(), Prompt: "review"}
	const route = `{"routingVersion":3,"complexity":"STANDARD","contextBudget":1200,"estimatedSkillTokens":200,"estimatedContextOverBudget":false,"allowSubagents":false,"skills":[{"id":"review","path":"/private/skill"}]}`
	p, err := decodeMaestroCompactRoute([]byte(route), request)
	if err != nil || p.ValidateFor(request) != nil || len(p.Skills) != 1 || p.Skills[0] != "review" || p.ContextBudget != 1200 || p.DispatchAllowed {
		t.Fatalf("unexpected projection: %+v %v", p, err)
	}
	for _, bad := range []string{
		`{}`,
		strings.Replace(route, `"allowSubagents":false,`, "", 1),
		strings.Replace(route, `"routingVersion":3`, `"routingVersion":2`, 1),
		strings.Replace(route, `"id":"review"`, `"id":"../secret"`, 1),
		strings.Replace(route, `"contextBudget":1200`, `"contextBudget":-1`, 1),
		route + "{}",
	} {
		if _, err := decodeMaestroCompactRoute([]byte(bad), request); err == nil {
			t.Fatal("invalid compact route accepted")
		}
	}
}
