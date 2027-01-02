package web

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/entitlement"
	nexuscore "github.com/IAPro-Community/nexus/internal/nexus"
)

const (
	autoConnectCheckInterval = 15 * time.Second
	autoConnectMinBackoff    = 10 * time.Second
	autoConnectMaxBackoff    = 5 * time.Minute
)

// autoConnect keeps the Remote Connect tunnel up while the owner preference
// is on. One loop per server; cancel is nil while it is not running.
type autoConnect struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

// remoteConnectAvailability is implemented by hosts that share one
// installation between processes. Hosts without it are always available.
type remoteConnectAvailability interface{ Available() bool }

func remoteAutoConnectEnabled() bool {
	cfg, err := config.LoadConfig()
	return err == nil && cfg.RemoteAutoConnect
}

func remoteKeepAwakeEnabled() bool {
	cfg, err := config.LoadConfig()
	return err == nil && !cfg.RemoteAllowSleep
}

// startAutoConnect starts the loop when the owner opted in. It is safe to
// call repeatedly and never blocks the caller.
func (s *Server) startAutoConnect() {
	if s.managerInternal || !remoteAutoConnectEnabled() {
		return
	}
	s.autoConnect.mu.Lock()
	defer s.autoConnect.mu.Unlock()
	if s.autoConnect.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.autoConnect.cancel = cancel
	go runAutoConnect(ctx, s.autoConnectStep, sleepContext)
}

func (s *Server) resumeAutoConnect() {
	if host, _ := s.remoteConnectSnapshot(); host != nil {
		s.startAutoConnect()
	}
}

func (s *Server) pauseAutoConnect() {
	s.autoConnect.mu.Lock()
	defer s.autoConnect.mu.Unlock()
	if s.autoConnect.cancel != nil {
		s.autoConnect.cancel()
		s.autoConnect.cancel = nil
	}
}

// runAutoConnect repeats step, waiting longer after each consecutive failure
// so a computer without network never hammers the tunnel service.
func runAutoConnect(ctx context.Context, step func(context.Context) error, sleep func(context.Context, time.Duration) bool) {
	backoff := autoConnectMinBackoff
	for ctx.Err() == nil {
		wait := autoConnectCheckInterval
		if err := step(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("automatic remote connection failed; retrying", "error", err, "retry_in", backoff)
			wait = backoff
			backoff = min(backoff*2, autoConnectMaxBackoff)
		} else {
			backoff = autoConnectMinBackoff
		}
		if !sleep(ctx, wait) {
			return
		}
	}
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// autoConnectStep makes sure a tunnel is up. An active or starting tunnel is
// success, whoever started it.
func (s *Server) autoConnectStep(ctx context.Context) error {
	tm := s.tunnelManager()
	tm.mu.Lock()
	busy := tm.closed || tm.starting || tunnelIsActive(tm.tunnel)
	tm.mu.Unlock()
	if busy {
		return nil
	}
	host, _ := s.remoteConnectSnapshot()
	if shared, ok := host.(remoteConnectAvailability); ok && !shared.Available() {
		// Another Nexus process already serves this installation.
		return nil
	}
	if err := nexuscore.Default().RequireCapability(ctx, entitlement.CapRemoteAccess); err != nil {
		return err
	}
	if _, err := s.startTunnel(ctx); err != nil {
		return err
	}
	return nil
}

// handleTunnelPreferences serves PUT /api/v1/tunnel/preferences. The current
// values are part of the tunnel status; only the ones sent are changed.
func (s *Server) handleTunnelPreferences(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		AutoConnect *bool `json:"auto_connect"`
		KeepAwake   *bool `json:"keep_awake"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil ||
		(body.AutoConnect == nil && body.KeepAwake == nil) {
		writeError(w, http.StatusBadRequest, "auto_connect or keep_awake is required")
		return
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if body.AutoConnect != nil {
		cfg.RemoteAutoConnect = *body.AutoConnect
	}
	if body.KeepAwake != nil {
		cfg.RemoteAllowSleep = !*body.KeepAwake
	}
	if err := config.SaveConfig(cfg); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if body.AutoConnect != nil {
		if *body.AutoConnect {
			s.resumeAutoConnect()
		} else {
			// Turning the preference off only stops future automatic starts;
			// the owner ends the current connection explicitly.
			s.pauseAutoConnect()
		}
	}
	if body.KeepAwake != nil {
		s.awake.Set(*body.KeepAwake && s.auth != nil && s.auth.IsTunnelActive())
	}
	writeJSON(w, http.StatusOK, map[string]bool{
		"auto_connect": cfg.RemoteAutoConnect, "keep_awake": !cfg.RemoteAllowSleep,
	})
}
