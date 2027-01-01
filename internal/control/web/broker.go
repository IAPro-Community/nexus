package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/gorilla/websocket"
)

const (
	terminalMissionAdmissionReleasedCode = "MISSION_ADMISSION_RELEASED"
	defaultMissionOutcomeTTL             = 5 * time.Minute
)

type missionAdmissionMeta struct {
	generation uint64
	runtimeID  string
}

type retainedMissionOutcome struct {
	runtimeID  string
	generation uint64
	message    TerminalMessage
	expiresAt  time.Time
}

// AgentTerminalBroker manages per-agent WebSocket connections and handles
// runtime generation switches without remounting the browser xterm (Gate 4).
//
// Browser identity is AgentID. The broker observes the current
// RuntimeGeneration and reconnects the IPC transport underneath when the
// generation changes, emitting runtime_changed / agent_state /
// continuity_state frames to all observers.
type AgentTerminalBroker struct {
	mu                        sync.RWMutex
	agents                    map[string]*agentTerminalState // agentID → state
	blockedMissionPrompt      map[string]missionPromptBlock
	nextMissionGen            uint64
	bootID                    string
	missionMeta               map[string]missionAdmissionMeta
	missionOutcomes           map[string]retainedMissionOutcome
	missionOutcomeTTL         time.Duration
	now                       func() time.Time
	onBeforeRuntimeChangeLock func()
}

