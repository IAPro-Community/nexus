package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/IAPro-Community/nexus/internal/browser"
	"github.com/IAPro-Community/nexus/internal/browsercontrol"
	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/extensions"
	"github.com/IAPro-Community/nexus/internal/keepawake"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/voice"
)

// DefaultPort is the default TCP port for the Web Control Center when no
// --port flag or NEXUS_WEB_PORT environment variable is provided.
const DefaultPort = 13000

type ServerOptions struct {
	Host string
	Port int
	// URLHost is a loopback-only display/advertisement host that can differ
	// from Host, the address actually bound by the listener.
	URLHost string
	NoOpen  bool
	Remote  bool
	// ManagerInternal enables passwordless access to the standalone Manager
	// surface for clients inside the explicit private CIDR allowlist only.
	ManagerInternal   bool
	ManagerAllowCIDRs []string
	DisableHostsFile  bool   // embedded native surfaces must not require administrator access
	TunnelHost        string // public hostname of Cloudflare Quick Tunnel (e.g., xxx.trycloudflare.com)
	// RemotePresence is the publisher of an explicitly enrolled installation.
	// It is not a feature flag and does not enable remote access by itself.
	RemotePresence RemotePresencePublisher
	// RemoteConnect owns the SDK stream and publication lifecycle. Never
	// configure a second presence publisher for the same installation.
	RemoteConnect RemoteConnectHost
	// RemoteConnectOwner is the shared SDK owner handler, protected by
	// the existing Nexus local-session and CSRF boundary.
	RemoteConnectOwner http.Handler
}

type Server struct {
	// awake is nil on servers built without NewServer, as in tests.
	awake              *keepawake.Holder
	httpServer         *http.Server
	listener           net.Listener
	auth               *AuthManager
	api                *APIHandler
	terminal           *TerminalHub
	browsers           *browsercontrol.Manager
	bootstrapMu        sync.RWMutex // guards bootstrap, renewed while serving
	bootstrap          string
	url                string
	pid                int
	hostname           string // registered /etc/hosts entry (empty if none)
	loopback           bool   // true when bound to localhost/127.0.0.1
	tunnelHost         string // Cloudflare Quick Tunnel public hostname
	managerInternal    bool
	managerLANNetworks []*net.IPNet
	managerLANCSRF     string
	managerLANIP       net.IP
	managerLANPort     string
	tunnel             *tunnelManager
	tunnelMu           sync.Mutex
	push               *pushService
	pushInit           sync.Once
	pushErr            error

	remotePresence RemotePresencePublisher
	remoteResume   RemoteResumeStore

	// remoteConnectMu orders the asynchronous SDK host installation with the
	// readers that project it: the peer stream, the owner API and system info.
	remoteConnectMu    sync.RWMutex
	remoteConnect      RemoteConnectHost
	remoteConnectOwner http.Handler
	autoConnect        autoConnect

	// attentionSource feeds the Web Push watcher with the current pending
	// attention items. It is nil until routes are registered.
	attentionSource func(context.Context) (*runner.AttentionGroup, error)
	// runtimeAttention lists the agents the interface shows, for the same use.
	runtimeAttention func(context.Context) ([]registry.RuntimeSession, error)
	// answerAttention sends one answer to the exact question it was given for.
	answerAttention func(context.Context, string, registry.AttentionResponseExpectation, string) error
	// runtimeFinished lists the agents that ended their work meanwhile.
	runtimeFinished func(context.Context) ([]nexus.FinishedRuntime, error)
	// runtimeEnded is the same for the phone summary, which looks further back.
	runtimeEnded func(context.Context) ([]nexus.FinishedRuntime, error)
	// accountsInUse lists the measured accounts of the agents opened in Nexus.
	accountsInUse   func(context.Context) ([]nexus.HUDProvider, error)
	pushWatchOnce   sync.Once
	pushWatchMu     sync.Mutex
	pushWatchCancel context.CancelFunc

	// chatRuns reconciles workspace chat runs orphaned by a previous process;
	// wired in NewServer and invoked once in Start.
	chatRuns workspaceChatLifecycle
	// voice may be running a local transcription program.
	voice *voice.Service
}

func (s *Server) tunnelManager() *tunnelManager {
	s.tunnelMu.Lock()
	defer s.tunnelMu.Unlock()
	if s.tunnel == nil {
		s.tunnel = &tunnelManager{}
	}
	return s.tunnel
}

// cookieSecure returns the Secure flag for session cookies. Non-loopback
// binds (e.g. --remote on a private IP) set Secure to protect cookies
// traversing the network in plaintext. When a Cloudflare Quick Tunnel is
// active, cookies must also be Secure even on loopback because traffic
// traverses the internet.
func (s *Server) cookieSecure() bool {
	if s.auth == nil {
		return !s.loopback
	}
	return s.auth.RequiresSecureCookie()
}

