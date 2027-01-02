// Package browsercontrol runs isolated Chromium sessions for the Nexus workspace.
// Chromium never exposes its DevTools endpoint outside the loopback interface.
package browsercontrol

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/gorilla/websocket"
)

const MaxSessions = 4
const chromiumDisableExtensionsFlag = "--disable-extensions"

// CreateOptions configures optional browser session creation settings.
type CreateOptions struct {
	ProfileID string
}

type Info struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	ProfileID      string    `json:"profile_id,omitempty"`
	URL            string    `json:"url"`
	Title          string    `json:"title,omitempty"`
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	OwnerRuntimeID string    `json:"owner_runtime_id,omitempty"`
	ActiveActor    string    `json:"active_actor,omitempty"`
	LastActiveAt   time.Time `json:"last_active_at,omitempty"`
}

var sensitiveURLParameter = regexp.MustCompile(`(?i)(token|secret|password|passwd|auth|session|cookie|credential|api[_-]?key|access[_-]?key|signature|code)`)
var jwtLikeURLSegment = regexp.MustCompile(`(?i)([a-z0-9_-]{16,}\.){2}[a-z0-9_-]{16,}`)
var emailAddress = regexp.MustCompile(`(?i)\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b`)
var labeledSecret = regexp.MustCompile(`(?i)\b(bearer\s+|(?:api[_ -]?key|access[_ -]?token|refresh[_ -]?token|token|secret|password|passwd|authorization|cookie|session[_ -]?id)\s*[:=]\s*)([^\s,;<>"']+)`)
var authorizationHeader = regexp.MustCompile(`(?i)\b(authorization\s*[:=]\s*)(?:bearer\s+)?[^\s,;<>"']+`)
var jwtLikeText = regexp.MustCompile(`(?i)\b(?:[a-z0-9_-]{16,}\.){2}[a-z0-9_-]{16,}\b`)
var commonSecretToken = regexp.MustCompile(`\b(?:sk-[A-Za-z0-9_-]{12,}|gh[pousr]_[A-Za-z0-9_]{16,}|xox[baprs]-[A-Za-z0-9-]{12,}|AIza[A-Za-z0-9_-]{20,})\b`)

func publicURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u == nil {
		return ""
	}
	u.User = nil
	u.Fragment = ""
	u.RawFragment = ""
	if u.RawQuery != "" {
		query := u.Query()
		for key := range query {
			if sensitiveURLParameter.MatchString(key) {
				query.Set(key, "[REDACTED]")
			}
		}
		u.RawQuery = query.Encode()
	}
	u.Path = jwtLikeURLSegment.ReplaceAllString(u.Path, "[REDACTED]")
	u.RawPath = ""
	return u.String()
}

func scrubBrowserText(value string) string {
	value = authorizationHeader.ReplaceAllString(value, "$1[REDACTED]")
	value = labeledSecret.ReplaceAllString(value, "$1[REDACTED]")
	value = jwtLikeText.ReplaceAllString(value, "[REDACTED_TOKEN]")
	value = commonSecretToken.ReplaceAllString(value, "[REDACTED_TOKEN]")
	return emailAddress.ReplaceAllString(value, "[REDACTED_EMAIL]")
}

func sanitizeSnapshotValue(value any, key string) any {
	switch item := value.(type) {
	case map[string]any:
		for childKey, child := range item {
			if sensitiveURLParameter.MatchString(childKey) {
				item[childKey] = "[REDACTED]"
				continue
			}
			item[childKey] = sanitizeSnapshotValue(child, childKey)
		}
		return item
	case []any:
		for index := range item {
			item[index] = sanitizeSnapshotValue(item[index], key)
		}
		return item
	case string:
		if key == "url" {
			return publicURL(item)
		}
		return scrubBrowserText(item)
	default:
		return value
	}
}

func sanitizeSnapshotJSON(raw json.RawMessage) (json.RawMessage, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("decode browser snapshot: %w", err)
	}
	clean, err := json.Marshal(sanitizeSnapshotValue(value, ""))
	if err != nil {
		return nil, fmt.Errorf("encode sanitized browser snapshot: %w", err)
	}
	return clean, nil
}

type Action struct {
	Type       string  `json:"type"`
	URL        string  `json:"url,omitempty"`
	Text       string  `json:"text,omitempty"`
	Selector   string  `json:"selector,omitempty"`
	TimeoutMS  int     `json:"timeout_ms,omitempty"`
	Width      int     `json:"width,omitempty"`
	Height     int     `json:"height,omitempty"`
	Key        string  `json:"key,omitempty"`
	X          float64 `json:"x,omitempty"`
	Y          float64 `json:"y,omitempty"`
	DeltaY     float64 `json:"delta_y,omitempty"`
	ClickCount int     `json:"click_count,omitempty"`
	Button     string  `json:"button,omitempty"`
}

type Session struct {
	mu                           sync.Mutex
	info                         Info
	previewOrigin                string
	previewRegistry              *RuntimePreviewRegistry
	previewViolation             bool
	onPreviewViolation           func()
	wsURL                        string
	cmd                          *exec.Cmd
	done                         chan struct{}
	directory                    string
	persistent                   bool
	profileRelease               func()
	researchOnly                 bool
	researchP2PBlocked           bool
	researchProxy                *researchEgressProxy
	closed                       bool
	cdpConn                      *websocket.Conn
	cdpNextID                    int
	researchRemoteIPs            map[string]researchDocumentResponse
	researchMainTargetID         string
	researchExtensionsDisabled   bool
	researchMainFrameID          string
	researchMainLoaderID         string
	researchUnsafe               researchUnsafeResponse
	researchTargetsSeen          bool
	researchTargetConn           *websocket.Conn
	researchTargetNextID         int
	researchTargetMonitorHealthy atomic.Bool
	researchTargetUnsafe         atomic.Bool
	researchNetworkGuard         bool
	researchNetworkGuardReady    bool
	researchGuardTimer           *time.Timer
	researchGuardEpoch           uint64
	controller                   string
	controllerUntil              time.Time
	handoff                      Handoff
	streamMu                     sync.Mutex
	streamReaders                map[chan []byte]struct{}
	streamCancel                 context.CancelFunc
}

type cdpProtocolError struct {
	message string
}

func (e cdpProtocolError) Error() string { return e.message }

type Manager struct {
	runtimeMu           sync.Mutex
	mu                  sync.RWMutex
	sessions            map[string]*Session
	pending             int
	closing             bool
	profileRoot         string
	profileReservations map[string]struct{}
	grants              map[[32]byte]grantEntry
	previewRegistry     *RuntimePreviewRegistry
}

