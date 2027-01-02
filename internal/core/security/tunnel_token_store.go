package security

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	namedTunnelTokenDir  = "web-auth"
	namedTunnelTokenFile = "named-tunnel.token"
)

func namedTunnelTokenPath(dataDir string) (string, error) {
	if strings.TrimSpace(dataDir) == "" {
		return "", errors.New("data directory is required")
	}
	return filepath.Join(dataDir, namedTunnelTokenDir, namedTunnelTokenFile), nil
}

// SaveNamedTunnelToken persists the Cloudflare Named Tunnel token with 0600
// permissions inside <dataDir>/web-auth/, never inside config.json or logs.
func SaveNamedTunnelToken(dataDir, token string) error {
	trimmed := strings.TrimSpace(token)
	if len(trimmed) < 16 {
		return errors.New("tunnel token is invalid or too short")
	}
	path, err := namedTunnelTokenPath(dataDir)
	if err != nil {
		return err
	}
	return writeAtomicPrivateFile(path, []byte(trimmed+"\n"))
}

// LoadNamedTunnelToken reads the persisted Cloudflare Named Tunnel token.
func LoadNamedTunnelToken(dataDir string) (string, error) {
	path, err := namedTunnelTokenPath(dataDir)
	if err != nil {
		return "", err
	}
	if err := checkStrictPrivateFile(path); err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(raw))
	clear(raw)
	if token == "" {
		return "", os.ErrNotExist
	}
	return token, nil
}

// HasNamedTunnelToken reports whether a saved Named Tunnel token exists.
func HasNamedTunnelToken(dataDir string) bool {
	token, err := LoadNamedTunnelToken(dataDir)
	return err == nil && token != ""
}

// DeleteNamedTunnelToken removes the persisted Named Tunnel token.
func DeleteNamedTunnelToken(dataDir string) error {
	path, err := namedTunnelTokenPath(dataDir)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
