package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/entitlement"
	"github.com/IAPro-Community/nexus/internal/core/security"
	nexuscore "github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/service"
)

// TunnelStatusResponse is the contract returned by tunnel status/start/stop.
type TunnelStatusResponse struct {
	Active   bool `json:"active"`
	Starting bool `json:"starting"`
	// StartingSince lets every open page show how long the address has been
	// in preparation. Unix seconds, present only while starting.
	StartingSince        int64  `json:"starting_since,omitempty"`
	URL                  string `json:"url,omitempty"`
	BootstrapURL         string `json:"bootstrap_url,omitempty"`
	CloudflaredInstalled bool   `json:"cloudflared_installed"`
	CloudflaredVersion   string `json:"cloudflared_version,omitempty"`
	// StableURL tells the operator whether the public origin survives a
	// restart. A Quick Tunnel mints a random hostname every time, which
	// breaks an installed PWA and its host-bound session cookie.
	StableURL bool `json:"stable_url"`
	// NamedHostname is the configured stable hostname, when a Named Tunnel
	// transport is configured or active.
	NamedHostname string `json:"named_hostname,omitempty"`
	// NamedTunnelConfigured reports whether a Named Tunnel hostname+token pair
	// is available from env or saved settings.
	NamedTunnelConfigured bool `json:"named_tunnel_configured"`
	// NamedTunnelSource identifies where the Named Tunnel config comes from:
	// "env" or "saved". Empty when not configured.
	NamedTunnelSource string `json:"named_tunnel_source,omitempty"`
	// RemoteOrigin is the published private origin (a tailnet hostname or a
	// private DNS name) when the operator configured one. It is stable by
	// construction and needs no Cloudflare tunnel to serve the paired device.
	RemoteOrigin string `json:"remote_origin,omitempty"`
	// AutoConnect is the owner preference to start the connection together
	// with Nexus.
	AutoConnect bool `json:"auto_connect"`
	// KeepAwake is the owner preference to stop the computer from sleeping
	// while remote access is on.
	KeepAwake bool   `json:"keep_awake"`
	Error     string `json:"error,omitempty"`
}

// tunnelManager holds the runtime state for the Cloudflare Quick Tunnel.
type tunnelManager struct {
	mu          sync.Mutex
	tunnel      *Tunnel
	cancel      context.CancelFunc
	startCancel context.CancelFunc
	starting    bool
	startSeq    uint64
	// startError is the last failed startup, shown by the status endpoint
	// because a start may outlive the request that asked for it.
	startError string
	startedAt  time.Time

	closed         bool
	presenceCancel context.CancelFunc
	presenceDone   chan struct{}
	presenceHost   RemoteConnectHost
	// connectURL is the public address of the generation that currently
	// admits Remote Connect devices. It is readable without mu on purpose:
	// product operations run inside the SDK gate, and stopping a tunnel holds
	// mu while closing that same gate, so taking mu there would deadlock.
	connectURL atomic.Pointer[string]
}

// trackTunnelExit ensures that an old cloudflared process cannot invalidate
// a newer tunnel generation's authentication when it exits asynchronously.
func tunnelIsActive(tunnel *Tunnel) bool {
	if tunnel == nil {
		return false
	}
	tunnel.mu.Lock()
	defer tunnel.mu.Unlock()
	return !tunnel.stopped
}

func (s *Server) trackTunnelExit(tunnel *Tunnel) {
	onExit := func() {
		tm := s.tunnelManager()
		tm.mu.Lock()
		owned := tm.tunnel == tunnel
		var host string
		if owned {
			tm.cancelPresenceLocked()
			tm.tunnel = nil
			tm.cancel = nil
			host = extractTunnelHost(tunnel.URL)
			// Keep revocation within the generation lock: a stale exit
			// must never disarm auth after a replacement tunnel starts.
			s.auth.SetTunnelActive(false)
		}
		tm.mu.Unlock()
		// UnregisterTunnelHost is a fast map delete but does not need to
		// hold tm.mu; doing it outside reduces lock contention.
		if owned && host != "" {
			originpolicy.UnregisterTunnelHost(host)
		}
	}
	// cloudflared's waiter reads OnExit under tunnel.mu. Register under
	// the same lock and handle an exit that already happened.
	tunnel.mu.Lock()
	tunnel.OnExit = onExit
	alreadyStopped := tunnel.stopped
	tunnel.mu.Unlock()
	if alreadyStopped {
		onExit()
	}
}

