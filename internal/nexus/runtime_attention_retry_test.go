package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

type attentionTransportFixture struct {
	runtimeID string
	requests  chan protocol.Request
	count     atomic.Int32
	release   chan struct{}
	once      sync.Once
	close     func() error
	// refusal makes the host decline; set it before the first request.
	refusal string
}

func newAttentionTransportFixture(t *testing.T, acknowledge bool) *attentionTransportFixture {
	t.Helper()
	f := &attentionTransportFixture{
		runtimeID: fmt.Sprintf("attention-retry-%d", time.Now().UnixNano()),
		requests:  make(chan protocol.Request, 8),
		release:   make(chan struct{}),
	}
	listener, err := protocol.Listen(f.runtimeID)
	if err != nil {
		t.Fatal(err)
	}
	f.close = listener.Close
	t.Cleanup(func() {
		f.once.Do(func() { close(f.release) })
		_ = listener.Close()
	})
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				var request protocol.Request
				if err := json.NewDecoder(conn).Decode(&request); err != nil {
					return
				}
				f.count.Add(1)
				f.requests <- request
				<-f.release
				if f.refusal != "" {
					_ = json.NewEncoder(conn).Encode(protocol.Response{Version: protocol.ProtocolVersion, ID: request.ID, Error: f.refusal})
					return
				}
				if acknowledge {
					_ = json.NewEncoder(conn).Encode(protocol.Response{Version: protocol.ProtocolVersion, ID: request.ID, OK: true})
				}
			}()
		}
	}()
	return f
}

func attentionRetrySession(runtimeID string, structured bool) (registry.RuntimeSession, registry.AttentionResponseExpectation) {
	session := registry.RuntimeSession{
		RuntimeID: runtimeID, State: registry.StateWaiting,
		HostGeneration: 44, ProviderGeneration: 55,
		AttentionReason: "QUESTION", AttentionKind: "needs_user", AttentionContext: "Continue?",
		PromptKind: "yn", AttentionSource: "INFERRED", AttentionFingerprint: "retry-fingerprint", AttentionRevision: 3,
	}
	expected := registry.AttentionResponseExpectation{Fingerprint: session.AttentionFingerprint, Revision: 3, Generation: "44:55"}
	if structured {
		session.State = registry.StateApproval
		session.AttentionReason = "APPROVAL"
		session.PromptKind = "choice"
		session.AttentionSource = "AUTHORITATIVE"
		session.AttentionInteractionID = "req-1"
		session.AttentionOptions = []registry.AttentionOption{{ID: "allow_once", Name: "Allow once"}, {ID: "deny", Name: "Deny"}}
		expected.InteractionID = session.AttentionInteractionID
	}
	return session, expected
}