func (b *AgentTerminalBroker) ensureBootIDLocked() string {
	if b.bootID != "" {
		return b.bootID
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err == nil {
		b.bootID = hex.EncodeToString(raw[:])
	} else {
		b.bootID = fmt.Sprintf("%x", b.currentTime().UnixNano())
	}
	return b.bootID
}

func (b *AgentTerminalBroker) outcomeTTL() time.Duration {
	if b.missionOutcomeTTL > 0 {
		return b.missionOutcomeTTL
	}
	return defaultMissionOutcomeTTL
}

func (b *AgentTerminalBroker) currentTime() time.Time {
	if b.now != nil {
		return b.now()
	}
	return time.Now()
}

// SetRuntimeID associates the attached runtime generation with the agent state.
func (b *AgentTerminalBroker) SetRuntimeID(agentID, runtimeID string) {
	if agentID == "" || runtimeID == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if state := b.agents[agentID]; state != nil {
		state.runtimeID = runtimeID
	}
}

type missionPromptBlock struct {
	runtimeID string
	code      string
}

const (
	missionPromptBlockTooLarge     = "MISSION_PROMPT_TOO_LARGE"
	missionPromptBlockClearUnknown = "MISSION_ADMISSION_UNKNOWN"
)

type agentTerminalState struct {
	runtimeChangeMu   sync.Mutex
	agentID           string
	runtimeID         string // current IPC target
	connections       map[*websocket.Conn]TerminalObserver
	writerConn        *websocket.Conn // single CONTROL writer
	missionConn       *websocket.Conn // terminal whose prompt is being admitted as a Mission
	missionSessionID  string
	missionCancel     func(bool) bool
	missionStatus     *TerminalMessage
	missionGeneration uint64
	missionWaiters    map[*websocket.Conn]TerminalObserver
	lease             string        // "CONTROL" | "VIEW_ONLY"
	runtimeChanged    chan struct{} // closed + recreated on generation switch
}

// TerminalObserver represents one browser tab connected to an agent's terminal.
type TerminalObserver struct {
	conn    *websocket.Conn
	role    string // "CONTROL" | "VIEW_ONLY"
	created time.Time
	writeMu *sync.Mutex
	passive bool   // never promoted: it writes only after an explicit request
	viewer  bool   // asks for the keyboard by typing, when it is free
	session string // authenticated session, which identifies the device
	// sameDevice compares sessions, which rotate while a socket stays open.
	sameDevice func(string, string) bool
	onPromote  func() error // bind the SessionHost lease before notifying the browser
}

func writeTerminal(conn *websocket.Conn, mu *sync.Mutex, payload []byte) {
	if conn == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_ = conn.WriteMessage(websocket.TextMessage, payload)
}

// writeLeaseStatusIfCurrent serializes the role check and websocket frame with
// every other writer for that connection. A stale role frame is either
// suppressed or ordered before the later role transition's frame.
func (b *AgentTerminalBroker) writeLeaseStatusIfCurrent(
	agentID string,
	conn *websocket.Conn,
	expectedWriter bool,
	messages ...any,
) bool {
	if conn == nil {
		return false
	}
	b.mu.RLock()
	state := b.agents[agentID]
	observer, attached := TerminalObserver{}, false
	if state != nil {
		observer, attached = state.connections[conn]
	}
	b.mu.RUnlock()
	if !attached || observer.writeMu == nil {
		return false
	}

	observer.writeMu.Lock()
	defer observer.writeMu.Unlock()
	b.mu.RLock()
	state = b.agents[agentID]
	_, attached = TerminalObserver{}, false
	if state != nil {
		_, attached = state.connections[conn]
	}
	isWriter := attached && state.writerConn == conn
	b.mu.RUnlock()
	if !attached || isWriter != expectedWriter {
		return false
	}
	for _, message := range messages {
		payload, err := json.Marshal(message)
		if err != nil {
			continue
		}
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_ = conn.WriteMessage(websocket.TextMessage, payload)
	}
	return true
}

func missionAdmissionReleasedMessage(role string) []byte {
	payload, _ := json.Marshal(map[string]string{
		"type": "lease", "role": role, "code": terminalMissionAdmissionReleasedCode,
	})
	return payload
}

func collectMissionAdmissionWaiters(state *agentTerminalState) []TerminalObserver {
	var waiters []TerminalObserver
	for candidate, observer := range state.missionWaiters {
		delete(state.missionWaiters, candidate)
		if candidate == state.writerConn {
			continue
		}
		if _, attached := state.connections[candidate]; attached {
			waiters = append(waiters, observer)
		}
	}
	return waiters
}

func (b *AgentTerminalBroker) notifyMissionAdmissionReleased(agentID string, waiters []TerminalObserver) {
	if len(waiters) == 0 {
		return
	}
	for _, waiter := range waiters {
		if waiter.conn == nil {
			continue
		}
		// Serialize the current-role check with every other frame for this
		// observer. If a waiter takes control while admission is ending, this
		// notice must not arrive after its CONTROL frame and demote the UI.
		waiter.writeMu.Lock()
		b.mu.RLock()
		isWriter := b.agents[agentID] != nil && b.agents[agentID].writerConn == waiter.conn
		b.mu.RUnlock()
		if isWriter {
			// The host-promotion hook sends CONTROL after SessionHost confirms its
			// lease. This status notification must not grant it early.
			waiter.writeMu.Unlock()
			continue
		}
		payload := missionAdmissionReleasedMessage("VIEW_ONLY")
		_ = waiter.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_ = waiter.conn.WriteMessage(websocket.TextMessage, payload)
		waiter.writeMu.Unlock()
	}
}

var defaultBroker = &AgentTerminalBroker{
	agents: make(map[string]*agentTerminalState),
}

// DefaultBroker returns the global terminal broker singleton.
func DefaultBroker() *AgentTerminalBroker {
	return defaultBroker
}

// Attach registers a new WebSocket connection for the given agent. If the
// agent already has a runtime, it receives bounded history replay. Returns
// the assigned lease role. writeMu must be the sole writer mutex for conn.
func (b *AgentTerminalBroker) Attach(agentID string, conn *websocket.Conn, hasRuntime bool, writeMu *sync.Mutex) string {
	return b.attach(agentID, conn, hasRuntime, false, writeMu)
}

// AttachPassive registers a connection that only watches. It never receives
// the writer lease on its own, neither now nor when the writer leaves, so a
// phone looking at a terminal cannot resize or take over the desktop one.
func (b *AgentTerminalBroker) AttachPassive(agentID string, conn *websocket.Conn, writeMu *sync.Mutex) {
	b.attach(agentID, conn, false, true, writeMu)
}

func (b *AgentTerminalBroker) attach(agentID string, conn *websocket.Conn, hasRuntime, passive bool, writeMu *sync.Mutex) string {
	b.mu.Lock()
	defer b.mu.Unlock()

	state, ok := b.agents[agentID]
	if !ok {
		state = &agentTerminalState{
			agentID:        agentID,
			connections:    make(map[*websocket.Conn]TerminalObserver),
			missionWaiters: make(map[*websocket.Conn]TerminalObserver),
			runtimeChanged: make(chan struct{}),
		}
		b.agents[agentID] = state
	}
	if state.runtimeChanged == nil {
		state.runtimeChanged = make(chan struct{})
	}

	role := "VIEW_ONLY"
	if state.writerConn == nil && state.missionConn == nil && hasRuntime {
		role = "CONTROL"
		state.writerConn = conn
	}

	state.connections[conn] = TerminalObserver{
		conn:    conn,
		role:    role,
		created: time.Now(),
		writeMu: writeMu,
		passive: passive,
	}

	return role
}

// SetSession records which signed-in device a connection belongs to, and how
// to tell whether two sessions are that same device.
func (b *AgentTerminalBroker) SetSession(
	agentID string, conn *websocket.Conn, session string, sameDevice func(string, string) bool,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if state := b.agents[agentID]; state != nil {
		if observer, attached := state.connections[conn]; attached {
			observer.session = session
			observer.sameDevice = sameDevice
			state.connections[conn] = observer
		}
	}
}

// HeldElsewhere reports whether another device holds the terminal.
func (b *AgentTerminalBroker) HeldElsewhere(agentID string, conn *websocket.Conn, sameDevice func(string, string) bool) bool {
	b.mu.Lock()
	state := b.agents[agentID]
	if state == nil || state.writerConn == nil || state.writerConn == conn {
		b.mu.Unlock()
		return false
	}
	writer, own := state.connections[state.writerConn].session, state.connections[conn].session
	b.mu.Unlock()
	return !sameDevice(writer, own)
}

// SetPromotionHook binds a fully attached host IPC stream to this WebSocket.
// A transferred broker CONTROL lease is only useful when the SessionHost also
// grants input to the promoted stream. No separate client identity is created.
func (b *AgentTerminalBroker) SetPromotionHook(agentID string, conn *websocket.Conn, hook func() error) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.agents[agentID]
	if state == nil || hook == nil {
		return false
	}
	observer, exists := state.connections[conn]
	if !exists {
		return false
	}
	observer.onPromote = hook
	state.connections[conn] = observer
	if _, waiting := state.missionWaiters[conn]; waiting {
		state.missionWaiters[conn] = observer
	}
	return true
}

