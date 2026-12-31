package desktop

import (
	"context"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func startCore(t *testing.T) *web.Server {
	t.Helper()
	srv, err := web.NewServer(web.ServerOptions{Host: "127.0.0.1", Port: 0, DisableHostsFile: true})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Start() }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		// The Core opened the database in the test folder, and Windows refuses
		// to delete a file that is still open.
		nexus.Default().Shutdown()
	})
	return srv
}

// The window keeps the session it opened with. After the service forgets it,
// the app must be able to get another one by itself.
func TestRefreshBootstrapReplacesASessionTheCoreForgot(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	srv := startCore(t)
	app := NewApp(nil, nil, BootstrapInfo{ServerURL: srv.URL(), SessionToken: "forgotten", CSRFToken: "old"})

	var info BootstrapInfo
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if info, err = app.RefreshBootstrapFromCore(); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	if info.ServerURL != srv.URL() || info.SessionToken == "" || info.SessionToken == "forgotten" || info.CSRFToken == "old" {
		t.Fatalf("session was not replaced: url=%q", info.ServerURL)
	}
	if app.GetBootstrapInfo() != info {
		t.Fatal("the new session was not kept for the other windows")
	}
}
