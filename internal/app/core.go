package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

// CoreConfig encapsulates runtime options for the reusable Nexus Core.
type CoreConfig struct {
	Host              string
	Port              int
	URLHost           string
	NoOpen            bool
	Remote            bool
	ManagerInternal   bool
	ManagerAllowCIDRs []string
	// DisableHostsFile prevents embedded/native surfaces from requiring
	// administrator privileges just to register the optional nexus.localhost alias.
	DisableHostsFile   bool
	Language           string
	TunnelHost         string // Cloudflare Quick Tunnel public hostname
	RemotePresence     web.RemotePresencePublisher
	RemoteConnect      web.RemoteConnectHost
	RemoteConnectOwner http.Handler
}

// Core encapsulates the entire Nexus backend and control server lifecycle.
// It is shared between the CLI ('nexus web' / 'nexus serve') and the native Desktop shell.
type Core struct {
	mu        sync.Mutex
	cfg       CoreConfig
	server    *web.Server
	readyChan chan struct{}
	stopChan  chan struct{}
	stopped   bool
}

// NewCore initializes the Nexus Core instance without starting background listeners.
func NewCore(cfg CoreConfig) (*Core, error) {
	// Desktop and HUD are opened from the menu, with no shell profile on PATH.
	nexusruntime.EnsureCLIPath()
	initRegistry()
	appCfg, _ := config.LoadConfig()
	lang := cfg.Language
	if lang == "" {
		lang = appCfg.Language
	}
	localization.Set(localization.Resolve("", lang))

	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}

	return &Core{
		cfg:       cfg,
		readyChan: make(chan struct{}),
		stopChan:  make(chan struct{}),
	}, nil
}

// Start launches the Nexus Control API server and signals Ready() when listening.
func (c *Core) Start(ctx context.Context) error {
	web.HoldTunnelToken() // before any child process can inherit it
	if !c.cfg.ManagerInternal {
		nexus.Default().StartQuotaMonitor(ctx)
		nexus.Default().StartCapacityMonitor(ctx)
		nexus.Default().StartLocalUsage(ctx)
	}
	c.mu.Lock()
	presence := c.cfg.RemotePresence
	if !c.cfg.ManagerInternal && presence == nil && c.cfg.RemoteConnect == nil {
		presence = defaultRemotePresence(nexus.Default().Store())
	}
	srv, err := web.NewServer(web.ServerOptions{
		Host:               c.cfg.Host,
		Port:               c.cfg.Port,
		URLHost:            c.cfg.URLHost,
		NoOpen:             c.cfg.NoOpen,
		Remote:             c.cfg.Remote,
		ManagerInternal:    c.cfg.ManagerInternal,
		ManagerAllowCIDRs:  c.cfg.ManagerAllowCIDRs,
		DisableHostsFile:   c.cfg.DisableHostsFile,
		TunnelHost:         c.cfg.TunnelHost,
		RemotePresence:     presence,
		RemoteConnect:      c.cfg.RemoteConnect,
		RemoteConnectOwner: c.cfg.RemoteConnectOwner,
	})
	if err != nil {
		c.mu.Unlock()
		return fmt.Errorf("failed to start Nexus Core server: %w", err)
	}
	c.server = srv
	close(c.readyChan)
	c.mu.Unlock()

	// The SDK Remote Connect host is composed asynchronously behind the
	// explicit opt-in flag. The OS credential store can block without a
	// cancellable deadline, so composition must never delay server readiness:
	// the legacy remote access flow stays untouched until installation.
	if !c.cfg.ManagerInternal {
		composeRemoteConnectForStartup(ctx, c.server, nexus.Default().Store())
	}

	if !c.cfg.ManagerInternal && os.Getenv("NEXUS_DISABLE_ORPHAN_REAP") != "1" {
		go func() {
			if reg := nexus.Default().RuntimeRegistry(); reg != nil {
				_ = launcher.ReapOrphanHosts(reg.List())
			}
		}()
	}

	// If a context was provided, wait for context cancellation in background
	go func() {
		select {
		case <-ctx.Done():
			_ = c.Stop(context.Background())
		case <-c.stopChan:
		}
	}()

	return srv.Start()
}