// SetProfileRoot overrides where persistent browser profiles are stored.
// Tests use this to isolate profile directories from the user's DataDir.
func (m *Manager) SetProfileRoot(dir string) {
	m.mu.Lock()
	m.profileRoot = strings.TrimSpace(dir)
	m.mu.Unlock()
}

func (m *Manager) resolveProfileRoot() (string, error) {
	m.mu.RLock()
	root := m.profileRoot
	m.mu.RUnlock()
	if root != "" {
		return root, nil
	}
	dataDir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dataDir, "browser-profiles"), nil
}

func sanitizeProfileSegment(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(trimmed))
	changed := false
	for _, r := range trimmed {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
			changed = true
		}
	}
	stem := b.String()
	if stem == "" || stem == "." || stem == ".." || strings.Contains(stem, "..") || strings.HasPrefix(stem, ".") || len(stem) > 80 || changed {
		sum := sha256.Sum256([]byte(trimmed))
		prefix := stem
		if len(prefix) > 32 {
			prefix = prefix[:32]
		}
		prefix = strings.Trim(strings.ReplaceAll(prefix, "..", "_"), "._")
		if prefix == "" {
			prefix = "profile"
		}
		return prefix + "-" + hex.EncodeToString(sum[:8])
	}
	return stem
}

func ensurePrivateProfileDirectory(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("browser profile path must be a real directory: %s", path)
	}
	if err := os.Chmod(path, 0700); err != nil {
		return err
	}
	return nil
}

// reservePersistentProfileDir atomically reserves a profile path for this
// manager until the caller has either registered its live session or failed.
// The release function must be called on every return path.
func (m *Manager) reservePersistentProfileDir(projectID, profileID string) (string, bool, func(), error) {
	projSeg := sanitizeProfileSegment(projectID)
	profSeg := sanitizeProfileSegment(profileID)
	if projSeg == "" || profSeg == "" {
		return "", false, nil, nil
	}
	root, err := m.resolveProfileRoot()
	if err != nil {
		return "", false, nil, err
	}
	dir := filepath.Join(root, projSeg, profSeg)
	m.mu.Lock()
	inUse := false
	for _, existing := range m.sessions {
		if existing.directory == dir {
			inUse = true
			break
		}
	}
	if _, reserved := m.profileReservations[dir]; reserved {
		inUse = true
	}
	if inUse {
		m.mu.Unlock()
		return "", false, nil, nil
	}
	if m.profileReservations == nil {
		m.profileReservations = make(map[string]struct{})
	}
	m.profileReservations[dir] = struct{}{}
	m.mu.Unlock()

	var profileLock *os.File
	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() {
			if profileLock != nil {
				_ = profileLock.Close()
			}
			m.mu.Lock()
			delete(m.profileReservations, dir)
			m.mu.Unlock()
		})
	}
	for _, path := range []string{root, filepath.Dir(dir), dir} {
		if err := ensurePrivateProfileDirectory(path); err != nil {
			release()
			return "", false, nil, err
		}
	}
	lockPath := filepath.Join(dir, ".nexus-profile.lock")
	profileLock, err = openExclusiveLockFile(lockPath)
	if err != nil {
		release()
		return "", false, nil, fmt.Errorf("open persistent browser profile lock: %w", err)
	}
	if err := profileLock.Chmod(0o600); err != nil {
		release()
		return "", false, nil, fmt.Errorf("secure persistent browser profile lock: %w", err)
	}
	if err := tryExclusiveFileLock(profileLock); err != nil {
		release()
		return "", false, nil, fmt.Errorf("persistent browser profile is already locked: %w", err)
	}
	// DevToolsActivePort is only a discovery hint and must not survive into a
	// new launch. Leave Chromium's Singleton* markers to Chromium: an orphaned
	// browser may still own them after its Nexus manager exits.
	if err := removeStaleDevToolsPort(dir); err != nil {
		release()
		return "", false, nil, fmt.Errorf("clear stale browser DevTools port: %w", err)
	}
	return dir, true, release, nil
}

func removeStaleDevToolsPort(dir string) error {
	err := os.Remove(filepath.Join(dir, "DevToolsActivePort"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func NewManager() *Manager { return NewManagerWithRuntimePreviewInspector(nil) }

// NewManagerWithRuntimePreviewInspector enables runtime-owned previews only
// when a platform supervisor can prove process lineage and socket ownership.
// A nil inspector keeps runtime previews fail-closed; user-granted browser
// sessions continue to support ordinary external navigation.
func NewManagerWithRuntimePreviewInspector(inspector RuntimePreviewInspector) *Manager {
	return &Manager{sessions: make(map[string]*Session), previewRegistry: NewRuntimePreviewRegistry(inspector)}
}

// RegisterRuntimePreview is reserved for a Nexus process supervisor. It is not
// exposed by the browser MCP/API surface, and fails closed without an inspector.
func (m *Manager) RegisterRuntimePreview(reg RuntimePreviewRegistration) error {
	if m == nil || m.previewRegistry == nil {
		return errors.New("runtime preview supervisor unavailable")
	}
	m.runtimeMu.Lock()
	defer m.runtimeMu.Unlock()
	return m.previewRegistry.Register(reg)
}

func (m *Manager) RevokeRuntimePreview(runtimeID string) {
	if m == nil {
		return
	}
	m.runtimeMu.Lock()
	if m.previewRegistry != nil {
		m.previewRegistry.Revoke(runtimeID)
	}
	if session, ok := m.FindRuntimeBrowser(runtimeID); ok {
		m.Close(session.info.ID)
	}
	m.runtimeMu.Unlock()
}

func publicActorIdentity(actor string) string {
	switch {
	case strings.HasPrefix(actor, "human:"):
		return "human"
	case strings.HasPrefix(actor, "agent:"):
		return actor
	case actor != "":
		return "other"
	default:
		return ""
	}
}

// infoLocked returns browser metadata without exposing authenticated human
// session IDs that are embedded in internal controller identities.
func (s *Session) infoLocked() Info {
	item := s.info
	item.URL = publicURL(item.URL)
	item.ActiveActor = ""
	if s.controller != "" && time.Now().Before(s.controllerUntil) {
		item.ActiveActor = publicActorIdentity(s.controller)
	}
	return item
}

// NormalizeURL prepends an appropriate HTTP or HTTPS scheme to a raw URL string
// when no scheme is supplied, trimming surrounding whitespace.
// Localhost, loopback and zero addresses default to http://; domain names default to https://.
func NormalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return raw
	}
	if strings.HasPrefix(lower, "//") {
		return "https:" + raw
	}
	// If it already has an explicit scheme (e.g. ftp://, file://, javascript:, vbscript:, data:, about:)
	if strings.Contains(raw, "://") ||
		strings.HasPrefix(lower, "javascript:") ||
		strings.HasPrefix(lower, "vbscript:") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "about:") ||
		strings.HasPrefix(lower, "mailto:") {
		return raw
	}
	host := raw
	if idx := strings.IndexAny(host, "/?#"); idx != -1 {
		host = host[:idx]
	}
	lowerHost := strings.ToLower(host)
	if lowerHost == "localhost" || strings.HasPrefix(lowerHost, "localhost:") ||
		lowerHost == "127.0.0.1" || strings.HasPrefix(lowerHost, "127.0.0.1:") ||
		lowerHost == "0.0.0.0" || strings.HasPrefix(lowerHost, "0.0.0.0:") ||
		lowerHost == "[::1]" || strings.HasPrefix(lowerHost, "[::1]:") {
		return "http://" + raw
	}
	return "https://" + raw
}