func (b *AgentTerminalBroker) notifyTerminalPromotion(agentID string, observer TerminalObserver) {
	if observer.conn == nil || !b.IsWriter(agentID, observer.conn) {
		return
	}
	// A browser CONTROL notification must never follow a failed SessionHost
	// acquisition. The broker had selected the candidate, but that selection
	// alone does not grant the host stream permission to send input.
	if observer.onPromote == nil {
		// Attach is still in progress. Keep the broker reservation; the initial
		// attached-stream lease handshake will confirm it after the hook exists.
		return
	}
	if observer.onPromote() != nil {
		b.mu.Lock()
		cleared := false
		if state := b.agents[agentID]; state != nil && state.writerConn == observer.conn {
			state.writerConn = nil
			state.lease = "VIEW_ONLY"
			cleared = true
		}
		b.mu.Unlock()
		if !cleared {
			return // another takeover superseded the failed promotion
		}
		b.writeLeaseStatusIfCurrent(agentID, observer.conn, false,
			map[string]string{"type": "lease", "role": "VIEW_ONLY"},
			map[string]string{
				"type": "error", "code": "HOST_LEASE_TRANSFER_FAILED",
				"data": "Terminal host lease transfer could not be confirmed; retry acquiring control.",
			},
		)
		b.announceFreeKeyboard(agentID)
		return
	}
	b.writeLeaseStatusIfCurrent(agentID, observer.conn, true,
		map[string]string{"type": "lease", "role": "CONTROL"},
	)
}

// Detach removes a WebSocket connection and transfers writer lease if needed.
func (b *AgentTerminalBroker) Detach(agentID string, conn *websocket.Conn) {
	b.mu.Lock()

	state, ok := b.agents[agentID]
	if !ok {
		b.mu.Unlock()
		return
	}

	leaving := state.connections[conn]
	delete(state.connections, conn)
	delete(state.missionWaiters, conn)
	// Keep the admission reservation until EndMissionAdmission runs. The
	// detached writer may have released control before disconnecting; clearing
	// missionConn here would strand waiting peers with no writer and allow a
	// later client to bypass the still-running admission.

	var candidates []TerminalObserver
	held := state.writerConn == conn
	if held {
		state.writerConn = nil
		if state.missionConn != conn {
			for _, obs := range state.connections {
				if !obs.passive {
					candidates = append(candidates, obs)
				}
			}
		}
	}
	b.mu.Unlock()

	// A dropped network or a reload is not a hand over: only another tab of the
	// same device inherits the lease. Anyone else asks for it. The comparison
	// takes the authentication lock, so it runs outside the broker lock.
	var transfer TerminalObserver
	for _, obs := range candidates {
		if obs.session != leaving.session &&
			(leaving.sameDevice == nil || !leaving.sameDevice(leaving.session, obs.session)) {
			continue
		}
		b.mu.Lock()
		current, attached := state.connections[obs.conn]
		if attached && b.agents[agentID] == state && state.writerConn == nil && state.missionConn == nil {
			state.writerConn = obs.conn
			state.lease = "CONTROL"
			transfer = current
		}
		b.mu.Unlock()
		break
	}

	b.mu.Lock()
	if b.agents[agentID] == state && len(state.connections) == 0 && state.missionConn == nil {
		delete(b.agents, agentID)
	}
	b.mu.Unlock()

	b.notifyTerminalPromotion(agentID, transfer)
	// Also when a viewer left: the one that stays may now size the terminal.
	b.announceFreeKeyboard(agentID)
}