// Ready returns a channel that is closed as soon as the Core server is bound and ready for requests.
func (c *Core) Ready() <-chan struct{} {
	return c.readyChan
}

// URL returns the base loopback URL of the running server.
func (c *Core) URL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server == nil {
		return ""
	}
	return c.server.URL()
}

// BootstrapURL returns the authenticated one-time bootstrap URL.
func (c *Core) BootstrapURL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server == nil {
		return ""
	}
	return c.server.BootstrapURL()
}

// Handler returns the HTTP handler of the underlying Nexus Core server.
func (c *Core) Handler() http.Handler {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server == nil {
		return nil
	}
	return c.server.Handler()
}

// CreateDesktopSession provisions a pre-authenticated session for the native desktop shell.
func (c *Core) CreateDesktopSession() (*web.Session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server == nil {
		return nil, fmt.Errorf("nexus core server not initialized")
	}
	return c.server.CreateDesktopSession()
}

// AttachRemoteTunnel connects a CLI-owned cloudflared process to the shared
// Web server lifecycle, so Settings can issue fresh invitations for CLI tunnels.
func (c *Core) AttachRemoteTunnel(tunnel *web.Tunnel) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server == nil {
		return fmt.Errorf("nexus core server not initialized")
	}
	return c.server.AttachExternalTunnel(tunnel)
}

// NewRemoteInvitationURL generates a distinct one-time login for the CLI to
// print, rather than reusing the process-wide bootstrap token.
func (c *Core) NewRemoteInvitationURL() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server == nil {
		return "", fmt.Errorf("nexus core server not initialized")
	}
	_, inviteURL, _, err := c.server.NewTunnelInviteURL()
	return inviteURL, err
}

// Stop gracefully shuts down the Core server and clears loopback state.
func (c *Core) Stop(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	c.mu.Lock()
	if !c.stopped {
		c.stopped = true
		close(c.stopChan)
	}
	srv := c.server
	c.mu.Unlock()

	return stopCoreServices(ctx, func(context.Context) error {
		if srv == nil {
			return nil
		}
		srv.StopChatAgents()
		shutdownCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown Core HTTP server: %w", err)
		}
		return nil
	}, func(context.Context) error {
		// HTTP shutdown may use its own short deadline. Nexus still gets a fresh
		// bounded window to join providers and close durable state safely.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return nexus.Default().ShutdownContext(shutdownCtx)
	})
}

func stopCoreServices(ctx context.Context, stopServer, stopNexus func(context.Context) error) error {
	var serverErr, nexusErr error
	if stopServer != nil {
		serverErr = stopServer(ctx)
	}
	if stopNexus != nil {
		nexusErr = stopNexus(ctx)
	}
	return errors.Join(serverErr, nexusErr)
}

// HasActiveWork returns true if any agent or mission is actively running.
func (c *Core) HasActiveWork() (bool, string) {
	n := nexus.Default()
	if n == nil {
		return false, ""
	}
	missionsEnabled := nexus.AdvancedFeatureEnabled(nexus.FeatureMissions)
	var st *store.Store
	if missionsEnabled {
		st = n.Store()
	}
	return hasActiveWorkIn(n.RuntimeRegistry(), st, missionsEnabled)
}

func hasActiveWorkIn(reg *registry.Registry, st *store.Store, missionsEnabled bool) (bool, string) {
	if reg != nil {
		if active := reg.ListActive(); len(active) > 0 {
			return true, fmt.Sprintf("%d active agent runtime(s) running", len(active))
		}
	}
	if missionsEnabled && st != nil {
		if runs, err := st.ListMissionRuns(); err == nil {
			activeMissions := 0
			for _, run := range runs {
				state := runner.State(run.State)
				if !runner.IsTerminalState(state) && state != runner.StatePaused && state != runner.StateBlockedNeedsUser {
					activeMissions++
				}
			}
			if activeMissions > 0 {
				return true, fmt.Sprintf("%d active mission run(s) in progress", activeMissions)
			}
		}
	}
	return false, ""
}
