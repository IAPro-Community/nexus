package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// The same process-host IPC connection must receive lease_acquire *before*
// the remaining browser gets the new CONTROL role. A WS-only handoff causes
// input to be dropped by SessionHost even though the UI says CONTROL.
func TestBrokerPromotesHostLeaseBeforeBrowserControl(t *testing.T) {
	for _, operation := range []string{"disconnect", "release"} {
		t.Run(operation, func(t *testing.T) {
			connected := make(chan *websocket.Conn, 2)
			upgrader := websocket.Upgrader{
				CheckOrigin: func(r *http.Request) bool { return true },
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err == nil {
					connected <- conn
				}
			}))
			defer server.Close()
			url := "ws" + strings.TrimPrefix(server.URL, "http")
			connect := func() (*websocket.Conn, *websocket.Conn) {
				t.Helper()
				client, _, err := websocket.DefaultDialer.Dial(url, nil)
				if err != nil {
					t.Fatal(err)
				}
				host := <-connected
				t.Cleanup(func() {
					client.Close()
					host.Close()
				})
				return client, host
			}
			clientA, hostA := connect()
			_, hostB := connect()
			b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
			if role := b.Attach("agent", hostA, true, &sync.Mutex{}); role != "CONTROL" {
				t.Fatalf("initial role=%s", role)
			}
			if role := b.Attach("agent", hostB, true, &sync.Mutex{}); role != "VIEW_ONLY" {
				t.Fatalf("second role=%s", role)
			}
			var promoted atomic.Int32
			if !b.SetPromotionHook("agent", hostA, func() error {
				promoted.Add(1)
				return nil
			}) {
				t.Fatal("could not register host-lease transfer hook")
			}
			if !b.TakeControl("agent", hostB) {
				t.Fatal("mobile control request not granted")
			}
			_ = clientA.SetReadDeadline(time.Now().Add(3 * time.Second))
			var role map[string]string
			if err := clientA.ReadJSON(&role); err != nil || role["role"] != "VIEW_ONLY" {
				t.Fatalf("expected demotion: %+v, %v", role, err)
			}
			if operation == "disconnect" {
				b.Detach("agent", hostB)
			} else {
				b.ReleaseControl("agent", hostB)
			}
			if err := clientA.ReadJSON(&role); err != nil || role["role"] != "CONTROL" {
				t.Fatalf("expected promotion: %+v, %v", role, err)
			}
			if promoted.Load() != 1 {
				t.Fatalf("browser received CONTROL without exactly one host acquire: %d", promoted.Load())
			}
			if b.Writer("agent") != hostA {
				t.Fatal("broker writer does not match promoted stream")
			}
			b.Detach("agent", hostA)
			b.Detach("agent", hostB)
		})
	}
}

func TestBrokerPromotionHookRejectsUnknownConnection(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	if b.SetPromotionHook("missing", nil, func() error { return nil }) {
		t.Fatal("unattached connection must not register a host lease callback")
	}
}

func TestBrokerSuppressesStaleControlAfterWriterChangesBeforeFrame(t *testing.T) {
	connected := make(chan *websocket.Conn, 2)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		host := <-connected
		t.Cleanup(func() { _ = client.Close(); _ = host.Close() })
		return client, host
	}
	_, hostA := connect()
	clientB, hostB := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	hostBMu := &sync.Mutex{}
	if b.Attach("agent", hostA, true, &sync.Mutex{}) != "CONTROL" || b.Attach("agent", hostB, true, hostBMu) != "VIEW_ONLY" {
		t.Fatal("unexpected initial broker lease roles")
	}
	if acquired, _ := b.takeControl("agent", hostB); !acquired {
		t.Fatal("could not reserve host B")
	}
	if wrote := b.writeLeaseStatusIfCurrent("agent", hostB, false,
		map[string]string{"type": "lease", "role": "VIEW_ONLY"},
	); wrote {
		t.Fatal("stale VIEW_ONLY frame was written after host B regained the broker lease")
	}

	hostBMu.Lock()
	staleControlDone := make(chan bool, 1)
	go func() {
		staleControlDone <- b.writeLeaseStatusIfCurrent("agent", hostB, true,
			map[string]string{"type": "lease", "role": "CONTROL"},
		)
	}()
	_, revoked := b.takeControl("agent", hostA)
	hostBMu.Unlock()
	if wrote := <-staleControlDone; wrote {
		t.Fatal("stale CONTROL frame was written after broker ownership changed")
	}
	b.notifyRevokedWriter("agent", revoked)
	_ = clientB.SetReadDeadline(time.Now().Add(time.Second))
	var message map[string]string
	if err := clientB.ReadJSON(&message); err != nil || message["role"] != "VIEW_ONLY" {
		t.Fatalf("revocation frame=%v err=%v, want VIEW_ONLY", message, err)
	}
	b.Detach("agent", hostA)
	b.Detach("agent", hostB)
}

