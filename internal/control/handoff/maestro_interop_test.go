package handoff

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// Opt in with a local Bridge that supports plans.routePreview. Run with an
// isolated HOME and no provider CLIs. Never call runs.submit or start a worker.
func TestMaestroInstalledRoutingPreview(t *testing.T) {
	bin := os.Getenv("NEXUS_MAESTRO_DURABLE_TEST_PATH")
	if bin == "" {
		t.Skip("requires an installed durable Maestro Bridge")
	}
	t.Setenv("NEXUS_MAESTRO_BIN", bin)
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-b", "review")
	git("-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "fixture")
	content := "Review the project documentation and describe the expected setup."
	request := MaestroRoutePreviewRequest{
		ArtifactID: "prompt-local", Version: 1, Content: content, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(content))),
		Proposal:    json.RawMessage(`{"tasks":[{"id":"documentation","title":"Review project setup","objective":"Review project documentation and list the setup steps","acceptanceCriteria":["Provide reproducible instructions for the setup"]}]}`),
		Assignments: []MaestroWorkAssignment{{TaskID: "documentation", ProviderID: "codex", Sandbox: "read-only", WorktreePath: root}},
	}
	preview, err := FetchMaestroRoutePreview(t.Context(), root, request)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.PreviewOnly || preview.Executable || preview.Ready || preview.Reviewable() || len(preview.Assignments) != 1 {
		t.Fatal("an isolated project without a provider must stay blocked")
	}
	row := preview.Assignments[0]
	if row.Branch != "review" || row.HeadCommit == "" || row.WorkspaceID == "" || row.Status != "BLOCKED" {
		t.Fatalf("expected a blocked route with Git identity, status=%s code=%s", row.Status, row.Code)
	}
}
