package browsercontrol

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
)

type RuntimeCapability struct {
	RuntimeID string    `json:"runtime_id"`
	ProjectID string    `json:"project_id"`
	ExpiresAt time.Time `json:"expires_at"`
	Digest    string    `json:"digest"`
}
type localEndpoint struct {
	URL string `json:"url"`
	PID int    `json:"pid"`
}

func browserDataDir() (string, error) {
	dir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "browser-capabilities"), nil
}
func safeRuntimeID(id string) bool {
	if id == "" || len(id) > 160 || filepath.Base(id) != id || strings.ContainsAny(id, "/\\:") {
		return false
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
func capabilityName(id string) string {
	return "runtime-" + id + ".json"
}

func IssueRuntimeCapability(runtimeID, projectID string) (string, error) {
	if strings.TrimSpace(projectID) == "" || len(projectID) > 200 {
		return "", errors.New("browser project scope required")
	}
	if !safeRuntimeID(runtimeID) {
		return "", errors.New("invalid runtime id")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	token := "nbr_" + runtimeID + "." + hex.EncodeToString(secret)
	digest := sha256.Sum256([]byte(token))
	cap := RuntimeCapability{RuntimeID: runtimeID, ProjectID: projectID, ExpiresAt: time.Now().Add(24 * time.Hour), Digest: hex.EncodeToString(digest[:])}
	data, err := json.Marshal(cap)
	if err != nil {
		return "", err
	}
	dir, err := browserDataDir()
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if err = os.Chmod(dir, 0700); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	// Publish a complete, private file in one rename even when renewing an ID.
	tmp := ".pending-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	defer root.Remove(tmp)
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return "", writeErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := root.Rename(tmp, capabilityName(runtimeID)); err != nil {
		return "", err
	}
	return token, nil
}
func RevokeRuntimeCapability(runtimeID string) {
	if !safeRuntimeID(runtimeID) {
		return
	}
	dir, err := browserDataDir()
	if err != nil {
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return
	}
	defer root.Close()
	_ = root.Remove(capabilityName(runtimeID))
}
func ResolveRuntimeCapability(token string) (RuntimeCapability, bool) {
	if !strings.HasPrefix(token, "nbr_") {
		return RuntimeCapability{}, false
	}
	parts := strings.SplitN(strings.TrimPrefix(token, "nbr_"), ".", 2)
	if len(parts) != 2 || len(parts[1]) != 64 {
		return RuntimeCapability{}, false
	}
	if !safeRuntimeID(parts[0]) {
		return RuntimeCapability{}, false
	}
	dir, err := browserDataDir()
	if err != nil {
		return RuntimeCapability{}, false
	}
	data, err := readFileInDirRoot(dir, capabilityName(parts[0]))
	if err != nil {
		return RuntimeCapability{}, false
	}
	var cap RuntimeCapability
	if json.Unmarshal(data, &cap) != nil || cap.RuntimeID != parts[0] || cap.ProjectID == "" || time.Now().After(cap.ExpiresAt) {
		return RuntimeCapability{}, false
	}
	actual := sha256.Sum256([]byte(token))
	expected, err := hex.DecodeString(cap.Digest)
	if err != nil || subtle.ConstantTimeCompare(expected, actual[:]) != 1 {
		return RuntimeCapability{}, false
	}
	sess, ok := registry.DefaultRegistry().Get(cap.RuntimeID)
	if !ok || (sess.ProjectID != "" && sess.ProjectID != cap.ProjectID) || !sess.HostLive() {
		return RuntimeCapability{}, false
	}
	return cap, true
}
func endpointFile() (string, error) {
	dir, err := browserDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "core-endpoint.json"), nil
}

// endpointFileForPID returns the per-instance endpoint record. Every Nexus web
// server owns exactly one record, so a second instance can never erase the
// discovery pointer of an instance that is still serving.
func endpointFileForPID(pid int) (string, error) {
	if pid < 1 {
		return "", errors.New("invalid endpoint pid")
	}
	dir, err := browserDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fmt.Sprintf("core-endpoint-%d.json", pid)), nil
}

func endpointPrefix() string { return "core-endpoint-" }

// PublishBrowserEndpoint records the loopback MCP broker of one Nexus web
// server. The per-PID record is authoritative; the legacy single record is
// kept only for older readers and is never stolen from a live instance.
func PublishBrowserEndpoint(port, pid int) error {
	if port < 1 || port > 65535 || pid < 1 {
		return errors.New("invalid core endpoint")
	}
	dir, err := browserDataDir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err = os.Chmod(dir, 0700); err != nil {
		return err
	}
	b, err := json.Marshal(localEndpoint{URL: "http://127.0.0.1:" + strconv.Itoa(port) + "/api/v1/browser/mcp", PID: pid})
	if err != nil {
		return err
	}
	path, err := endpointFileForPID(pid)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		return err
	}
	// The legacy pointer is a convenience for readers that do not scan. A live
	// instance keeps it, so discovery survives another instance starting or
	// stopping.
	legacy, err := endpointFile()
	if err != nil {
		return nil
	}
	if existing, readErr := os.ReadFile(legacy); readErr != nil || !endpointOwnedByLiveProcess(existing) {
		if writeErr := os.WriteFile(legacy, b, 0600); writeErr != nil {
			return writeErr
		}
	}
	return nil
}