func NewServer(opts ServerOptions) (*Server, error) {
	if opts.RemoteConnectOwner != nil && opts.RemoteConnect == nil {
		return nil, errors.New("remote connect owner handler requires its host runtime")
	}
	if opts.RemotePresence != nil && opts.RemoteConnect != nil {
		return nil, errors.New("remote connect requires a single presence owner")
	}
	if opts.Host == "" {
		opts.Host = "127.0.0.1"
	}
	var managerLANNetworks []*net.IPNet
	if opts.ManagerInternal {
		if opts.RemotePresence != nil || opts.RemoteConnect != nil || opts.RemoteConnectOwner != nil {
			return nil, errors.New("manager internal mode cannot start remote presence or Remote Connect")
		}
		if opts.TunnelHost != "" || remoteOriginConfigured() || tunnelTokenFromEnv() != "" || os.Getenv("NEXUS_TUNNEL_HOSTNAME") != "" {
			return nil, errors.New("manager internal mode cannot run with a public tunnel or remote origin")
		}
		var err error
		managerLANNetworks, err = ValidateManagerLAN(opts.Host, opts.ManagerAllowCIDRs)
		if err != nil {
			return nil, err
		}
		// A private bind is an explicit exposure, even though authorization is
		// restricted to the manager surface and the configured source networks.
		opts.Remote = true
	}
	if opts.Port < 0 || opts.Port > 65535 {
		opts.Port = DefaultPort
	}

	// Enforce the loopback-default binding policy before opening any socket.
	if err := ValidateBind(opts.Host, opts.Remote); err != nil {
		return nil, err
	}
	urlHost := opts.Host
	if opts.URLHost != "" {
		if !isLoopbackHost(opts.Host) || !isLoopbackHost(opts.URLHost) {
			return nil, errors.New("URL host override is allowed only for loopback servers")
		}
		urlHost = opts.URLHost
	}

	addr := net.JoinHostPort(opts.Host, strconv.Itoa(opts.Port))
	l, err := net.Listen("tcp", addr)
	if err != nil {
		// "address already in use" is the most common start failure: point at
		// the two ways out instead of only restating the kernel error.
		if isAddressInUse(err) {
			return nil, fmt.Errorf("failed to bind to %s: %w. Another process is using this port; start with --port <other> or --port 0 to pick a free one", addr, err)
		}
		return nil, fmt.Errorf("failed to bind to %s: %w", addr, err)
	}

	tcpAddr := l.Addr().(*net.TCPAddr)
	portStr := strconv.Itoa(tcpAddr.Port)

	storeDir := ""
	loopback := isLoopbackHost(opts.Host)
	if loopback {
		storeDir = loopbackAuthStoreDir()
	}

	auth, bootstrapToken, err := NewAuthManagerWithStore(opts.Host, portStr, storeDir)
	if err != nil {
		_ = l.Close()
		return nil, fmt.Errorf("failed to initialize auth manager: %w", err)
	}

	api := NewAPIHandler(auth)
	nexusHandler := NewNexusHandler(auth)
	nexusHandler.setHostFilesystemEnabled(hostFilesystemEnabled(opts.Host))
	// The probe is evaluated per request: a tunnel can start after boot.
	nexusHandler.setRemoteExposureProbe(func() bool { return remoteOriginConfigured() || auth.IsTunnelActive() })
	terminalHub := NewTerminalHub(auth, nexus.Default().RuntimeRegistry())
	terminalHub.SetNexus(nexus.Default())

	csrfBytes := make([]byte, 32)
	if _, err := rand.Read(csrfBytes); err != nil {
		_ = l.Close()
		return nil, fmt.Errorf("failed to initialize manager internal CSRF token: %w", err)
	}
	s := &Server{
		listener:           l,
		auth:               auth,
		api:                api,
		terminal:           terminalHub,
		chatRuns:           nexusHandler,
		voice:              nexusHandler.voice,
		browsers:           browsercontrol.NewManagerWithRuntimePreviewInspector(browsercontrol.NewSystemRuntimePreviewInspector()),
		bootstrap:          bootstrapToken,
		url:                "http://" + net.JoinHostPort(urlHost, portStr),
		pid:                os.Getpid(),
		loopback:           loopback,
		tunnel:             &tunnelManager{},
		managerInternal:    opts.ManagerInternal,
		managerLANNetworks: managerLANNetworks,
		managerLANCSRF:     hex.EncodeToString(csrfBytes),
		managerLANIP:       tcpAddr.IP,
		managerLANPort:     portStr,
	}

	nexusHandler.managerInternal = s.managerInternal
	api.resumeSession = s.tryResumeRemoteSession
	s.remotePresence = opts.RemotePresence
	s.remoteConnect = opts.RemoteConnect
	s.remoteConnectOwner = opts.RemoteConnectOwner
	if s.remoteConnect != nil {
		s.remotePresence = s.remoteConnect
	}

	mux := http.NewServeMux()
	if s.managerInternal {
		registerManagerInternalRoutes(mux, routeDependencies{server: s, api: api, nexusHandler: nexusHandler})
	} else {
		registerRoutes(mux, routeDependencies{server: s, api: api, nexusHandler: nexusHandler})
	}

	// Static Files & SPA Routing
	distFS, distErr := DistFileSystem()
	if distErr == nil {
		assetHandler := newSPAAssetHandler(distFS)
		if s.managerInternal {
			mux.Handle("/", s.managerInternalPageGate(assetHandler))
		} else {
			mux.Handle("/", assetHandler)
		}
	}
	if distErr != nil {
		fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<h1>IAPro Nexus Workspace OS</h1><p>Web frontend initializing...</p>"))
		})
		if s.managerInternal {
			mux.Handle("/", s.managerInternalPageGate(fallback))
		} else {
			mux.Handle("/", fallback)
		}
	}

	handler := withGzip(mux)
	handler = s.withSecurityHeaders(handler)
	if s.managerInternal {
		handler = s.managerInternalBoundary(handler)
	}
	s.httpServer = &http.Server{
		Handler:     handler,
		ReadTimeout: 15 * time.Second,
		// Composer auto_plan may take up to ~90s (CLI oneshot); keep headroom for JSON write.
		WriteTimeout: 120 * time.Second,
	}

	s.publishListenState()

	// Register nexus.localhost in /etc/hosts only when explicitly opted in via
	// NEXUS_ENABLE_HOSTS_FILE=1. Modern systems resolve *.localhost via RFC 6761
	// natively without requiring root privileges.
	if !opts.DisableHostsFile && os.Getenv("NEXUS_ENABLE_HOSTS_FILE") == "1" && os.Getenv("NEXUS_DISABLE_HOSTS_FILE") != "1" {
		if err := EnsureNexusHostsEntry(); err != nil {
			fmt.Fprintf(os.Stderr, "nexus web: could not register %s in /etc/hosts: %v\n", nexusHostname, err)
		} else {
			s.hostname = nexusHostname
		}
	}

	// Keep the computer reachable while a tunnel exposes it.
	s.awake = keepawake.New()
	s.auth.onTunnelChange = func(active bool) {
		s.awake.Set(active && remoteKeepAwakeEnabled())
	}

	// Register Cloudflare tunnel host for origin validation and arm tunnel
	// auth mode so CLI `nexus tunnel` matches API StartTunnel (one-time
	// bootstrap, no query-token WS, Secure cookies).
	if opts.TunnelHost != "" {
		s.tunnelHost = opts.TunnelHost
		originpolicy.RegisterTunnelHost(opts.TunnelHost)
		s.auth.SetTunnelActive(true)
	}

	return s, nil
}

