package web

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/gorilla/websocket"
)

type terminalAdmissionWebSocketAuth struct {
	manager   *AuthManager
	sessionID string
}

func terminalAdmissionWebSocket(
	t *testing.T,
	start func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error),
	cancel func(context.Context, string, string) (*runner.MissionRun, error),
	authOptions ...terminalAdmissionWebSocketAuth,
) (*websocket.Conn, string) {
	t.Helper()

	runtimeID := "terminal-admission-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "-")
	agentID := runtimeID + "-agent"
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatalf("listen for runtime attach: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	hostReady := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			hostReady <- acceptErr
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		line, readErr := reader.ReadBytes('\n')
		if readErr != nil {
			hostReady <- readErr
			return
		}
		var request protocol.Request
		if readErr = json.Unmarshal(line, &request); readErr != nil {
			hostReady <- readErr
			return
		}
		if request.Command != protocol.CmdAttach {
			hostReady <- io.ErrUnexpectedEOF
			return
		}
		response, responseErr := protocol.NewResponse("")
		if responseErr != nil {
			hostReady <- responseErr
			return
		}
		response.ID = request.ID
		encoded, responseErr := json.Marshal(response)
		if responseErr == nil {
			_, responseErr = conn.Write(append(encoded, '\n'))
		}
		hostReady <- responseErr
		if responseErr == nil {
			for {
				line, readErr := reader.ReadBytes('\n')
				if readErr != nil {
					return
				}
				line = extractAttachedTestRequestFrame(line)
				if len(line) == 0 {
					continue
				}
				var attachedRequest protocol.Request
				if json.Unmarshal(line, &attachedRequest) != nil {
					continue // ordinary PTY input is not a control frame
				}
				if attachedRequest.Command != protocol.CmdLeaseAcquire && attachedRequest.Command != protocol.CmdInput && attachedRequest.Command != protocol.CmdLeaseRelease {
					continue
				}
				responseValue := "input_received"
				switch attachedRequest.Command {
				case protocol.CmdLeaseAcquire:
					responseValue = "lease_acquired"
				case protocol.CmdLeaseRelease:
					responseValue = "lease_released"
				}
				leaseResponse, leaseErr := protocol.NewResponse(responseValue)
				if leaseErr != nil {
					return
				}
				leaseResponse.CorrelationID = attachedRequest.ID
				encodedLeaseResponse, marshalErr := json.Marshal(leaseResponse)
				if marshalErr != nil {
					return
				}
				if _, writeErr := conn.Write(append(encodedLeaseResponse, '\n')); writeErr != nil {
					return
				}
			}
		}
	}()

	session := registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "test", ProfileID: "default",
		Workspace: t.TempDir(), State: registry.StateRunning, Transport: "mock",
		ControlEndpoint: protocol.EndpointPath(runtimeID), ProjectID: "project-test",
		Labels: map[string]string{"nexus.interactive_lead": "true"},
	}
	reg := registry.NewRegistry("")
	if err := reg.Register(session); err != nil {
		t.Fatalf("register terminal fixture: %v", err)
	}

	hub := NewTerminalHub(nil, reg)
	hub.missionAdmissionStarter = start
	hub.missionAdmissionCanceler = cancel
	if len(authOptions) > 0 {
		hub.auth = authOptions[0].manager
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	t.Cleanup(server.Close)
	headers := http.Header{"Origin": []string{server.URL}}
	if len(authOptions) > 0 && authOptions[0].sessionID != "" {
		headers.Set("Cookie", (&http.Cookie{Name: sessionCookieName, Value: authOptions[0].sessionID}).String())
	}
	conn, response, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(server.URL, "http"),
		headers,
	)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("connect terminal WebSocket (HTTP %d): %v", status, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	select {
	case err := <-hostReady:
		if err != nil {
			t.Fatalf("fake SessionHost attach: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("fake SessionHost did not receive attach")
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		var message TerminalMessage
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read initial terminal frame: %v", err)
		}
		if message.Type == "lease" && message.Role == "CONTROL" {
			break
		}
	}
	return conn, agentID
}

func readAdmissionFrame(t *testing.T, conn *websocket.Conn, match func(TerminalMessage) bool) TerminalMessage {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var message TerminalMessage
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read terminal admission frame: %v", err)
		}
		if match(message) {
			return message
		}
	}
}