// endpointOwnedByLiveProcess reports whether the record points at a process
// that is still running.
func endpointOwnedByLiveProcess(raw []byte) bool {
	var ep localEndpoint
	if json.Unmarshal(raw, &ep) != nil {
		return false
	}
	return ep.PID > 0 && registry.IsProcessAlive(ep.PID)
}

// UnpublishBrowserEndpoint removes only the record owned by this process. A
// different instance that is still serving keeps its own discovery pointer.
func UnpublishBrowserEndpoint(pid int) {
	if pid < 1 {
		return
	}
	if path, err := endpointFileForPID(pid); err == nil {
		_ = os.Remove(path)
	}
	path, err := endpointFile()
	if err != nil {
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var ep localEndpoint
	if json.Unmarshal(b, &ep) == nil && ep.PID == pid {
		_ = os.Remove(path)
	}
}

// DiscoverBrowserEndpoint returns the MCP broker URL of a running Nexus web
// server. The legacy pointer is checked first, then every per-PID record, so a
// live instance is always discoverable even after another instance exits.
func DiscoverBrowserEndpoint() string {
	dir, err := browserDataDir()
	if err != nil {
		return ""
	}
	if url := endpointURLFromFile(filepath.Join(dir, "core-endpoint.json")); url != "" {
		return url
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, endpointPrefix()) || !strings.HasSuffix(name, ".json") {
			continue
		}
		if url := endpointURLFromFile(filepath.Join(dir, name)); url != "" {
			return url
		}
	}
	return ""
}

func readFileInDirRoot(dir, name string) ([]byte, error) {
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) {
		return nil, errors.New("invalid file name")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 1<<20))
}

// endpointURLFromFile validates one endpoint record: the owner must be alive,
// the URL must be the loopback MCP route and the broker must answer health.
func endpointURLFromFile(path string) string {
	b, err := readFileInDirRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return ""
	}
	var ep localEndpoint
	if json.Unmarshal(b, &ep) != nil {
		return ""
	}
	if ep.PID > 0 && !registry.IsProcessAlive(ep.PID) {
		return ""
	}
	hp := strings.TrimPrefix(ep.URL, "http://127.0.0.1:")
	if !strings.HasSuffix(hp, "/api/v1/browser/mcp") {
		return ""
	}
	port := strings.TrimSuffix(hp, "/api/v1/browser/mcp")
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return ""
	}
	client := &http.Client{Timeout: 350 * time.Millisecond}
	resp, err := client.Get("http://127.0.0.1:" + port + "/api/v1/health")
	if err != nil {
		return ""
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	return ep.URL
}

// A provider-native MCP stdio adapter to the same authorized Core browser.
// Secrets remain in the supervised process environment, not in MCP configs.
func ServeBrowserMCPStdio(ctx context.Context, stdin io.Reader, stdout io.Writer) error {
	token := os.Getenv("NEXUS_BROWSER_TOKEN")
	endpoint := os.Getenv("NEXUS_BROWSER_MCP_URL")
	if !strings.HasPrefix(token, "nbr_") || !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		return errors.New("nexus browser capability not provisioned")
	}
	address := strings.TrimPrefix(endpoint, "http://")
	host, _, err := net.SplitHostPort(strings.SplitN(address, "/", 2)[0])
	if err != nil || host != "127.0.0.1" {
		return errors.New("invalid local MCP endpoint")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	scan := bufio.NewScanner(stdin)
	scan.Buffer(make([]byte, 4096), 1024*1024)
	for scan.Scan() {
		line := append([]byte(nil), scan.Bytes()...)
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(line))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("browser MCP broker unavailable: %w", err)
		}
		result, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		var obj struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.Unmarshal(line, &obj)
		if len(obj.ID) == 0 {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("browser MCP HTTP %d", resp.StatusCode)
		}
		if len(result) > 0 {
			if _, err := stdout.Write(append(bytes.TrimSpace(result), '\n')); err != nil {
				return err
			}
		}
	}
	return scan.Err()
}