func TestAttentionResponseRetryNeverDispatchesTwice(t *testing.T) {
	transport := newAttentionTransportFixture(t, true)
	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(transport.runtimeID, false)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	first := make(chan error, 1)
	go func() { first <- service.RespondToAttention(context.Background(), transport.runtimeID, expected, "y") }()
	select {
	case request := <-transport.requests:
		if request.Command != protocol.CmdRespondToAttention {
			t.Fatalf("command=%s, want respond_to_attention", request.Command)
		}
		var input protocol.AttentionResponsePayload
		if err := json.Unmarshal(request.Payload, &input); err != nil || input.Text != "y" {
			t.Fatalf("input=%+v err=%v", input, err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("initial response did not reach the transport")
	}
	if err := service.RespondToAttention(context.Background(), transport.runtimeID, expected, "y"); !errors.Is(err, ErrAttentionDeliveryUncertain) {
		t.Fatalf("concurrent retry should report pending delivery, got %v", err)
	}
	if err := service.RespondToAttention(context.Background(), transport.runtimeID, expected, "n"); !errors.Is(err, registry.ErrAttentionConflict) {
		t.Fatalf("competing answer must conflict while delivery is pending, got %v", err)
	}
	transport.once.Do(func() { close(transport.release) })
	if err := <-first; err != nil {
		t.Fatalf("initial response: %v", err)
	}
	if err := reg.UpdateAttentionMeta(transport.runtimeID, registry.AttentionUpdate{State: registry.StateRunning, Kind: "working"}); err != nil {
		t.Fatal(err)
	}
	_ = transport.close()
	restarted := NewRuntimeApplicationService(registry.NewRegistry(path), nil, nil)
	if err := restarted.RespondToAttention(context.Background(), transport.runtimeID, expected, "y"); err != nil {
		t.Fatalf("submitted retry after restart: %v", err)
	}
	if err := restarted.RespondToAttention(context.Background(), transport.runtimeID, expected, "n"); !errors.Is(err, registry.ErrAttentionConflict) {
		t.Fatalf("changed answer must conflict, got %v", err)
	}
	stale := expected
	stale.Revision++
	if err := restarted.RespondToAttention(context.Background(), transport.runtimeID, stale, "y"); !errors.Is(err, registry.ErrAttentionConflict) {
		t.Fatalf("changed revision must conflict, got %v", err)
	}
	if got := transport.count.Load(); got != 1 {
		t.Fatalf("transport dispatches=%d, want 1", got)
	}
}

func TestAttentionUncertainDeliveryRetryRemainsUncertainAfterRestart(t *testing.T) {
	transport := newAttentionTransportFixture(t, false)
	transport.once.Do(func() { close(transport.release) })
	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(transport.runtimeID, false)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	if err := service.RespondToAttention(context.Background(), transport.runtimeID, expected, "y"); !errors.Is(err, ErrAttentionDeliveryUncertain) {
		t.Fatalf("dropped transport acknowledgement must be uncertain, got %v", err)
	}
	_ = transport.close()
	restarted := NewRuntimeApplicationService(registry.NewRegistry(path), nil, nil)
	if err := restarted.RespondToAttention(context.Background(), transport.runtimeID, expected, "y"); !errors.Is(err, ErrAttentionDeliveryUncertain) {
		t.Fatalf("uncertain retry after restart: %v", err)
	}
	if got := transport.count.Load(); got != 1 {
		t.Fatalf("uncertain operation was resent: dispatches=%d", got)
	}
}

func TestAttentionPendingClaimAfterRestartNeverDispatches(t *testing.T) {
	transport := newAttentionTransportFixture(t, true)
	transport.once.Do(func() { close(transport.release) })
	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(transport.runtimeID, false)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	digest := attentionOperationDigest(expected, registry.AttentionOperationResponse, "y")
	if claim, err := reg.ClaimAttentionOperation(session.RuntimeID, expected, registry.AttentionOperationResponse, digest, ""); err != nil || !claim.Dispatch {
		t.Fatalf("initial durable reservation=%+v err=%v", claim, err)
	}
	restarted := NewRuntimeApplicationService(registry.NewRegistry(path), nil, nil)
	if err := restarted.RespondToAttention(context.Background(), session.RuntimeID, expected, "y"); !errors.Is(err, ErrAttentionDeliveryUncertain) {
		t.Fatalf("pending retry after restart: %v", err)
	}
	if got := transport.count.Load(); got != 0 {
		t.Fatalf("pending operation was dispatched after restart: %d requests", got)
	}
}

func TestAttentionStructuredDenyRetryUsesExactOptionWithoutResending(t *testing.T) {
	transport := newAttentionTransportFixture(t, true)
	transport.once.Do(func() { close(transport.release) })
	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(transport.runtimeID, true)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	if err := service.ChooseAttention(context.Background(), transport.runtimeID, expected, "deny"); err != nil {
		t.Fatalf("structured deny: %v", err)
	}
	request := <-transport.requests
	var choice protocol.ChooseInteractionPayload
	if err := json.Unmarshal(request.Payload, &choice); err != nil || request.Command != protocol.CmdChooseInteraction || choice.InteractionID != "req-1" || choice.OptionID != "deny" {
		t.Fatalf("structured choice command=%s choice=%+v err=%v", request.Command, choice, err)
	}
	_ = transport.close()
	restarted := NewRuntimeApplicationService(registry.NewRegistry(path), nil, nil)
	if err := restarted.ChooseAttention(context.Background(), transport.runtimeID, expected, "deny"); err != nil {
		t.Fatalf("structured deny retry after restart: %v", err)
	}
	if err := restarted.ChooseAttention(context.Background(), transport.runtimeID, expected, "allow_once"); !errors.Is(err, registry.ErrAttentionConflict) {
		t.Fatalf("different option must conflict, got %v", err)
	}
	if got := transport.count.Load(); got != 1 {
		t.Fatalf("structured choice dispatches=%d, want 1", got)
	}
}

func TestAttentionStructuredDenyUncertainRetryNeverResends(t *testing.T) {
	transport := newAttentionTransportFixture(t, false)
	transport.once.Do(func() { close(transport.release) })
	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(transport.runtimeID, true)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	if err := service.ChooseAttention(context.Background(), transport.runtimeID, expected, "deny"); !errors.Is(err, ErrAttentionDeliveryUncertain) {
		t.Fatalf("structured deny without acknowledgement: %v", err)
	}
	restarted := NewRuntimeApplicationService(registry.NewRegistry(path), nil, nil)
	if err := restarted.ChooseAttention(context.Background(), transport.runtimeID, expected, "deny"); !errors.Is(err, ErrAttentionDeliveryUncertain) {
		t.Fatalf("uncertain structured deny retry: %v", err)
	}
	if got := transport.count.Load(); got != 1 {
		t.Fatalf("uncertain structured deny dispatches=%d, want 1", got)
	}
}

func TestAttentionResponseLeavesRevisionAvailableOnUnknownCommandHost(t *testing.T) {
	runtimeID := fmt.Sprintf("attention-legacy-%d", time.Now().UnixNano())
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	var legacyPhase atomic.Bool
	legacyPhase.Store(true)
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
				if legacyPhase.Load() {
					resp := protocol.NewErrorResponse(`unknown command "respond_to_attention"`)
					resp.ID = request.ID
					_ = json.NewEncoder(conn).Encode(resp)
					return
				}
				_ = json.NewEncoder(conn).Encode(protocol.Response{
					Version: protocol.ProtocolVersion, ID: request.ID, OK: true,
				})
			}()
		}
	}()

	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(runtimeID, false)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	if err := service.RespondToAttention(context.Background(), runtimeID, expected, "y"); !errors.Is(err, ErrAttentionHostIncompatible) {
		t.Fatalf("legacy host error=%v, want ErrAttentionHostIncompatible", err)
	}
	stored, ok := reg.Get(runtimeID)
	if !ok {
		t.Fatal("runtime vanished from registry")
	}
	if stored.AttentionSubmittedRevision != 0 || stored.AttentionSubmission != nil {
		t.Fatalf("legacy unknown command consumed revision: submitted=%d submission=%+v",
			stored.AttentionSubmittedRevision, stored.AttentionSubmission)
	}

	legacyPhase.Store(false)
	if err := service.RespondToAttention(context.Background(), runtimeID, expected, "y"); err != nil {
		t.Fatalf("retry against compatible host failed: %v", err)
	}
}

