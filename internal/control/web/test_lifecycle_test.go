package web

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// serveForTest serves srv until the test ends and waits for Start to return.
// Start reads the data directory while it brings background services up, so a
// server that outlives its test writes into the directory of the next one.
// Call it after the test has set its data directory.
func serveForTest(t *testing.T, srv *Server) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); _ = srv.Start() }()
	t.Cleanup(func() {
		_ = srv.Shutdown(context.Background())
		<-done
	})
}

// resetProcessSingletons gives the test its own Nexus service and runtime
// registry. They are reset together because the service keeps the registry it
// was built with: resetting only one leaves a server listing runtimes from a
// different registry than the one Nexus writes to. Call it after the test has
// set its data directory.
func resetProcessSingletons(t *testing.T) {
	t.Helper()
	reset := func() {
		nexus.ResetDefaultForTest()
		registry.ResetDefaultRegistryForTest()
	}
	reset()
	t.Cleanup(reset)
}

func TestFixturesKeepNexusOnTheProcessRegistry(t *testing.T) {
	for name, fixture := range map[string]func(*testing.T){
		"nex conversation": func(t *testing.T) { nexDialogueFixture(t) },
		"project delete":   func(t *testing.T) { openTestWebProjectHarness(t) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NEXUS_DATA_DIR", t.TempDir())
			resetProcessSingletons(t)
			_ = nexus.Default()
			t.Run("fixture", fixture)
			if nexus.Default().RuntimeRegistry() != registry.DefaultRegistry() {
				t.Fatal("the fixture left Nexus on a registry the server no longer uses")
			}
		})
	}
}

func TestStartedServerDoesNotOutliveItsTest(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	resetProcessSingletons(t)
	for range 20 {
		t.Run("server", func(t *testing.T) { newStartedTestServer(t) })
		stacks := make([]byte, 4<<20)
		stacks = stacks[:runtime.Stack(stacks, true)]
		for _, goroutine := range strings.Split(string(stacks), "\n\n") {
			// The second form is a goroutine that has not reached Start yet.
			if strings.Contains(goroutine, "web.(*Server).Start(") || strings.Contains(goroutine, "web.newStartedTestServer") {
				t.Fatalf("the server is still running after its test ended:\n%s", goroutine)
			}
		}
	}
}