func readAdmissionFrameWithoutOutcome(
	t *testing.T,
	conn *websocket.Conn,
	id string,
	match func(TerminalMessage) bool,
) TerminalMessage {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var message TerminalMessage
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read terminal admission frame: %v", err)
		}
		if message.ID == id && (message.Type == "input_ack" || message.Type == "input_rejected") {
			t.Fatalf("partially delivered input produced a definite outcome: %+v", message)
		}
		if match(message) {
			return message
		}
	}
}

func extractAttachedTestRequestFrame(data []byte) []byte {
	marker := strings.Index(string(data), `{"version":1`)
	if marker < 0 {
		return nil
	}
	return data[marker:]
}

func terminalAdmissionWebSocketPair(
	t *testing.T,
	start func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error),
	clearer ...func(func(string) error, string) error,
) (*websocket.Conn, *websocket.Conn, string) {
	return terminalAdmissionWebSocketPairWithAuth(t, start, nil, "", "", clearer...)
}

func terminalAdmissionWebSocketPairWithAuth(
	t *testing.T,
	start func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error),
	auth *AuthManager,
	desktopSessionID string,
	phoneSessionID string,
	clearer ...func(func(string) error, string) error,
) (*websocket.Conn, *websocket.Conn, string) {
	t.Helper()

	runtimeID := "terminal-admission-pair-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "-")
	agentID := runtimeID + "-agent"
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatalf("listen for paired runtime attach: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	serveHost := func(conn net.Conn) {
		defer conn.Close()
		reader := bufio.NewReader(conn)
		for {
			line, readErr := reader.ReadBytes('\n')
			if readErr != nil {
				return
			}
			line = extractAttachedTestRequestFrame(line)
			if len(line) == 0 {
				continue
			}
			var request protocol.Request
			if json.Unmarshal(line, &request) != nil {
				continue // attached terminal input is a plain PTY byte stream
			}
			responseValue := ""
			if request.Command == protocol.CmdLeaseAcquire {
				responseValue = "lease_acquired"
			}
			response, responseErr := protocol.NewResponse(responseValue)
			if responseErr != nil {
				return
			}
			response.ID = request.ID
			encoded, marshalErr := json.Marshal(response)
			if marshalErr != nil {
				return
			}
			if _, writeErr := conn.Write(append(encoded, '\n')); writeErr != nil {
				return
			}
		}
	}
	go func() {
		for accepted := 0; accepted < 2; accepted++ {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go serveHost(conn)
		}
	}()

	session := registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "test", ProfileID: "default",
		Workspace: t.TempDir(), State: registry.StateRunning, Transport: "mock",
		ControlEndpoint: protocol.EndpointPath(runtimeID), ProjectID: "project-test",
		Labels: map[string]string{"nexus.interactive_lead": "true"},
	}
	reg := registry.NewRegistry("")
	if err := reg.Register(session); err != nil {
		t.Fatalf("register paired terminal fixture: %v", err)
	}
	hub := NewTerminalHub(nil, reg)
	hub.missionAdmissionStarter = start
	hub.auth = auth
	if len(clearer) > 0 {
		hub.missionPromptClearer = clearer[0]
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	t.Cleanup(server.Close)
	dial := func(sessionID string) *websocket.Conn {
		headers := http.Header{"Origin": []string{server.URL}}
		if sessionID != "" {
			headers.Set("Cookie", (&http.Cookie{Name: sessionCookieName, Value: sessionID}).String())
		}
		conn, response, dialErr := websocket.DefaultDialer.Dial(
			"ws"+strings.TrimPrefix(server.URL, "http"),
			headers,
		)
		if dialErr != nil {
			status := 0
			if response != nil {
				status = response.StatusCode
			}
			t.Fatalf("connect paired terminal WebSocket (HTTP %d): %v", status, dialErr)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	desktop := dial(desktopSessionID)
	deadline := time.Now().Add(3 * time.Second)
	for DefaultBroker().Writer(agentID) == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if DefaultBroker().Writer(agentID) == nil {
		t.Fatal("initial paired terminal did not attach as writer before second dial")
	}
	phone := dial(phoneSessionID)
	return desktop, phone, agentID
}

func TestTerminalPromotionClearsPartialInteractivePromptState(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	started := make(chan string, 1)
	desktop, phone, _ := terminalAdmissionWebSocketPair(t,
		func(_ context.Context, _ registry.RuntimeSession, prompt string) (*nexus.DispatchResult, error) {
			started <- prompt
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, nil
		},
	)
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "VIEW_ONLY"
	})
	if err := desktop.WriteJSON(TerminalMessage{Type: "input", ID: "partial-prompt", Data: "run mission "}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "input_ack" && message.ID == "partial-prompt"
	})

	if err := phone.WriteJSON(TerminalMessage{Type: "lease_acquire"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "VIEW_ONLY"
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	if err := phone.WriteJSON(TerminalMessage{Type: "lease_release"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})

	if err := desktop.WriteJSON(TerminalMessage{Type: "input", ID: "new-command", Data: "status\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "input_ack" && message.ID == "new-command"
	})
	select {
	case prompt := <-started:
		t.Fatalf("stale partial prompt triggered Mission admission after lease promotion: %q", prompt)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestTerminalMissionAdmissionRejectionReleasesInputLock(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	conn, agentID := terminalAdmissionWebSocket(t, func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error) {
		return &nexus.DispatchResult{Status: nexus.DispatchRejected}, context.DeadlineExceeded
	}, nil)
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "mission-1", Data: "run mission verify the change\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "BLOCKED" && message.ID == "mission-1"
	})
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "input_rejected" && message.ID == "mission-1"
	})
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("rejected admission retained the control reservation")
	}

	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "next-input", Data: "echo after rejection"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "input_ack" && message.ID == "next-input"
	})
}