func TestBrokerKeepsWriterReservationDuringAttachWithoutPromotionHook(t *testing.T) {
	connected := make(chan *websocket.Conn, 2)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		host := <-connected
		t.Cleanup(func() { _ = client.Close(); _ = host.Close() })
		return client, host
	}
	_, previous := connect()
	client, attaching := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.Attach("agent", previous, true, &sync.Mutex{})
	b.Attach("agent", attaching, true, &sync.Mutex{})
	b.Detach("agent", previous)
	if b.Writer("agent") != attaching {
		t.Fatal("attach-in-progress candidate lost its broker writer reservation")
	}
	_ = client.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	var message map[string]string
	if err := client.ReadJSON(&message); err == nil {
		t.Fatalf("broker sent an unconfirmed promotion frame: %+v", message)
	}
}

func TestBrokerTakeControlDoesNotWaitForPreviousWriterSocket(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	previous := &websocket.Conn{}
	requester := &websocket.Conn{}
	previousWriteMu := &sync.Mutex{}
	b.Attach("agent", previous, true, previousWriteMu)
	b.Attach("agent", requester, true, &sync.Mutex{})

	// A blocked browser writer must not hold the broker reservation operation.
	previousWriteMu.Lock()
	type result struct {
		acquired bool
		revoked  TerminalObserver
	}
	done := make(chan result, 1)
	go func() {
		acquired, revoked := b.takeControl("agent", requester)
		done <- result{acquired: acquired, revoked: revoked}
	}()
	select {
	case got := <-done:
		previousWriteMu.Unlock()
		if !got.acquired || got.revoked.conn != previous {
			t.Fatalf("unexpected lease reservation: acquired=%v revoked=%p", got.acquired, got.revoked.conn)
		}
	case <-time.After(100 * time.Millisecond):
		previousWriteMu.Unlock()
		<-done
		t.Fatal("broker lease reservation waited on the previous browser's socket writer")
	}
	if b.Writer("agent") != requester {
		t.Fatal("requester did not become the broker writer")
	}
}

func TestBrokerMissionAdmissionReservesControlLease(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	writer := &websocket.Conn{}
	contender := &websocket.Conn{}
	lateJoiner := &websocket.Conn{}
	if role := b.Attach("agent", writer, true, &sync.Mutex{}); role != "CONTROL" {
		t.Fatalf("initial role=%s", role)
	}
	if !b.BeginMissionAdmission("agent", writer) {
		t.Fatal("current writer could not reserve its admission")
	}
	if !b.MissionAdmissionInProgress("agent") {
		t.Fatal("mission reservation was not observable to waiting clients")
	}
	if role := b.Attach("agent", contender, true, &sync.Mutex{}); role != "VIEW_ONLY" {
		t.Fatalf("new connection took control during admission: %s", role)
	}
	if b.TakeControl("agent", contender) {
		t.Fatal("another connection took control while admission was in progress")
	}
	b.ReleaseControl("agent", writer)
	if b.Writer("agent") != nil {
		t.Fatal("release transferred control before the admission settled")
	}
	b.Detach("agent", contender)
	b.EndMissionAdmission("agent", writer)
	if b.MissionAdmissionInProgress("agent") {
		t.Fatal("mission reservation remained after admission ended")
	}
	if role := b.Attach("agent", lateJoiner, true, &sync.Mutex{}); role != "CONTROL" {
		t.Fatalf("new connection could not take control after admission ended: %s", role)
	}
}

func TestBrokerNotifiesWaitingClientWhenMissionAdmissionEnds(t *testing.T) {
	connected := make(chan *websocket.Conn, 2)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		host := <-connected
		t.Cleanup(func() {
			_ = client.Close()
			_ = host.Close()
		})
		return client, host
	}
	_, writer := connect()
	waiterClient, waiter := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.Attach("agent", writer, true, &sync.Mutex{})
	b.Attach("agent", waiter, true, &sync.Mutex{})
	if !b.BeginMissionAdmission("agent", writer) {
		t.Fatal("writer could not reserve Mission admission")
	}
	if b.TakeControl("agent", waiter) {
		t.Fatal("waiting client took control during Mission admission")
	}
	b.EndMissionAdmission("agent", writer)

	_ = waiterClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var message map[string]string
	if err := waiterClient.ReadJSON(&message); err != nil {
		t.Fatalf("read Mission admission release notification: %v", err)
	}
	if message["type"] != "lease" || message["role"] != "VIEW_ONLY" ||
		message["code"] != terminalMissionAdmissionReleasedCode {
		t.Fatalf("unexpected Mission admission release notification: %+v", message)
	}

	// A waiter can become broker writer while admission-release notifications
	// are draining. The release notice must not grant CONTROL before the host
	// promotion hook confirms its attached-stream lease.
	b.mu.Lock()
	state := b.agents["agent"]
	state.writerConn = waiter
	state.lease = "CONTROL"
	currentWriter := state.connections[waiter]
	b.mu.Unlock()
	b.notifyMissionAdmissionReleased("agent", []TerminalObserver{currentWriter})
	_ = waiterClient.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	if err := waiterClient.ReadJSON(&message); err == nil {
		t.Fatalf("release notification announced an unconfirmed host lease: %+v", message)
	}
	_ = waiterClient.SetReadDeadline(time.Time{})
}