func ValidURL(raw string) error {
	raw = NormalizeURL(raw)
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return errors.New("browser URL must be an HTTP(S) address without embedded credentials")
	}
	host := strings.ToLower(u.Hostname())
	if host == "metadata.google.internal" || host == "metadata" {
		return errors.New("cloud metadata destinations are blocked")
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()) {
		return errors.New("link-local, multicast and metadata addresses are blocked")
	}
	return nil
}

func chromeExecutable() (string, error) {
	if p := os.Getenv("NEXUS_CHROMIUM_PATH"); p != "" {
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("NEXUS_CHROMIUM_PATH: %w", err)
		}
		return p, nil
	}
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge", "msedge", "chrome", "chrome.exe", "msedge.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	candidates := []string{}
	if runtime.GOOS == "darwin" {
		candidates = append(candidates, "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge")
	}
	if runtime.GOOS == "windows" {
		for _, root := range []string{os.Getenv("PROGRAMFILES"), os.Getenv("PROGRAMFILES(X86)"), os.Getenv("LOCALAPPDATA")} {
			if root != "" {
				candidates = append(candidates, filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"), filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"))
			}
		}
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("Chromium/Chrome/Edge not found; install a Chromium browser or set NEXUS_CHROMIUM_PATH")
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type target struct {
	Type                 string `json:"type"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func findPage(port string) (string, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/json/list")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("DevTools returned %d", resp.StatusCode)
	}
	var pages []target
	if err := json.NewDecoder(resp.Body).Decode(&pages); err != nil {
		return "", err
	}
	for _, page := range pages {
		if page.Type == "page" && strings.HasPrefix(page.WebSocketDebuggerURL, "ws://127.0.0.1:") {
			return page.WebSocketDebuggerURL, nil
		}
		// Chromium sometimes publishes a localhost URL rather than an IPv4 address.
		if page.Type == "page" && strings.HasPrefix(page.WebSocketDebuggerURL, "ws://localhost:") {
			return page.WebSocketDebuggerURL, nil
		}
	}
	return "", errors.New("chromium has no debuggable page")
}

func findBrowser(port string) (string, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/json/version")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("DevTools returned %d", resp.StatusCode)
	}
	var version struct {
		BrowserWebSocketURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&version); err != nil {
		return "", err
	}
	if !strings.HasPrefix(version.BrowserWebSocketURL, "ws://127.0.0.1:"+port+"/devtools/browser/") {
		return "", errors.New("chromium browser target is not loopback")
	}
	return version.BrowserWebSocketURL, nil
}

func researchPageTargetID(wsURL string) string {
	parsed, err := url.Parse(wsURL)
	if err != nil || !strings.HasPrefix(parsed.Path, "/devtools/page/") {
		return ""
	}
	return strings.TrimPrefix(parsed.Path, "/devtools/page/")
}

func setupResearchTargetMonitor(ctx context.Context, port string, s *Session) bool {
	url, err := findBrowser(port)
	if err != nil {
		return false
	}
	dialer := websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	conn, _, err := dialer.DialContext(ctx, url, nil)
	if err != nil {
		return false
	}
	var nextID int
	call := func(method string, params any) error {
		nextID++
		commandID := nextID
		_ = conn.SetReadDeadline(time.Now().Add(8 * time.Second))
		_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
		if err := conn.WriteJSON(map[string]any{"id": commandID, "method": method, "params": params}); err != nil {
			return err
		}
		for {
			var msg struct {
				ID     int             `json:"id"`
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return err
			}
			if msg.Method != "" {
				if err := handleResearchTargetEvent(s, conn, &nextID, msg.Method, msg.Params); err != nil {
					return err
				}
				continue
			}
			if msg.ID != commandID {
				continue
			}
			if msg.Error != nil {
				return cdpProtocolError{message: msg.Error.Message}
			}
			return nil
		}
	}
	if err := call("Target.setAutoAttach", map[string]any{
		"autoAttach": true, "waitForDebuggerOnStart": true, "flatten": true,
	}); err != nil {
		_ = conn.Close()
		return false
	}
	if err := call("Target.setDiscoverTargets", map[string]any{"discover": true}); err != nil {
		_ = conn.Close()
		return false
	}
	// The setup calls need bounded reads, but the event monitor must remain
	// alive across idle periods. Leaving the setup deadline in place would
	// silently stop worker observation after eight seconds.
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		_ = conn.Close()
		return false
	}
	s.researchTargetConn = conn
	s.researchTargetNextID = nextID
	s.researchTargetMonitorHealthy.Store(true)
	go s.readResearchTargetEvents(conn)
	return true
}

func handleResearchTargetEvent(s *Session, conn *websocket.Conn, nextID *int, method string, params json.RawMessage) error {
	if method == "Target.targetCreated" || method == "Target.targetInfoChanged" {
		if targetType := researchUnverifiableTargetType(s, params); targetType != "" {
			s.researchTargetUnsafe.Store(true)
			s.mu.Lock()
			s.markResearchUnverifiableResponse(method + ":" + targetType)
			s.mu.Unlock()
		}
		return nil
	}
	if method != "Target.attachedToTarget" {
		return nil
	}
	var event struct {
		SessionID          string `json:"sessionId"`
		WaitingForDebugger bool   `json:"waitingForDebugger"`
		TargetInfo         struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
			URL      string `json:"url"`
		} `json:"targetInfo"`
	}
	if err := json.Unmarshal(params, &event); err != nil {
		s.researchTargetUnsafe.Store(true)
		s.mu.Lock()
		s.markResearchUnverifiableResponse("unparseable attached target")
		s.mu.Unlock()
		return err
	}
	if targetType := researchUnverifiableTargetInfoForSession(s, event.TargetInfo.Type, event.TargetInfo.URL, event.TargetInfo.TargetID); targetType != "" {
		s.researchTargetUnsafe.Store(true)
		s.mu.Lock()
		s.markResearchUnverifiableResponse(method + ":" + targetType)
		s.mu.Unlock()
	}
	if !event.WaitingForDebugger || event.SessionID == "" {
		return nil
	}
	*nextID = *nextID + 1
	_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
	return conn.WriteJSON(map[string]any{
		"id": *nextID, "sessionId": event.SessionID,
		"method": "Runtime.runIfWaitingForDebugger", "params": map[string]any{},
	})
}

func (s *Session) readResearchTargetEvents(conn *websocket.Conn) {
	for {
		var msg struct {
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := conn.ReadJSON(&msg); err != nil {
			s.researchTargetMonitorHealthy.Store(false)
			s.mu.Lock()
			if s.researchTargetConn == conn {
				s.researchTargetsSeen = false
			}
			s.mu.Unlock()
			_ = conn.Close()
			return
		}
		if msg.Method == "" {
			continue
		}
		nextID := s.researchTargetNextID
		if err := handleResearchTargetEvent(s, conn, &nextID, msg.Method, msg.Params); err != nil {
			s.researchTargetMonitorHealthy.Store(false)
			s.mu.Lock()
			s.researchTargetsSeen = false
			s.mu.Unlock()
			return
		}
		s.mu.Lock()
		s.researchTargetNextID = nextID
		s.mu.Unlock()
	}
}

func resolveChromeUserAgent(binary string) string {
	fullVersion := "156.0.0.0"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, binary, "--version").Output(); err == nil {
		m := regexp.MustCompile(`\b(\d+)\.(\d+\.\d+\.\d+)\b`).FindStringSubmatch(string(out))
		if len(m) > 2 {
			fullVersion = m[1] + ".0.0.0"
		} else {
			mShort := regexp.MustCompile(`\b(\d+)\b`).FindStringSubmatch(string(out))
			if len(mShort) > 1 {
				fullVersion = mShort[1] + ".0.0.0"
			}
		}
	}
	switch runtime.GOOS {
	case "darwin":
		return fmt.Sprintf("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s Safari/537.36", fullVersion)
	case "windows":
		return fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s Safari/537.36", fullVersion)
	default:
		return fmt.Sprintf("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s Safari/537.36", fullVersion)
	}
}

func (m *Manager) Create(ctx context.Context, projectID, initialURL string) (Info, error) {
	return m.CreateWithOptions(ctx, projectID, initialURL, CreateOptions{})
}

func (m *Manager) CreateWithOptions(ctx context.Context, projectID, initialURL string, opts CreateOptions) (Info, error) {
	return m.createWithProfile(ctx, projectID, initialURL, opts.ProfileID, "", "", nil)
}

// CreateNexResearchSession starts a disposable, empty-profile Browser session
// for one public page review. P2P and Service Workers are disabled before the
// first page navigation so a pre-existing connection cannot feed the review.
func (m *Manager) CreateNexResearchSession(ctx context.Context, projectID, initialURL string) (Info, error) {
	cleanURL := researchURL(initialURL, publicResearchOrigin)
	if cleanURL == "" {
		return Info{}, ErrNexResearchUnavailable
	}
	info, err := m.createWithProxyPolicy(ctx, projectID, cleanURL, "", "", "", nil, true, researchProxyPolicy{})
	if err != nil {
		return Info{}, err
	}
	time.AfterFunc(researchNetworkGuardTTL, func() { m.Close(info.ID) })
	return info, nil
}

func (m *Manager) create(ctx context.Context, projectID, initialURL, ownerRuntimeID, previewOrigin string, previewRegistry *RuntimePreviewRegistry) (Info, error) {
	return m.createWithProfile(ctx, projectID, initialURL, "", ownerRuntimeID, previewOrigin, previewRegistry)
}

func (m *Manager) createWithProfile(ctx context.Context, projectID, initialURL, profileID, ownerRuntimeID, previewOrigin string, previewRegistry *RuntimePreviewRegistry) (Info, error) {
	return m.createWithPolicy(ctx, projectID, initialURL, profileID, ownerRuntimeID, previewOrigin, previewRegistry, false)
}

func (m *Manager) createWithPolicy(ctx context.Context, projectID, initialURL, profileID, ownerRuntimeID, previewOrigin string, previewRegistry *RuntimePreviewRegistry, researchOnly bool) (Info, error) {
	return m.createWithProxyPolicy(ctx, projectID, initialURL, profileID, ownerRuntimeID, previewOrigin, previewRegistry, researchOnly, researchProxyPolicy{})
}

func (m *Manager) createWithProxyPolicy(ctx context.Context, projectID, initialURL, profileID, ownerRuntimeID, previewOrigin string, previewRegistry *RuntimePreviewRegistry, researchOnly bool, proxyPolicy researchProxyPolicy) (Info, error) {
	if strings.TrimSpace(projectID) == "" {
		return Info{}, errors.New("project_id required")
	}
	if initialURL == "" {
		initialURL = "https://example.org"
	} else {
		initialURL = NormalizeURL(initialURL)
	}
	if err := ValidURL(initialURL); err != nil {
		return Info{}, err
	}
	m.mu.Lock()
	if m.closing {
		m.mu.Unlock()
		return Info{}, errors.New("browser manager is shutting down")
	}
	if len(m.sessions)+m.pending >= MaxSessions {
		m.mu.Unlock()
		return Info{}, fmt.Errorf("maximum %d browser sessions", MaxSessions)
	}
	m.pending++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.pending--
		m.mu.Unlock()
	}()
	binary, err := chromeExecutable()
	if err != nil {
		return Info{}, err
	}
	id, err := randomID()
	if err != nil {
		return Info{}, err
	}
	var directory string
	var persistent bool
	var profileRelease func()
	defer func() {
		if profileRelease != nil {
			profileRelease()
		}
	}()
	if ownerRuntimeID == "" && !researchOnly && strings.TrimSpace(profileID) != "" {
		pDir, ok, release, pErr := m.reservePersistentProfileDir(projectID, profileID)
		if pErr != nil {
			return Info{}, fmt.Errorf("reserve browser profile: %w", pErr)
		}
		if !ok {
			return Info{}, errors.New("browser profile is already in use")
		}
		profileRelease = release
		directory = pDir
		persistent = true
	}
	if directory == "" {
		directory, err = os.MkdirTemp("", "nexus-chromium-")
		if err != nil {
			return Info{}, err
		}
		if err := os.Chmod(directory, 0700); err != nil {
			_ = os.RemoveAll(directory)
			return Info{}, err
		}
	}
	removeDirOnExit := func() {
		if persistent {
			_ = removeStaleDevToolsPort(directory)
			return
		}
		_ = os.RemoveAll(directory)
	}
	var researchProxy *researchEgressProxy
	if researchOnly {
		researchProxy, err = newResearchEgressProxy(proxyPolicy)
		if err != nil {
			removeDirOnExit()
			return Info{}, fmt.Errorf("start Research egress proxy: %w", err)
		}
	}
	userAgent := resolveChromeUserAgent(binary)
	args := []string{
		"--headless=new", "--remote-debugging-port=0", "--remote-debugging-address=127.0.0.1",
		"--user-data-dir=" + directory, "--no-first-run", "--no-default-browser-check",
		chromiumDisableExtensionsFlag, "--disable-background-networking", "--window-size=1280,800",
		"--disable-blink-features=AutomationControlled",
		"--lang=pt-BR,pt,en-US,en",
		"--user-agent=" + userAgent,
	}
	if researchProxy != nil {
		args = append(args, "--proxy-server=http://"+researchProxy.endpoint, "--proxy-bypass-list=<-loopback>", "--disable-quic")
		if researchProxy.testOnlyAllowInsecureTLSCerts {
			args = append(args, "--ignore-certificate-errors")
		}
	}
	args = append(args, "about:blank")
	cmd := exec.Command(binary, args...)
	if err := cmd.Start(); err != nil {
		if researchProxy != nil {
			researchProxy.Close()
		}
		removeDirOnExit()
		return Info{}, err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	cleanup := func() {
		_ = cmd.Process.Kill()
		<-done
		if researchProxy != nil {
			researchProxy.Close()
		}
		removeDirOnExit()
	}
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	var port, ws string
	start := time.NewTicker(100 * time.Millisecond)
	defer start.Stop()
	for ws == "" {
		select {
		case <-ctx.Done():
			cleanup()
			return Info{}, ctx.Err()
		case <-done:
			if researchProxy != nil {
				researchProxy.Close()
			}
			removeDirOnExit()
			return Info{}, errors.New("chromium exited before DevTools became ready")
		case <-deadline.C:
			cleanup()
			return Info{}, errors.New("chromium DevTools startup timeout")
		case <-start.C:
			b, err := os.ReadFile(filepath.Join(directory, "DevToolsActivePort"))
			if err != nil {
				continue
			}
			line := strings.SplitN(string(b), "\n", 2)[0]
			n, parseErr := strconv.Atoi(strings.TrimSpace(line))
			if parseErr != nil || n < 1 || n > 65535 {
				continue
			}
			port = strconv.Itoa(n)
			ws, _ = findPage(port)
		}
	}
	s := &Session{
		info:          Info{ID: id, ProjectID: projectID, ProfileID: strings.TrimSpace(profileID), URL: initialURL, Width: 1280, Height: 800, OwnerRuntimeID: ownerRuntimeID, LastActiveAt: time.Now()},
		previewOrigin: previewOrigin, previewRegistry: previewRegistry,
		wsURL: ws, researchMainTargetID: researchPageTargetID(ws), researchExtensionsDisabled: true,
		cmd: cmd, done: done, directory: directory, persistent: persistent, researchOnly: researchOnly,
		researchProxy: researchProxy,
	}
	if ownerRuntimeID != "" {
		s.onPreviewViolation = func() { m.Close(id) }
	}
	_ = s.call(ctx, "Network.enable", map[string]any{}, nil)
	if researchOnly {
		if err := s.call(ctx, "Network.setCacheDisabled", map[string]any{"cacheDisabled": true}, nil); err != nil {
			cleanup()
			return Info{}, ErrNexResearchUnavailable
		}
		if err := s.call(ctx, "Network.setBypassServiceWorker", map[string]any{"bypass": true}, nil); err != nil {
			cleanup()
			return Info{}, ErrNexResearchUnavailable
		}
		if err := s.call(ctx, "Network.emulateNetworkConditionsByRule", map[string]any{
			"matchedNetworkConditions": []any{}, "blockP2P": true,
		}, nil); err != nil {
			cleanup()
			return Info{}, ErrNexResearchUnavailable
		}
		s.researchNetworkGuard = true
		s.researchNetworkGuardReady = true
		s.researchP2PBlocked = true
	}
	s.researchTargetsSeen = setupResearchTargetMonitor(ctx, port, s)
	_ = s.call(ctx, "Network.setUserAgentOverride", map[string]any{
		"userAgent":      userAgent,
		"acceptLanguage": "pt-BR,pt;q=0.9,en-US;q=0.8,en;q=0.7",
	}, nil)
	_ = s.call(ctx, "Page.enable", map[string]any{}, nil)
	if researchOnly {
		if err := s.call(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": researchDisableWebRTCScript,
		}, nil); err != nil {
			cleanup()
			return Info{}, ErrNexResearchUnavailable
		}
	}
	if s.previewOrigin != "" {
		if err := s.call(ctx, "Fetch.enable", map[string]any{"patterns": []map[string]string{{"urlPattern": "*", "requestStage": "Request"}}}, nil); err != nil {
			cleanup()
			return Info{}, fmt.Errorf("enable runtime preview navigation guard: %w", err)
		}
	}
	_ = s.call(ctx, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false,
	}, nil)
	_ = s.call(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": "Object.defineProperty(navigator, 'webdriver', { get: () => undefined });" +
			"Object.defineProperty(navigator, 'languages', { get: () => ['pt-BR', 'pt', 'en-US', 'en'] });" +
			"Object.defineProperty(navigator, 'language', { get: () => 'pt-BR' });" +
			"if (!window.chrome) { window.chrome = { runtime: {}, loadTimes: () => {}, csi: () => {}, app: {} }; };" +
			"const getParam = WebGLRenderingContext.prototype.getParameter;" +
			"WebGLRenderingContext.prototype.getParameter = function(p) {" +
			"  if (p === 37445) return 'Intel Open Source Technology Center';" +
			"  if (p === 37446) return 'Mesa DRI Intel(R) HD Graphics (Skylake GT2)';" +
			"  return getParam.apply(this, arguments);" +
			"};" +
			"if (typeof WebGL2RenderingContext !== 'undefined') {" +
			"  const getParam2 = WebGL2RenderingContext.prototype.getParameter;" +
			"  WebGL2RenderingContext.prototype.getParameter = function(p) {" +
			"    if (p === 37445) return 'Intel Open Source Technology Center';" +
			"    if (p === 37446) return 'Mesa DRI Intel(R) HD Graphics (Skylake GT2)';" +
			"    return getParam2.apply(this, arguments);" +
			"  };" +
			"}",
	}, nil)
	if err := s.navigate(ctx, initialURL); err != nil && !isNetworkNavigationError(err) {
		cleanup()
		return Info{}, err
	}
	m.mu.Lock()
	if m.closing {
		m.mu.Unlock()
		cleanup()
		return Info{}, errors.New("browser manager is shutting down")
	}
	s.profileRelease = profileRelease
	m.sessions[id] = s
	profileRelease = nil
	m.mu.Unlock()
	return s.Info(), nil
}

func (m *Manager) List(projectID string) []Info {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]Info, 0)
	for _, s := range m.sessions {
		s.mu.Lock()
		if !s.researchOnly && (projectID == "" || s.info.ProjectID == projectID) {
			result = append(result, s.infoLocked())
		}
		s.mu.Unlock()
	}
	return result
}

func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.RLock()
	s, ok := m.sessions[id]
	m.mu.RUnlock()
	return s, ok
}

func (m *Manager) Close(id string) bool {
	m.mu.Lock()
	s, exists := m.sessions[id]
	if exists {
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	if !exists {
		return false
	}
	// Immediately revoke every credential scoped to this browser.
	m.mu.Lock()
	for digest, entry := range m.grants {
		if entry.SessionID == id {
			delete(m.grants, digest)
		}
	}
	m.mu.Unlock()
	s.stopStream()
	s.mu.Lock()
	s.closed = true
	s.researchNetworkGuard = false
	s.researchNetworkGuardReady = false
	s.researchTargetMonitorHealthy.Store(false)
	s.researchGuardEpoch++
	if s.researchGuardTimer != nil {
		s.researchGuardTimer.Stop()
		s.researchGuardTimer = nil
	}
	if s.cdpConn != nil {
		_ = s.cdpConn.Close()
		s.cdpConn = nil
	}
	if s.researchTargetConn != nil {
		_ = s.researchTargetConn.Close()
		s.researchTargetConn = nil
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	if s.done != nil {
		<-s.done
	}
	if s.researchProxy != nil {
		s.researchProxy.Close()
	}
	if s.persistent {
		_ = removeStaleDevToolsPort(s.directory)
	} else if s.directory != "" {
		_ = os.RemoveAll(s.directory)
	}
	profileRelease := s.profileRelease
	s.profileRelease = nil
	s.mu.Unlock()
	if profileRelease != nil {
		profileRelease()
	}
	return true
}

func (m *Manager) Shutdown() {
	m.mu.Lock()
	m.closing = true
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Close(id)
	}
}

// call is serialized by Session.mu. One CDP connection is reused for commands
// and snapshots. A failed connection is discarded and dialed again next time.
func (s *Session) call(ctx context.Context, method string, params any, into any) error {
	if s.closed {
		return errors.New("browser session closed")
	}
	timeout := 8 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		return context.DeadlineExceeded
	}
	if s.cdpConn == nil {
		dialer := websocket.Dialer{HandshakeTimeout: timeout}
		conn, _, err := dialer.DialContext(ctx, s.wsURL, nil)
		if err != nil {
			return fmt.Errorf("DevTools connect: %w", err)
		}
		s.cdpConn = conn
	}
	c := s.cdpConn
	_ = c.SetReadDeadline(time.Now().Add(timeout))
	_ = c.SetWriteDeadline(time.Now().Add(timeout))
	s.cdpNextID++
	id := s.cdpNextID
	fail := func(err error) error {
		_ = c.Close()
		s.cdpConn = nil
		return err
	}
	if err := c.WriteJSON(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return fail(err)
	}
	for {
		var msg struct {
			ID     int             `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := c.ReadJSON(&msg); err != nil {
			return fail(err)
		}
		if msg.ID != id {
			if msg.Method == "Network.responseReceived" {
				s.recordResearchResponse(msg.Params)
			}
			if isResearchUnverifiableNetworkEvent(msg.Method) {
				s.markResearchUnverifiableResponse(msg.Method)
			}
			if targetType := researchUnverifiableTargetType(s, msg.Params); (msg.Method == "Target.targetCreated" || msg.Method == "Target.targetInfoChanged") && targetType != "" {
				s.researchTargetUnsafe.Store(true)
				s.markResearchUnverifiableResponse(msg.Method + ":" + targetType)
			}
			if msg.Method == "Target.attachedToTarget" {
				var event struct {
					SessionID          string `json:"sessionId"`
					WaitingForDebugger bool   `json:"waitingForDebugger"`
					TargetInfo         struct {
						TargetID string `json:"targetId"`
						Type     string `json:"type"`
						URL      string `json:"url"`
					} `json:"targetInfo"`
				}
				if json.Unmarshal(msg.Params, &event) != nil {
					s.researchTargetUnsafe.Store(true)
					s.markResearchUnverifiableResponse("unparseable attached target")
				} else if targetType := researchUnverifiableTargetInfoForSession(s, event.TargetInfo.Type, event.TargetInfo.URL, event.TargetInfo.TargetID); targetType != "" {
					s.researchTargetUnsafe.Store(true)
					s.markResearchUnverifiableResponse("Target.attachedToTarget:" + targetType)
				}
				if event.WaitingForDebugger && event.SessionID != "" {
					s.cdpNextID++
					if err := c.WriteJSON(map[string]any{
						"id": s.cdpNextID, "sessionId": event.SessionID,
						"method": "Runtime.runIfWaitingForDebugger", "params": map[string]any{},
					}); err != nil {
						return fail(err)
					}
				}
			}
			if msg.Method == "Fetch.requestPaused" && s.previewOrigin != "" {
				if err := s.handlePreviewRequestPaused(c, msg.Params); err != nil {
					return err
				}
			}
			continue
		}
		if msg.Error != nil {
			return cdpProtocolError{message: msg.Error.Message}
		}
		if into != nil {
			return json.Unmarshal(msg.Result, into)
		}
		return nil
	}
}