func TestOversizedTerminalMissionPromptRemainsBlockedAfterLeaseReacquire(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	conn, agentID := terminalAdmissionWebSocket(t, func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error) {
		t.Error("oversized Mission prompt must not be dispatched")
		return nil, nil
	}, nil)
	runtimeID := strings.TrimSuffix(agentID, "-agent")
	t.Cleanup(func() {
		DefaultBroker().ClearMissionPromptBlocked(agentID, runtimeID)
	})
	prompt := "run mission " + strings.Repeat("x", 33*1024)
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "oversized", Data: prompt + "\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "BLOCKED" && message.Code == "MISSION_PROMPT_TOO_LARGE"
	})
	if DefaultBroker().MissionPromptBlockCode(agentID, runtimeID) != missionPromptBlockTooLarge {
		t.Fatal("oversized PTY line was not recorded by the broker")
	}

	if err := conn.WriteJSON(TerminalMessage{Type: "lease_acquire"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrameWithoutOutcome(t, conn, "oversized", func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "enter-again", Data: "\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "BLOCKED" && message.Code == "MISSION_PROMPT_TOO_LARGE"
	})
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "input_rejected" && message.ID == "enter-again"
	})

	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "clear-line", Data: "\x15"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "input_ack" && message.ID == "clear-line"
	})
	if DefaultBroker().MissionPromptBlockCode(agentID, runtimeID) != "" {
		t.Fatal("Ctrl+U must clear the persistent guard with the PTY line")
	}
}