func TestBrokerMissionAdmissionCanResumeCancelAndPublishOutcomeAfterReconnect(t *testing.T) {
	connected := make(chan *websocket.Conn, 2)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		host := <-connected
		t.Cleanup(func() {
			_ = client.Close()
			_ = host.Close()
		})
		return client, host
	}

	_, owner := connect()
	reconnectedClient, reconnected := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	if role := b.Attach("agent", owner, true, &sync.Mutex{}); role != "CONTROL" {
		t.Fatalf("initial owner role=%s, want CONTROL", role)
	}
	if !b.BeginMissionAdmission("agent", owner) {
		t.Fatal("owner could not reserve Mission admission")
	}
	generation := b.MissionAdmissionGeneration("agent", owner)
	if generation == 0 {
		t.Fatal("Mission admission did not receive a generation")
	}
	if !b.SetMissionAdmissionCancel("agent", generation, "session-owner", func(restorePrompt bool) bool {
		return restorePrompt
	}) {
		t.Fatal("Mission admission cancellation hook was not registered")
	}
	if !b.PublishMissionAdmissionStatus("agent", generation, TerminalMessage{
		Type: "promotion", Role: "STARTING", ID: "mission-reconnect", Prompt: "run mission check",
	}) {
		t.Fatal("Mission admission status was not published")
	}
	if role := b.Attach("agent", reconnected, true, &sync.Mutex{}); role != "VIEW_ONLY" {
		t.Fatalf("reconnected terminal role=%s, want VIEW_ONLY during admission", role)
	}
	if !b.WriteCurrentMissionAdmissionStatus("agent", reconnected) {
		t.Fatal("reconnected terminal did not receive the active admission snapshot")
	}

	reconnectedClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var starting TerminalMessage
	if err := reconnectedClient.ReadJSON(&starting); err != nil {
		t.Fatalf("read resumed admission status: %v", err)
	}
	if starting.Type != "promotion" || starting.Role != "STARTING" || starting.ID != "mission-reconnect" {
		t.Fatalf("resumed status=%+v, want active Mission snapshot", starting)
	}
	if code := b.RequestMissionAdmissionCancel("agent", "different-session", nil); code != "MISSION_ADMISSION_NOT_OWNER" {
		t.Fatalf("different session cancel code=%q, want MISSION_ADMISSION_NOT_OWNER", code)
	}
	if code := b.RequestMissionAdmissionCancel("agent", "session-rotated", func(owner, requester string) bool {
		return owner == "session-owner" && requester == "session-rotated"
	}); code != "" {
		t.Fatalf("rotated owner cancellation code=%q, want success", code)
	}
	if code := b.RequestMissionAdmissionCancel("agent", "session-owner", nil); code != "" {
		t.Fatalf("owner cancellation code=%q, want success", code)
	}
	var cancelPending TerminalMessage
	if err := reconnectedClient.ReadJSON(&cancelPending); err != nil {
		t.Fatalf("read cancellation status: %v", err)
	}
	if cancelPending.Role != "STARTING" || cancelPending.Code != terminalPromotionCancelRequestedCode {
		t.Fatalf("cancel status=%+v, want explicit cancellation pending", cancelPending)
	}

	b.EndMissionAdmission("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", generation, TerminalMessage{
		Type: "promotion", Role: terminalPromotionCanceledRole, Code: terminalPromotionCanceledCode,
		ID: "mission-reconnect", Prompt: "run mission check",
	}) {
		t.Fatal("Mission outcome was not published to the reconnected terminal")
	}
	var outcome TerminalMessage
	for {
		if err := reconnectedClient.ReadJSON(&outcome); err != nil {
			t.Fatalf("read Mission outcome: %v", err)
		}
		if outcome.Type == "promotion" && outcome.Role == terminalPromotionCanceledRole {
			break
		}
	}
	if outcome.Role != terminalPromotionCanceledRole || outcome.ID != "mission-reconnect" || outcome.Prompt != "run mission check" {
		t.Fatalf("outcome=%+v, want restored canceled Mission", outcome)
	}
}