// takeControl reserves the writer lease without notifying the previous owner.
// The terminal handler uses this while it holds its cross-session lease lock,
// then sends the revocation after releasing that lock.
func (b *AgentTerminalBroker) takeControl(agentID string, conn *websocket.Conn) (bool, TerminalObserver) {
	b.mu.Lock()

	state, ok := b.agents[agentID]
	if !ok {
		b.mu.Unlock()
		return false, TerminalObserver{}
	}
	if _, attached := state.connections[conn]; !attached {
		b.mu.Unlock()
		return false, TerminalObserver{} // detached/foreign browser cannot become the broker writer
	}
	if state.missionConn != nil && state.missionConn != conn {
		if observer, attached := state.connections[conn]; attached {
			if state.missionWaiters == nil {
				state.missionWaiters = make(map[*websocket.Conn]TerminalObserver)
			}
			state.missionWaiters[conn] = observer
		}
		b.mu.Unlock()
		return false, TerminalObserver{}
	}
	delete(state.missionWaiters, conn)

	if state.writerConn == conn {
		b.mu.Unlock()
		return true, TerminalObserver{} // already the writer
	}

	var revoke TerminalObserver
	if state.writerConn != nil {
		if obs, ok := state.connections[state.writerConn]; ok {
			revoke = obs
		}
	}

	state.writerConn = conn
	state.lease = "CONTROL"
	b.mu.Unlock()
	return true, revoke
}

func (b *AgentTerminalBroker) notifyRevokedWriter(agentID string, observer TerminalObserver) {
	if observer.conn == nil {
		return
	}
	b.writeLeaseStatusIfCurrent(agentID, observer.conn, false,
		map[string]string{"type": "lease", "role": "VIEW_ONLY"},
	)
}

// TakeControl steals the writer lease from the current writer.
func (b *AgentTerminalBroker) TakeControl(agentID string, conn *websocket.Conn) bool {
	acquired, revoke := b.takeControl(agentID, conn)
	if acquired {
		b.notifyRevokedWriter(agentID, revoke)
	}
	return acquired
}

// MissionAdmissionInProgress reports whether a terminal writer currently
// reserves control while an explicit Mission request is being admitted.
func (b *AgentTerminalBroker) MissionAdmissionInProgress(agentID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.agents[agentID]
	return state != nil && state.missionConn != nil
}

// MissionAdmissionGeneration identifies the current admission so a late
// completion from a disconnected owner cannot overwrite a newer Mission.
func (b *AgentTerminalBroker) MissionAdmissionGeneration(agentID string, owner *websocket.Conn) uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	state := b.agents[agentID]
	if state == nil || state.missionConn != owner {
		return 0
	}
	return state.missionGeneration
}

// SetMissionAdmissionCancel exposes explicit cancellation to another
// authenticated terminal connection after the original socket disconnects.
func (b *AgentTerminalBroker) SetMissionAdmissionCancel(
	agentID string,
	generation uint64,
	sessionID string,
	cancel func(bool) bool,
) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.agents[agentID]
	if state == nil || state.missionConn == nil || state.missionGeneration != generation || cancel == nil {
		return false
	}
	state.missionCancel = cancel
	state.missionSessionID = sessionID
	return true
}

// PublishMissionAdmissionStatus stores the latest state and broadcasts it to
// connected observers. Terminal outcomes survive full disconnect until expired
// or cleared by a runtime change or a newer admission.
func (b *AgentTerminalBroker) PublishMissionAdmissionStatus(
	agentID string,
	generation uint64,
	message TerminalMessage,
) bool {
	copyMessage := message
	b.mu.Lock()
	if copyMessage.AdmissionID == "" && generation > 0 {
		copyMessage.AdmissionID = fmt.Sprintf("mission-%s-%d", b.ensureBootIDLocked(), generation)
	}
	state := b.agents[agentID]
	var connections []*websocket.Conn
	if copyMessage.Role == "STARTING" {
		if state == nil || state.missionConn == nil || state.missionGeneration != generation {
			b.mu.Unlock()
			return false
		}
		if state.missionStatus != nil && state.missionStatus.Role != "STARTING" {
			b.mu.Unlock()
			return false
		}
		if state.missionStatus != nil &&
			state.missionStatus.Code == terminalPromotionCancelRequestedCode &&
			copyMessage.Code != terminalPromotionCancelRequestedCode {
			copyMessage.Code = terminalPromotionCancelRequestedCode
		}
		state.missionStatus = &copyMessage
		connections = make([]*websocket.Conn, 0, len(state.connections))
		for conn := range state.connections {
			connections = append(connections, conn)
		}
	} else {
		meta, ok := b.missionMeta[agentID]
		if !ok || meta.generation != generation {
			b.mu.Unlock()
			return false
		}
		if existing, exists := b.missionOutcomes[agentID]; exists && existing.generation == generation {
			b.mu.Unlock()
			return false
		}
		if b.missionOutcomes == nil {
			b.missionOutcomes = make(map[string]retainedMissionOutcome)
		}
		b.missionOutcomes[agentID] = retainedMissionOutcome{
			runtimeID:  meta.runtimeID,
			generation: generation,
			message:    copyMessage,
			expiresAt:  b.currentTime().Add(b.outcomeTTL()),
		}
		if state != nil {
			if state.missionGeneration == generation {
				state.missionStatus = nil
			}
			connections = make([]*websocket.Conn, 0, len(state.connections))
			for conn := range state.connections {
				connections = append(connections, conn)
			}
		}
	}
	b.mu.Unlock()
	for _, conn := range connections {
		b.writeCurrentMissionAdmissionStatus(agentID, conn)
	}
	return true
}