// setAuthenticatedSessionCookie stores a browser session across ordinary
// browser restarts (up to the session's expiry). Server-side idle/absolute TTL
// still applies; remote sessions never survive a Nexus server restart.
func (s *Server) setAuthenticatedSessionCookie(w http.ResponseWriter, r *http.Request, sess *Session) {
	http.SetCookie(w, frameCookie(&http.Cookie{
		Name:     sessionCookieName,
		Value:    sess.ID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   s.cookieSecure() && !s.auth.directLocalRequest(r),
		Expires:  sess.ExpiresAt,
		MaxAge:   int(sessionTTL.Seconds()),
	}, sess))
}

func (s *Server) handleSessionRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	old := s.auth.AuthenticateRequest(r)
	if old == nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if old.NonPersistable && strings.HasPrefix(old.ID, "manager-lan:") {
		writeJSON(w, http.StatusOK, map[string]any{
			"authenticated": true, "csrf_token": old.CSRFToken,
			"expires_at": old.ExpiresAt, "idle_timeout": int(sessionIdleTTL.Seconds()),
			"role": sessionRole(old),
		})
		return
	}
	next, err := s.auth.RotateSession(old.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to rotate session")
		return
	}
	s.setAuthenticatedSessionCookie(w, r, next)
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "csrf_token": next.CSRFToken, "expires_at": next.ExpiresAt, "idle_timeout": int(sessionIdleTTL.Seconds()), "role": sessionRole(next)})
}

