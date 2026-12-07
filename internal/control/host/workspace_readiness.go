package host

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

const workspaceReadinessTimeout = 10 * time.Second

var errWorkspaceReadiness = errors.New("native Maestro plugin readiness not verified")

type workspaceReadinessChallenge struct {
	dir   string
	nonce string
}

type workspaceReadinessReceipt struct {
	SchemaVersion  int      `json:"schemaVersion"`
	Plugin         string   `json:"plugin"`
	Provider       string   `json:"provider"`
	Nonce          string   `json:"nonce"`
	PID            int      `json:"pid"`
	Hooks          []string `json:"hooks"`
	RoutingEnabled bool     `json:"routingEnabled"`
}

func newWorkspaceReadinessChallenge() (*workspaceReadinessChallenge, error) {
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, errWorkspaceReadiness
	}
	dir, err := os.MkdirTemp("", "nexus-maestro-ready-")
	if err != nil {
		return nil, errWorkspaceReadiness
	}
	return &workspaceReadinessChallenge{dir: dir, nonce: hex.EncodeToString(nonce[:])}, nil
}

func (c *workspaceReadinessChallenge) close() {
	_ = os.RemoveAll(c.dir)
}

// Never inherit stale challenges from another host. Only the dedicated
// provider child receives its own challenge; no registry or logs contain it.
func workspaceReadinessEnv(env []string, challenge *workspaceReadinessChallenge) []string {
	if env == nil {
		env = os.Environ()
	}
	result := make([]string, 0, len(env)+2)
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "NEXUS_MAESTRO_READY_DIR") || strings.EqualFold(key, "NEXUS_MAESTRO_READY_NONCE") {
			continue
		}
		result = append(result, entry)
	}
	if challenge != nil {
		result = append(result, "NEXUS_MAESTRO_READY_DIR="+challenge.dir, "NEXUS_MAESTRO_READY_NONCE="+challenge.nonce)
	}
	return result
}

func (c *workspaceReadinessChallenge) verify(pid int) error {
	path := filepath.Join(c.dir, "ready.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return os.ErrNotExist
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 4096 {
		return errWorkspaceReadiness
	}
	file, err := os.Open(path)
	if err != nil {
		return errWorkspaceReadiness
	}
	defer file.Close()
	var receipt workspaceReadinessReceipt
	decoder := json.NewDecoder(io.LimitReader(file, 4097))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&receipt); err != nil {
		return errWorkspaceReadiness
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errWorkspaceReadiness
	}
	if receipt.SchemaVersion != 1 || receipt.Plugin != "maestro.harness-coexistence" ||
		receipt.Provider != "opencode" || receipt.Nonce != c.nonce || pid <= 0 ||
		receipt.PID != pid || !receipt.RoutingEnabled ||
		!reflect.DeepEqual(receipt.Hooks, []string{"prompt", "context", "experimental.idle"}) {
		return errWorkspaceReadiness
	}
	return nil
}

func (c *workspaceReadinessChallenge) wait(ctx context.Context, pid int) error {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return errWorkspaceReadiness
		}
		err := c.verify(pid)
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		select {
		case <-ctx.Done():
			return errWorkspaceReadiness
		case <-ticker.C:
		}
	}
}
