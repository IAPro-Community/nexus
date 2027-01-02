package nexus

import (
	"context"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestPackageReadinessNamesEveryMissingField(t *testing.T) {
	ready := store.WorkPackage{ID: "s1", Title: "Code", Goal: "Change", AcceptanceCriteria: []string{"works"}, VerificationRequirements: []string{"go test ./..."}}
	if got := packageReadinessProblems(ready); len(got) != 0 {
		t.Fatalf("ready step = %v", got)
	}
	ready.VerificationRequirements = []string{" "}
	if got := packageReadinessProblems(ready); len(got) != 1 || got[0] != "is missing verification requirements" {
		t.Fatalf("step without a check = %v", got)
	}
	plan := store.WorkPlan{Phases: []store.PlanPhase{{Packages: []store.WorkPackage{{ID: "s2"}}}}}
	if got := validatePlanReadiness(plan); len(got) != 4 || !strings.HasPrefix(got[0], "flow step s2 is missing") {
		t.Fatalf("admission = %v", got)
	}
}

// The run refuses this plan, so the preview must not call it ready.
func TestPreviewIsNotReadyForAPlanTheRunRefuses(t *testing.T) {
	n := openTestNexus(t)
	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateProject(store.Project{Name: "Preview readiness", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := n.CreateWorkPlan(context.Background(), project.ID, "Plan", "", []store.PlanPhase{{
		ID: "phase", Title: "Build", Order: 1,
		Packages: []store.WorkPackage{{
			ID: "step", Title: "Build", Goal: "Build", Role: "implementer",
			AssignmentStrategy: "AUTO", AcceptanceCriteria: []string{"builds"},
		}},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := n.PreviewPlanExecution(context.Background(), plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Ready || !strings.Contains(strings.Join(preview.Blockers, "\n"), "is missing verification requirements") {
		t.Fatalf("ready=%t blockers=%v", preview.Ready, preview.Blockers)
	}
}