func TestBrokerPromotesWriterBeforeNotifyingOtherMissionWaiters(t *testing.T) {
	connected := make(chan *websocket.Conn, 3)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		host := <-connected
		t.Cleanup(func() {
			_ = client.Close()
			_ = host.Close()
		})
		return client, host
	}
	_, writer := connect()
	promotedClient, promoted := connect()
	delayedClient, delayed := connect()
	writerMu := &sync.Mutex{}
	promotedMu := &sync.Mutex{}
	delayedMu := &sync.Mutex{}
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.Attach("agent", writer, true, writerMu)
	b.Attach("agent", promoted, true, promotedMu)
	b.Attach("agent", delayed, true, delayedMu)
	if !b.SetPromotionHook("agent", promoted, func() error { return nil }) {
		t.Fatal("could not bind the promoted host lease")
	}
	if !b.BeginMissionAdmission("agent", writer) {
		t.Fatal("writer could not reserve Mission admission")
	}
	if b.TakeControl("agent", promoted) || b.TakeControl("agent", delayed) {
		t.Fatal("a waiting client took control before admission ended")
	}
	b.mu.Lock()
	state := b.agents["agent"]
	promotedObserver := state.missionWaiters[promoted]
	promotedObserver.created = time.Now().Add(-time.Second)
	state.missionWaiters[promoted] = promotedObserver
	b.mu.Unlock()
	b.ReleaseControl("agent", writer)

	// Holding this observer's socket lock simulates a stalled browser writer.
	// It must not postpone the selected writer's CONTROL notification.
	delayedMu.Lock()
	done := make(chan struct{})
	go func() {
		b.EndMissionAdmission("agent", writer)
		close(done)
	}()
	_ = promotedClient.SetReadDeadline(time.Now().Add(2 * time.Second))
	var promotion map[string]string
	if err := promotedClient.ReadJSON(&promotion); err != nil || promotion["role"] != "CONTROL" {
		delayedMu.Unlock()
		<-done
		t.Fatalf("promoted writer was delayed by another waiter: %+v, %v", promotion, err)
	}
	delayedMu.Unlock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Mission admission notifications did not finish after the waiter unlocked")
	}
	_ = delayedClient.SetReadDeadline(time.Now().Add(2 * time.Second))
	var released map[string]string
	if err := delayedClient.ReadJSON(&released); err != nil || released["code"] != terminalMissionAdmissionReleasedCode {
		t.Fatalf("other waiter missed the release notification: %+v, %v", released, err)
	}
}

func TestBrokerMissionDisconnectTransfersControlOnlyAfterAdmissionEnds(t *testing.T) {
	connected := make(chan *websocket.Conn, 3)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		host := <-connected
		t.Cleanup(func() {
			_ = client.Close()
			_ = host.Close()
		})
		return client, host
	}
	_, desktop := connect()
	_, phone := connect()
	phoneClient, waiting := connect()

	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	if role := b.Attach("agent", desktop, true, &sync.Mutex{}); role != "CONTROL" {
		t.Fatalf("desktop role=%s", role)
	}
	if role := b.Attach("agent", phone, true, &sync.Mutex{}); role != "VIEW_ONLY" {
		t.Fatalf("phone role=%s", role)
	}
	if !b.TakeControl("agent", phone) {
		t.Fatal("phone could not take control")
	}
	if !b.BeginMissionAdmission("agent", phone) {
		t.Fatal("phone could not reserve its Mission admission")
	}
	b.ReleaseControl("agent", phone)
	if role := b.Attach("agent", waiting, true, &sync.Mutex{}); role != "VIEW_ONLY" {
		t.Fatalf("waiting client bypassed Mission reservation: role=%s", role)
	}
	if b.TakeControl("agent", waiting) {
		t.Fatal("waiting client took control before admission ended")
	}
	if b.Writer("agent") != nil {
		t.Fatal("released writer unexpectedly retained control")
	}

	b.Detach("agent", phone)
	if !b.MissionAdmissionInProgress("agent") {
		t.Fatal("detach cleared the active Mission reservation")
	}
	if b.Writer("agent") != nil {
		t.Fatal("detach transferred control before admission ended")
	}
	var hostLeaseAcquired atomic.Int32
	if !b.SetPromotionHook("agent", waiting, func() error {
		hostLeaseAcquired.Add(1)
		return nil
	}) {
		t.Fatal("waiting client could not register its host lease")
	}
	b.EndMissionAdmission("agent", phone)

	_ = phoneClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var message map[string]string
	if err := phoneClient.ReadJSON(&message); err != nil {
		t.Fatalf("read promoted lease: %v", err)
	}
	if message["type"] != "lease" || message["role"] != "CONTROL" {
		t.Fatalf("unexpected promoted lease: %+v", message)
	}
	if b.Writer("agent") != waiting || hostLeaseAcquired.Load() != 1 {
		t.Fatalf("control was not transferred with one host lease: writer=%p hook=%d", b.Writer("agent"), hostLeaseAcquired.Load())
	}
}