func TestAttentionResponseAllowsHostWithStaleRecordedBinaryFingerprint(t *testing.T) {
	runtimeID := fmt.Sprintf("attention-bin-upgraded-%d", time.Now().UnixNano())
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		var request protocol.Request
		if err := json.NewDecoder(conn).Decode(&request); err != nil {
			return
		}
		if request.Command != protocol.CmdRespondToAttention {
			response := protocol.NewErrorResponse("unexpected command")
			response.ID = request.ID
			_ = json.NewEncoder(conn).Encode(response)
			return
		}
		_ = json.NewEncoder(conn).Encode(protocol.Response{
			Version: protocol.ProtocolVersion, ID: request.ID, OK: true,
		})
	}()

	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(runtimeID, false)
	session.HostBinaryPath = t.TempDir() + "/missing-old-nexus"
	session.HostBinaryFingerprint = "deadbeef"
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	if err := service.RespondToAttention(context.Background(), runtimeID, expected, "y"); err != nil {
		t.Fatalf("response to upgraded host with old recorded binary failed: %v", err)
	}
	stored, ok := reg.Get(runtimeID)
	if !ok {
		t.Fatal("runtime vanished from registry")
	}
	if stored.AttentionSubmittedRevision != expected.Revision {
		t.Fatalf("submitted revision = %d, want %d", stored.AttentionSubmittedRevision, expected.Revision)
	}
}

