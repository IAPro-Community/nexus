package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

const (
	webAuthDirName       = "web-auth"
	sessionsFileName     = "sessions.json"
	deviceFileName       = "device.json"
	listenFileName       = "listen.json"
	listenFilePrefix     = "listen-"
	listenFileSuffix     = ".json"
	webAuthFileMode      = 0o600
	webAuthDirMode       = 0o700
	maxPersistedSessions = 8
	sessionPersistMinGap = time.Minute
)

type persistedSession struct {
	ID           string    `json:"id"`
	CSRFToken    string    `json:"csrf_token"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	LastActiveAt time.Time `json:"last_active_at"`
}

type persistedAuth struct {
	Sessions []persistedSession `json:"sessions"`
}

type persistedDevice struct {
	Token string `json:"token"`
}

// ListenState is the on-disk pointer to the running Web Control Center so
// `nexus web open` can re-auth from any terminal.
type ListenState struct {
	URL             string `json:"url"`
	BootstrapURL    string `json:"bootstrap_url"`
	BootstrapToken  string `json:"bootstrap_token,omitempty"`
	PID             int    `json:"pid"`
	Loopback        bool   `json:"loopback"`
	ManagerInternal bool   `json:"manager_internal,omitempty"`
}

func loopbackAuthStoreDir() string {
	dir, err := config.DataDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, webAuthDirName)
}

func (a *AuthManager) persistLocked() error {
	if a.storeDir == "" || a.effectiveExposureLocked() != ExposureLoopback {
		return nil
	}
	if err := os.MkdirAll(a.storeDir, webAuthDirMode); err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to persist sessions: %v\n", err)
		return err
	}
	payload := persistedAuth{Sessions: make([]persistedSession, 0, len(a.sessions))}
	now := time.Now()
	for _, sess := range a.sessions {
		if sess == nil || sess.Remote || sess.NonPersistable || now.After(sess.ExpiresAt) {
			continue
		}
		if now.Sub(sess.LastActiveAt) > sessionIdleTTL {
			continue
		}
		payload.Sessions = append(payload.Sessions, persistedSession{
			ID:           sess.ID,
			CSRFToken:    sess.CSRFToken,
			CreatedAt:    sess.CreatedAt,
			ExpiresAt:    sess.ExpiresAt,
			LastActiveAt: sess.LastActiveAt,
		})
	}
	sort.Slice(payload.Sessions, func(i, j int) bool {
		return payload.Sessions[i].CreatedAt.After(payload.Sessions[j].CreatedAt)
	})
	if len(payload.Sessions) > maxPersistedSessions {
		payload.Sessions = payload.Sessions[:maxPersistedSessions]
	}
	data, err := json.Marshal(payload)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to persist sessions: %v\n", err)
		return err
	}
	if err := atomicWriteFile(filepath.Join(a.storeDir, sessionsFileName), data); err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to persist sessions: %v\n", err)
		return err
	}
	a.lastPersist = now
	return nil
}

func (a *AuthManager) clearPersistedSessionsLocked() error {
	if a.storeDir == "" {
		return nil
	}
	path := filepath.Join(a.storeDir, sessionsFileName)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (a *AuthManager) loadPersistedLocked() {
	if a.storeDir == "" || !a.isLoopbackListen() {
		return
	}
	data, err := os.ReadFile(filepath.Join(a.storeDir, sessionsFileName))
	if err != nil || len(data) == 0 {
		return
	}
	var payload persistedAuth
	if json.Unmarshal(data, &payload) != nil {
		return
	}
	now := time.Now()
	for _, item := range payload.Sessions {
		if item.ID == "" || item.CSRFToken == "" || now.After(item.ExpiresAt) {
			continue
		}
		lastActive := item.LastActiveAt
		if lastActive.IsZero() {
			lastActive = item.CreatedAt
		}
		if now.Sub(lastActive) > sessionIdleTTL {
			continue
		}
		a.sessions[item.ID] = &Session{
			ID:           item.ID,
			CSRFToken:    item.CSRFToken,
			CreatedAt:    item.CreatedAt,
			ExpiresAt:    item.ExpiresAt,
			LastActiveAt: lastActive,
		}
	}
}

func (a *AuthManager) persistDeviceTokenLocked() error {
	if a.storeDir == "" || a.deviceToken == "" || !a.isLoopbackListen() || remoteOriginConfigured() {
		return nil
	}
	if err := os.MkdirAll(a.storeDir, webAuthDirMode); err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to persist device token: %v\n", err)
		return err
	}
	data, err := json.Marshal(persistedDevice{Token: a.deviceToken})
	if err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to persist device token: %v\n", err)
		return err
	}
	if err := atomicWriteFile(filepath.Join(a.storeDir, deviceFileName), data); err != nil {
		fmt.Fprintf(os.Stderr, "nexus web: failed to persist device token: %v\n", err)
		return err
	}
	return nil
}

func (a *AuthManager) loadDeviceTokenLocked() {
	if a.storeDir == "" || !a.isLoopbackListen() || a.deviceToken != "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(a.storeDir, deviceFileName))
	if err != nil || len(data) == 0 {
		return
	}
	var payload persistedDevice
	if json.Unmarshal(data, &payload) != nil {
		return
	}
	token := strings.TrimSpace(payload.Token)
	if token == "" {
		return
	}
	a.deviceToken = token
}

func writeListenState(state ListenState) error {
	if !state.Loopback {
		state.BootstrapURL = ""
		state.BootstrapToken = ""
	}
	dir := loopbackAuthStoreDir()
	if dir == "" {
		return os.ErrInvalid
	}
	if err := os.MkdirAll(dir, webAuthDirMode); err != nil {
		return err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := atomicWriteFile(listenStatePath(dir, state.PID), data); err != nil {
		return err
	}
	pruneStaleListenStates(dir, state.PID)
	return nil
}

// pruneStaleListenStates removes dead-PID listen-*.json markers while leaving
// active Nexus servers and keepPID untouched.
func pruneStaleListenStates(dir string, keepPID int) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, listenFilePrefix) || !strings.HasSuffix(name, listenFileSuffix) {
			continue
		}
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var state ListenState
		if json.Unmarshal(data, &state) != nil {
			if info, statErr := entry.Info(); statErr == nil && time.Since(info.ModTime()) > 10*time.Second {
				_ = os.Remove(path)
			}
			continue
		}
		if state.PID <= 0 || state.PID == keepPID {
			continue
		}
		if !processAlive(state.PID) {
			_ = os.Remove(path)
		}
	}
}

func listenStatePath(dir string, pid int) string {
	if pid <= 0 {
		return filepath.Join(dir, listenFileName)
	}
	return filepath.Join(dir, fmt.Sprintf("%s%d%s", listenFilePrefix, pid, listenFileSuffix))
}

func removeListenState(pid int) {
	dir := loopbackAuthStoreDir()
	if dir == "" {
		return
	}
	if pid > 0 {
		_ = os.Remove(listenStatePath(dir, pid))
	}
	// Remove the single-file format written by earlier Nexus versions when it
	// belongs to this server. Other live servers keep their own state files.
	path := filepath.Join(dir, listenFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var current ListenState
	if json.Unmarshal(data, &current) != nil {
		_ = os.Remove(path)
		return
	}
	if current.PID != 0 && current.PID != pid {
		return
	}
	_ = os.Remove(path)
}

// ReadListenState returns the listen file if a live nexus web process owns it.
func ReadListenState() (ListenState, error) {
	return readListenState(nil, listenHealthOK)
}

// ListenStateForURL returns the listen file for a live loopback server whose
// URL matches target. A linked HUD uses it to stay bound to the core that
// launched it instead of any other local core that happens to be running.
func ListenStateForURL(target string) (ListenState, error) {
	want, err := url.Parse(strings.TrimRight(strings.TrimSpace(target), "/"))
	if err != nil || want.Scheme == "" || want.Host == "" {
		return ListenState{}, os.ErrNotExist
	}
	return readListenState(func(state ListenState) bool {
		got, err := url.Parse(strings.TrimRight(strings.TrimSpace(state.URL), "/"))
		if err != nil {
			return false
		}
		return strings.EqualFold(got.Scheme, want.Scheme) &&
			strings.EqualFold(got.Host, want.Host) &&
			strings.TrimRight(got.Path, "/") == strings.TrimRight(want.Path, "/")
	}, listenHealthOK)
}

// ReadLoopbackListenStateForBind only reuses an existing local server on the
// address and port requested by a second local launch. Port zero means that
// the caller explicitly requested a fresh ephemeral socket.
func ReadLoopbackListenStateForBind(host string, port int) (ListenState, error) {
	if port <= 0 || host == "" || !isLoopbackHost(host) {
		return ListenState{}, os.ErrNotExist
	}
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Timeout:       400 * time.Millisecond,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return readListenState(func(state ListenState) bool {
		u, err := url.Parse(state.URL)
		if err != nil || !state.Loopback || u.Hostname() == "" || !isLoopbackHost(u.Hostname()) ||
			u.Scheme != "http" || u.User != nil || u.Port() != strconv.Itoa(port) ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return false
		}
		a, b := net.ParseIP(host), net.ParseIP(u.Hostname())
		return strings.EqualFold(host, u.Hostname()) || (a != nil && b != nil && a.Equal(b))
	}, func(base string) bool {
		resp, err := client.Get(strings.TrimRight(base, "/") + "/api/v1/health")
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		var status struct {
			Status  string `json:"status"`
			Version string `json:"version"`
		}
		return resp.StatusCode == http.StatusOK && strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") &&
			json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&status) == nil &&
			status.Status == "ok" && status.Version != ""
	})
}

func readListenState(match func(ListenState) bool, healthy func(string) bool) (ListenState, error) {
	dir := loopbackAuthStoreDir()
	if dir == "" {
		return ListenState{}, os.ErrNotExist
	}
	pruneStaleListenStates(dir, 0)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ListenState{}, err
	}
	type candidate struct {
		path    string
		modTime time.Time
		legacy  bool
	}
	candidates := make([]candidate, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		legacy := name == listenFileName
		if !legacy && (!strings.HasPrefix(name, listenFilePrefix) || !strings.HasSuffix(name, listenFileSuffix)) {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		candidates = append(candidates, candidate{
			path:    filepath.Join(dir, name),
			modTime: info.ModTime(),
			legacy:  legacy,
		})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].modTime.Equal(candidates[j].modTime) && candidates[i].legacy != candidates[j].legacy {
			return !candidates[i].legacy
		}
		return candidates[i].modTime.After(candidates[j].modTime)
	})
	for _, candidate := range candidates {
		data, err := os.ReadFile(candidate.path)
		if err != nil {
			continue
		}
		var state ListenState
		if json.Unmarshal(data, &state) != nil || state.URL == "" || !processAlive(state.PID) {
			continue
		}
		if match != nil && !match(state) {
			continue
		}
		// Manager LAN mode intentionally omits /api/v1/health (it would reveal
		// the version), so it is probed through a route it does serve. A live
		// PID alone proves nothing: the system may have reused it.
		probe := healthy
		if state.ManagerInternal {
			probe = managerListenOK
		}
		if probe(state.URL) {
			return state, nil
		}
	}
	return ListenState{}, os.ErrNotExist
}

// managerListenOK reports whether a Manager LAN server answers at baseURL. The
// configured networks may exclude this machine, so the server's own boundary
// refusal is also proof that it is running.
func managerListenOK(baseURL string) bool {
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Timeout:       400 * time.Millisecond,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/v1/manager/access")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var body struct {
		AccessMode string `json:"access_mode"`
		Error      string `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&body) != nil {
		return false
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return body.AccessMode == "internal-network"
	case http.StatusForbidden:
		return strings.HasPrefix(body.Error, "manager internal mode:")
	}
	return false
}

func listenHealthOK(baseURL string) bool {
	return listenHealthOKWith(&http.Client{Timeout: 400 * time.Millisecond}, baseURL)
}

func listenHealthOKWith(client *http.Client, baseURL string) bool {
	resp, err := client.Get(baseURL + "/api/v1/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func atomicWriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(webAuthFileMode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return nil
}