func (s *Session) handlePreviewRequestPaused(c *websocket.Conn, raw json.RawMessage) error {
	var event struct {
		RequestID    string `json:"requestId"`
		ResourceType string `json:"resourceType"`
		Request      struct {
			URL string `json:"url"`
		} `json:"request"`
	}
	if err := json.Unmarshal(raw, &event); err != nil || event.RequestID == "" {
		return errors.New("invalid Chromium preview navigation event")
	}
	target, _, parseErr := parseRuntimePreviewURL(event.Request.URL)
	if parseErr == nil && runtimePreviewOrigin(target) == s.previewOrigin {
		s.cdpNextID++
		return c.WriteJSON(map[string]any{"id": s.cdpNextID, "method": "Fetch.continueRequest", "params": map[string]any{"requestId": event.RequestID}})
	}
	s.cdpNextID++
	_ = c.WriteJSON(map[string]any{"id": s.cdpNextID, "method": "Fetch.failRequest", "params": map[string]any{"requestId": event.RequestID, "errorReason": "BlockedByClient"}})
	if event.ResourceType != "Document" {
		return nil
	}
	s.previewViolation = true
	s.closed = true
	if s.previewRegistry != nil {
		s.previewRegistry.Revoke(s.info.OwnerRuntimeID)
	}
	s.cdpConn = nil
	_ = c.Close()
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	if s.onPreviewViolation != nil {
		go s.onPreviewViolation()
	}
	return errors.New("runtime preview attempted cross-origin document navigation; browser session stopped")
}