func TestUnknownMissionPromptClearFailureRemainsBlockedAfterLeaseTransfer(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	started := make(chan string, 1)
	desktop, phone, agentID := terminalAdmissionWebSocketPair(t,
		func(_ context.Context, _ registry.RuntimeSession, prompt string) (*nexus.DispatchResult, error) {
			started <- prompt
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, nil
		},
		func(func(string) error, string) error { return errors.New("injected clear-line write failure") },
	)
	runtimeID := strings.TrimSuffix(agentID, "-agent")
	t.Cleanup(func() { DefaultBroker().ClearMissionPromptBlocked(agentID, runtimeID) })
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "VIEW_ONLY"
	})

	if err := desktop.WriteJSON(TerminalMessage{Type: "input", ID: "mission-clear-unknown", Data: "run mission check this\r"}); err != nil {
		t.Fatal(err)
	}
	blocked := readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "BLOCKED" &&
			message.Code == missionPromptBlockClearUnknown
	})
	if !strings.Contains(blocked.Data, "Ctrl+U") {
		t.Fatalf("unknown clear notice does not explain safe recovery: %q", blocked.Data)
	}
	if DefaultBroker().MissionPromptBlockCode(agentID, runtimeID) != missionPromptBlockClearUnknown {
		t.Fatal("uncertain PTY cleanup was not persisted in the broker")
	}

	if err := phone.WriteJSON(TerminalMessage{Type: "lease_acquire"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "VIEW_ONLY"
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	if err := phone.WriteJSON(TerminalMessage{Type: "input", ID: "retry-enter", Data: "\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "BLOCKED" &&
			message.Code == missionPromptBlockClearUnknown
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "input_rejected" && message.ID == "retry-enter"
	})
	select {
	case prompt := <-started:
		t.Fatalf("uncleared PTY prompt was admitted after lease transfer: %q", prompt)
	case <-time.After(100 * time.Millisecond):
	}

	if err := phone.WriteJSON(TerminalMessage{Type: "input", ID: "clear-unknown", Data: "\x15"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "input_ack" && message.ID == "clear-unknown"
	})
	if DefaultBroker().MissionPromptBlockCode(agentID, runtimeID) != "" {
		t.Fatal("Ctrl+U must clear the persistent guard after unknown cleanup")
	}
}

func TestTerminalMissionAdmissionCancellationConfirmsCanceledRun(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	started := make(chan struct{})
	conn, agentID := terminalAdmissionWebSocket(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			close(started)
			<-ctx.Done()
			return &nexus.DispatchResult{Status: nexus.DispatchAccepted, RunID: "cancel-run"}, nil
		},
		func(context.Context, string, string) (*runner.MissionRun, error) {
			return &runner.MissionRun{ID: "cancel-run", State: runner.StateCanceledByUser}, nil
		},
	)
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "mission-cancel", Data: "run mission verify the change\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == "mission-cancel"
	})
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("mission admission callback did not start")
	}
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "interrupt", Data: "\x03"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == terminalPromotionCanceledRole &&
			message.Code == terminalPromotionCanceledCode && message.ID == "mission-cancel"
	})
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "input_ack" && message.ID == "mission-cancel"
	})
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("confirmed cancellation retained the control reservation")
	}
}

func TestTerminalMissionAdmissionSurvivesWebSocketDisconnect(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan context.Context, 1)
	releaseDispatch := make(chan struct{})
	conn, agentID := terminalAdmissionWebSocket(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			started <- ctx
			<-releaseDispatch
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, errors.New("controlled rejection")
		}, nil, terminalAdmissionWebSocketAuth{manager: auth, sessionID: session.ID},
	)
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "mission-disconnect", Data: "run mission verify disconnect recovery\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == "mission-disconnect"
	})
	var admissionContext context.Context
	select {
	case admissionContext = <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("mission admission callback did not start")
	}

	if err := conn.Close(); err != nil {
		t.Fatalf("close terminal connection: %v", err)
	}
	select {
	case <-admissionContext.Done():
		t.Fatalf("ordinary WebSocket disconnect canceled Mission admission: %v", admissionContext.Err())
	case <-time.After(100 * time.Millisecond):
	}
	auth.RevokeSession(session.ID)
	select {
	case <-admissionContext.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("session revocation after WebSocket disconnect did not cancel Mission admission")
	}

	close(releaseDispatch)
	deadline := time.Now().Add(3 * time.Second)
	for DefaultBroker().MissionAdmissionInProgress(agentID) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("completed Mission admission retained the broker reservation")
	}
}