// WriteCurrentMissionAdmissionStatus sends the newest snapshot to one newly
// attached socket. It rechecks after acquiring the socket writer lock so a
// concurrent progress update cannot be followed by a stale snapshot.
func (b *AgentTerminalBroker) WriteCurrentMissionAdmissionStatus(agentID string, conn *websocket.Conn) bool {
	return b.writeCurrentMissionAdmissionStatus(agentID, conn)
}

// BroadcastTerminalMessage sends an admission receipt or status to every
// currently attached observer using that socket's single-writer mutex.
func (b *AgentTerminalBroker) BroadcastTerminalMessage(agentID string, message any) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	b.mu.RLock()
	state := b.agents[agentID]
	observers := make([]TerminalObserver, 0)
	if state != nil {
		observers = make([]TerminalObserver, 0, len(state.connections))
		for _, observer := range state.connections {
			observers = append(observers, observer)
		}
	}
	b.mu.RUnlock()

	var firstErr error
	for _, observer := range observers {
		if observer.conn == nil || observer.writeMu == nil {
			continue
		}
		observer.writeMu.Lock()
		b.mu.RLock()
		current := b.agents[agentID]
		attached := false
		if current != nil {
			_, attached = current.connections[observer.conn]
		}
		b.mu.RUnlock()
		if attached {
			_ = observer.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if writeErr := observer.conn.WriteMessage(websocket.TextMessage, data); writeErr != nil && firstErr == nil {
				firstErr = writeErr
			}
		}
		observer.writeMu.Unlock()
	}
	return firstErr
}

func (b *AgentTerminalBroker) writeCurrentMissionAdmissionStatus(agentID string, conn *websocket.Conn) bool {
	if conn == nil {
		return false
	}
	b.mu.RLock()
	state := b.agents[agentID]
	observer, attached := TerminalObserver{}, false
	if state != nil {
		observer, attached = state.connections[conn]
	}
	b.mu.RUnlock()
	if !attached || observer.writeMu == nil {
		return false
	}
	observer.writeMu.Lock()
	defer observer.writeMu.Unlock()
	b.mu.Lock()
	state = b.agents[agentID]
	current, stillAttached := TerminalObserver{}, false
	var status *TerminalMessage
	if state != nil {
		current, stillAttached = state.connections[conn]
		if stillAttached && current.writeMu == observer.writeMu {
			if state.missionConn != nil && state.missionStatus != nil {
				copyMessage := *state.missionStatus
				status = &copyMessage
			} else if outcome, ok := b.missionOutcomes[agentID]; ok {
				if !b.currentTime().Before(outcome.expiresAt) {
					delete(b.missionOutcomes, agentID)
				} else if outcome.runtimeID == "" || state.runtimeID == "" || outcome.runtimeID == state.runtimeID {
					copyMessage := outcome.message
					status = &copyMessage
				}
			}
		}
	}
	b.mu.Unlock()
	if !stillAttached || status == nil || current.writeMu != observer.writeMu {
		return false
	}
	data, err := json.Marshal(status)
	if err != nil {
		return false
	}
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return conn.WriteMessage(websocket.TextMessage, data) == nil
}

// RequestMissionAdmissionCancel invokes the owner-scoped cancellation hook.
// The callback runs outside the broker lock because it synchronizes against
// the owner's input state. Successful requests are reflected to all observers.
func (b *AgentTerminalBroker) RequestMissionAdmissionCancel(
	agentID string,
	sessionID string,
	sameSession func(ownerSessionID, requesterSessionID string) bool,
) string {
	b.mu.RLock()
	state := b.agents[agentID]
	var cancel func(bool) bool
	var generation uint64
	var ownerSessionID string
	if state != nil && state.missionConn != nil {
		cancel = state.missionCancel
		generation = state.missionGeneration
		ownerSessionID = state.missionSessionID
	}
	b.mu.RUnlock()
	if cancel == nil {
		return "MISSION_ADMISSION_NOT_ACTIVE"
	}
	if ownerSessionID != sessionID && (sameSession == nil || !sameSession(ownerSessionID, sessionID)) {
		return "MISSION_ADMISSION_NOT_OWNER"
	}
	if !cancel(true) {
		return "MISSION_ADMISSION_NOT_ACTIVE"
	}
	b.mu.Lock()
	state = b.agents[agentID]
	var message *TerminalMessage
	if state != nil && state.missionConn != nil && state.missionGeneration == generation &&
		state.missionStatus != nil && state.missionStatus.Role == "STARTING" &&
		state.missionStatus.Code != terminalPromotionCancelRequestedCode {
		copyMessage := *state.missionStatus
		copyMessage.Code = terminalPromotionCancelRequestedCode
		state.missionStatus = &copyMessage
		message = &copyMessage
	}
	connections := make([]*websocket.Conn, 0)
	if message != nil {
		connections = make([]*websocket.Conn, 0, len(state.connections))
		for conn := range state.connections {
			connections = append(connections, conn)
		}
	}
	b.mu.Unlock()
	for _, conn := range connections {
		b.writeCurrentMissionAdmissionStatus(agentID, conn)
	}
	return ""
}