func (s *Server) handleSessionLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sess := s.auth.AuthenticateRequest(r)
	if sess == nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if sess.NonPersistable && strings.HasPrefix(sess.ID, "manager-lan:") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.auth.RevokeSession(sess.ID)
	var resumeRevokeErr error
	if sess.DeviceID != "" {
		resumeRevokeErr = s.revokeRemoteResumeByDevice(r.Context(), sess.DeviceID)
		s.forgetPush(func(owner PushOwner) bool { return owner.DeviceID == sess.DeviceID })
	}
	if sess.ConnectDeviceID != "" && resumeRevokeErr == nil {
		resumeRevokeErr = s.revokeRemoteResumeByConnectDevice(r.Context(), sess.ConnectDeviceID)
	}
	clearRemoteResumeCookie(w)
	http.SetCookie(w, frameCookie(&http.Cookie{Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1, Expires: time.Unix(1, 0), Secure: s.cookieSecure()}, sess))
	s.clearLoopbackDeviceCookie(w)
	if resumeRevokeErr != nil {
		writeError(w, http.StatusServiceUnavailable, "session ended, but persistent resume revocation failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func projectSubroute(path string) string {
	switch {
	case strings.HasSuffix(path, "/layout"):
		return "layout"
	case strings.HasSuffix(path, "/agents"):
		return "agents"
	case strings.HasSuffix(path, "/plans"):
		return "plans"
	case strings.HasSuffix(path, "/open-os"):
		return "open-os"
	case strings.HasSuffix(path, "/git/branches"):
		return "git-branches"
	case strings.HasSuffix(path, "/git/diff"):
		return "git-diff"
	case strings.HasSuffix(path, "/git/checkout"):
		return "git-checkout"
	default:
		return "detail"
	}
}

// withSecurityHeaders applies defense-in-depth HTTP security headers to every
// response, including CSP, MIME sniffing prevention and framing protection.
func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && originpolicy.Validate(r.Host, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-CSRF-Token, X-Nexus-Session, Accept")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
		}

		// Uploads are multipart and set their own, smaller limits.
		if r.Body != nil && !isUpload(r) {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		}

		h := w.Header()
		// Nexus Connect shows this computer inside its own page, but only on the
		// tunnel address it handed out.
		frameAncestors := "'none'"
		if s.connectFrameable(r.Host) {
			frameAncestors = connectAppOrigin
		}
		h.Set("Content-Security-Policy",
			"default-src 'self' wails:; "+
				"script-src 'self' wails:; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: blob: wails:; "+
				"font-src 'self' data:; "+
				"connect-src 'self' ws: wss: wails:; "+
				"base-uri 'self'; "+
				"form-action 'self'; "+
				"frame-ancestors "+frameAncestors+"; "+
				"object-src 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		// Voice capture (getUserMedia) is a first-class feature: microphone
		// must stay available to the app's own origin, otherwise every voice
		// action fails silently in the browser pane. Camera and the rest stay
		// denied.
		h.Set("Permissions-Policy", "camera=(), microphone=(self), geolocation=(), payment=()")
		if frameAncestors == "'none'" {
			h.Set("X-Frame-Options", "DENY")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routeRuntime(h *NexusHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/execution-role") {
			s.authMiddleware(h.handleRuntimeExecutionRole)(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/typed-agent") {
			s.authMiddleware(s.api.handleTypedAgent)(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/attachments") {
			s.authMiddleware(s.api.handleRuntimeAttachment)(w, r)
			return
		}

		// Check for WebSocket terminal route: /api/v1/runtimes/:id/terminal
		if strings.HasSuffix(r.URL.Path, "/terminal") {
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/runtimes/"), "/")
			if len(parts) == 2 && parts[1] == "terminal" {
				if !s.auth.ValidateOrigin(r) {
					logTerminalWSRejection(r, http.StatusForbidden, "invalid origin")
					writeError(w, http.StatusForbidden, "invalid origin")
					return
				}
				if s.auth.AuthenticateRequest(r) == nil {
					logTerminalWSRejection(r, http.StatusUnauthorized, "authentication required")
					writeError(w, http.StatusUnauthorized, "authentication required")
					return
				}
				// A viewer session may observe but never attach an interactive
				// terminal, which can execute arbitrary commands.
				if sess := s.auth.AuthenticateRequest(r); sess != nil && !sess.CanControl() {
					logTerminalWSRejection(r, http.StatusForbidden, "read-only session")
					writeError(w, http.StatusForbidden, "read-only session: terminal access is not allowed")
					return
				}
				runtimeID := parts[0]
				agentID, err := nexus.Default().ResolveAgentByRuntimeID(runtimeID)
				if err != nil || agentID == "" {
					agentID = runtimeID
				}
				s.terminal.HandleWebSocket(w, r, agentID, runtimeID)
				return
			}
		}

		// Normal REST API runtime action
		s.authMiddleware(s.api.handleRuntimeDetail)(w, r)
	}
}

// routePlan dispatches plan detail, compile, and run routes.
func (s *Server) routePlan(h *NexusHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.auth.ValidateOrigin(r) {
			writeError(w, http.StatusForbidden, "invalid origin")
			return
		}
		sess := s.auth.AuthenticateRequest(r)
		if sess == nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if !enforceControl(sess, w, r) {
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			csrf := r.Header.Get(csrfHeaderName)
			if csrf == "" || csrf != sess.CSRFToken {
				writeError(w, http.StatusForbidden, "invalid CSRF token")
				return
			}
		}
		if optionalFeatureMutationBlocked(w, r, featureFlow) {
			return
		}
		if strings.HasSuffix(r.URL.Path, "/parallel-challenge") &&
			optionalFeatureMutationBlocked(w, r, featureParallelChallenge) {
			return
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/delegation/approve"):
			h.handlePlanDelegationApprove(w, r)
		case strings.HasSuffix(r.URL.Path, "/compile"):
			h.handlePlanCompile(w, r)
		case strings.HasSuffix(r.URL.Path, "/run"):
			if optionalFeatureMutationBlocked(w, r, featureMissions) {
				return
			}
			h.handlePlanRun(w, r)
		case strings.HasSuffix(r.URL.Path, "/restore"):
			h.handlePlanRestore(w, r)
		case strings.HasSuffix(r.URL.Path, "/diff"):
			h.handlePlanDiff(w, r)
		case strings.HasSuffix(r.URL.Path, "/leader"):
			h.handleFlowLeader(w, r)
		case strings.HasSuffix(r.URL.Path, "/clone"):
			h.handleFlowClone(w, r)
		case strings.HasSuffix(r.URL.Path, "/execution-preview"):
			h.handlePlanExecutionPreview(w, r)
		case strings.HasSuffix(r.URL.Path, "/preflight"):
			h.handleFlowPreflight(w, r)
		case strings.HasSuffix(r.URL.Path, "/parallel-challenge"):
			h.handlePlanParallelChallenge(w, r)
		default:
			h.handlePlanDetail(w, r)
		}
	}
}

// routeRun dispatches autonomous mission run detail and step actions.
func (s *Server) routeRun(h *NexusHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.auth.ValidateOrigin(r) {
			writeError(w, http.StatusForbidden, "invalid origin")
			return
		}
		sess := s.auth.AuthenticateRequest(r)
		if sess == nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if !enforceControl(sess, w, r) {
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			csrf := r.Header.Get(csrfHeaderName)
			if csrf == "" || csrf != sess.CSRFToken {
				writeError(w, http.StatusForbidden, "invalid CSRF token")
				return
			}
		}
		if optionalFeatureMutationBlocked(w, r, featureMissions) {
			return
		}
		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/runs/"), "/")
		parts := strings.Split(path, "/")
		if len(parts) == 2 && strings.EqualFold(parts[1], "routing") {
			h.handleRunRouting(w, r, parts[0])
			return
		}
		if len(parts) == 2 && strings.EqualFold(parts[1], "validation-evidence") {
			h.handleRunValidationEvidence(w, r, parts[0])
			return
		}
		if len(parts) == 2 && strings.EqualFold(parts[1], "evidence-bundle") {
			h.handleRunEvidenceBundle(w, r, parts[0])
			return
		}
		h.handleRunDetail(w, r)
	}
}

// isReadOnlyMethod reports whether an HTTP method cannot change server or
// workspace state. A viewer session may only use these.
func isReadOnlyMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// enforceControl refuses a mutating request from a read-only (viewer) remote
// session. It must run before any handler side effect.
// managerAllowedPaths is the exact allowlist for a narrow manager session.
// A manager device receives the account inventory and declared allocations,
// never terminals, files, agents, dispatch or administrative settings. Remote
// authorization is enforced here rather than by hiding UI: an unlisted route
// is refused before any handler runs. Matching is exact on purpose: a prefix
// rule would silently grant a future sibling route (for example a new
// /api/v1/resources/<x>) to a restricted device without review.
var managerAllowedPaths = map[string]struct{}{
	"/api/v1/manager/assignments":           {},
	"/api/v1/manager/metrics":               {},
	"/api/v1/manager/usage":                 {},
	"/api/v1/manager/history":               {},
	"/api/v1/manager/subscriptions":         {},
	"/api/v1/manager/subscriptions/link":    {},
	"/api/v1/manager/subscriptions/history": {},
	"/api/v1/manager/report":                {},
	"/api/v1/manager/access":                {},
	// The session endpoints let the restricted SPA render its header and end
	// or refresh its own session without granting workspace access.
	"/api/v1/session":        {},
	"/api/v1/session/logout": {},
	"/api/v1/session/rotate": {},
	// Read-only capacity evidence backing the manager projections.
	"/api/v1/capacity/status":  {},
	"/api/v1/capacity/history": {},
	// Cost summary is read-only and already aggregates the same evidence.
	"/api/v1/cost/summary": {},
	"/api/v1/resources":    {},
}

func managerPathAllowed(path string) bool {
	_, ok := managerAllowedPaths[path]
	return ok
}

// managerWriteAllowed is the subset of the allowlist a manager session may
// mutate. Declaring an allocation is the administrative write in scope, and a
// restricted device may also end or rotate its own session: neither grants
// workspace access, and rotation preserves the narrow role.
func managerWriteAllowed(path string) bool {
	return path == "/api/v1/manager/assignments" ||
		strings.HasPrefix(path, "/api/v1/manager/assignments/") ||
		path == "/api/v1/manager/subscriptions" ||
		path == "/api/v1/manager/subscriptions/link" ||
		path == "/api/v1/session/logout" ||
		path == "/api/v1/session/rotate"
}

func enforceControl(sess *Session, w http.ResponseWriter, r *http.Request) bool {
	if sess == nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return false
	}
	// A narrow manager session is confined to the manager allowlist, whatever
	// the HTTP method. Read-only routes outside it are refused too: inventory
	// access must not imply workspace visibility.
	if sess.IsManagerOnly() {
		if !managerPathAllowed(r.URL.Path) {
			writeError(w, http.StatusForbidden, "manager session: this device cannot access the workspace")
			return false
		}
		// Writes are allowed only for the routes that constitute manager
		// administration (declared allocations). Reading inventory or evidence
		// stays GET-only, so the role can never mutate workspace state.
		if !isReadOnlyMethod(r.Method) && !managerWriteAllowed(r.URL.Path) {
			writeError(w, http.StatusForbidden, "manager session: this device cannot change the workspace")
			return false
		}
		return true
	}
	if sess.CanControl() {
		return true
	}
	if isReadOnlyMethod(r.Method) {
		// "refresh" skips the cache and probes the machine again, which is not
		// something a read-only device may start.
		if query := r.URL.Query(); query.Has("refresh") {
			query.Del("refresh")
			r.URL.RawQuery = query.Encode()
		}
		return true
	}
	// A device may always end or refresh its own session; rotation keeps the role.
	if r.URL.Path == "/api/v1/session/logout" || r.URL.Path == "/api/v1/session/rotate" {
		return true
	}
	writeError(w, http.StatusForbidden, "read-only session: this device cannot change the workspace")
	return false
}

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.managerInternal && managerPathAllowed(r.URL.Path) {
			s.managerInternalMiddleware(next).ServeHTTP(w, r)
			return
		}
		if !s.auth.ValidateOrigin(r) {
			writeError(w, http.StatusForbidden, "invalid origin")
			return
		}

		// Enforce authentication on all API routes, including GET requests
		sess := s.auth.AuthenticateRequest(r)
		if sess == nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		// A viewer session is read-only: mutating requests are refused before
		// the handler runs, so a viewer device can never mutate the workspace.
		if !enforceControl(sess, w, r) {
			return
		}

		// Non-GET requests require CSRF token validation
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			csrf := r.Header.Get(csrfHeaderName)
			if csrf == "" || csrf != sess.CSRFToken {
				writeError(w, http.StatusForbidden, "invalid CSRF token")
				return
			}
		}

		next(w, r)
	}
}

