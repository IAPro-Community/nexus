package cooldown

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestCooldownConcurrentProcessesPreserveRecords(t *testing.T) {
	if os.Getenv("NEXUS_COOLDOWN_HELPER") == "1" {
		runCooldownWriterHelper(t)
		return
	}

	stateDir := t.TempDir()
	t.Setenv("NEXUS_STATE_DIR", stateDir)
	t.Setenv("AI_MANAGER_STATE_DIR", stateDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)
	barrierDir := t.TempDir()
	startPath := filepath.Join(barrierDir, "start")
	const writerCount = 2
	commands := make([]*exec.Cmd, 0, writerCount)
	for index := range writerCount {
		readyPath := filepath.Join(barrierDir, fmt.Sprintf("ready-%d", index))
		cmd := exec.Command(os.Args[0], "-test.run=^TestCooldownConcurrentProcessesPreserveRecords$")
		cmd.Env = append(os.Environ(),
			"NEXUS_COOLDOWN_HELPER=1",
			"NEXUS_STATE_DIR="+stateDir,
			"AI_MANAGER_STATE_DIR="+stateDir,
			"AI_CLI_STATE_DIR="+stateDir,
			"NEXUS_COOLDOWN_READY="+readyPath,
			"NEXUS_COOLDOWN_START="+startPath,
			fmt.Sprintf("NEXUS_COOLDOWN_ID=account-%d", index),
		)
		if err := cmd.Start(); err != nil {
			t.Fatalf("start cooldown writer %d: %v", index, err)
		}
		commands = append(commands, cmd)
	}

	deadline := time.Now().Add(5 * time.Second)
	for index := range writerCount {
		readyPath := filepath.Join(barrierDir, fmt.Sprintf("ready-%d", index))
		for {
			if _, err := os.Stat(readyPath); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("cooldown writers did not reach the shared barrier")
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	if err := os.WriteFile(startPath, []byte("go"), 0o600); err != nil {
		t.Fatal(err)
	}
	for index, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("cooldown writer %d failed: %v", index, err)
		}
	}

	tracker := NewTracker()
	active := make(map[string]bool)
	for _, record := range tracker.ListActive() {
		active[record.AccountScope.AccountID] = true
	}
	for index := range writerCount {
		id := fmt.Sprintf("account-%d", index)
		if !active[id] {
			t.Fatalf("concurrent cooldown update for %s was lost: active=%v", id, active)
		}
	}
}

func TestExistingTrackerRefreshesDurableCooldownForSchedulerAndLineage(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("NEXUS_STATE_DIR", stateDir)
	t.Setenv("AI_MANAGER_STATE_DIR", stateDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	reader := NewTracker()
	writer := NewTracker()
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "writer", AccountID: "writer", IdentityVersion: "1"}
	writer.RecordRateLimitForScope(scope, time.Hour, nil, "synthetic refresh")

	limited, record := reader.IsRateLimitedForScope(scope)
	if !limited || record == nil || record.AccountScope != scope {
		t.Fatalf("existing scheduler tracker did not refresh durable cooldown: limited=%t record=%+v", limited, record)
	}
	active := reader.ListActive()
	if len(active) != 1 || active[0].AccountScope != scope {
		t.Fatalf("existing tracker did not refresh durable cooldown: got %+v", active)
	}
}

func runCooldownWriterHelper(t *testing.T) {
	t.Helper()
	tracker := NewTracker()
	readyPath := os.Getenv("NEXUS_COOLDOWN_READY")
	startPath := os.Getenv("NEXUS_COOLDOWN_START")
	accountID := os.Getenv("NEXUS_COOLDOWN_ID")
	if readyPath == "" || startPath == "" || accountID == "" {
		t.Fatal("cooldown writer helper is missing its fixture environment")
	}
	if err := os.WriteFile(readyPath, []byte("ready"), 0o600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(startPath); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("cooldown writer helper timed out at shared barrier")
		}
		time.Sleep(5 * time.Millisecond)
	}
	scope := model.AccountScope{ProviderID: "codex", ProfileID: accountID, AccountID: accountID, IdentityVersion: "1"}
	tracker.RecordRateLimitForScope(scope, time.Hour, nil, "synthetic concurrent write")
}