// BeginMissionAdmission reserves the current writer lease while a terminal
// prompt is being admitted. Without this reservation, another WebSocket could
// take control after the prompt is intercepted but before its line is cleared,
// then submit the same text to the Lead after the Mission starts.
func (b *AgentTerminalBroker) BeginMissionAdmission(agentID string, conn *websocket.Conn) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.agents[agentID]
	if state == nil || state.writerConn != conn || state.missionConn != nil {
		return false
	}
	if _, attached := state.connections[conn]; !attached {
		return false
	}
	state.missionConn = conn
	state.missionCancel = nil
	state.missionSessionID = ""
	state.missionStatus = nil
	b.nextMissionGen++
	if b.nextMissionGen == 0 {
		b.nextMissionGen++
	}
	state.missionGeneration = b.nextMissionGen
	if b.missionMeta == nil {
		b.missionMeta = make(map[string]missionAdmissionMeta)
	}
	if b.missionOutcomes == nil {
		b.missionOutcomes = make(map[string]retainedMissionOutcome)
	}
	b.missionMeta[agentID] = missionAdmissionMeta{
		generation: state.missionGeneration,
		runtimeID:  state.runtimeID,
	}
	delete(b.missionOutcomes, agentID)
	return true
}

// EndMissionAdmission releases the lease reservation created by
// BeginMissionAdmission. A released or detached writer does not regain control.
func (b *AgentTerminalBroker) EndMissionAdmission(agentID string, conn *websocket.Conn) {
	b.mu.Lock()
	transfer, waiters, _ := b.endMissionAdmissionLocked(agentID, conn)
	b.mu.Unlock()
	b.notifyTerminalPromotion(agentID, transfer)
	b.notifyMissionAdmissionReleased(agentID, waiters)
	b.announceFreeKeyboard(agentID)
}

// EndMissionAdmissionWithOutcome records the terminal outcome and releases the
// admission reservation under the same lock so no runtime change or competing
// admission can slip between EndMissionAdmission and PublishMissionAdmissionStatus.
func (b *AgentTerminalBroker) EndMissionAdmissionWithOutcome(
	agentID string,
	conn *websocket.Conn,
	generation uint64,
	outcome TerminalMessage,
) bool {
	b.mu.Lock()
	recorded := false
	meta, ok := b.missionMeta[agentID]
	if ok && meta.generation == generation {
		if existing, exists := b.missionOutcomes[agentID]; !exists || existing.generation != generation {
			copyMessage := outcome
			if copyMessage.AdmissionID == "" && generation > 0 {
				copyMessage.AdmissionID = fmt.Sprintf("mission-%s-%d", b.ensureBootIDLocked(), generation)
			}
			if b.missionOutcomes == nil {
				b.missionOutcomes = make(map[string]retainedMissionOutcome)
			}
			b.missionOutcomes[agentID] = retainedMissionOutcome{
				runtimeID:  meta.runtimeID,
				generation: generation,
				message:    copyMessage,
				expiresAt:  b.currentTime().Add(b.outcomeTTL()),
			}
			recorded = true
		}
	}
	transfer, waiters, connections := b.endMissionAdmissionLocked(agentID, conn)
	b.mu.Unlock()
	if recorded {
		for _, observerConn := range connections {
			b.writeCurrentMissionAdmissionStatus(agentID, observerConn)
		}
	}
	b.notifyTerminalPromotion(agentID, transfer)
	b.notifyMissionAdmissionReleased(agentID, waiters)
	b.announceFreeKeyboard(agentID)
	return recorded
}

func (b *AgentTerminalBroker) endMissionAdmissionLocked(
	agentID string,
	conn *websocket.Conn,
) (TerminalObserver, []TerminalObserver, []*websocket.Conn) {
	var transfer TerminalObserver
	var waiters []TerminalObserver
	var connections []*websocket.Conn
	if state := b.agents[agentID]; state != nil && state.missionConn == conn {
		connections = make([]*websocket.Conn, 0, len(state.connections))
		for candidate := range state.connections {
			connections = append(connections, candidate)
		}
		state.missionConn = nil
		state.missionCancel = nil
		state.missionSessionID = ""
		state.missionStatus = nil
		if state.writerConn == nil {
			var selectedAt time.Time
			for candidate, observer := range state.missionWaiters {
				if candidate == conn || observer.passive {
					continue
				}
				if _, attached := state.connections[candidate]; !attached {
					continue
				}
				if transfer.conn == nil || observer.created.Before(selectedAt) {
					transfer = observer
					selectedAt = observer.created
				}
			}
			if transfer.conn != nil {
				state.writerConn = transfer.conn
				state.lease = "CONTROL"
			}
		}
		if state.writerConn == nil {
			for candidate, observer := range state.connections {
				if candidate == conn || observer.passive {
					continue
				}
				state.writerConn = observer.conn
				state.lease = "CONTROL"
				transfer = observer
				break
			}
		}
		waiters = collectMissionAdmissionWaiters(state)
		if len(state.connections) == 0 {
			delete(b.agents, agentID)
		}
	}
	return transfer, waiters, connections
}

