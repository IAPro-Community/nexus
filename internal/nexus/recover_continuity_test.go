package nexus

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/host"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type recordingContinuityLauncher struct {
	opts []launcher.LaunchOptions
}

func (l *recordingContinuityLauncher) Launch(_ context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	l.opts = append(l.opts, opts)
	id := opts.RuntimeID
	if id == "" {
		id = "rt_recorded"
	}
	sess := &registry.RuntimeSession{
		RuntimeID:         id,
		AgentID:           opts.AgentID,
		Title:             opts.Title,
		ProviderID:        opts.ProviderID,
		ProfileID:         opts.ProfileID,
		ProviderSessionID: opts.ProviderSessionID,
		Workspace:         opts.Workspace,
		Labels:            opts.Labels,
		State:             registry.StateRunning,
		Transport:         "mock",
		StartedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}
	_ = registry.DefaultRegistry().Register(*sess)
	return sess, nil
}

func (l *recordingContinuityLauncher) Stop(runtimeID string) error {
	return registry.DefaultRegistry().UpdateState(runtimeID, registry.StateStopped)
}

func TestRecoverAgent_SyncsDiscoveredSessionIDAndResumesUnderAutoPolicy(t *testing.T) {
	n := openTestNexus(t)
	rec := &recordingContinuityLauncher{}
	n.launcher = rec
	drivers := driver.NewRegistry()
	drivers.Register(driver.NewFakeDriver())
	n.drivers = drivers

	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	projDir := t.TempDir()
	proj, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: projDir})
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: proj.ID, Name: "Dev", Status: store.AgentRecoverable})
	if err != nil {
		t.Fatal(err)
	}
	rev, err := st.AddRevision(agent.ID, `{"provider":"fake","profile":"default","continuity_policy":"auto"}`)
	if err != nil {
		t.Fatal(err)
	}
	agent.CurrentRevisionID = rev.ID
	if err := st.UpdateAgent(agent); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddGeneration(store.RuntimeGeneration{
		AgentID: agent.ID, RevisionID: rev.ID, RuntimeID: "rt_prev",
		Provider: "fake", Profile: "default", ProviderSession: "",
		StartedAt: time.Now().UTC(), State: "STOPPED",
	}); err != nil {
		t.Fatal(err)
	}
	// Simulate SessionHost discovering a provider session ID in runtimes.json only.
	if err := registry.DefaultRegistry().Register(registry.RuntimeSession{
		RuntimeID: "rt_prev", ProviderID: "fake", ProfileID: "default",
		ProviderSessionID: "sess-discovered-99", State: registry.StateStale,
	}); err != nil {
		t.Fatal(err)
	}

	recovered, err := n.RecoverAgent(context.Background(), agent.ID)
	if err != nil {
		t.Fatalf("RecoverAgent: %v", err)
	}
	if recovered.ProviderSessionID != "sess-discovered-99" {
		t.Fatalf("recovered ProviderSessionID = %q, want sess-discovered-99", recovered.ProviderSessionID)
	}
	if len(rec.opts) != 1 || !reflect.DeepEqual(rec.opts[0].Args, []string{"resume", "sess-discovered-99"}) {
		t.Fatalf("expected resume args [resume sess-discovered-99], got %+v", rec.opts)
	}
	prevGen, err := st.GenerationByRuntimeID("rt_prev")
	if err != nil || prevGen.ProviderSession != "sess-discovered-99" {
		t.Fatalf("expected previous generation to sync discovered session ID, got %q (%v)", prevGen.ProviderSession, err)
	}
	curGen, err := st.CurrentGeneration(agent.ID)
	if err != nil || curGen.Continuity != store.ContinuityNativeResumeUnverified {
		t.Fatalf("expected continuity %q, got %q (%v)", store.ContinuityNativeResumeUnverified, curGen.Continuity, err)
	}
}

func TestStartProjectShellWithOptions_RestoresAndConfinesCwd(t *testing.T) {
	n := openTestNexus(t)
	rec := &recordingContinuityLauncher{}
	n.launcher = rec
	drivers := driver.NewRegistry()
	drivers.Register(driver.NewFakeDriver())
	n.drivers = drivers

	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	projDir := t.TempDir()
	subDir := filepath.Join(projDir, "web")
	outsideDir := t.TempDir()
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	proj, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: projDir})
	if err != nil {
		t.Fatal(err)
	}
	dataDir, err := config.DataDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := host.SaveTerminalSnapshot(dataDir, "slot-web", host.TerminalSnapshotMeta{
		SlotID: "slot-web", ProjectID: proj.ID, Title: "Web Dev", LastCwd: subDir,
	}, []byte("ready\r\n")); err != nil {
		t.Fatal(err)
	}

	sess, restoredCwd, err := n.StartProjectShellWithOptions(context.Background(), proj.ID, ProjectShellOptions{
		SlotID:          "slot-web",
		RestoreSnapshot: true,
		StartupCommand:  "npm run dev",
	})
	if err != nil {
		t.Fatalf("StartProjectShellWithOptions restore: %v", err)
	}
	evalSub, _ := filepath.EvalSymlinks(subDir)
	if restoredCwd != evalSub || sess.Workspace != evalSub {
		t.Fatalf("expected restored subdir %q, got cwd=%q workspace=%q", evalSub, restoredCwd, sess.Workspace)
	}
	if sess.Title != "Web Dev" || sess.Labels[registry.LabelShellSlot] != "slot-web" ||
		sess.Labels[registry.LabelRestoreSnapshot] != "1" ||
		sess.Labels[registry.LabelStartupCommand] != "npm run dev" ||
		sess.Labels[registry.LabelRunStartupCommand] != "1" {
		t.Fatalf("unexpected shell metadata/labels: title=%q labels=%#v", sess.Title, sess.Labels)
	}

	_, fallbackCwd, err := n.StartProjectShellWithOptions(context.Background(), proj.ID, ProjectShellOptions{
		SlotID: "slot-escape",
		Cwd:    outsideDir,
	})
	if err != nil {
		t.Fatalf("StartProjectShellWithOptions escape check: %v", err)
	}
	if fallbackCwd != filepath.Clean(projDir) {
		t.Fatalf("expected outside cwd to fall back to project root %q, got %q", projDir, fallbackCwd)
	}
}