// AttachExternalTunnel makes CLI-started tunnels visible in the same status,
// invite, stop, and cleanup flow as tunnels launched from Settings.
func (s *Server) AttachExternalTunnel(tunnel *Tunnel) error {
	if tunnel == nil || extractTunnelHost(tunnel.URL) == "" ||
		extractTunnelHost(tunnel.URL) != s.tunnelHost || !s.auth.IsTunnelActive() {
		return fmt.Errorf("external tunnel does not match the active server hostname")
	}
	tm := s.tunnelManager()
	tm.mu.Lock()
	if tm.closed || tm.starting || tunnelIsActive(tm.tunnel) || !tunnelIsActive(tunnel) {
		tm.mu.Unlock()
		return fmt.Errorf("tunnel cannot be attached to the current server generation")
	}
	tm.tunnel = tunnel
	tm.cancel = tunnel.cancel
	tm.startPresenceLocked(s.remotePresence, tunnel.URL)
	tm.mu.Unlock()
	s.trackTunnelExit(tunnel)
	return nil
}

// NewTunnelInviteURL issues a fresh host-bound authorization link after the
// public tunnel has been registered, independent of server bootstrap age.
// The pairing code is the short typed alternative to the QR link.
func (s *Server) NewTunnelInviteURL() (string, string, string, error) {
	return s.NewTunnelInviteURLWithRole(RoleController)
}

// NewTunnelInviteURLWithRole issues an invitation bound to a permission role.
// RoleViewer produces a read-only session on the paired device.
//
// The address shared with the device is the live tunnel URL while a Cloudflare
// tunnel runs, and the published private origin otherwise (a tailnet hostname
// or a private DNS name). Without either there is no address to pair.
func (s *Server) NewTunnelInviteURLWithRole(role string) (string, string, string, error) {
	tm := s.tunnelManager()
	tm.mu.Lock()
	active := !tm.starting && tunnelIsActive(tm.tunnel)
	url := ""
	if active {
		url = tm.tunnel.URL
	}
	tm.mu.Unlock()
	if !active || url == "" {
		origin, ok := originpolicy.RemoteOrigin()
		if !ok {
			return "", "", "", fmt.Errorf("no active tunnel")
		}
		url = origin
	}
	token, code, err := s.auth.IssueTunnelInvitationWithRole(extractTunnelHost(url), role)
	if err != nil {
		return "", "", "", err
	}
	return url, url + "/#nexus_bootstrap=" + token, code, nil
}

func (s *Server) handleTunnelStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	installed, version := cloudflaredStatus()

	tm := s.tunnelManager()
	tm.mu.Lock()
	active := !tm.starting && tunnelIsActive(tm.tunnel)
	starting := tm.starting
	startError := tm.startError
	var startingSince int64
	if starting {
		startingSince = tm.startedAt.Unix()
	}
	url := ""
	if active {
		url = tm.tunnel.URL
	}
	tm.mu.Unlock()

	stableURL, namedHostname := tunnelOriginStability(url)
	namedCfg, namedSource, namedConfigured := ResolveNamedTunnelConfig()
	if namedConfigured && namedHostname == "" {
		namedHostname = namedCfg.Hostname
	}
	remoteOrigin, _ := originpolicy.RemoteOrigin()
	if !stableURL && remoteOrigin != "" {
		// A published private origin is stable by construction: it is a
		// name the operator controls, not a hostname the transport mints at
		// every start. Reporting it as unstable would tell the operator
		// that the installed app breaks on restart, which is false.
		stableURL = true
	}

	writeJSON(w, http.StatusOK, TunnelStatusResponse{
		Active:                active,
		Starting:              starting,
		URL:                   url,
		CloudflaredInstalled:  installed,
		CloudflaredVersion:    version,
		StableURL:             stableURL,
		NamedHostname:         namedHostname,
		NamedTunnelConfigured: namedConfigured,
		NamedTunnelSource:     namedSource,
		RemoteOrigin:          remoteOrigin,
		AutoConnect:           remoteAutoConnectEnabled(),
		KeepAwake:             remoteKeepAwakeEnabled(),
		StartingSince:         startingSince,
		Error:                 startError,
	})
}

