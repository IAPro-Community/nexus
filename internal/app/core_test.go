package app

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestCoreStopRunsNexusShutdownAfterHTTPShutdownFailure(t *testing.T) {
	serverErr := errors.New("http shutdown deadline")
	nexusErr := errors.New("nexus shutdown deadline")
	nexusCalled := false
	err := stopCoreServices(context.Background(),
		func(context.Context) error { return serverErr },
		func(context.Context) error {
			nexusCalled = true
			return nexusErr
		},
	)
	if !nexusCalled {
		t.Fatal("Nexus shutdown must run even when HTTP shutdown fails")
	}
	if !errors.Is(err, serverErr) || !errors.Is(err, nexusErr) {
		t.Fatalf("Core stop must preserve both shutdown errors, got %v", err)
	}
}

func TestCoreLifecycle(t *testing.T) {
	// Keep the lifecycle test hermetic: the default-on SDK composition would
	// otherwise touch the real OS keyring and the developer installation lock.
	t.Setenv("NEXUS_REMOTE_CONNECT_SDK", "0")
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	nexus.ResetDefaultForTest()
	t.Cleanup(nexus.ResetDefaultForTest)
	// Account for a fresh database and all migrations before timing the HTTP lifecycle.
	if nexus.Default().Store() == nil {
		t.Fatal("failed to initialize isolated store")
	}
	core, err := NewCore(CoreConfig{
		Host:   "127.0.0.1",
		Port:   0, // ephemeral port
		NoOpen: true,
	})
	if err != nil {
		t.Fatalf("failed to create Core: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errChan := make(chan error, 1)
	go func() {
		errChan <- core.Start(ctx)
	}()

	select {
	case <-core.Ready():
		// Core is listening
	case err := <-errChan:
		t.Fatalf("Core exited before readiness: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Core to be ready")
	}

	url := core.URL()
	if url == "" {
		t.Fatal("expected non-empty URL")
	}

	resp, err := http.Get(url + "/api/v1/health")
	if err != nil {
		t.Fatalf("health check failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}

	// Test graceful shutdown
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer stopCancel()
	if err := core.Stop(stopCtx); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
}