func TestAttentionResponseIdempotentReplaySucceedsAfterHostBinaryUpgrade(t *testing.T) {
	runtimeID := fmt.Sprintf("attention-replay-upgraded-%d", time.Now().UnixNano())
	path := t.TempDir() + "/runtimes.json"
	reg := registry.NewRegistry(path)
	session, expected := attentionRetrySession(runtimeID, false)
	digest := attentionOperationDigest(expected, registry.AttentionOperationResponse, "y")
	session.AttentionSubmittedRevision = expected.Revision
	session.AttentionSubmission = &registry.AttentionSubmission{
		Expectation: expected,
		Operation:   registry.AttentionOperationResponse,
		Digest:      digest,
		Status:      registry.AttentionSubmissionSubmitted,
	}
	session.HostBinaryPath = t.TempDir() + "/old-upgraded-nexus"
	session.HostBinaryFingerprint = "deadbeef"
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	if err := service.RespondToAttention(context.Background(), runtimeID, expected, "y"); err != nil {
		t.Fatalf("idempotent replay after host binary upgrade failed: %v", err)
	}
}

func TestAttentionChoiceLeavesRevisionAvailableOnUnsupportedHost(t *testing.T) {
	for _, legacyError := range []string{
		`unknown command "choose_interaction"`,
		"STRUCTURED_INTERACTION_UNAVAILABLE",
	} {
		t.Run(legacyError, func(t *testing.T) {
			runtimeID := fmt.Sprintf("attention-choice-legacy-%d", time.Now().UnixNano())
			listener, err := protocol.Listen(runtimeID)
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()

			var legacyPhase atomic.Bool
			legacyPhase.Store(true)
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
						if legacyPhase.Load() {
							response := protocol.NewErrorResponse(legacyError)
							response.ID = request.ID
							_ = json.NewEncoder(conn).Encode(response)
							return
						}
						_ = json.NewEncoder(conn).Encode(protocol.Response{
							Version: protocol.ProtocolVersion, ID: request.ID, OK: true,
						})
					}()
				}
			}()

			path := t.TempDir() + "/runtimes.json"
			reg := registry.NewRegistry(path)
			session, expected := attentionRetrySession(runtimeID, true)
			if err := reg.Register(session); err != nil {
				t.Fatal(err)
			}
			service := NewRuntimeApplicationService(reg, nil, nil)
			if err := service.ChooseAttention(context.Background(), runtimeID, expected, "deny"); !errors.Is(err, ErrAttentionHostIncompatible) {
				t.Fatalf("legacy structured host error=%v, want ErrAttentionHostIncompatible", err)
			}
			stored, ok := reg.Get(runtimeID)
			if !ok {
				t.Fatal("runtime vanished from registry")
			}
			if stored.AttentionSubmittedRevision != 0 || stored.AttentionSubmission != nil {
				t.Fatalf("legacy unsupported choice consumed revision: submitted=%d submission=%+v",
					stored.AttentionSubmittedRevision, stored.AttentionSubmission)
			}

			legacyPhase.Store(false)
			if err := service.ChooseAttention(context.Background(), runtimeID, expected, "deny"); err != nil {
				t.Fatalf("retry against compatible host failed: %v", err)
			}
		})
	}
}