func TestTerminalMissionAdmissionCancelsWhenDisconnectedSessionExpires(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	previousInterval := admissionSessionCheckInterval
	admissionSessionCheckInterval = 15 * time.Millisecond
	t.Cleanup(func() { admissionSessionCheckInterval = previousInterval })

	var now atomic.Int64
	base := time.Now()
	now.Store(base.UnixNano())
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	auth.clock = func() time.Time { return time.Unix(0, now.Load()) }
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}

	started := make(chan context.Context, 1)
	releaseDispatch := make(chan struct{})
	conn, agentID := terminalAdmissionWebSocket(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			started <- ctx
			<-releaseDispatch
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, ctx.Err()
		},
		nil,
		terminalAdmissionWebSocketAuth{manager: auth, sessionID: session.ID},
	)
	if err := conn.WriteJSON(TerminalMessage{
		Type: "input", ID: "mission-expire-disconnected", Data: "run mission check session expiry\r",
	}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == "mission-expire-disconnected"
	})
	var admissionContext context.Context
	select {
	case admissionContext = <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("Mission admission did not start")
	}
	_ = conn.Close()
	select {
	case <-admissionContext.Done():
		t.Fatalf("admission canceled before session expiry: %v", admissionContext.Err())
	case <-time.After(80 * time.Millisecond):
	}
	// Advance clock past idle TTL without calling any other AuthManager method.
	now.Store(base.Add(sessionIdleTTL + time.Minute).UnixNano())
	select {
	case <-admissionContext.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("expired disconnected session did not cancel Mission admission")
	}
	close(releaseDispatch)
	deadline := time.Now().Add(3 * time.Second)
	for DefaultBroker().MissionAdmissionInProgress(agentID) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("expired Mission admission retained its broker reservation")
	}
}

func TestLostDeviceRevocationEndsSessionSocketAdmissionAndPush(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")

	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	invite, _, err := auth.IssueTunnelInvitationWithRole("phone.trycloudflare.com", RoleController)
	if err != nil {
		t.Fatal(err)
	}
	phoneSess, ok := auth.ExchangeBootstrapTokenForHost(invite, "phone.trycloudflare.com")
	if !ok {
		t.Fatal("phone pairing failed")
	}
	deviceID, ok := auth.AnnotateDevice(phoneSess.ID, "Lost Phone", "mobile")
	if !ok {
		t.Fatal("annotate lost device failed")
	}
	hostSess, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}

	srv := &Server{auth: auth, push: testPushService(t)}
	srv.pushInit.Do(func() {})
	sub := testSubscription(t, "https://push.example/lost-phone")
	sub.PushOwner = PushOwner{DeviceID: deviceID}
	if err := srv.push.SubscribeDevice(sub); err != nil {
		t.Fatal(err)
	}

	started := make(chan context.Context, 1)
	releaseDispatch := make(chan struct{})
	conn, _ := terminalAdmissionWebSocket(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			started <- ctx
			<-releaseDispatch
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, ctx.Err()
		},
		nil,
		terminalAdmissionWebSocketAuth{manager: auth, sessionID: phoneSess.ID},
	)
	if err := conn.WriteJSON(TerminalMessage{
		Type: "input", ID: "mission-lost-device", Data: "run mission on lost device\r",
	}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == "mission-lost-device"
	})
	var admissionContext context.Context
	select {
	case admissionContext = <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("Mission admission did not start")
	}

	// Host revokes the lost device via the real HTTP handler.
	req := httptest.NewRequest(http.MethodDelete, "http://127.0.0.1/api/v1/remote/devices?device_id="+deviceID, nil)
	req.Header.Set("Origin", "http://127.0.0.1")
	req.Header.Set(csrfHeaderName, hostSess.CSRFToken)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: hostSess.ID})
	rec := httptest.NewRecorder()
	srv.authMiddleware(srv.handleRemoteDevices)(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("device revoke status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 1. HTTP session rejected (401).
	checkReq := httptest.NewRequest(http.MethodGet, "https://phone.trycloudflare.com/api/v1/push/state", nil)
	checkReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: phoneSess.ID})
	checkRec := httptest.NewRecorder()
	srv.authMiddleware(srv.handlePushState)(checkRec, checkReq)
	if checkRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked phone session got %d, want 401", checkRec.Code)
	}
	// 2. Push subscription removed.
	if srv.push.Count() != 0 {
		t.Fatalf("revoked device kept %d push subscriptions", srv.push.Count())
	}
	// 3. Mission admission canceled.
	select {
	case <-admissionContext.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("revoked device Mission admission was not canceled")
	}
	// 4. WebSocket closed.
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, readErr := conn.ReadMessage(); readErr == nil {
		t.Fatal("revoked device WebSocket remained open")
	}
	close(releaseDispatch)
}