func (s *Server) handleTunnelStart(w http.ResponseWriter, r *http.Request) {
	if s.managerInternal {
		writeError(w, http.StatusForbidden, "remote tunnels are disabled in manager internal mode")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := nexuscore.Default().RequireCapability(r.Context(), entitlement.CapRemoteAccess); err != nil {
		writeError(w, http.StatusForbidden, "remote access entitlement denied: "+err.Error())
		return
	}

	// The startup belongs to the server, not to this request: publishing the
	// address can take minutes and must survive a page reload. Stop cancels it.
	type startResult struct {
		tunnel *Tunnel
		err    *tunnelStartError
	}
	result := make(chan startResult, 1)
	go func() {
		tunnel, err := s.startTunnel(context.WithoutCancel(r.Context()))
		if err == nil {
			// An explicit start resumes the owner's automatic connection
			// preference after a previous explicit stop.
			s.resumeAutoConnect()
		}
		result <- startResult{tunnel, err}
	}()
	var tunnel *Tunnel
	var startErr *tunnelStartError
	select {
	case done := <-result:
		tunnel, startErr = done.tunnel, done.err
	case <-time.After(tunnelStartResponseWait):
		installed, version := cloudflaredStatus()
		writeJSON(w, http.StatusAccepted, TunnelStatusResponse{
			Starting:             true,
			CloudflaredInstalled: installed,
			CloudflaredVersion:   version,
			AutoConnect:          remoteAutoConnectEnabled(),
		})
		return
	}
	if startErr != nil {
		if !startErr.detailed {
			writeError(w, startErr.status, startErr.message)
			return
		}
		installed, version := cloudflaredStatus()
		writeJSON(w, startErr.status, TunnelStatusResponse{
			CloudflaredInstalled: installed,
			CloudflaredVersion:   version,
			Error:                startErr.message,
		})
		return
	}
	installed, version := cloudflaredStatus()
	stableURL, namedHostname := tunnelOriginStability(tunnel.URL)
	writeJSON(w, http.StatusOK, TunnelStatusResponse{
		Active:               true,
		URL:                  tunnel.URL,
		CloudflaredInstalled: installed,
		CloudflaredVersion:   version,
		StableURL:            stableURL,
		NamedHostname:        namedHostname,
		AutoConnect:          remoteAutoConnectEnabled(),
	})
}

// tunnelStartResponseWait bounds how long the start request itself waits; a
// variable so tests do not have to.
var tunnelStartResponseWait = 20 * time.Second

// tunnelStartError carries the HTTP projection of a failed start. detailed
// failures also report the cloudflared installation state.
type tunnelStartError struct {
	status   int
	message  string
	detailed bool
}

func (e *tunnelStartError) Error() string { return e.message }

// startTunnel owns the whole tunnel startup sequence for both the explicit
// Settings action and the automatic connection. The caller authorizes it.
func (s *Server) startTunnel(parent context.Context) (started *Tunnel, startErr *tunnelStartError) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	tm := s.tunnelManager()
	tm.mu.Lock()
	if tm.closed || tunnelIsActive(tm.tunnel) || tm.starting {
		tm.mu.Unlock()
		return nil, &tunnelStartError{status: http.StatusConflict, message: "tunnel already active"}
	}
	// Install cancellation atomically with the pending-start flag, so a
	// concurrent Stop can always cancel DNS/download/process startup.
	tm.starting = true
	tm.startSeq++
	startSeq := tm.startSeq
	tm.startCancel = cancel
	tm.startError = ""
	tm.startedAt = time.Now()
	tm.mu.Unlock()

	defer func() {
		tm.mu.Lock()
		// A canceled startup is the owner's choice, not a failure to report.
		if startErr != nil && ctx.Err() == nil && tm.startSeq == startSeq {
			tm.startError = startErr.message
		}
		// An older handler must never erase a newer generation's cancel
		// function after its own startup has already unwound.
		if tm.startSeq == startSeq {
			tm.startCancel = nil
		}
		tm.mu.Unlock()
	}()

	// A named tunnel keeps the same public hostname across restarts, which is
	// what an installed PWA and its session cookie depend on. Without explicit
	// configuration the Quick Tunnel remains the default.
	launchCtx, launchCancel := context.WithTimeout(ctx, 90*time.Second)
	defer launchCancel()
	tunnel, err := startConfiguredTunnel(launchCtx, s.port())
	if err != nil {
		tm.mu.Lock()
		tm.starting = false
		tm.mu.Unlock()
		return nil, &tunnelStartError{status: http.StatusBadGateway, message: err.Error(), detailed: true}
	}

	// Stop may have canceled a startup while StartTunnel was fetching or
	// launching cloudflared. Never publish a process after that cancellation.
	tm.mu.Lock()
	if err := ctx.Err(); err != nil {
		tm.starting = false
		tm.mu.Unlock()
		_ = tunnel.Stop()
		return nil, &tunnelStartError{status: http.StatusConflict, message: "tunnel startup canceled"}
	}
	// Arm auth fail-closed before readiness. Register the tunnel under the
	// same manager lock so concurrent Stop sees and terminates it.
	if tunnelHost := extractTunnelHost(tunnel.URL); tunnelHost != "" {
		originpolicy.RegisterTunnelHost(tunnelHost)
		s.tunnelHost = tunnelHost
	}
	s.auth.SetTunnelActive(true)
	tm.tunnel = tunnel
	tm.cancel = tunnel.cancel
	tm.mu.Unlock()
	s.trackTunnelExit(tunnel)

	readyCtx, readyCancel := context.WithTimeout(ctx, tunnel.ReadinessTimeout())
	defer readyCancel()
	if err := tunnel.WaitForTunnel(readyCtx); err != nil {
		tm.mu.Lock()
		if tm.tunnel == tunnel {
			tm.tunnel = nil
			tm.cancel = nil
			if tunnelHost := extractTunnelHost(tunnel.URL); tunnelHost != "" {
				originpolicy.UnregisterTunnelHost(tunnelHost)
			}
			s.auth.SetTunnelActive(false)
		}
		tm.starting = false
		tm.mu.Unlock()
		_ = tunnel.Stop()
		return nil, &tunnelStartError{status: http.StatusBadGateway, message: "tunnel readiness failed: " + err.Error(), detailed: true}
	}

	tm.mu.Lock()
	running := !tm.closed && tm.tunnel == tunnel && tunnelIsActive(tunnel) && ctx.Err() == nil
	tm.starting = false
	if !running && tm.tunnel == tunnel {
		tm.tunnel = nil
		tm.cancel = nil
		if tunnelHost := extractTunnelHost(tunnel.URL); tunnelHost != "" {
			originpolicy.UnregisterTunnelHost(tunnelHost)
		}
		s.auth.SetTunnelActive(false)
	}
	if running {
		tm.startPresenceLocked(s.remotePresence, tunnel.URL)
	}
	tm.mu.Unlock()
	if !running {
		_ = tunnel.Stop()
		return nil, &tunnelStartError{status: http.StatusBadGateway, message: "tunnel closed during startup"}
	}

	return tunnel, nil
}