func (s *Session) navigate(ctx context.Context, raw string) error {
	if err := s.validateNavigation(raw); err != nil {
		return err
	}
	raw = NormalizeURL(raw)
	var result struct {
		ErrorText string `json:"errorText"`
	}
	if err := s.call(ctx, "Page.navigate", map[string]any{"url": raw}, &result); err != nil {
		return err
	}
	s.info.URL = raw
	s.info.LastActiveAt = time.Now()
	if result.ErrorText != "" {
		return &NavigationError{URL: raw, Reason: result.ErrorText}
	}
	return nil
}

func (s *Session) validateNavigation(raw string) error {
	raw = NormalizeURL(raw)
	if err := ValidURL(raw); err != nil {
		return err
	}
	if s.previewOrigin != "" {
		target, _, err := parseRuntimePreviewURL(raw)
		if err != nil || runtimePreviewOrigin(target) != s.previewOrigin {
			return errors.New("runtime preview navigation must stay on the supervised origin")
		}
		if s.previewRegistry == nil {
			return errors.New("runtime preview registration is unavailable")
		}
		if _, err := s.previewRegistry.Resolve(s.info.OwnerRuntimeID, s.info.ProjectID, raw); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) Do(ctx context.Context, a Action) (Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.doLocked(ctx, a)
}

func (s *Session) doLocked(ctx context.Context, a Action) (Info, error) {
	if s.closed {
		return Info{}, errors.New("browser session closed")
	}
	s.info.LastActiveAt = time.Now()
	var err error
	switch a.Type {
	case "navigate":
		err = s.navigate(ctx, a.URL)
	case "click_selector":
		err = s.clickSelector(ctx, a.Selector)
	case "fill_selector":
		err = s.fillSelector(ctx, a.Selector, a.Text)
	case "wait_selector":
		err = s.waitSelector(ctx, a.Selector, a.TimeoutMS)
	case "viewport":
		if a.Width < 320 || a.Width > 1920 || a.Height < 240 || a.Height > 1200 {
			return Info{}, errors.New("viewport dimensions out of range")
		}
		err = s.call(ctx, "Emulation.setDeviceMetricsOverride", map[string]any{
			"width": a.Width, "height": a.Height, "deviceScaleFactor": 1, "mobile": a.Width < 600,
		}, nil)
		if err == nil {
			s.info.Width = a.Width
			s.info.Height = a.Height
		}
	case "reload":
		err = s.call(ctx, "Page.reload", map[string]any{"ignoreCache": false}, nil)
	case "back", "forward":
		var history struct {
			CurrentIndex int `json:"currentIndex"`
			Entries      []struct {
				ID int `json:"id"`
			} `json:"entries"`
		}
		err = s.call(ctx, "Page.getNavigationHistory", map[string]any{}, &history)
		if err == nil {
			target := history.CurrentIndex - 1
			if a.Type == "forward" {
				target = history.CurrentIndex + 1
			}
			if target >= 0 && target < len(history.Entries) {
				err = s.call(ctx, "Page.navigateToHistoryEntry", map[string]any{"entryId": history.Entries[target].ID}, nil)
			}
		}
	case "click":
		if a.X < 0 || a.Y < 0 || a.X >= float64(s.info.Width) || a.Y >= float64(s.info.Height) {
			return Info{}, errors.New("click outside viewport")
		}
		btn := a.Button
		if btn != "right" && btn != "middle" {
			btn = "left"
		}
		count := a.ClickCount
		if count <= 0 {
			count = 1
		}
		p := map[string]any{"x": a.X, "y": a.Y, "button": btn, "clickCount": count}
		p["type"] = "mousePressed"
		err = s.call(ctx, "Input.dispatchMouseEvent", p, nil)
		if err == nil {
			p["type"] = "mouseReleased"
			err = s.call(ctx, "Input.dispatchMouseEvent", p, nil)
		}
	case "mouse_down":
		if a.X < 0 || a.Y < 0 || a.X >= float64(s.info.Width) || a.Y >= float64(s.info.Height) {
			return Info{}, errors.New("click outside viewport")
		}
		btn := a.Button
		if btn != "right" && btn != "middle" {
			btn = "left"
		}
		count := a.ClickCount
		if count <= 0 {
			count = 1
		}
		p := map[string]any{"x": a.X, "y": a.Y, "button": btn, "clickCount": count, "type": "mousePressed"}
		err = s.call(ctx, "Input.dispatchMouseEvent", p, nil)
	case "mouse_up":
		if a.X < 0 || a.Y < 0 || a.X >= float64(s.info.Width) || a.Y >= float64(s.info.Height) {
			return Info{}, errors.New("click outside viewport")
		}
		btn := a.Button
		if btn != "right" && btn != "middle" {
			btn = "left"
		}
		count := a.ClickCount
		if count <= 0 {
			count = 1
		}
		p := map[string]any{"x": a.X, "y": a.Y, "button": btn, "clickCount": count, "type": "mouseReleased"}
		err = s.call(ctx, "Input.dispatchMouseEvent", p, nil)
	case "mouse_move":
		if a.X < 0 || a.Y < 0 || a.X >= float64(s.info.Width) || a.Y >= float64(s.info.Height) {
			return Info{}, errors.New("click outside viewport")
		}
		p := map[string]any{"x": a.X, "y": a.Y, "type": "mouseMoved"}
		err = s.call(ctx, "Input.dispatchMouseEvent", p, nil)
	case "select_all":
		var out struct{}
		err = s.call(ctx, "Runtime.evaluate", map[string]any{
			"expression": "document.execCommand('selectAll', false, null)",
		}, &out)
	case "scroll":
		err = s.call(ctx, "Input.dispatchMouseEvent", map[string]any{"type": "mouseWheel", "x": a.X, "y": a.Y, "deltaX": 0, "deltaY": a.DeltaY}, nil)
	case "type":
		if len(a.Text) > 8192 {
			return Info{}, errors.New("text too long")
		}
		err = s.call(ctx, "Input.insertText", map[string]any{"text": a.Text}, nil)
	case "key":
		codes := map[string]int{
			"Enter": 13, "Tab": 9, "Escape": 27, "Backspace": 8,
			"ArrowUp": 38, "ArrowDown": 40, "ArrowLeft": 37, "ArrowRight": 39,
			"Delete": 46, "Home": 36, "End": 35, "PageUp": 33, "PageDown": 34,
			"Space": 32,
		}
		if a.Key == " " || a.Key == "Space" {
			err = s.call(ctx, "Input.insertText", map[string]any{"text": " "}, nil)
		} else if code, ok := codes[a.Key]; ok {
			p := map[string]any{"type": "keyDown", "key": a.Key, "windowsVirtualKeyCode": code, "nativeVirtualKeyCode": code}
			err = s.call(ctx, "Input.dispatchKeyEvent", p, nil)
			if err == nil {
				p["type"] = "keyUp"
				err = s.call(ctx, "Input.dispatchKeyEvent", p, nil)
			}
		} else if len(a.Key) > 0 {
			err = s.call(ctx, "Input.insertText", map[string]any{"text": a.Key}, nil)
		} else {
			return Info{}, errors.New("unsupported key")
		}
	default:
		return Info{}, errors.New("unsupported browser action")
	}
	if err != nil {
		return Info{}, err
	}
	return s.infoLocked(), nil
}

func (s *Session) Screenshot(ctx context.Context) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.screenshotLocked(ctx)
}