func TestTerminalMissionAdmissionCanBeCancelledFromAnotherConnection(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	started := make(chan struct{}, 1)
	desktop, phone, agentID := terminalAdmissionWebSocketPair(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			started <- struct{}{}
			<-ctx.Done()
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, ctx.Err()
		},
	)
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "VIEW_ONLY"
	})

	const admissionID = "mission-cancel-from-phone"
	if err := desktop.WriteJSON(TerminalMessage{
		Type: "input", ID: admissionID, Data: "run mission verify reconnect recovery\r",
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("Mission admission did not start")
	}
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == admissionID
	})
	if err := phone.WriteJSON(TerminalMessage{Type: "mission_cancel"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" &&
			message.Code == terminalPromotionCancelRequestedCode
	})
	outcome := readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == terminalPromotionCanceledRole && message.ID == admissionID
	})
	if outcome.Prompt != "run mission verify reconnect recovery" {
		t.Fatalf("canceled admission did not return its recoverable prompt: %+v", outcome)
	}
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("canceled admission retained its broker reservation")
	}
}

func TestTerminalMissionAdmissionCancelRejectsAnotherAuthenticatedSession(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	phoneSession, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{}, 1)
	desktop, phone, agentID := terminalAdmissionWebSocketPairWithAuth(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			started <- struct{}{}
			<-ctx.Done()
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, ctx.Err()
		},
		auth,
		owner.ID,
		phoneSession.ID,
	)
	readAdmissionFrame(t, desktop, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "CONTROL"
	})
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "lease" && message.Role == "VIEW_ONLY"
	})
	const prompt = "run mission verify phone ownership"
	if err := desktop.WriteJSON(TerminalMessage{Type: "input", ID: "mission-other-session", Data: prompt + "\r"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("Mission admission did not start")
	}
	readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == "mission-other-session"
	})
	if err := phone.WriteJSON(TerminalMessage{Type: "mission_cancel"}); err != nil {
		t.Fatal(err)
	}
	denied := readAdmissionFrame(t, phone, func(message TerminalMessage) bool {
		return message.Type == "error"
	})
	if denied.Code != "MISSION_ADMISSION_NOT_OWNER" {
		t.Fatalf("cancel error code=%q, want explicit owner denial", denied.Code)
	}
	if !DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("a different authenticated session canceled the owner's Mission")
	}
}

func TestTerminalMissionPromotedOutcomeCarriesOriginalPrompt(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	conn, _ := terminalAdmissionWebSocket(t,
		func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error) {
			return &nexus.DispatchResult{Status: nexus.DispatchAccepted, RunID: "prompt-recovery-run"}, nil
		},
		nil,
	)
	const prompt = "run mission verify restored prompt after reload"
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "prompt-recovery", Data: prompt + "\r"}); err != nil {
		t.Fatal(err)
	}
	outcome := readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "PROMOTED" && message.ID == "prompt-recovery"
	})
	if outcome.Prompt != prompt {
		t.Fatalf("promoted outcome prompt=%q, want original prompt %q", outcome.Prompt, prompt)
	}
}

func TestTerminalMissionAdmissionSurvivesLeaseRelease(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	started := make(chan context.Context, 1)
	releaseDispatch := make(chan struct{})
	conn, agentID := terminalAdmissionWebSocket(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			started <- ctx
			<-releaseDispatch
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return &nexus.DispatchResult{Status: nexus.DispatchRejected}, errors.New("controlled rejection")
		}, nil,
	)
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "mission-release", Data: "run mission verify release recovery\r"}); err != nil {
		t.Fatal(err)
	}
	readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "STARTING" && message.ID == "mission-release"
	})
	var admissionContext context.Context
	select {
	case admissionContext = <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("mission admission callback did not start")
	}
	if err := conn.WriteJSON(TerminalMessage{Type: "lease_release"}); err != nil {
		t.Fatalf("release terminal lease: %v", err)
	}
	if err := conn.WriteJSON(TerminalMessage{Type: "resize", Rows: 20, Cols: 40}); err != nil {
		t.Fatalf("send resize after lease release: %v", err)
	}
	if err := conn.WriteJSON(TerminalMessage{Type: "lease_acquire"}); err != nil {
		t.Fatalf("request lease after background release: %v", err)
	}
	select {
	case <-admissionContext.Done():
		t.Fatalf("release or a later non-writer frame canceled Mission admission: %v", admissionContext.Err())
	case <-time.After(150 * time.Millisecond):
	}

	close(releaseDispatch)
	deadline := time.Now().Add(3 * time.Second)
	for DefaultBroker().MissionAdmissionInProgress(agentID) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("completed Mission admission retained the broker reservation")
	}
}