func (s *Server) handleTunnelStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// An explicit stop wins over the automatic connection until the owner
	// starts it again or Nexus restarts.
	s.pauseAutoConnect()

	tm := s.tunnelManager()
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Also cancel the pre-publication phase, when tm.tunnel is still nil.
	// Keep starting=true until the canceled Start handler has unwound.
	if tm.starting && tm.startCancel != nil {
		tm.startCancel()
	}
	tm.cancelPresenceLocked()
	if !tunnelIsActive(tm.tunnel) {
		writeJSON(w, http.StatusOK, TunnelStatusResponse{Active: false})
		return
	}

	// Unregister tunnel host
	if tm.tunnel.URL != "" {
		if tunnelHost := extractTunnelHost(tm.tunnel.URL); tunnelHost != "" {
			originpolicy.UnregisterTunnelHost(tunnelHost)
		}
	}

	_ = tm.tunnel.Stop()
	tm.tunnel = nil
	if tm.cancel != nil {
		tm.cancel()
		tm.cancel = nil
	}

	// Inform auth manager that tunnel is no longer active.
	s.auth.SetTunnelActive(false)

	writeJSON(w, http.StatusOK, TunnelStatusResponse{Active: false})
}

// extractTunnelHost extracts the hostname from a tunnel URL.
func extractTunnelHost(tunnelURL string) string {
	if strings.HasPrefix(tunnelURL, "https://") {
		url := strings.TrimPrefix(tunnelURL, "https://")
		if idx := strings.Index(url, "/"); idx >= 0 {
			return url[:idx]
		}
		return url
	}
	return ""
}