// ReleaseControl voluntarily releases the writer lease.
func (b *AgentTerminalBroker) ReleaseControl(agentID string, conn *websocket.Conn) {
	b.mu.Lock()

	state, ok := b.agents[agentID]
	if !ok || state.writerConn != conn {
		b.mu.Unlock()
		return
	}

	state.writerConn = nil
	var transfer TerminalObserver
	if state.missionConn == nil {
		for c, obs := range state.connections {
			if c == conn || obs.passive {
				continue
			}
			state.writerConn = obs.conn
			state.lease = "CONTROL"
			transfer = obs
			break
		}
	}
	b.mu.Unlock()

	b.notifyTerminalPromotion(agentID, transfer)
	b.announceFreeKeyboard(agentID)
}

// FailWriterAcquire makes a failed host-side lease acquisition fail closed.
// No alternate WebSocket is promoted until a fresh, explicit acquisition.
func (b *AgentTerminalBroker) FailWriterAcquire(agentID string, conn *websocket.Conn) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if state := b.agents[agentID]; state != nil && state.writerConn == conn {
		state.writerConn = nil
		state.lease = "VIEW_ONLY"
	}
}

// IsWriter returns true if the given WebSocket connection currently holds the
// authoritative CONTROL lease for the agent (§45, A6 single writer authority).
func (b *AgentTerminalBroker) IsWriter(agentID string, conn *websocket.Conn) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()

	state, ok := b.agents[agentID]
	if !ok {
		return false
	}
	return state.writerConn == conn
}

// Writer returns the current authoritative writer connection for the agent.
func (b *AgentTerminalBroker) Writer(agentID string) *websocket.Conn {
	b.mu.RLock()
	defer b.mu.RUnlock()

	state, ok := b.agents[agentID]
	if !ok {
		return nil
	}
	return state.writerConn
}

// WatchRuntimeChanged returns a channel that is closed when the runtime
// generation changes for the given agent. Returns nil if agent has no state.
func (b *AgentTerminalBroker) WatchRuntimeChanged(agentID string) <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()

	state, ok := b.agents[agentID]
	if !ok {
		return nil
	}
	if state.runtimeChanged == nil {
		state.runtimeChanged = make(chan struct{})
	}
	return state.runtimeChanged
}

// CurrentRuntimeID returns the current runtime ID for an agent, or empty string.
func (b *AgentTerminalBroker) CurrentRuntimeID(agentID string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	state, ok := b.agents[agentID]
	if !ok {
		return ""
	}
	return state.runtimeID
}

// MarkMissionPromptBlocked remembers a PTY line that must be cleared before
// it can be submitted. The reason is retained so reconnecting clients receive
// the right recovery message.
func (b *AgentTerminalBroker) MarkMissionPromptBlocked(agentID, runtimeID, code string) {
	if agentID == "" || runtimeID == "" || code == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.blockedMissionPrompt == nil {
		b.blockedMissionPrompt = make(map[string]missionPromptBlock)
	}
	b.blockedMissionPrompt[agentID] = missionPromptBlock{runtimeID: runtimeID, code: code}
}

// MissionPromptBlockCode keeps the guard across terminal reconnects.
// A new runtime generation cannot contain the old PTY line, so stale entries
// are discarded when a different runtime is observed.
func (b *AgentTerminalBroker) MissionPromptBlockCode(agentID, runtimeID string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	blocked := b.blockedMissionPrompt[agentID]
	if blocked.runtimeID == "" {
		return ""
	}
	if runtimeID != "" && blocked.runtimeID != runtimeID {
		delete(b.blockedMissionPrompt, agentID)
		return ""
	}
	return blocked.code
}

// ClearMissionPromptBlocked clears the guard only for the runtime
// whose PTY line was blocked (or unconditionally when runtimeID is empty).
func (b *AgentTerminalBroker) ClearMissionPromptBlocked(agentID, runtimeID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.blockedMissionPrompt == nil {
		return
	}
	blocked := b.blockedMissionPrompt[agentID]
	if blocked.runtimeID != "" && (runtimeID == "" || blocked.runtimeID == runtimeID) {
		delete(b.blockedMissionPrompt, agentID)
	}
}

