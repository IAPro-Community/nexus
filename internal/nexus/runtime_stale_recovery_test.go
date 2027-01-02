package nexus

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestRecoverLiveStaleRuntimesRestoresVerifiedHostState(t *testing.T) {
	runtimeID := fmt.Sprintf("stale-startup-%d", time.Now().UnixNano())
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go func() {
				defer conn.Close()
				var request protocol.Request
				if err := json.NewDecoder(conn).Decode(&request); err != nil {
					return
				}
				if request.Command != protocol.CmdPing {
					response := protocol.NewErrorResponse("unexpected command")
					response.ID = request.ID
					_ = json.NewEncoder(conn).Encode(response)
					return
				}
				status, _ := protocol.NewResponse(protocol.StatusData{
					RuntimeID: runtimeID,
					PID:       os.Getpid(),
					HostPID:   os.Getpid(),
					State:     string(registry.StateWaiting),
				})
				status.ID = request.ID
				_ = json.NewEncoder(conn).Encode(status)
			}()
		}
	}()

	reg := registry.NewRegistry(t.TempDir() + "/runtimes.json")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:       runtimeID,
		ProviderID:      "agy",
		ProfileID:       "default",
		Workspace:       t.TempDir(),
		PID:             os.Getpid(),
		HostPID:         os.Getpid(),
		State:           registry.StateStale,
		AttentionReason: "APPROVAL",
		AttentionKind:   "needs_user",
		PromptKind:      "native_status",
	}); err != nil {
		t.Fatal(err)
	}
	// Dead rows must stay STALE while the live host row is recovered.
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:  "dead-stale-row",
		ProviderID: "claude",
		ProfileID:  "default",
		Workspace:  t.TempDir(),
		PID:        99999999,
		HostPID:    99999999,
		State:      registry.StateStale,
	}); err != nil {
		t.Fatal(err)
	}

	service := NewRuntimeApplicationService(reg, nil, nil)
	if recovered := service.RecoverLiveStaleRuntimes(context.Background()); recovered != 1 {
		t.Fatalf("recovered=%d, want 1", recovered)
	}
	stored, ok := reg.Get(runtimeID)
	if !ok || stored.State != registry.StateWaiting {
		t.Fatalf("expected WAITING after recovery, got %+v (found=%v)", stored, ok)
	}
	if stored.AttentionReason != "APPROVAL" || stored.AttentionKind != "needs_user" || stored.PromptKind != "native_status" {
		t.Fatalf("attention metadata lost during recovery: %+v", stored)
	}
	if dead, ok := reg.Get("dead-stale-row"); !ok || dead.State != registry.StateStale {
		t.Fatalf("dead STALE row changed unexpectedly: %+v (found=%v)", dead, ok)
	}
}