// managerInternalMiddleware grants a request-scoped Manager role only after
// checking the direct peer address against the explicitly configured CIDRs.
// It does not mint a reusable cookie or session. Mutations also require an
// exact same-origin JSON request and a process-random CSRF token fetched from
// the Manager session endpoint.
func (s *Server) managerInternalMiddleware(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !managerPathAllowed(r.URL.Path) {
			writeError(w, http.StatusForbidden, "manager internal mode: route outside manager scope")
			return
		}
		peerIP, ok := requestPeerIP(r)
		if !ok || !s.managerLANAllowed(peerIP) {
			writeError(w, http.StatusForbidden, "manager internal mode: client outside configured network")
			return
		}
		if !isReadOnlyMethod(r.Method) {
			if !managerWriteAllowed(r.URL.Path) || !requireManagerLANOrigin(r) || !sameOriginFetch(r) {
				writeError(w, http.StatusForbidden, "manager internal mode: same-origin manager write required")
				return
			}
			if mediaType := strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]); mediaType != "application/json" {
				writeError(w, http.StatusUnsupportedMediaType, "manager internal mode: JSON required")
				return
			}
			if r.Header.Get(csrfHeaderName) != s.managerLANCSRF {
				writeError(w, http.StatusForbidden, "manager internal mode: invalid CSRF token")
				return
			}
		}
		if !isReadOnlyMethod(r.Method) && r.Method != http.MethodPut && r.Method != http.MethodPost && r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		now := time.Now().UTC()
		session := &Session{
			ID: "manager-lan:" + peerIP.String(), CSRFToken: s.managerLANCSRF,
			CreatedAt: now, ExpiresAt: now.Add(sessionTTL), LastActiveAt: now,
			NonPersistable: true, Remote: true, Role: RoleManager,
		}
		ctx := context.WithValue(r.Context(), managerLANSessionContextKey{}, session)
		next(w, r.WithContext(ctx))
	})
}

func (s *Server) managerInternalPageGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peerIP, ok := requestPeerIP(r)
		if !ok || !s.managerLANAllowed(peerIP) {
			writeError(w, http.StatusForbidden, "manager internal mode: client outside configured network")
			return
		}
		isManagerPage := r.URL.Path == "/manager" || strings.HasPrefix(r.URL.Path, "/manager/")
		if !isManagerPage && (filepath.Ext(r.URL.Path) == "" || filepath.Base(r.URL.Path) == "index.html") {
			// In this mode the Workspace shell is not a public surface. Only the
			// Manager SPA route and its static assets are served to allowed peers;
			// the shared index document is never exposed as a direct route.
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) managerSessionHandler(next http.HandlerFunc) http.HandlerFunc {
	if !s.managerInternal {
		return next
	}
	return s.managerInternalMiddleware(next).ServeHTTP
}

