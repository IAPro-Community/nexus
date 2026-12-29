package host

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTerminalSnapshot_SaveLoadAndCap(t *testing.T) {
	dir := t.TempDir()
	slotID := "shell-slot:abc-123"
	oversized := bytes.Repeat([]byte("X"), MaxTerminalSnapshotBytes+1024)
	copy(oversized[len(oversized)-4:], []byte("TAIL"))

	meta := TerminalSnapshotMeta{
		SlotID:    slotID,
		ProjectID: "proj_1",
		Title:     "Dev Server",
		LastCwd:   "/projetos/nexus/web",
		UpdatedAt: time.Now().UTC(),
	}
	if err := SaveTerminalSnapshot(dir, slotID, meta, oversized); err != nil {
		t.Fatalf("SaveTerminalSnapshot: %v", err)
	}

	gotMeta, gotLog, err := LoadTerminalSnapshot(dir, slotID)
	if err != nil {
		t.Fatalf("LoadTerminalSnapshot: %v", err)
	}
	if gotMeta.ProjectID != "proj_1" || gotMeta.Title != "Dev Server" || gotMeta.LastCwd != "/projetos/nexus/web" {
		t.Fatalf("unexpected meta: %+v", gotMeta)
	}
	if len(gotLog) != MaxTerminalSnapshotBytes {
		t.Fatalf("scrollback len = %d, want %d", len(gotLog), MaxTerminalSnapshotBytes)
	}
	if !bytes.HasSuffix(gotLog, []byte("TAIL")) {
		t.Fatalf("expected trailing bytes to be preserved")
	}
}

func TestSanitizeSlotID_BlocksTraversal(t *testing.T) {
	dir := t.TempDir()
	slotID := "../../etc/passwd"
	safe := SanitizeSlotID(slotID)
	if strings.Contains(safe, "/") || strings.Contains(safe, "..") || strings.Contains(safe, "\\") {
		t.Fatalf("unsafe sanitized slot id: %q", safe)
	}
	if err := SaveTerminalSnapshot(dir, slotID, TerminalSnapshotMeta{Title: "safe"}, []byte("hi")); err != nil {
		t.Fatalf("SaveTerminalSnapshot: %v", err)
	}
	snapDir := TerminalSnapshotDir(dir)
	entries, err := os.ReadDir(snapDir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 files inside %s, got %v (err=%v)", snapDir, entries, err)
	}
	for _, entry := range entries {
		full := filepath.Join(snapDir, entry.Name())
		if filepath.Dir(full) != snapDir {
			t.Fatalf("file escaped snapshot dir: %s", full)
		}
	}
}

func TestPreseedRingBuffer_IncludesMarker(t *testing.T) {
	rb := NewRingBuffer(4096)
	preseed := []byte("previous line\r\n")
	rb.Write(preseed)
	rb.Write([]byte(RestoredSessionMarker))
	got := string(rb.ReplaySnapshot())
	if !strings.Contains(got, "previous line") || !strings.Contains(got, "Sessão restaurada") {
		t.Fatalf("unexpected preseeded buffer: %q", got)
	}
}
