package telemetry

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryImportOncePreservesOrderAndOriginal(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AI_CLI_STATE_DIR", dir)
	t.Setenv("NEXUS_STATE_DIR", dir)
	f := filepath.Join(dir, "history.jsonl")
	raw := "{\"profile_id\":\"first\"}\ninvalid\n{\"profile_id\":\"last\"}\n"
	if err := os.WriteFile(f, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		events, err := ReadRecentEvents(0)
		if err != nil || len(events) != 2 || events[0].ProfileID != "last" {
			t.Fatalf("import: %v %v", events, err)
		}
	}
	if err := LogEvent(Event{ProfileID: "new", Timestamp: time.Now()}); err != nil {
		t.Fatal(err)
	}
	events, err := ReadRecentEvents(2)
	if err != nil || len(events) != 2 || events[0].ProfileID != "new" || events[1].ProfileID != "last" {
		t.Fatalf("recent: %v %v", events, err)
	}
	data, err := os.ReadFile(f)
	if err != nil || string(data) != raw {
		t.Fatal("legacy history modified")
	}
	if _, err = os.Stat(filepath.Join(dir, "telemetry.sqlite")); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AI_CLI_STATE_DIR", dir)
	t.Setenv("NEXUS_STATE_DIR", dir)
	if err := os.Symlink(filepath.Join(t.TempDir(), "other"), filepath.Join(dir, "history.jsonl")); err != nil {
		t.Skip(err)
	}
	if _, err := ReadRecentEvents(1); err == nil {
		t.Fatal("accepted linked history")
	}
}