func (s *Server) managerLANAllowed(ip net.IP) bool {
	for _, network := range s.managerLANNetworks {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// managerHostAllowed enforces the exact listener authority for manager LAN
// mode. Only the configured listener IP:port (or localhost:port when the
// listener is loopback) is accepted; X-Forwarded-Host and arbitrary DNS names
// are never trusted. This blocks DNS-rebinding reads from a browser inside
// the authorized network.
func (s *Server) managerHostAllowed(hostHeader string) bool {
	host := strings.TrimSpace(hostHeader)
	if host == "" {
		return false
	}
	parsedHost, parsedPort, err := net.SplitHostPort(host)
	if err != nil {
		// Browsers omit the default HTTP port from Host.
		parsedHost, parsedPort = host, "80"
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			parsedHost = host[1 : len(host)-1]
		} else if strings.Contains(host, ":") {
			return false
		}
	}
	if parsedPort != s.managerLANPort {
		return false
	}
	if ip := net.ParseIP(parsedHost); ip != nil {
		return s.managerLANIP != nil && ip.Equal(s.managerLANIP)
	}
	if s.loopback && strings.EqualFold(parsedHost, "localhost") {
		return true
	}
	return false
}

// managerInternalBoundary is the single external gate for manager LAN mode:
// it validates the direct peer against the configured CIDRs, the exact Host
// of the listener, and refuses explicitly cross-site Fetch Metadata before
// any CORS/OPTIONS/handler/SPA/asset processing.
func (s *Server) managerInternalBoundary(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peerIP, ok := requestPeerIP(r)
		if !ok || !s.managerLANAllowed(peerIP) {
			writeError(w, http.StatusForbidden, "manager internal mode: client outside configured network")
			return
		}
		if !s.managerHostAllowed(r.Host) {
			writeError(w, http.StatusForbidden, "manager internal mode: host not allowed")
			return
		}
		if strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "cross-site") && !managerPageNavigation(r) {
			writeError(w, http.StatusForbidden, "manager internal mode: cross-site request rejected")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// managerPageNavigation reports a top-level browser navigation to the Manager
// page, such as following a link from another site. The page is static and
// reads its data through same-origin requests; API calls, subresources and
// frames stay subject to the cross-site rejection.
func managerPageNavigation(r *http.Request) bool {
	return r.Method == http.MethodGet &&
		(r.URL.Path == "/manager" || strings.HasPrefix(r.URL.Path, "/manager/")) &&
		strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Mode")), "navigate") &&
		strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Dest")), "document")
}

func requestPeerIP(r *http.Request) (net.IP, bool) {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		return nil, false
	}
	ip := net.ParseIP(host)
	return ip, ip != nil
}

func (s *Server) URL() string {
	return s.url
}

func (s *Server) BootstrapURL() string {
	// The token lives in the browser fragment. The SPA exchanges it through
	// POST, so it never travels in an HTTP request URL or server access log.
	return s.url + "/#nexus_bootstrap=" + s.BootstrapToken()
}

// BootstrapToken returns the bootstrap token for trusted local programmatic
// clients. Browser launches carry it only in a fragment, which is removed by
// the SPA before normal navigation and is never sent in an HTTP request.
func (s *Server) BootstrapToken() string {
	s.bootstrapMu.RLock()
	defer s.bootstrapMu.RUnlock()
	return s.bootstrap
}

func (s *Server) publishListenState() {
	if err := writeListenState(ListenState{
		URL:             s.url,
		BootstrapURL:    s.BootstrapURL(),
		BootstrapToken:  s.BootstrapToken(),
		PID:             s.pid,
		Loopback:        s.loopback,
		ManagerInternal: s.managerInternal,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to write listen state: %v\n", err)
	}
}

// renewLocalBootstrap replaces the token local programs sign in with. Each
// token still expires, but a service that stays up for days keeps a valid one
// on disk for the Desktop, the HUD and `nexus web open`.
func (s *Server) renewLocalBootstrap() error {
	token, err := s.auth.RenewLocalBootstrapToken()
	if err != nil {
		return err
	}
	s.bootstrapMu.Lock()
	s.bootstrap = token
	s.bootstrapMu.Unlock()
	s.publishListenState()
	return nil
}

func (s *Server) keepLocalBootstrapFresh(ctx context.Context) {
	ticker := time.NewTicker(loopbackBootstrapTTL / 2)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.renewLocalBootstrap(); err != nil {
				slog.Error("renew local sign-in token failed", "error", err)
			}
		}
	}
}

