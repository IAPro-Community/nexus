//go:build !windows

package handoff

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/host"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const continuityPTYReady = "NEXUS_CONTINUITY_PTY_READY"

const (
	continuityPTYAgentID   = "agent-pty-continuity"
	continuityPTYProjectID = "project-pty-continuity"
)

func startContinuityPTYHost(t *testing.T, reg *registry.Registry, runtimeID, workspace string, discoverers ...host.SessionIDDiscovererFunc) (*host.SessionHost, registry.RuntimeSession) {
	t.Helper()
	session := registry.RuntimeSession{
		RuntimeID:    runtimeID,
		AgentID:      continuityPTYAgentID,
		ProjectID:    continuityPTYProjectID,
		ProviderID:   "test",
		ProfileID:    "synthetic",
		Workspace:    workspace,
		State:        registry.StateStarting,
		ControlLevel: registry.ControlLevelTerminal,
	}
	if err := reg.Register(session); err != nil {
		t.Fatalf("register synthetic PTY runtime %s: %v", runtimeID, err)
	}
	config := host.Config{
		Session:  session,
		Registry: reg,
		Binary:   "/bin/sh",
		Args:     []string{"-c", "stty -echo; printf '" + continuityPTYReady + "\\n'; exec cat"},
		Env:      os.Environ(),
		Cwd:      workspace,
	}
	if len(discoverers) > 0 {
		config.SessionIDDiscoverer = discoverers[0]
	}
	sh, err := host.NewSessionHost(config)
	if err != nil {
		t.Fatalf("construct synthetic PTY host %s: %v", runtimeID, err)
	}
	if err := sh.Start(); err != nil {
		t.Fatalf("start synthetic PTY host %s: %v", runtimeID, err)
	}
	t.Cleanup(func() {
		_ = sh.Stop()
		sh.Wait()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := protocol.WaitForEndpoint(ctx, runtimeID, 5*time.Second); err != nil {
		t.Fatalf("wait for PTY endpoint %s: %v", runtimeID, err)
	}
	stored, ok := reg.Get(runtimeID)
	if !ok || stored.PID <= 0 || stored.State != registry.StateRunning {
		t.Fatalf("synthetic PTY runtime was not registered as running: ok=%t session=%+v", ok, stored)
	}
	return sh, stored
}

func attachContinuityPTY(t *testing.T, runtimeID string) *protocol.Client {
	t.Helper()
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		t.Fatalf("connect PTY client to %s: %v", runtimeID, err)
	}
	response, err := client.Send(protocol.CmdAttach, nil)
	if err != nil {
		_ = client.Close()
		t.Fatalf("attach PTY client to %s: %v", runtimeID, err)
	}
	output := string(response.Data)
	if !strings.Contains(output, continuityPTYReady) {
		if err := client.RawConn().SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
			_ = client.Close()
			t.Fatalf("set PTY attach deadline: %v", err)
		}
		buf := make([]byte, 1024)
		for !strings.Contains(output, continuityPTYReady) {
			n, readErr := client.RawConn().Read(buf)
			if n > 0 {
				output += string(buf[:n])
			}
			if readErr != nil {
				_ = client.Close()
				t.Fatalf("PTY readiness marker not observed for %s: %v; output=%q", runtimeID, readErr, output)
			}
		}
	}
	if err := client.ClearDeadline(); err != nil {
		_ = client.Close()
		t.Fatalf("clear PTY attach deadline: %v", err)
	}
	return client
}

func sendContinuityPTYTextOnce(t *testing.T, client *protocol.Client, value string) {
	t.Helper()
	if _, err := client.RawConn().Write([]byte(value + "\n")); err != nil {
		t.Fatalf("write PTY test input: %v", err)
	}
	if err := client.RawConn().SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatalf("set PTY input deadline: %v", err)
	}
	defer func() { _ = client.ClearDeadline() }()
	var output strings.Builder
	buf := make([]byte, 1024)
	for !strings.Contains(output.String(), value) {
		n, err := client.RawConn().Read(buf)
		if n > 0 {
			output.Write(buf[:n])
		}
		if err != nil {
			t.Fatalf("PTY did not echo input %q: %v; output=%q", value, err, output.String())
		}
	}
	if got := strings.Count(output.String(), value); got != 1 {
		t.Fatalf("input %q crossed the PTY %d times, output=%q", value, got, output.String())
	}
}