func TestBrokerHostLeaseFailureNeverGrantsBrowserControl(t *testing.T) {
	for _, operation := range []string{"disconnect", "release"} {
		t.Run(operation, func(t *testing.T) {
			connected := make(chan *websocket.Conn, 2)
			upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err == nil {
					connected <- conn
				}
			}))
			defer server.Close()
			url := "ws" + strings.TrimPrefix(server.URL, "http")
			connect := func() (*websocket.Conn, *websocket.Conn) {
				t.Helper()
				client, _, err := websocket.DefaultDialer.Dial(url, nil)
				if err != nil {
					t.Fatal(err)
				}
				host := <-connected
				t.Cleanup(func() {
					_ = client.Close()
					_ = host.Close()
				})
				return client, host
			}
			clientA, hostA := connect()
			_, hostB := connect()
			broker := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
			broker.Attach("agent", hostA, true, &sync.Mutex{})
			broker.Attach("agent", hostB, true, &sync.Mutex{})
			if !broker.SetPromotionHook("agent", hostA, func() error {
				return errors.New("simulated host lease write error")
			}) {
				t.Fatal("missing promotion hook")
			}
			if !broker.TakeControl("agent", hostB) {
				t.Fatal("second client could not take control")
			}
			_ = clientA.SetReadDeadline(time.Now().Add(3 * time.Second))
			var msg map[string]string
			if err := clientA.ReadJSON(&msg); err != nil || msg["role"] != "VIEW_ONLY" {
				t.Fatalf("initial demotion = %+v, %v", msg, err)
			}
			if operation == "disconnect" {
				broker.Detach("agent", hostB)
			} else {
				broker.ReleaseControl("agent", hostB)
			}
			if err := clientA.ReadJSON(&msg); err != nil || msg["role"] != "VIEW_ONLY" {
				t.Fatalf("host acquisition failure must not announce CONTROL: %+v, %v", msg, err)
			}
			if err := clientA.ReadJSON(&msg); err != nil || msg["type"] != "error" {
				t.Fatalf("host acquisition failure must be reported: %+v, %v", msg, err)
			}
			if msg["code"] != "HOST_LEASE_TRANSFER_FAILED" {
				t.Fatalf("host acquisition error code=%q, want recoverable lease failure", msg["code"])
			}
			if got := broker.Writer("agent"); got != nil {
				t.Fatalf("broker granted a writer without SessionHost authority: %v", got)
			}
			broker.Detach("agent", hostA)
			broker.Detach("agent", hostB)
		})
	}
}

func TestBrokerTakeControlRejectsUnattachedBrowser(t *testing.T) {
	foreign := &websocket.Conn{}
	broker := &AgentTerminalBroker{agents: map[string]*agentTerminalState{
		"agent": {connections: make(map[*websocket.Conn]TerminalObserver)},
	}}
	if broker.TakeControl("agent", foreign) {
		t.Fatal("unattached WebSocket must not be allowed to take the writer lease")
	}
	if broker.Writer("agent") != nil {
		t.Fatal("unattached connection was recorded as authoritative writer")
	}
}

func TestBrokerFailWriterAcquireDoesNotRevokeAnotherWriter(t *testing.T) {
	first := &websocket.Conn{}
	second := &websocket.Conn{}
	broker := &AgentTerminalBroker{agents: map[string]*agentTerminalState{
		"agent": {
			connections: map[*websocket.Conn]TerminalObserver{
				first:  {conn: first},
				second: {conn: second},
			},
			writerConn: second,
		},
	}}
	broker.FailWriterAcquire("agent", first)
	if broker.Writer("agent") != second {
		t.Fatal("failed old acquisition must not revoke the current writer")
	}
	broker.FailWriterAcquire("agent", second)
	if broker.Writer("agent") != nil {
		t.Fatal("failed active acquisition must clear the unconfirmed writer")
	}
}

func TestBrokerRetainsMissionOutcomeAcrossFullDisconnectAndReplaysOnReconnect(t *testing.T) {
	connected := make(chan *websocket.Conn, 4)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		serverConn := <-connected
		t.Cleanup(func() { _ = serverConn.Close() })
		return client, serverConn
	}

	_, owner := connect()
	reconnectedClient, reconnected := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	if role := b.Attach("agent", owner, true, &sync.Mutex{}); role != "CONTROL" {
		t.Fatalf("owner role=%s, want CONTROL", role)
	}
	b.SetRuntimeID("agent", "rt-1")
	if !b.BeginMissionAdmission("agent", owner) {
		t.Fatal("owner could not reserve Mission admission")
	}
	generation := b.MissionAdmissionGeneration("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", generation, TerminalMessage{
		Type: "promotion", Role: "STARTING", ID: "mission-offline", Prompt: "run mission offline",
	}) {
		t.Fatal("STARTING status was not published")
	}
	b.Detach("agent", owner)
	b.EndMissionAdmission("agent", owner)

	if !b.PublishMissionAdmissionStatus("agent", generation, TerminalMessage{
		Type: "promotion", Role: "PROMOTED", ID: "mission-offline", Data: "Mission started",
	}) {
		t.Fatal("terminal outcome was dropped when no clients were connected")
	}
	if role := b.Attach("agent", reconnected, true, &sync.Mutex{}); role != "CONTROL" {
		t.Fatalf("reconnected role=%s, want CONTROL", role)
	}
	b.SetRuntimeID("agent", "rt-1")
	if !b.WriteCurrentMissionAdmissionStatus("agent", reconnected) {
		t.Fatal("reconnected terminal did not receive retained Mission outcome")
	}
	_ = reconnectedClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var outcome TerminalMessage
	if err := reconnectedClient.ReadJSON(&outcome); err != nil {
		t.Fatalf("read retained outcome: %v", err)
	}
	if outcome.Role != "PROMOTED" || outcome.ID != "mission-offline" || outcome.AdmissionID == "" {
		t.Fatalf("outcome=%+v, want PROMOTED with AdmissionID", outcome)
	}

	if !b.BeginMissionAdmission("agent", reconnected) {
		t.Fatal("next admission could not start")
	}
	if nextGen := b.MissionAdmissionGeneration("agent", reconnected); nextGen <= generation {
		t.Fatalf("nextGen=%d, want > %d (monotonic across reconnect)", nextGen, generation)
	}
}