func (s *Server) Start() error {
	cleanup := s.startBackgroundServices()
	defer cleanup()
	err := s.httpServer.Serve(s.listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// startBackgroundServices runs the process-wide side effects that only make
// sense for the full Workspace server. Manager LAN mode is passive: it never
// reconciles workspace chat runs, starts phone attention push or publishes the
// loopback browser endpoint.
func (s *Server) startBackgroundServices() func() {
	if s.managerInternal {
		return func() {}
	}
	// Close chat runs orphaned by a previous process before serving traffic:
	// a restart during a delegated turn would otherwise brick the thread
	// (409 on send, 409 on cancel, no way out).
	if s.chatRuns != nil {
		s.chatRuns.ReconcileWorkspaceChatRuns()
	}
	// Rows misclassified as STALE by the retired binary-fingerprint gate can
	// still have a live SessionHost. Recover them before attention push starts
	// so waiting agents and terminal attach see the real state again.
	if s.api != nil && s.api.runtimes != nil {
		recoverCtx, cancelRecover := context.WithTimeout(context.Background(), 2*time.Second)
		recovered := s.api.runtimes.RecoverLiveStaleRuntimes(recoverCtx)
		cancelRecover()
		if recovered > 0 {
			slog.Info("recovered live stale runtimes", "count", recovered)
		}
	}
	// Notify paired phones only after the attention projection is wired.
	s.startAttentionPush()
	extensionsCtx, stopExtensions := context.WithCancel(context.Background())
	go extensions.Watch(extensionsCtx)
	if s.loopback && s.auth != nil {
		go s.keepLocalBootstrapFresh(extensionsCtx)
	}
	// A Nexus CLI process discovers only the loopback broker URL. Browser
	// grants are separately scoped and cannot authenticate the Nexus UI.
	if tcp, ok := s.listener.Addr().(*net.TCPAddr); ok {
		if err := browsercontrol.PublishBrowserEndpoint(tcp.Port, s.pid); err != nil {
			// A broker that cannot be discovered leaves every provider without
			// browser access, so the failure must be visible, not swallowed.
			slog.Error("publish browser endpoint failed", "port", tcp.Port, "pid", s.pid, "error", err)
		}
	}
	return func() {
		stopExtensions()
		browsercontrol.UnpublishBrowserEndpoint(s.pid)
	}
}

func (s *Server) Handler() http.Handler {
	if s.httpServer == nil {
		return nil
	}
	return s.httpServer.Handler
}

func (s *Server) CreateDesktopSession() (*Session, error) {
	sess, err := s.auth.CreateSession()
	if err != nil {
		return nil, err
	}
	s.auth.SetDesktopSession(sess)
	return sess, nil
}

// handleAuthBootstrap exchanges a one-time bootstrap token sent via POST body
// for a session cookie. The token must never appear in URLs, logs, or browser
// history.
func (s *Server) handleAuthBootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.auth == nil || (!s.auth.directLocalRequest(r) && !verifiedHTTPSRequest(r)) {
		writeError(w, http.StatusUpgradeRequired, "HTTPS required for remote pairing")
		return
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		if !originpolicy.Validate(r.Host, origin) {
			writeError(w, http.StatusForbidden, "invalid origin")
			return
		}
		// HTTP LAN cannot retain Secure cookies. Require a TLS proxy/tunnel,
		// rather than transmitting bearer cookies in plaintext.
		requestHost := r.Host
		if parsedHost, _, err := net.SplitHostPort(requestHost); err == nil {
			requestHost = parsedHost
		} else {
			requestHost = strings.Trim(requestHost, "[]")
		}
		if strings.HasPrefix(strings.ToLower(origin), "http://") &&
			!isLoopbackHost(requestHost) {
			writeError(w, http.StatusUpgradeRequired, "HTTPS required for network access; use a TLS proxy or HTTPS tunnel")
			return
		}
	}
	var body struct {
		Token string `json:"token"`
		// Embedded is the page saying it runs inside the Connect frame. It only
		// picks cookie attributes, and only for Connect sessions.
		Embedded bool `json:"embedded"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil || body.Token == "" {
		writeError(w, http.StatusBadRequest, "missing bootstrap token")
		return
	}
	var sess *Session
	ok := false
	if s.auth.directLocalRequest(r) {
		sess, ok = s.auth.ExchangeLocalBootstrapToken(body.Token)
	}
	if !ok {
		sess, ok = s.auth.ExchangeBootstrapTokenForHost(body.Token, r.Host)
		if !ok || sess == nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired bootstrap token")
			return
		}
		label, kind := DeviceLabelFromUserAgent(r.UserAgent())
		_, _ = s.auth.AnnotateDevice(sess.ID, label, kind)
		// A framed session reconnects through Connect, not by a resume cookie.
		if !body.Embedded || !s.auth.MarkEmbedded(sess.ID) {
			s.maybeIssueRemoteResumeGrant(w, r, sess)
		}
	}
	s.setAuthenticatedSessionCookie(w, r, sess)
	s.setLoopbackDeviceCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"csrf_token":    sess.CSRFToken,
		"expires_at":    sess.ExpiresAt,
		"role":          sessionRole(sess),
	})
}

// handleAuthPair exchanges a short human-typed pairing code (shown next to the
// tunnel QR link in Settings) for a session cookie, so a remote device can
// pair without scanning or pasting the QR bootstrap link. The code inherits
// the invitation's host binding, TTL, single-use semantics and brute-force
// guard; it is never accepted from loopback bootstrap or persisted anywhere.
func (s *Server) handleAuthPair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.auth == nil || (!s.auth.directLocalRequest(r) && !verifiedHTTPSRequest(r)) {
		writeError(w, http.StatusUpgradeRequired, "HTTPS required for remote pairing")
		return
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		if !originpolicy.Validate(r.Host, origin) {
			writeError(w, http.StatusForbidden, "invalid origin")
			return
		}
		// HTTP LAN cannot retain Secure cookies. Require a TLS proxy/tunnel,
		// rather than transmitting bearer cookies in plaintext.
		requestHost := r.Host
		if parsedHost, _, err := net.SplitHostPort(requestHost); err == nil {
			requestHost = parsedHost
		} else {
			requestHost = strings.Trim(requestHost, "[]")
		}
		if strings.HasPrefix(strings.ToLower(origin), "http://") &&
			!isLoopbackHost(requestHost) {
			writeError(w, http.StatusUpgradeRequired, "HTTPS required for network access; use a TLS proxy or HTTPS tunnel")
			return
		}
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "missing pairing code")
		return
	}
	sess, ok := s.auth.ExchangeAccessCode(body.Code, r.Host)
	if !ok || sess == nil {
		writeError(w, http.StatusUnauthorized, "invalid or expired pairing code")
		return
	}
	label, kind := DeviceLabelFromUserAgent(r.UserAgent())
	_, _ = s.auth.AnnotateDevice(sess.ID, label, kind)
	s.maybeIssueRemoteResumeGrant(w, r, sess)
	s.setAuthenticatedSessionCookie(w, r, sess)
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"csrf_token":    sess.CSRFToken,
		"expires_at":    sess.ExpiresAt,
		"role":          sessionRole(sess),
	})
}

// handleAuthLoopbackReauth mints a fresh session for a previously paired
// loopback browser (HttpOnly device cookie) when the fragment bootstrap was
// lost. The process bootstrap secret is never accepted as an anonymous
// capability. Remote / tunnel binds never expose this path.
func (s *Server) handleAuthLoopbackReauth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.auth == nil || !s.auth.directLocalRequest(r) {
		writeError(w, http.StatusForbidden, "loopback reauth unavailable")
		return
	}
	if !requireExactOrigin(r) || !sameOriginFetch(r) {
		writeError(w, http.StatusForbidden, "invalid origin")
		return
	}
	deviceCookie, err := r.Cookie(deviceCookieName)
	if err != nil || deviceCookie == nil || !s.auth.MatchLoopbackDeviceToken(deviceCookie.Value) {
		writeError(w, http.StatusForbidden, "loopback device pairing required")
		return
	}
	sess, err := s.auth.CreateSession()
	if err != nil || sess == nil {
		writeError(w, http.StatusUnauthorized, "unable to mint loopback session")
		return
	}
	s.setAuthenticatedSessionCookie(w, r, sess)
	s.setLoopbackDeviceCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"csrf_token":    sess.CSRFToken,
		"expires_at":    sess.ExpiresAt,
		"idle_timeout":  int(sessionIdleTTL.Seconds()),
	})
}

func (s *Server) setLoopbackDeviceCookie(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil || !s.auth.directLocalRequest(r) {
		return
	}
	token, err := s.auth.IssueDirectLocalDeviceToken(r)
	if err != nil || token == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     deviceCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   false,
		MaxAge:   int(deviceCookieTTL.Seconds()),
	})
}

func (s *Server) clearLoopbackDeviceCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     deviceCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   s.cookieSecure(),
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func clientIsLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) handleDesktopBootstrap(w http.ResponseWriter, r *http.Request) {
	if !originpolicy.IsTrustedDesktopRequest(r.Host, r.Header.Get("Origin"), r.Header.Get("Referer")) {
		writeError(w, http.StatusForbidden, "desktop origin required")
		return
	}

	desktopSess := s.auth.GetDesktopSession()
	if desktopSess == nil {
		writeError(w, http.StatusNotFound, "desktop session not available")
		return
	}
	// Origin/Referer identify the Wails document but are forgeable by any local
	// process talking to loopback. Require the pre-provisioned desktop bearer as
	// a second factor before returning session material.
	sess := s.auth.AuthenticateRequest(r)
	if sess == nil || sess.ID != desktopSess.ID {
		writeError(w, http.StatusUnauthorized, "desktop session authentication required")
		return
	}
	s.setAuthenticatedSessionCookie(w, r, sess)
	writeJSON(w, http.StatusOK, map[string]any{
		"serverUrl":     s.url,
		"sessionToken":  sess.ID,
		"csrfToken":     sess.CSRFToken,
		"authenticated": true,
	})
}

// StopChatAgents stops the agents started by the chat and waits for them. Call
// it before Shutdown, whose deadline is too short to stop a process.
func (s *Server) StopChatAgents() {
	if s != nil && s.chatRuns != nil && !s.managerInternal {
		s.chatRuns.StopWorkspaceChat()
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	browsercontrol.UnpublishBrowserEndpoint(s.pid)
	s.pauseAutoConnect()
	s.voice.Close()
	s.pushWatchMu.Lock()
	pushWatchCancel := s.pushWatchCancel
	s.pushWatchCancel = nil
	s.pushWatchMu.Unlock()
	if pushWatchCancel != nil {
		pushWatchCancel()
	}
	if s.browsers != nil {
		s.browsers.Shutdown()
	}
	removeListenState(s.pid)
	if tunnel := s.tunnelManager(); tunnel != nil {
		tunnel.mu.Lock()
		tunnel.closed = true
		tunnel.cancelPresenceLocked()
		if s.auth != nil {
			s.auth.SetTunnelActive(false)
		}
		presenceDone := tunnel.presenceDone
		active := tunnel.tunnel
		tunnel.tunnel = nil
		tunnel.starting = false
		startCancel := tunnel.startCancel
		tunnel.startCancel = nil
		tunnel.mu.Unlock()
		if startCancel != nil {
			startCancel()
		}
		if active != nil {
			if host := extractTunnelHost(active.URL); host != "" {
				originpolicy.UnregisterTunnelHost(host)
			}
			_ = active.Stop()
		}
		if presenceDone != nil {
			select {
			case <-presenceDone:
			case <-ctx.Done():
			}
		}
	}
	if s.hostname != "" {
		if err := RemoveHostsEntry(s.hostname, nexusIP); err != nil {
			fmt.Fprintf(os.Stderr, "nexus web: could not remove %s from /etc/hosts: %v\n", s.hostname, err)
		}
	}
	if s.tunnelHost != "" {
		originpolicy.UnregisterTunnelHost(s.tunnelHost)
	}
	if s.auth != nil {
		s.auth.SetTunnelActive(false)
		if sess := s.auth.GetDesktopSession(); sess != nil {
			s.auth.RevokeSession(sess.ID)
		}
	}
	return s.httpServer.Shutdown(ctx)
}

// isAddressInUse reports an occupied port. Windows returns WSAEADDRINUSE, which
// Go does not map to syscall.EADDRINUSE.
func isAddressInUse(err error) bool {
	const wsaEAddrInUse = syscall.Errno(10048)
	return errors.Is(err, syscall.EADDRINUSE) || (runtime.GOOS == "windows" && errors.Is(err, wsaEAddrInUse))
}

func OpenBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return startDetached(exec.Command("rundll32", "url.dll", "FileProtocolHandler", url))
	case "darwin":
		return startDetached(exec.Command("open", "-n", "-a", "Google Chrome", "--args", "--app="+url))
	default:
		// Chromium --app= reuses the existing app window by origin and drops the
		// URL fragment. Bootstrap tokens live in #nexus_bootstrap=…, so auth
		// launches must open a normal browser window/tab instead.
		if strings.Contains(url, "nexus_bootstrap=") {
			return browser.Open([]string{url})
		}
		return browser.OpenAppWindow(url)
	}
}

// startDetached launches a fire-and-forget launcher and reaps it, so the web
// core never accumulates zombie children from browser handoffs.
func startDetached(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