func TestReleaseAttentionOperationGuards(t *testing.T) {
	cases := []struct {
		name        string
		status      registry.AttentionSubmissionStatus
		releaseExp  bool
		wrongDigest bool
		wantCleared bool
	}{
		{name: "submitted stays locked", status: registry.AttentionSubmissionSubmitted, releaseExp: true, wantCleared: false},
		{name: "uncertain stays locked", status: registry.AttentionSubmissionUncertain, releaseExp: true, wantCleared: false},
		{name: "wrong digest stays locked", status: registry.AttentionSubmissionPending, releaseExp: true, wrongDigest: true, wantCleared: false},
		{name: "wrong expectation stays locked", status: registry.AttentionSubmissionPending, releaseExp: false, wantCleared: false},
		{name: "matching pending releases", status: registry.AttentionSubmissionPending, releaseExp: true, wantCleared: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtimeID := fmt.Sprintf("release-guard-%d", time.Now().UnixNano())
			reg := registry.NewRegistry(t.TempDir() + "/runtimes.json")
			session, expected := attentionRetrySession(runtimeID, false)
			digest := attentionOperationDigest(expected, registry.AttentionOperationResponse, "y")
			session.AttentionSubmittedRevision = expected.Revision
			session.AttentionSubmission = &registry.AttentionSubmission{
				Expectation: expected,
				Operation:   registry.AttentionOperationResponse,
				Digest:      digest,
				Status:      tc.status,
			}
			if err := reg.Register(session); err != nil {
				t.Fatal(err)
			}
			releaseExp := expected
			if !tc.releaseExp {
				releaseExp.Revision = expected.Revision + 1
			}
			releaseDigest := digest
			if tc.wrongDigest {
				releaseDigest = "different-digest"
			}
			if err := reg.ReleaseAttentionOperation(runtimeID, releaseExp, releaseDigest); err != nil {
				t.Fatalf("ReleaseAttentionOperation error: %v", err)
			}
			stored, ok := reg.Get(runtimeID)
			if !ok {
				t.Fatal("runtime vanished")
			}
			cleared := stored.AttentionSubmission == nil && stored.AttentionSubmittedRevision == 0
			if cleared != tc.wantCleared {
				t.Fatalf("cleared=%v want %v (submitted=%d submission=%+v)",
					cleared, tc.wantCleared, stored.AttentionSubmittedRevision, stored.AttentionSubmission)
			}
		})
	}
}

// The host typed nothing, so the phone is told the question moved on instead of
// "the delivery is uncertain", and the revision is not used up.
func TestAttentionRefusedByHostIsAConflictAndKeepsTheRevision(t *testing.T) {
	transport := newAttentionTransportFixture(t, true)
	transport.refusal = "ATTENTION_ANSWERED_AT_TERMINAL"
	transport.once.Do(func() { close(transport.release) })
	reg := registry.NewRegistry(t.TempDir() + "/runtimes.json")
	session, expected := attentionRetrySession(transport.runtimeID, false)
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	service := NewRuntimeApplicationService(reg, nil, nil)
	for attempt := 1; attempt <= 2; attempt++ {
		err := service.RespondToAttention(context.Background(), transport.runtimeID, expected, "y")
		if !errors.Is(err, registry.ErrAttentionConflict) {
			t.Fatalf("attempt %d: %v, want a conflict", attempt, err)
		}
	}
	if got := transport.count.Load(); got != 2 {
		t.Fatalf("dispatches=%d, want the released revision to be asked again", got)
	}
}