func TestBrokerClearsAndExpiresRetainedMissionOutcome(t *testing.T) {
	connected := make(chan *websocket.Conn, 6)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		serverConn := <-connected
		t.Cleanup(func() { _ = serverConn.Close() })
		return client, serverConn
	}

	now := time.Unix(1_700_000_000, 0)
	b := &AgentTerminalBroker{
		agents:            make(map[string]*agentTerminalState),
		missionOutcomeTTL: 2 * time.Minute,
		now:               func() time.Time { return now },
	}
	_, owner := connect()
	ownerClient2, peer := connect()
	_ = ownerClient2
	b.Attach("agent", owner, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-1")
	if !b.BeginMissionAdmission("agent", owner) {
		t.Fatal("could not begin admission")
	}
	gen := b.MissionAdmissionGeneration("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", gen, TerminalMessage{
		Type: "promotion", Role: "STARTING", Code: terminalPromotionCancelRequestedCode, ID: "m1",
	}) {
		t.Fatal("cancel requested publish failed")
	}
	// A progress tick with empty code must not downgrade CANCEL_REQUESTED.
	if !b.PublishMissionAdmissionStatus("agent", gen, TerminalMessage{
		Type: "promotion", Role: "STARTING", Code: "", ID: "m1",
	}) {
		t.Fatal("progress tick publish failed")
	}
	b.mu.RLock()
	stillCancelRequested := b.agents["agent"].missionStatus.Code == terminalPromotionCancelRequestedCode
	b.mu.RUnlock()
	if !stillCancelRequested {
		t.Fatal("progress tick overwrote CANCEL_REQUESTED")
	}

	b.EndMissionAdmission("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", gen, TerminalMessage{
		Type: "promotion", Role: terminalPromotionCanceledRole, Code: terminalPromotionCanceledCode,
		ID: "m1", Prompt: "old prompt",
	}) {
		t.Fatal("canceled outcome publish failed")
	}
	b.NotifyRuntimeChanged("agent", "rt-1", "rt-2", "test", "default", "fresh")
	b.Attach("agent", peer, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-2")
	if b.WriteCurrentMissionAdmissionStatus("agent", peer) {
		t.Fatal("runtime change did not clear old Mission outcome")
	}

	// Verify TTL expiration on the same runtime.
	if !b.BeginMissionAdmission("agent", owner) {
		t.Fatal("could not begin second admission")
	}
	gen2 := b.MissionAdmissionGeneration("agent", owner)
	b.EndMissionAdmission("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", gen2, TerminalMessage{
		Type: "promotion", Role: terminalPromotionCanceledRole, Code: terminalPromotionCanceledCode,
		ID: "m2", Prompt: "expiring prompt",
	}) {
		t.Fatal("second canceled outcome publish failed")
	}
	now = now.Add(3 * time.Minute)
	_, late := connect()
	b.Attach("agent", late, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-2")
	if b.WriteCurrentMissionAdmissionStatus("agent", late) {
		t.Fatal("expired Mission outcome was still replayed")
	}
}

func TestBrokerAdmissionIDIsUniqueAcrossBrokerRestarts(t *testing.T) {
	connected := make(chan *websocket.Conn, 4)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		serverConn := <-connected
		t.Cleanup(func() { _ = serverConn.Close() })
		return client, serverConn
	}

	publishOne := func() string {
		client, conn := connect()
		b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
		b.Attach("agent", conn, true, &sync.Mutex{})
		b.SetRuntimeID("agent", "rt-1")
		if !b.BeginMissionAdmission("agent", conn) {
			t.Fatal("could not begin admission")
		}
		gen := b.MissionAdmissionGeneration("agent", conn)
		b.EndMissionAdmission("agent", conn)
		if !b.PublishMissionAdmissionStatus("agent", gen, TerminalMessage{
			Type: "promotion", Role: "PROMOTED", ID: "m-restart",
		}) {
			t.Fatal("could not publish PROMOTED outcome")
		}
		_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
		var msg TerminalMessage
		if err := client.ReadJSON(&msg); err != nil {
			t.Fatalf("read promoted outcome: %v", err)
		}
		if msg.AdmissionID == "" {
			t.Fatal("missing AdmissionID")
		}
		return msg.AdmissionID
	}

	first := publishOne()
	second := publishOne()
	if first == second {
		t.Fatalf("AdmissionID collided across fresh broker instances: %q", first)
	}
}

func TestBrokerDeliversMissionOutcomeAfterRuntimeChangeDuringAdmission(t *testing.T) {
	connected := make(chan *websocket.Conn, 4)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		serverConn := <-connected
		t.Cleanup(func() { _ = serverConn.Close() })
		return client, serverConn
	}

	client, owner := connect()
	lateClient, lateConn := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.Attach("agent", owner, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-1")
	if !b.BeginMissionAdmission("agent", owner) {
		t.Fatal("could not begin admission")
	}
	gen := b.MissionAdmissionGeneration("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", gen, TerminalMessage{
		Type: "promotion", Role: "STARTING", ID: "m-handoff", Prompt: "run handoff mission",
	}) {
		t.Fatal("could not publish STARTING")
	}
	b.NotifyRuntimeChanged("agent", "rt-1", "rt-2", "test", "default", "resume")
	b.EndMissionAdmission("agent", owner)
	if !b.PublishMissionAdmissionStatus("agent", gen, TerminalMessage{
		Type: "promotion", Role: "PROMOTED", ID: "m-handoff", Data: "Mission started",
	}) {
		t.Fatal("could not publish PROMOTED after runtime change")
	}

	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	var got TerminalMessage
	for {
		if err := client.ReadJSON(&got); err != nil {
			t.Fatalf("client did not receive PROMOTED after runtime change: %v", err)
		}
		if got.Type == "promotion" && got.Role == "PROMOTED" {
			break
		}
	}
	if got.ID != "m-handoff" || got.AdmissionID == "" {
		t.Fatalf("unexpected promoted frame: %+v", got)
	}

	b.Attach("agent", lateConn, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-2")
	if !b.WriteCurrentMissionAdmissionStatus("agent", lateConn) {
		t.Fatal("reconnected client on rt-2 did not receive PROMOTED outcome")
	}
	_ = lateClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var replayed TerminalMessage
	if err := lateClient.ReadJSON(&replayed); err != nil {
		t.Fatalf("read replayed PROMOTED on rt-2: %v", err)
	}
	if replayed.Role != "PROMOTED" || replayed.AdmissionID != got.AdmissionID {
		t.Fatalf("replayed=%+v, want PROMOTED %q", replayed, got.AdmissionID)
	}
}

func TestBrokerEndMissionAdmissionWithOutcomeIsAtomicUnderZeroConnectionsAndRuntimeChange(t *testing.T) {
	connected := make(chan *websocket.Conn, 4)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			connected <- conn
		}
	}))
	defer server.Close()
	connect := func() (*websocket.Conn, *websocket.Conn) {
		t.Helper()
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		serverConn := <-connected
		t.Cleanup(func() { _ = serverConn.Close() })
		return client, serverConn
	}

	_, owner := connect()
	lateClient, late := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.Attach("agent", owner, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-1")
	if !b.BeginMissionAdmission("agent", owner) {
		t.Fatal("could not begin admission")
	}
	gen := b.MissionAdmissionGeneration("agent", owner)
	b.Detach("agent", owner)
	if !b.EndMissionAdmissionWithOutcome("agent", owner, gen, TerminalMessage{
		Type: "promotion", Role: "PROMOTED", ID: "m-atomic", Data: "ok",
	}) {
		t.Fatal("atomic EndMissionAdmissionWithOutcome failed with zero connections")
	}
	// Duplicate terminal outcome for the same generation must be rejected.
	if b.EndMissionAdmissionWithOutcome("agent", owner, gen, TerminalMessage{
		Type: "promotion", Role: "BLOCKED", ID: "m-atomic",
	}) {
		t.Fatal("duplicate terminal outcome was accepted")
	}
	b.Attach("agent", late, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-1")
	if !b.WriteCurrentMissionAdmissionStatus("agent", late) {
		t.Fatal("late client did not receive atomically retained outcome")
	}
	_ = lateClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var msg TerminalMessage
	if err := lateClient.ReadJSON(&msg); err != nil {
		t.Fatalf("read retained atomic outcome: %v", err)
	}
	if msg.Role != "PROMOTED" || msg.ID != "m-atomic" || msg.AdmissionID == "" {
		t.Fatalf("unexpected outcome: %+v", msg)
	}

	// Verify NotifyRuntimeChanged keeps state.runtimeID and missionMeta.runtimeID
	// synchronized across runtimeChangeMu and clears stale zero-connection
	// outcomes recorded before the second lock completes.
	b.SetRuntimeID("agent", "rt-2")
	if !b.BeginMissionAdmission("agent", late) {
		t.Fatal("could not start second admission")
	}
	gen2 := b.MissionAdmissionGeneration("agent", late)
	b.mu.RLock()
	state := b.agents["agent"]
	b.mu.RUnlock()

	reached1 := make(chan struct{})
	b.mu.Lock()
	b.onBeforeRuntimeChangeLock = func() {
		select {
		case <-reached1:
		default:
			close(reached1)
		}
	}
	b.mu.Unlock()
	state.runtimeChangeMu.Lock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.NotifyRuntimeChanged("agent", "rt-2", "rt-3", "test", "default", "resume")
	}()
	// Wait deterministically until NotifyRuntimeChanged has exited the first lock
	// and is about to acquire runtimeChangeMu.
	<-reached1
	b.mu.RLock()
	metaRuntime := b.missionMeta["agent"].runtimeID
	stateRuntime := state.runtimeID
	b.mu.RUnlock()
	if metaRuntime != "rt-2" || stateRuntime != "rt-2" {
		state.runtimeChangeMu.Unlock()
		<-done
		t.Fatalf("runtime drifted while runtimeChangeMu held: meta=%q state=%q", metaRuntime, stateRuntime)
	}
	// Release runtimeChangeMu and confirm both advance together to rt-3.
	state.runtimeChangeMu.Unlock()
	<-done
	b.mu.RLock()
	finalMetaRuntime := b.missionMeta["agent"].runtimeID
	finalStateRuntime := state.runtimeID
	b.mu.RUnlock()
	if finalMetaRuntime != "rt-3" || finalStateRuntime != "rt-3" {
		t.Fatalf("after runtime change meta=%q state=%q, want both rt-3", finalMetaRuntime, finalStateRuntime)
	}

	// Zero-connection outcome recorded while NotifyRuntimeChanged waits on
	// runtimeChangeMu must be cleared when NotifyRuntimeChanged enters its
	// serialized section so an rt-4 client never replays an rt-3 outcome.
	reached2 := make(chan struct{})
	b.mu.Lock()
	b.onBeforeRuntimeChangeLock = func() {
		select {
		case <-reached2:
		default:
			close(reached2)
		}
	}
	b.mu.Unlock()
	state.runtimeChangeMu.Lock()
	done2 := make(chan struct{})
	go func() {
		defer close(done2)
		b.NotifyRuntimeChanged("agent", "rt-3", "rt-4", "test", "default", "resume")
	}()
	<-reached2
	b.Detach("agent", late)
	if !b.EndMissionAdmissionWithOutcome("agent", late, gen2, TerminalMessage{
		Type: "promotion", Role: "PROMOTED", ID: "m-stale-rt3", Data: "stale",
	}) {
		state.runtimeChangeMu.Unlock()
		<-done2
		t.Fatal("zero-connection EndMissionAdmissionWithOutcome failed while runtimeChangeMu held")
	}
	state.runtimeChangeMu.Unlock()
	<-done2
	b.mu.Lock()
	b.onBeforeRuntimeChangeLock = nil
	b.mu.Unlock()
	b.mu.RLock()
	_, hasOutcome := b.missionOutcomes["agent"]
	_, hasMeta := b.missionMeta["agent"]
	b.mu.RUnlock()
	if hasOutcome || hasMeta {
		t.Fatalf("stale rt-3 admission state survived NotifyRuntimeChanged: hasOutcome=%v hasMeta=%v", hasOutcome, hasMeta)
	}
	_, reattach := connect()
	b.Attach("agent", reattach, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-4")
	if b.WriteCurrentMissionAdmissionStatus("agent", reattach) {
		t.Fatal("late rt-4 client received stale rt-3 outcome")
	}
}

func TestBrokerNotifyRuntimeChangedRetriesWhenAgentStateRecreated(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	connected := make(chan *websocket.Conn, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		connected <- conn
	}))
	t.Cleanup(srv.Close)
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	connect := func() (*websocket.Conn, *websocket.Conn) {
		client, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		serverConn := <-connected
		t.Cleanup(func() { _ = serverConn.Close() })
		return client, serverConn
	}

	_, oldConn := connect()
	newClient, newConn := connect()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.Attach("agent", oldConn, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-old")
	b.mu.RLock()
	oldState := b.agents["agent"]
	b.mu.RUnlock()

	reached := make(chan struct{})
	b.onBeforeRuntimeChangeLock = func() {
		select {
		case <-reached:
		default:
			close(reached)
		}
	}
	oldState.runtimeChangeMu.Lock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.NotifyRuntimeChanged("agent", "rt-old", "rt-new", "test", "default", "resume")
	}()
	<-reached

	// Simulate the agent state being removed and recreated while NotifyRuntimeChanged
	// is waiting on the old state's runtimeChangeMu.
	b.Detach("agent", oldConn)
	b.Attach("agent", newConn, true, &sync.Mutex{})
	b.SetRuntimeID("agent", "rt-old")
	b.mu.Lock()
	b.onBeforeRuntimeChangeLock = nil
	b.mu.Unlock()
	oldState.runtimeChangeMu.Unlock()
	<-done

	b.mu.RLock()
	gotRuntime := b.agents["agent"].runtimeID
	b.mu.RUnlock()
	if gotRuntime != "rt-new" {
		t.Fatalf("recreated agent state runtimeID=%q, want rt-new", gotRuntime)
	}
	_ = newClient.SetReadDeadline(time.Now().Add(3 * time.Second))
	var msg TerminalMessage
	if err := newClient.ReadJSON(&msg); err != nil {
		t.Fatalf("recreated observer did not receive runtime_changed: %v", err)
	}
	if msg.Type != "runtime_changed" {
		t.Fatalf("msg.Type=%q, want runtime_changed", msg.Type)
	}
}
