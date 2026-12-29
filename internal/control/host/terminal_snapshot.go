package host

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// MaxTerminalSnapshotBytes caps persisted shell scrollback per slot.
	MaxTerminalSnapshotBytes = 64 * 1024
	// RestoredSessionMarker separates replayed pre-reboot scrollback from the
	// new live shell prompt.
	RestoredSessionMarker = "\r\n\x1b[2m─── Sessão restaurada ───\x1b[0m\r\n"
)

// TerminalSnapshotMeta stores lightweight restorable state for a project shell
// window slot. Secrets and raw process handles are never persisted.
type TerminalSnapshotMeta struct {
	SlotID    string    `json:"slot_id"`
	ProjectID string    `json:"project_id,omitempty"`
	Title     string    `json:"title,omitempty"`
	LastCwd   string    `json:"last_cwd,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SanitizeSlotID maps an arbitrary slot identifier onto a safe filename stem
// preventing path traversal and unbounded path lengths.
func SanitizeSlotID(slotID string) string {
	trimmed := strings.TrimSpace(slotID)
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
	// Avoid ".", "..", leading dots, or excessive length.
	if stem == "" || stem == "." || stem == ".." || strings.Contains(stem, "..") || strings.HasPrefix(stem, ".") || len(stem) > 96 || changed {
		sum := sha256.Sum256([]byte(trimmed))
		prefix := stem
		if len(prefix) > 32 {
			prefix = prefix[:32]
		}
		prefix = strings.Trim(strings.ReplaceAll(prefix, "..", "_"), "._")
		if prefix == "" {
			prefix = "slot"
		}
		return prefix + "-" + hex.EncodeToString(sum[:8])
	}
	return stem
}

// TerminalSnapshotDir returns the snapshot directory under dataDir.
func TerminalSnapshotDir(dataDir string) string {
	return filepath.Join(dataDir, "terminal-snapshots")
}

// SaveTerminalSnapshot atomically writes snapshot metadata and the trailing
// 64 KB of scrollback for a shell slot.
func SaveTerminalSnapshot(dataDir, slotID string, meta TerminalSnapshotMeta, scrollback []byte) error {
	dataDir = strings.TrimSpace(dataDir)
	safe := SanitizeSlotID(slotID)
	if dataDir == "" || safe == "" {
		return nil
	}
	dir := TerminalSnapshotDir(dataDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if meta.SlotID == "" {
		meta.SlotID = slotID
	}
	if meta.UpdatedAt.IsZero() {
		meta.UpdatedAt = time.Now().UTC()
	}
	if len(scrollback) > MaxTerminalSnapshotBytes {
		scrollback = scrollback[len(scrollback)-MaxTerminalSnapshotBytes:]
	}

	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(filepath.Join(dir, safe+".json"), append(metaBytes, '\n'), 0o600); err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, safe+".log"), scrollback, 0o600)
}

// LoadTerminalSnapshot reads persisted metadata and scrollback for a shell slot.
func LoadTerminalSnapshot(dataDir, slotID string) (TerminalSnapshotMeta, []byte, error) {
	dataDir = strings.TrimSpace(dataDir)
	safe := SanitizeSlotID(slotID)
	if dataDir == "" || safe == "" {
		return TerminalSnapshotMeta{}, nil, os.ErrNotExist
	}
	dir := TerminalSnapshotDir(dataDir)
	var meta TerminalSnapshotMeta
	metaPath := filepath.Join(dir, safe+".json")
	if raw, err := os.ReadFile(metaPath); err == nil {
		if err := json.Unmarshal(raw, &meta); err != nil {
			return TerminalSnapshotMeta{}, nil, err
		}
	} else if !os.IsNotExist(err) {
		return TerminalSnapshotMeta{}, nil, err
	}
	logPath := filepath.Join(dir, safe+".log")
	scrollback, err := os.ReadFile(logPath)
	if err != nil && !os.IsNotExist(err) {
		return meta, nil, err
	}
	if meta.SlotID == "" && len(scrollback) == 0 {
		return TerminalSnapshotMeta{}, nil, os.ErrNotExist
	}
	if len(scrollback) > MaxTerminalSnapshotBytes {
		scrollback = scrollback[len(scrollback)-MaxTerminalSnapshotBytes:]
	}
	return meta, scrollback, nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, time.Now().UnixNano())
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