// TestContinuityPTYEndToEnd models the irreversible part of a provider
// handoff with real child processes and SessionHost PTYs, but no provider CLI,
// profile, credential, or network. It stops A before starting B, restarts the
// Registry between launch and metadata completion, then reattaches a terminal
// client to the one registered successor.
func TestContinuityPTYEndToEnd(t *testing.T) {
	workspace := t.TempDir()
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	registryPath := filepath.Join(t.TempDir(), "runtimes.json")
	reg := registry.NewRegistry(registryPath)
	discoveryRelease := make(chan struct{})
	var releaseOnce sync.Once
	releaseDiscovery := func() { releaseOnce.Do(func() { close(discoveryRelease) }) }
	t.Cleanup(releaseDiscovery)
	discoveryStarted := make(chan struct{})
	discoverer := func(ctx context.Context, _ registry.RuntimeSession, _ time.Time) (string, error) {
		select {
		case <-discoveryStarted:
		default:
			close(discoveryStarted)
		}
		select {
		case <-discoveryRelease:
			return "synthetic-session-id", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	_, source := startContinuityPTYHost(t, reg, "continuity-pty-source", workspace, discoverer)
	if !registry.IsProcessAliveWithGeneration(source.PID, source.ProviderGeneration) {
		t.Fatalf("source PTY process is not verifiably live: %+v", source)
	}
	select {
	case <-discoveryStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("synthetic late session discovery did not start")
	}

	sourceClient := attachContinuityPTY(t, source.RuntimeID)
	sendContinuityPTYTextOnce(t, sourceClient, "SOURCE_INPUT_ONCE")
	if err := sourceClient.Detach(); err != nil {
		t.Fatalf("detach source PTY terminal: %v", err)
	}
	_ = sourceClient.Close()
	if !registry.IsProcessAliveWithGeneration(source.PID, source.ProviderGeneration) {
		t.Fatalf("detaching the terminal stopped the source PTY process: %+v", source)
	}
	reattached := attachContinuityPTY(t, source.RuntimeID)
	sendContinuityPTYTextOnce(t, reattached, "SOURCE_REATTACHED_ONCE")
	_ = reattached.Close()
	if _, err := reg.ClaimContinuity(source.RuntimeID, "pty-claim", "PTY_TEST"); err != nil {
		t.Fatal(err)
	}
	operation := registry.ContinuityOperation{
		ID:                   "pty-operation",
		Token:                "pty-claim",
		Reason:               "PTY_TEST",
		Stage:                registry.ContinuityPrepared,
		Kind:                 "context",
		LineageID:            "pty-lineage",
		SourceRuntimeID:      source.RuntimeID,
		SourceProvider:       source.ProviderID,
		SourceProfile:        source.ProfileID,
		SourceAccountScope:   source.AccountScope,
		SourcePID:            source.PID,
		SourceGeneration:     source.ProviderGeneration,
		SourceHostPID:        source.HostPID,
		SourceHostGeneration: source.HostGeneration,
		TargetProvider:       "test",
		TargetProfile:        "synthetic",
		PlannedSuccessorID:   "continuity-pty-successor",
		CheckpointID:         "pty-checkpoint",
		OwnerPID:             1 << 30,
		OwnerGeneration:      time.Now().UnixNano(),
	}
	if err := reg.BeginContinuity(operation); err != nil {
		t.Fatal(err)
	}
	releaseDiscovery()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if current, ok := reg.Get(source.RuntimeID); ok && current.ProviderSessionID == "synthetic-session-id" {
			source = current
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if source.ProviderSessionID != "synthetic-session-id" {
		t.Fatal("late native session ID was not adopted before handoff")
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "pty-claim", registry.ContinuityOperation{Stage: registry.ContinuitySourceStopping}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(source.RuntimeID, registry.StateStopping); err != nil {
		t.Fatal(err)
	}
	if !registry.IsProcessAliveWithGeneration(source.PID, source.ProviderGeneration) {
		t.Fatalf("source PTY process was not live before stop: %+v", source)
	}
	// The source SessionHost receives Stop through its control protocol; the
	// child exit is awaited before the journal can advance to target launch.
	stopClient, err := protocol.NewClient(source.RuntimeID)
	if err != nil {
		t.Fatalf("connect source stop client: %v", err)
	}
	if err := stopClient.Stop(); err != nil {
		_ = stopClient.Close()
		t.Fatalf("stop source PTY: %v", err)
	}
	_ = stopClient.Close()
	if err := waitForContinuityProcessExit(source.PID, 3*time.Second); err != nil {
		t.Fatal(err)
	}
	if registry.IsProcessAliveWithGeneration(source.PID, source.ProviderGeneration) {
		t.Fatalf("source provider process %d still writes after stop barrier", source.PID)
	}
	if err := reg.UpdateState(source.RuntimeID, registry.StateHandoff); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "pty-claim", registry.ContinuityOperation{Stage: registry.ContinuitySourceQuiesced}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "pty-claim", registry.ContinuityOperation{Stage: registry.ContinuityTargetStarting}); err != nil {
		t.Fatal(err)
	}

	_, successor := startContinuityPTYHost(t, reg, operation.PlannedSuccessorID, workspace)
	if !registry.IsProcessAliveWithGeneration(successor.PID, successor.ProviderGeneration) {
		t.Fatalf("successor PTY process is not verifiably live: %+v", successor)
	}

	// A fresh Registry models process restart after the child exists but before
	// continuity metadata was finalized. Reconciliation must adopt B and never
	// start another writer.
	restarted := registry.NewRegistry(registryPath)
	service := NewService(Dependencies{Registry: restarted})
	recovered, err := service.ReconcileContinuity(source.RuntimeID)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Status != registry.ContinuityRecoverySuccessor || recovered.Successor == nil {
		t.Fatalf("live successor was not reconciled: %+v", recovered)
	}
	if recovered.Successor.ParentRuntimeID != source.RuntimeID || recovered.Successor.HandoffType != "context" ||
		recovered.Successor.LineageID != operation.LineageID || recovered.Successor.State != registry.StateRunning {
		t.Fatalf("recovered successor metadata is incomplete: %+v", recovered.Successor)
	}

	repeated, err := service.ReconcileContinuity(source.RuntimeID)
	if err != nil || repeated.Successor == nil || repeated.Successor.RuntimeID != operation.PlannedSuccessorID {
		t.Fatalf("second reconciliation changed successor: result=%+v err=%v", repeated, err)
	}
	if len(registry.NewRegistry(registryPath).List()) != 2 {
		t.Fatalf("reconciliation created another runtime: %+v", registry.NewRegistry(registryPath).List())
	}
	if _, err := os.Stat(filepath.Join(dataDir, "lineage", "pty-lineage.json")); err != nil {
		t.Fatalf("recovery did not persist the handoff lineage: %v", err)
	}
	lineageData, err := os.ReadFile(filepath.Join(dataDir, "lineage", "pty-lineage.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lineage LineageRecord
	if err := json.Unmarshal(lineageData, &lineage); err != nil {
		t.Fatalf("decode recovered lineage: %v", err)
	}
	if lineage.CheckpointID != operation.CheckpointID || lineage.Type != "CONTEXT_HANDOFF" {
		t.Fatalf("recovered lineage lost checkpoint or type: %+v", lineage)
	}
	if recovered.Successor.AgentID != continuityPTYAgentID || recovered.Successor.ProjectID != continuityPTYProjectID {
		t.Fatalf("recovery lost Agent/project identity: %+v", recovered.Successor)
	}

	// The terminal client reconnects through the registered successor and a new
	// input is delivered exactly once after discovery/reconciliation completed.
	targetClient := attachContinuityPTY(t, operation.PlannedSuccessorID)
	sendContinuityPTYTextOnce(t, targetClient, "SUCCESSOR_INPUT_ONCE")
	_ = targetClient.Close()
	if registry.IsProcessAliveWithGeneration(source.PID, source.ProviderGeneration) {
		t.Fatalf("source PTY process leaked after continuity: %d", source.PID)
	}
}

func waitForContinuityProcessExit(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !registry.IsProcessAlive(pid) {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("process %d did not exit within %s", pid, timeout)
}