func TestTerminalAdmissionSessionWatcherKeepsRotatedAliasUntilAdmissionFinishes(t *testing.T) {
	for _, rotateAfterSocketCleanup := range []bool{false, true} {
		t.Run(map[bool]string{false: "rotation_before_socket_cleanup", true: "rotation_after_socket_cleanup"}[rotateAfterSocketCleanup], func(t *testing.T) {
			auth, _, err := NewAuthManager("127.0.0.1", "13000")
			if err != nil {
				t.Fatal(err)
			}
			session, err := auth.CreateSession()
			if err != nil {
				t.Fatal(err)
			}
			_, stopSocketWatch, active := auth.WatchSession(session.ID)
			if !active {
				t.Fatal("fresh session was not watchable")
			}
			done := make(chan struct{})
			revoked := make(chan struct{}, 1)
			watchTerminalAdmissionSession(done, auth, session.ID, func() { revoked <- struct{}{} })

			if !rotateAfterSocketCleanup {
				rotated, rotateErr := auth.RotateSession(session.ID)
				if rotateErr != nil {
					t.Fatal(rotateErr)
				}
				stopSocketWatch()
				select {
				case <-revoked:
					t.Fatal("session rotation was treated as revocation")
				default:
				}
				auth.RevokeSession(rotated.ID)
			} else {
				stopSocketWatch()
				rotated, rotateErr := auth.RotateSession(session.ID)
				if rotateErr != nil {
					t.Fatal(rotateErr)
				}
				select {
				case <-revoked:
					t.Fatal("post-disconnect rotation was treated as revocation")
				default:
				}
				auth.RevokeSession(rotated.ID)
			}
			select {
			case <-revoked:
			case <-time.After(time.Second):
				t.Fatal("revocation did not reach the active Mission admission watcher")
			}
			close(done)
		})
	}
}

func TestTerminalMissionAdmissionCancellationReportsReturnedRunState(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "auto")
	started := make(chan struct{})
	conn, agentID := terminalAdmissionWebSocket(t,
		func(ctx context.Context, _ registry.RuntimeSession, _ string) (*nexus.DispatchResult, error) {
			close(started)
			<-ctx.Done()
			return &nexus.DispatchResult{Status: nexus.DispatchAccepted, RunID: "late-finish-run"}, nil
		},
		func(context.Context, string, string) (*runner.MissionRun, error) {
			return &runner.MissionRun{ID: "late-finish-run", State: runner.StateCompletedVerified}, nil
		},
	)
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "mission-late", Data: "run mission verify the change\r"}); err != nil {
		t.Fatal(err)
	}
	starting := readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.ID == "mission-late"
	})
	if starting.Role != "STARTING" {
		t.Fatalf("expected Mission admission to start, got %+v", starting)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("mission admission callback did not start")
	}
	if err := conn.WriteJSON(TerminalMessage{Type: "input", ID: "interrupt-late", Data: "\x03"}); err != nil {
		t.Fatal(err)
	}
	blocked := readAdmissionFrame(t, conn, func(message TerminalMessage) bool {
		return message.Type == "promotion" && message.Role == "BLOCKED" && message.ID == "mission-late"
	})
	if !strings.Contains(blocked.Data, string(runner.StateCompletedVerified)) || strings.Contains(blocked.Data, "<nil>") {
		t.Fatalf("cancellation failure should explain the returned run state: %q", blocked.Data)
	}
	_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	var unexpected TerminalMessage
	if err := conn.ReadJSON(&unexpected); err == nil {
		if unexpected.ID == "mission-late" && (unexpected.Type == "input_ack" || unexpected.Type == "input_rejected") {
			t.Fatalf("unconfirmed Mission cancellation produced a delivery outcome: %+v", unexpected)
		}
	} else if timeout, ok := err.(interface{ Timeout() bool }); !ok || !timeout.Timeout() {
		t.Fatalf("read after unconfirmed cancellation: %v", err)
	}
	if DefaultBroker().MissionAdmissionInProgress(agentID) {
		t.Fatal("unconfirmed cancellation retained the control reservation")
	}
}