// tunnelOriginStability reports whether the public origin of a tunnel
// survives a restart, and the configured stable hostname when there is one.
// The operator needs this distinction: a Quick Tunnel mints a random
// hostname on every start, which breaks an installed PWA and its host-bound
// session cookie, while a Named Tunnel always serves the same origin.
//
// A published private origin (a tailnet hostname or a private DNS name) is
// stable by construction too: it does not depend on the Cloudflare transport.
func tunnelOriginStability(tunnelURL string) (stable bool, namedHostname string) {
	host := strings.ToLower(extractTunnelHost(tunnelURL))
	if host == "" {
		return false, ""
	}
	if named, _, ok := ResolveNamedTunnelConfig(); ok {
		configured := strings.ToLower(strings.TrimSpace(named.Hostname))
		if configured != "" && configured == host {
			return true, configured
		}
	}
	if originpolicy.IsTrustedRemoteHost(host) {
		return true, host
	}
	return false, ""
}

func (s *Server) port() int {
	// http.Server.Addr is empty when Serve is called with our pre-bound
	// listener. Cloudflared must use the actual TCP port, not DefaultPort.
	if s.listener != nil {
		if addr, ok := s.listener.Addr().(*net.TCPAddr); ok && addr.Port > 0 {
			return addr.Port
		}
	}
	return DefaultPort
}

// handleTunnelQR mints a fresh invitation on an authenticated POST.
// GET requests must never create or reveal credentials. The optional body
// selects the permission role granted to the paired device.
func (s *Server) handleTunnelQR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	role := RoleController
	var body struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err == nil {
		if trimmed := strings.ToLower(strings.TrimSpace(body.Role)); trimmed != "" {
			if trimmed != RoleController && trimmed != RoleViewer && trimmed != RoleManager {
				writeError(w, http.StatusBadRequest, "unsupported role")
				return
			}
			role = trimmed
		}
	}

	tunnelURL, bootstrapURL, accessCode, err := s.NewTunnelInviteURLWithRole(role)
	if err != nil {
		writeError(w, http.StatusConflict, "unable to generate invitation: "+err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"url":                tunnelURL,
		"bootstrap_url":      bootstrapURL,
		"access_code":        accessCode,
		"role":               role,
		"expires_in_seconds": int(remoteBootstrapTTL.Seconds()),
	})
}

// handleTunnelNamedConfig saves or removes the persistent Cloudflare Named
// Tunnel configuration (hostname in config.json, token in 0600 token store).
// It never echoes the token back in any response.
func (s *Server) handleTunnelNamedConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	dataDir, err := config.DataDir()
	if err != nil || strings.TrimSpace(dataDir) == "" {
		writeError(w, http.StatusInternalServerError, "data directory unavailable")
		return
	}
	switch r.Method {
	case http.MethodPut:
		var body struct {
			Hostname string `json:"hostname"`
			Token    string `json:"token"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		host, err := ValidateNamedTunnelHostname(body.Hostname)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		token := strings.TrimSpace(body.Token)
		if token != "" {
			if err := security.SaveNamedTunnelToken(dataDir, token); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		} else if !security.HasNamedTunnelToken(dataDir) {
			writeError(w, http.StatusBadRequest, "tunnel token is required")
			return
		}
		cfg, err := config.LoadConfig()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		cfg.NamedTunnelHostname = host
		if err := config.SaveConfig(cfg); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"named_tunnel_configured": true,
			"named_hostname":          host,
			"named_tunnel_source":     "saved",
		})
	case http.MethodDelete:
		_ = security.DeleteNamedTunnelToken(dataDir)
		cfg, err := config.LoadConfig()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		cfg.NamedTunnelHostname = ""
		if err := config.SaveConfig(cfg); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"named_tunnel_configured": false,
		})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleSystemServiceStatus reports the OS background service status and
// whether the explicit headless sealed identity exists.
func (s *Server) handleSystemServiceStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	st := service.GetStatus(ctx)
	dataDir, _ := config.DataDir()
	sealed := dataDir != "" && security.HasSealedHeadlessRemoteIdentity(dataDir)
	writeJSON(w, http.StatusOK, struct {
		service.Status
		HeadlessVaultSealed bool `json:"headless_vault_sealed"`
	}{
		Status:              st,
		HeadlessVaultSealed: sealed,
	})
}