// NotifyRuntimeChanged broadcasts a runtime_changed frame to all observers
// of the given agent. Called by the Nexus layer when a generation switch occurs.
func (b *AgentTerminalBroker) NotifyRuntimeChanged(agentID string, oldRuntimeID, newRuntimeID, provider, profile, continuity string) {
	for attempt := 0; attempt < 4; attempt++ {
		b.mu.Lock()
		state, ok := b.agents[agentID]
		if !ok {
			delete(b.missionOutcomes, agentID)
			delete(b.missionMeta, agentID)
			b.mu.Unlock()
			return
		}
		hook := b.onBeforeRuntimeChangeLock
		b.mu.Unlock()

		if hook != nil {
			hook()
		}

		state.runtimeChangeMu.Lock()

		b.mu.Lock()
		current, ok := b.agents[agentID]
		if !ok {
			if outcome, exists := b.missionOutcomes[agentID]; exists && outcome.runtimeID != newRuntimeID {
				delete(b.missionOutcomes, agentID)
			}
			delete(b.missionMeta, agentID)
			b.mu.Unlock()
			state.runtimeChangeMu.Unlock()
			return
		}
		if current != state {
			if outcome, exists := b.missionOutcomes[agentID]; exists && outcome.runtimeID != newRuntimeID {
				delete(b.missionOutcomes, agentID)
			}
			if current.missionConn == nil {
				delete(b.missionMeta, agentID)
			}
			b.mu.Unlock()
			state.runtimeChangeMu.Unlock()
			continue
		}

		state.runtimeID = newRuntimeID
		delete(b.missionOutcomes, agentID)
		if state.missionConn != nil {
			if meta, exists := b.missionMeta[agentID]; exists {
				meta.runtimeID = newRuntimeID
				b.missionMeta[agentID] = meta
			}
		} else {
			delete(b.missionMeta, agentID)
			state.missionStatus = nil
		}

		previousRuntimeChanged := state.runtimeChanged
		state.runtimeChanged = make(chan struct{})
		if blocked := b.blockedMissionPrompt[agentID]; blocked.runtimeID != "" &&
			blocked.runtimeID != newRuntimeID {
			delete(b.blockedMissionPrompt, agentID)
		}

		payload := protocol.RuntimeChangedPayload{
			AgentID:      agentID,
			OldRuntimeID: oldRuntimeID,
			NewRuntimeID: newRuntimeID,
			Provider:     provider,
			Profile:      profile,
			Continuity:   continuity,
		}
		payloadBytes, _ := json.Marshal(payload)

		msg := TerminalMessage{
			Type: "runtime_changed",
			Data: string(payloadBytes),
		}
		msgBytes, _ := json.Marshal(msg)

		observers := make([]TerminalObserver, 0, len(state.connections))
		for _, obs := range state.connections {
			observers = append(observers, obs)
		}
		b.mu.Unlock()
		for _, obs := range observers {
			writeTerminal(obs.conn, obs.writeMu, msgBytes)
		}
		if previousRuntimeChanged != nil {
			close(previousRuntimeChanged)
		}
		state.runtimeChangeMu.Unlock()
		return
	}
}

// NotifyAgentState broadcasts agent state to all observers.
func (b *AgentTerminalBroker) NotifyAgentState(agentID, agentState string) {
	b.mu.RLock()

	ats, ok := b.agents[agentID]
	if !ok {
		b.mu.RUnlock()
		return
	}

	payload := protocol.AgentStatePayload{
		AgentID: agentID,
		State:   agentState,
	}
	payloadBytes, _ := json.Marshal(payload)

	msg := TerminalMessage{
		Type: "agent_state",
		Data: string(payloadBytes),
	}
	msgBytes, _ := json.Marshal(msg)

	observers := make([]TerminalObserver, 0, len(ats.connections))
	for _, obs := range ats.connections {
		observers = append(observers, obs)
	}
	b.mu.RUnlock()
	for _, obs := range observers {
		writeTerminal(obs.conn, obs.writeMu, msgBytes)
	}
}

// NotifyContinuity broadcasts continuity status to all observers.
func (b *AgentTerminalBroker) NotifyContinuity(agentID, continuity string) {
	b.mu.RLock()

	ats, ok := b.agents[agentID]
	if !ok {
		b.mu.RUnlock()
		return
	}

	payload := protocol.ContinuityStatePayload{
		AgentID:    agentID,
		Continuity: continuity,
	}
	payloadBytes, _ := json.Marshal(payload)

	msg := TerminalMessage{
		Type: "continuity_state",
		Data: string(payloadBytes),
	}
	msgBytes, _ := json.Marshal(msg)

	observers := make([]TerminalObserver, 0, len(ats.connections))
	for _, obs := range ats.connections {
		observers = append(observers, obs)
	}
	b.mu.RUnlock()
	for _, obs := range observers {
		writeTerminal(obs.conn, obs.writeMu, msgBytes)
	}
}

// ObserverCount returns the number of connected observers for an agent.
func (b *AgentTerminalBroker) ObserverCount(agentID string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if state, ok := b.agents[agentID]; ok {
		return len(state.connections)
	}
	return 0
}