func (s *Session) screenshotLocked(ctx context.Context) ([]byte, error) {
	var out struct {
		Data string `json:"data"`
	}
	if err := s.call(ctx, "Page.captureScreenshot", map[string]any{"format": "jpeg", "quality": 65, "fromSurface": true}, &out); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(out.Data)
}

func (s *Session) Snapshot(ctx context.Context) (json.RawMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked(ctx)
}

func (s *Session) snapshotLocked(ctx context.Context) (json.RawMessage, error) {
	// Do not expose values of password fields or arbitrary script evaluation.
	const expression = `(()=>{
		const path=(el)=>{
			const result=[];
			for(let node=el;node&&node.nodeType===1&&result.length<10;node=node.parentElement){
				if(node.id){result.unshift('#'+CSS.escape(node.id));break;}
				let part=node.tagName.toLowerCase();
				const testid=node.getAttribute('data-testid');
				if(testid){part+='[data-testid="'+CSS.escape(testid)+'"]';result.unshift(part);break;}
				if(node.parentElement){
					const peers=Array.from(node.parentElement.children).filter(e=>e.tagName===node.tagName);
					if(peers.length>1)part+=':nth-of-type('+(peers.indexOf(node)+1)+')';
				}
				result.unshift(part);
			}
			return result.join(' > ');
		};
		return {url:location.href,title:document.title,untrusted:true,
			text:(document.body?.innerText||'').slice(0,12000),
			selection:(window.getSelection()?.toString()||'').slice(0,4000),
			elements:Array.from(document.querySelectorAll('a,button,input,textarea,select,[role="button"]')).slice(0,80).map(e=>({
				selector:path(e),tag:e.tagName,role:e.getAttribute('role'),
				label:e.getAttribute('aria-label')||e.getAttribute('placeholder')||'',
				text:(e.innerText||'').slice(0,100)
			}))};
	})()`
	var out struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := s.call(ctx, "Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true, "awaitPromise": false}, &out); err != nil {
		return nil, err
	}
	if len(out.Result.Value) == 0 {
		return json.RawMessage("{}"), nil
	}
	sanitized, err := sanitizeSnapshotJSON(out.Result.Value)
	if err != nil {
		return nil, err
	}
	var meta struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	}
	if json.Unmarshal(sanitized, &meta) == nil {
		if meta.URL != "" {
			s.info.URL = meta.URL
		}
		if meta.Title != "" {
			s.info.Title = meta.Title
		}
	}
	return sanitized, nil
}

func (s *Session) Info() Info {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.infoLocked()
}

type NavigationError struct {
	URL    string
	Reason string
}

func (e *NavigationError) Error() string { return "browser navigation failed: " + e.Reason }

// A session on an unreachable development URL must still be usable. The
// Chromium error page remains interactive and the address can be corrected.
func isNetworkNavigationError(err error) bool {
	var nav *NavigationError
	return errors.As(err, &nav)
}

// AcquireControl gives one authenticated Nexus session the input lease.
// An idle controller expires, enabling remote takeover without two devices
// typing into the same page. Reading frames/snapshots requires no lease.
func (s *Session) AcquireControl(owner string) (bool, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if owner == "" || s.closed {
		return false, ""
	}
	now := time.Now()
	if s.handoff.Status == "requested" || (s.handoff.Status == "human_active" && s.controller != owner) {
		return false, "browser paused for human intervention"
	}
	if strings.HasPrefix(owner, "human:") && strings.HasPrefix(s.controller, "agent:") {
		s.controller = owner
		s.controllerUntil = now.Add(25 * time.Second)
		s.info.ActiveActor = owner
		s.info.LastActiveAt = now
		return true, ""
	}
	if s.controller != "" && s.controller != owner && now.Before(s.controllerUntil) {
		return false, "another device controls this browser"
	}
	s.controller = owner
	s.controllerUntil = now.Add(25 * time.Second)
	s.info.ActiveActor = owner
	s.info.LastActiveAt = now
	return true, ""
}
func (s *Session) ReleaseControl(owner string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if owner != "" && s.controller == owner {
		s.controller = ""
		s.controllerUntil = time.Time{}
		s.info.ActiveActor = ""
	}
}
func (s *Session) CanControl(owner string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if owner == "" || s.closed || s.controller != owner {
		return false
	}
	if time.Now().After(s.controllerUntil) {
		s.controller = ""
		return false
	}
	return true
}
