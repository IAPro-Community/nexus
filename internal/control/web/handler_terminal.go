package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	providerspec "github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/promotion"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: CheckOrigin,
}

type TerminalMessage struct {
	Type   string `json:"type"` // "output", "input", "resize", "lease", "promotion", "trace", "error"
	Code   string `json:"code,omitempty"`
	Data   string `json:"data,omitempty"`
	Rows   int    `json:"rows,omitempty"`
	Cols   int    `json:"cols,omitempty"`
	Role   string `json:"role,omitempty"` // lease: CONTROL/VIEW_ONLY; promotion: ASK/STARTING/PROMOTED/FALLBACK/BLOCKED
	Stage  string `json:"stage,omitempty"`
	Size   int    `json:"size,omitempty"`
	Prompt string `json:"prompt,omitempty"`
	// ID is a stable delivery key for identified input and its Mission progress.
	ID string `json:"id,omitempty"`
	// IfFree marks a lease request sent by opening the terminal, not by a click:
	// it must not take the keyboard from someone typing on another device.
	IfFree bool `json:"if_free,omitempty"`
	// AdmissionID uniquely identifies one Mission admission across reconnects.
	AdmissionID string `json:"admission_id,omitempty"`
	Acks        bool   `json:"acks,omitempty"`
}

const missionAdmissionTimeout = 2 * time.Minute

// The established wire value is British-spelled; keep it stable for clients.
const terminalPromotionCanceledRole = "CANCELLED"                   //nolint:misspell
const terminalPromotionCanceledCode = "MISSION_ADMISSION_CANCELLED" //nolint:misspell
const terminalPromotionCancelRequestedCode = "MISSION_ADMISSION_CANCEL_REQUESTED"

func terminalMissionAdmissionProgressCode(cancelRequested, inputPaused bool) string {
	if cancelRequested {
		return terminalPromotionCancelRequestedCode
	}
	if inputPaused {
		return "MISSION_ADMISSION_INPUT_PAUSED"
	}
	return ""
}

type terminalMissionAdmission struct {
	done            chan struct{}
	generation      uint64
	cancel          context.CancelFunc
	prompt          string
	fallbackToLead  bool
	inputID         string
	delivery        *terminalInputDelivery
	cancelRequested bool
	cancelPrompt    bool
	inputPaused     bool
	inputNoticeSent bool
	inputRejected   bool
	finishing       bool
}

var admissionSessionCheckInterval = time.Second

// submitEnterGap separates a prompt from its Enter; see the session host.
const submitEnterGap = 150 * time.Millisecond

// watchTerminalAdmissionSession keeps revocation and expiry observable after a
// browser socket has closed. Mission admission outlives ordinary transport
// loss, but it must still stop when the session is revoked or expires.
func watchTerminalAdmissionSession(done <-chan struct{}, auth *AuthManager, sessionID string, onRevoked func()) {
	if auth == nil || sessionID == "" || onRevoked == nil {
		return
	}
	revoked, stopWatching, active := auth.WatchSession(sessionID)
	if !active {
		go onRevoked()
		return
	}
	go func() {
		defer stopWatching()
		interval := admissionSessionCheckInterval
		if interval <= 0 {
			interval = time.Second
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-revoked:
				onRevoked()
				return
			case <-ticker.C:
				if !auth.SessionActive(sessionID) {
					onRevoked()
					return
				}
			}
		}
	}()
}

// terminalInputDelivery is scoped to one WebSocket input frame. Its outcome
// must survive lease promotion callbacks that reset the surrounding editor
// state while the same frame is still being processed.
type terminalInputDelivery struct {
	id                         string
	failed                     bool
	rejected                   bool
	deferred                   bool
	delivered                  bool
	receiptClaimed             bool
	missionPromptOnly          bool
	missionPromptCleared       bool
	definitiveAfterPromptClear bool
}

func (d *terminalInputDelivery) reject() {
	if d == nil {
		return
	}
	if d.delivered {
		d.failed = true // a later segment was refused after an earlier one arrived
		return
	}
	d.rejected = true
}

func (d *terminalInputDelivery) rejectRequest() {
	if d == nil {
		return
	}
	if d.delivered {
		d.failed = true
		return
	}
	d.rejected = true
}

func (d *terminalInputDelivery) rejectAfterMissionPromptClear() {
	if d == nil {
		return
	}
	if d.delivered && d.missionPromptCleared {
		d.rejected = true
		d.definitiveAfterPromptClear = true
		return
	}
	d.reject()
}

func terminalInputMayAcknowledgeDefinitiveRejection(delivery *terminalInputDelivery) bool {
	return delivery != nil &&
		((delivery.missionPromptOnly && delivery.missionPromptCleared) || delivery.definitiveAfterPromptClear)
}

func terminalMissionInputAckKind(admission *terminalMissionAdmission) string {
	if admission == nil || (admission.delivery != nil && admission.delivery.failed) {
		return ""
	}
	if admission.delivery != nil && admission.delivery.delivered &&
		(admission.delivery.rejected || admission.inputRejected) &&
		!terminalInputMayAcknowledgeDefinitiveRejection(admission.delivery) {
		return ""
	}
	if admission.inputRejected || (admission.delivery != nil && admission.delivery.rejected) {
		return "input_rejected"
	}
	return "input_ack"
}

func (a *terminalMissionAdmission) requestCancel(restorePrompt bool) {
	if a == nil {
		return
	}
	a.cancelRequested = true
	a.cancelPrompt = a.cancelPrompt || restorePrompt
	if a.cancel != nil {
		a.cancel()
	}
}

// fallbackDefinitelyRejected tells a clean refusal, safe to send again, from a
// delivery that may have happened: text already in the field is not one.
func fallbackDefinitelyRejected(textTyped bool, err error) bool {
	if textTyped || !isTerminalCommandRejected(err) {
		return false
	}
	code := terminalCommandRejectionCode(err)
	return code == "LEASE_NOT_HELD" || code == "REQUEST_TOO_LARGE"
}

func terminalPromptSafeForFallback(prompt string) bool {
	// A tab is an interactive terminal command in many TUIs, not ordinary text.
	// Do not replay it automatically through the Lead fallback path.
	return !strings.ContainsAny(prompt, "\r\n\t")
}

func traceDocsCaptureTerminalStage(stage string) {
	if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
		log.Printf("nexus_docs_capture_terminal_stage=%s", stage)
	}
}

type TerminalHub struct {
	auth                     *AuthManager
	registry                 *registry.Registry
	nexus                    *nexus.Nexus
	inputReceipts            *store.Store
	missionAdmissionStarter  func(context.Context, registry.RuntimeSession, string) (*nexus.DispatchResult, error)
	missionAdmissionCanceler func(context.Context, string, string) (*runner.MissionRun, error)
	missionPromptClearer     func(func(string) error, string) error
}

func (h *TerminalHub) SetNexus(n *nexus.Nexus) {
	h.nexus = n
	if n != nil {
		h.inputReceipts = n.Store()
	}
}

func (h *TerminalHub) claimTerminalInput(
	ctx context.Context,
	agentID, inputID, payload string,
) (store.TerminalInputReceiptClaim, error) {
	if h.inputReceipts == nil {
		return "", nil
	}
	return h.inputReceipts.ClaimTerminalInput(ctx, agentID, inputID, payload)
}

func (h *TerminalHub) acknowledgeTerminalInput(
	agentID, inputID, kind string,
	write func(interface{}) error,
) {
	if inputID == "" {
		return
	}
	if kind == "input_ack" && h.inputReceipts != nil {
		if err := h.inputReceipts.AcknowledgeTerminalInput(context.Background(), agentID, inputID); err != nil {
			log.Printf("terminal input acknowledgement persistence failed agent=%q id=%q; withholding outcome: %v", agentID, inputID, err)
			return
		}
	}
	acknowledgeInput(write, inputID, kind)
}

func (h *TerminalHub) acknowledgeTerminalInputDelivery(
	agentID string,
	delivery *terminalInputDelivery,
	kind string,
	write func(interface{}) error,
) {
	if delivery != nil && kind == "input_rejected" && delivery.receiptClaimed {
		if delivery.failed || (delivery.delivered && !terminalInputMayAcknowledgeDefinitiveRejection(delivery)) {
			return
		}
		if h.inputReceipts != nil {
			if err := h.inputReceipts.ReleaseTerminalInputClaim(context.Background(), agentID, delivery.id); err != nil {
				log.Printf("terminal input rejection persistence failed agent=%q id=%q; withholding outcome: %v", agentID, delivery.id, err)
				return
			}
		}
	}
	if delivery != nil {
		h.acknowledgeTerminalInput(agentID, delivery.id, kind, write)
	}
}

// handleTerminalInputReceiptClaim consumes duplicate receipt outcomes. It
// returns true when the input must not be forwarded to the attached PTY.
func (h *TerminalHub) handleTerminalInputReceiptClaim(
	agentID, inputID string,
	claim store.TerminalInputReceiptClaim,
	write func(interface{}) error,
) bool {
	switch claim {
	case store.TerminalInputReceiptClaimed:
		return false
	case store.TerminalInputReceiptAcknowledged:
		acknowledgeInput(write, inputID, "input_ack")
	case store.TerminalInputReceiptPending:
		// A prior write may have reached the host. Silence preserves the
		// client's timeout-based unconfirmed outcome without inviting retry.
	case store.TerminalInputReceiptPayloadChange:
		// This payload was not written under the existing receipt ID.
		h.acknowledgeTerminalInput(agentID, inputID, "input_rejected", write)
	default:
		h.acknowledgeTerminalInput(agentID, inputID, "input_rejected", write)
	}
	return true
}

func NewTerminalHub(auth *AuthManager, registries ...*registry.Registry) *TerminalHub {
	reg := registry.DefaultRegistry()
	if len(registries) > 0 && registries[0] != nil {
		reg = registries[0]
	}
	return &TerminalHub{
		auth:     auth,
		registry: reg,
	}
}

func (h *TerminalHub) startMissionAdmission(
	ctx context.Context,
	session registry.RuntimeSession,
	prompt string,
) (*nexus.DispatchResult, error) {
	if h.missionAdmissionStarter != nil {
		return h.missionAdmissionStarter(ctx, session, prompt)
	}
	return startPromotedMission(ctx, h.nexus, session, prompt)
}

func (h *TerminalHub) cancelMissionAdmission(
	ctx context.Context,
	runID string,
	reason string,
) (*runner.MissionRun, error) {
	if h.missionAdmissionCanceler != nil {
		return h.missionAdmissionCanceler(ctx, runID, reason)
	}
	if h.nexus == nil {
		return nil, fmt.Errorf("mission cancellation is unavailable")
	}
	return h.nexus.CancelMissionRun(ctx, runID, reason)
}

func (h *TerminalHub) clearMissionPromptLine(write func(string) error, providerID string) error {
	if h.missionPromptClearer != nil {
		return h.missionPromptClearer(write, providerID)
	}
	return write(clearLineSequence(providerID))
}

// attachDialBudget bounds how long HandleWebSocket waits for the runtime's
// control pipe before answering 404. The launch handshake routinely needs
// multiple attempts over a couple of seconds to reach the pipe on a loaded
// machine, so a single short budget turned a live-but-slow host into a
// spurious 404 ("Unexpected response code: 404") that broke the terminal
// reconnect. The budget stays comfortably inside the frontend's
// TERMINAL_CONNECT_TIMEOUT_MS (30s) and the capture's lease timer (35s).
const attachDialBudget = 15 * time.Second

// dialAttachControl dials the runtime control pipe with the same patience the
// launch handshake uses: short per-attempt deadlines retried inside one bounded
// budget. Fast-fail stays intact because HostLive re-checks the host process
// (and its generation) after every attempt — a genuinely dead runtime still
// 404s within a single ~500ms attempt instead of burning the whole budget.
func dialAttachControl(sess registry.RuntimeSession, runtimeID string) (*protocol.Client, error) {
	return dialAttachControlBudget(sess, runtimeID, attachDialBudget)
}

func dialAttachControlBudget(
	sess registry.RuntimeSession,
	runtimeID string,
	budget time.Duration,
) (*protocol.Client, error) {
	started := time.Now()
	deadline := started.Add(budget)
	attempt := 0
	for {
		attempt++
		attemptCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		client, err := protocol.NewClientContext(attemptCtx, runtimeID)
		cancel()
		if err == nil {
			if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
				log.Printf(
					"nexus_docs_capture_diagnostic=pipe_dial_ready attempts=%d elapsed=%s",
					attempt,
					time.Since(started),
				)
			}
			return client, nil
		}
		if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
			log.Printf("nexus_docs_capture_diagnostic=pipe_dial_attempt attempt=%d err=%q", attempt, err.Error())
		}
		if !sess.HostLive() {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("control pipe did not accept within %s (%d attempts): %w", budget, attempt, err)
		}
		<-time.After(30 * time.Millisecond)
	}
}

func logTerminalWSRejection(r *http.Request, status int, reason string) {
	_, cookieErr := r.Cookie(sessionCookieName)
	log.Printf("[terminal-ws] rejected status=%d reason=%q path=%s host=%q origin=%q has_cookie=%v has_token_query=%v",
		status, reason, r.URL.Path, r.Host, r.Header.Get("Origin"), cookieErr == nil, r.URL.Query().Get("token") != "")
}

func (h *TerminalHub) HandleWebSocket(w http.ResponseWriter, r *http.Request, agentID string, runtimeID string) {
	traceDocsCaptureTerminalStage("request")
	if !CheckOrigin(r) {
		logTerminalWSRejection(r, http.StatusForbidden, "invalid origin")
		writeError(w, http.StatusForbidden, "invalid origin")
		return
	}
	var authenticatedSession *Session
	if h.auth != nil {
		authenticatedSession = h.auth.AuthenticateRequest(r)
		if authenticatedSession == nil {
			logTerminalWSRejection(r, http.StatusUnauthorized, "authentication required")
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
	}
	sessionID := ""
	if authenticatedSession != nil {
		sessionID = authenticatedSession.ID
	}
	clientIdentity, err := newTerminalClientIdentity(sessionID, agentID)
	if err != nil {
		logTerminalWSRejection(r, http.StatusInternalServerError, "client identity error: "+err.Error())
		http.Error(w, "unable to establish terminal client identity", http.StatusInternalServerError)
		return
	}
	traceDocsCaptureTerminalStage("authenticated")

	reg := h.registry
	sess, exists := reg.Get(runtimeID)
	if !exists {
		traceDocsCaptureTerminalStage("runtime-missing")
		logTerminalWSRejection(r, http.StatusNotFound, "runtime not found")
		writeError(w, http.StatusNotFound, "runtime not found")
		return
	}
	traceDocsCaptureTerminalStage("runtime-found")
	if !sess.HostLive() {
		// Do not upgrade: a "connected" WebSocket into a dead host leaves the
		// UI on a black xterm with no recover action (especially window chrome).
		logTerminalWSRejection(r, http.StatusNotFound, "runtime host is not running")
		writeError(w, http.StatusNotFound, "runtime host is not running")
		return
	}
	traceDocsCaptureTerminalStage("host-live")

	// Dial the control endpoint BEFORE the attach validation. A live
	// PID/STARTING row is not enough on Windows when the named pipe was never
	// created or its host is gone; prefer a fast HTTP 404 over a WebSocket
	// error overlay ("Runtime do Agente desconectado"). Dialing first keeps
	// the cheap liveness proof ahead of the IPC process identity handshake
	// and history replay, so a dead host fails fast instead of burning the
	// client's lease budget on validation.
	traceDocsCaptureTerminalStage("pipe-dial-start")
	client, err := dialAttachControl(sess, runtimeID)
	if err != nil {
		traceDocsCaptureTerminalStage("pipe-dial-failed")
		if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
			log.Printf("nexus_docs_capture_diagnostic=pipe_dial_error %s", err.Error())
		}
		logTerminalWSRejection(r, http.StatusNotFound, "pipe dial failed: "+err.Error())
		writeError(w, http.StatusNotFound, "runtime host is not running ("+err.Error()+")")
		return
	}
	traceDocsCaptureTerminalStage("pipe-connected")

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logTerminalWSRejection(r, http.StatusBadRequest, "websocket upgrade failed: "+err.Error())
		_ = client.Close()
		return
	}
	// Pastes are large, but no client message may grow without bound.
	ws.SetReadLimit(maxTerminalMessage)
	defer ws.Close()
	defer client.Close()
	var sessionRevokedByServer atomic.Bool
	var sessionRevoked <-chan struct{}
	var stopWatchingSession func()
	if h.auth != nil {
		var active bool
		sessionRevoked, stopWatchingSession, active = h.auth.WatchSession(sessionID)
		if !active {
			_ = ws.Close()
			return
		}
		defer stopWatchingSession()
	}
	traceDocsCaptureTerminalStage("websocket-upgraded")

	compatibilityStarted := time.Now()
	traceDocsCaptureTerminalStage("attach-validation-start")
	validatedSession, attachFailure := validateTerminalAttachSession(sess, client, reg)
	if attachFailure != nil {
		// Validate the WebSocket origin before changing registry state. Browser
		// WebSocket errors hide HTTP response bodies, so return a structured
		// protocol error after the upgrade for the UI to explain safe recovery.
		_ = client.Close()
		_ = ws.WriteJSON(TerminalMessage{
			Type: "error",
			Code: attachFailure.code,
			Data: attachFailure.data,
		})
		return
	}
	sess = validatedSession
	if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
		log.Printf("nexus_docs_capture_diagnostic=attach_validation_elapsed=%s", time.Since(compatibilityStarted))
	}
	traceDocsCaptureTerminalStage("attach-validation-finished")
	traceDocsCaptureTerminalStage("attach-compatible")

	var wsMu sync.Mutex
	safeWriteJSON := func(v any) error {
		wsMu.Lock()
		defer wsMu.Unlock()
		_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return ws.WriteJSON(v)
	}

	broker := DefaultBroker()
	hasRuntime := runtimeID != ""
	observing := r.URL.Query().Get("mode") == terminalObserveMode
	viewing := r.URL.Query().Get("mode") == terminalViewMode
	sizes := newTerminalSizeKeeper(sess, observing)
	// Registered before Detach so it runs after it: by then either another
	// client took the terminal over or the previous size must come back.
	defer func() { sizes.restore(broker.Writer(agentID) != nil) }()
	role := "VIEW_ONLY"
	// Neither a watcher nor a viewer is ever promoted without asking.
	switch {
	case viewing:
		broker.AttachViewer(agentID, ws, &wsMu)
	case observing:
		broker.AttachPassive(agentID, ws, &wsMu)
	default:
		role = broker.Attach(agentID, ws, hasRuntime, &wsMu)
	}
	// SessionHost grants the first attached stream its implicit writer lease.
	// Browser observers and broker VIEW_ONLY clients must opt out so opening a
	// mobile dashboard cannot seize the PTY from a CLI attached moments later.
	clientIdentity.Observe = observing || role != "CONTROL"
	if runtimeID != "" {
		broker.SetRuntimeID(agentID, runtimeID)
	}
	// Publish an initial observer role before the host stream is attached. A
	// later promotion must be ordered after this frame, never overwritten by it.
	announce := func(role string) TerminalMessage {
		lease := TerminalMessage{Type: "lease", Role: role}
		// A viewer learns that typing would not take the keyboard from anyone.
		if role == "VIEW_ONLY" && viewing && broker.Writer(agentID) == nil {
			lease.Code = leaseFreeCode
		}
		return lease
	}
	if role == "VIEW_ONLY" {
		_ = safeWriteJSON(announce(role))
	}
	broker.SetSession(agentID, ws, sessionID, h.auth.SameWebSocketSession)
	broker.WriteCurrentMissionAdmissionStatus(agentID, ws)
	defer func() {
		// Revoking a device hands the terminal back to whoever is left. A lost
		// connection does not: the same device is probably coming back.
		if sessionRevokedByServer.Load() {
			broker.ReleaseControl(agentID, ws)
		}
		broker.Detach(agentID, ws)
	}()

	stopChan := make(chan struct{})
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			close(stopChan)
			_ = ws.Close()
			_ = client.Close()
		})
	}
	defer stop()
	if sessionRevoked != nil {
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-sessionRevoked:
					sessionRevokedByServer.Store(true)
					stop()
					return
				case <-ticker.C:
					if !h.auth.SessionActive(sessionID) {
						sessionRevokedByServer.Store(true)
						stop()
						return
					}
				case <-stopChan:
					return
				}
			}
		}()
	}

	// Attach to host
	traceDocsCaptureTerminalStage("attach-command-start")
	resp, err := client.Send(protocol.CmdAttach, clientIdentity)
	if err != nil {
		// Same as NewClient: attach timeout is not proof the child exited.
		_ = safeWriteJSON(TerminalMessage{
			Type: "error",
			Data: "Failed to attach: runtime host is no longer responding (" + err.Error() + ").",
		})
		return
	}
	_ = client.ClearDeadline()
	traceDocsCaptureTerminalStage("attach-command-complete")

	rawConn := client.RawConn()
	terminalControl := newAttachedTerminalControl(rawConn, stopChan)
	sendHostInput := func(data string) error {
		if data == "" {
			return nil
		}
		_, err := terminalControl.send(protocol.CmdInput, protocol.InputPayload{Data: data, RequireLease: true})
		return err
	}
	var currentLeaseEpoch uint64
	acquireHostLease := func() error {
		epoch := nextTerminalLeaseEpoch()
		if err := sendAttachedLeaseCommandWithRetry(terminalControl, terminalLeaseCommand{Epoch: epoch}); err != nil {
			return err
		}
		currentLeaseEpoch = epoch
		return nil
	}
	// The broker and SessionHost must agree on the promoted writer. Serialize
	// host-side lease acquisition with input from the same attached stream.
	inputMu := sync.Mutex{}
	shadow := promotion.NewLineShadow()
	pendingPromotion := ""
	promotionInputBypass := false
	var activeInput *terminalInputDelivery
	markInputFailed := func() {
		if activeInput != nil {
			activeInput.failed = true
		}
	}
	markInputRejected := func() {
		if activeInput != nil {
			activeInput.rejectRequest()
		}
	}
	markInputDeliveryRejected := func() {
		if activeInput != nil {
			activeInput.reject()
		}
	}
	markInputDeferred := func() {
		if activeInput != nil {
			activeInput.deferred = true
		}
	}
	activeInputID := func() string {
		if activeInput == nil {
			return ""
		}
		return activeInput.id
	}
	var activeAdmission *terminalMissionAdmission
	blockedMissionPromptCode := broker.MissionPromptBlockCode(agentID, runtimeID)
	controlReady := make(chan struct{})
	if !broker.SetPromotionHook(agentID, ws, func() error {
		inputMu.Lock()
		defer inputMu.Unlock()
		select {
		case <-controlReady:
		case <-stopChan:
			return nil
		}
		// A lease may be revoked and returned without the previous writer
		// sending another frame. Clear state that only existed in its editing
		// context before the newly promoted writer can type into this stream.
		pendingPromotion = ""
		promotionInputBypass = false
		shadow.Reset()
		blockedMissionPromptCode = broker.MissionPromptBlockCode(agentID, runtimeID)
		unlockLease := lockTerminalLease(runtimeID)
		defer unlockLease()
		if !broker.IsWriter(agentID, ws) {
			return nil
		}
		return acquireHostLease()
	}) {
		return // detached before the attached host stream was ready
	}
	resizeRequests := make(chan [2]int, 1)
	go func() {
		for {
			select {
			case <-stopChan:
				return
			case size := <-resizeRequests:
				rpcClient, err := protocol.NewClient(runtimeID)
				if err == nil {
					// A queued size can outlive the lease while the host connects.
					if broker.MayResize(agentID, ws, viewing) {
						_ = rpcClient.Resize(size[0], size[1])
					}
					_ = rpcClient.Close()
				}
			}
		}
	}()

	if observing {
		// The grid must be known before the replay: drawing another client's
		// screen at a different width scrambles full-screen interfaces.
		last := sizes.announce([2]int{}, safeWriteJSON)
		go sizes.follow(last, safeWriteJSON, stopChan)
	}

	if ch := DefaultBroker().WatchRuntimeChanged(agentID); ch != nil {
		go func() {
			select {
			case <-ch:
				stop()
			case <-stopChan:
			}
		}()
	}

	// Initial ring buffer history. Older hosts may have echoed lease_acquire
	// into the PTY (and thus the ring); scrub so attach never floods xterm.
	var history string
	_ = json.Unmarshal(resp.Data, &history)
	if err := sendTerminalReplay(safeWriteJSON, history); err != nil {
		// Do not continue with a live stream if the initial replay handshake
		// failed. The client would inherit an unknown TUI framebuffer state.
		return
	}

	// Send initial dynamic title and attention if available
	if sess, ok := reg.Get(runtimeID); ok {
		if sess.DynamicTitle != "" {
			_ = safeWriteJSON(TerminalMessage{
				Type: "title",
				Data: sess.DynamicTitle,
			})
		}
		if sess.AttentionReason != "" && sess.AttentionContext != "" && sess.PromptKind != "" && sess.PromptKind != "none" {
			_ = safeWriteJSON(map[string]any{
				"type":             "attention",
				"runtime_id":       runtimeID,
				"attention_reason": sess.AttentionReason,
				"attention_kind":   sess.AttentionKind,
				"prompt_kind":      sess.PromptKind,
				"fingerprint":      sess.AttentionFingerprint,
				"context":          sess.AttentionContext,
				"project_id":       sess.ProjectID,
				"project_name":     sess.ProjectName,
				"dynamic_title":    sess.DynamicTitle,
			})
		}
	}

	// Subscribe to event bus for real-time attention and title frames
	eventCh, unsub := events.DefaultBus().Subscribe(runtimeID)
	defer unsub()
	go func() {
		for {
			select {
			case <-stopChan:
				return
			case ev, ok := <-eventCh:
				if !ok {
					return
				}
				if ev.Type == events.EventApprovalRequired || ev.Type == events.EventToolFinished {
					_ = safeWriteJSON(map[string]any{
						"type":             "attention",
						"runtime_id":       ev.RuntimeID,
						"attention_reason": ev.Data["attention_reason"],
						"attention_kind":   ev.Data["attention_kind"],
						"prompt_kind":      ev.Data["prompt_kind"],
						"fingerprint":      ev.Data["fingerprint"],
						"context":          ev.Data["context"],
						"project_id":       ev.Data["project_id"],
						"project_name":     ev.Data["project_name"],
						"dynamic_title":    ev.Data["dynamic_title"],
						"summary":          ev.Summary,
					})
				}
				if dt, ok := ev.Data["dynamic_title"].(string); ok && dt != "" {
					_ = safeWriteJSON(TerminalMessage{
						Type: "title",
						Data: dt,
					})
				}
			}
		}
	}()

	forwardInput := func(data string) bool {
		if data == "" {
			return true
		}
		if activeInputID() != "" && h.inputReceipts != nil {
			_, err := terminalControl.send(protocol.CmdInput, protocol.InputPayload{Data: data, RequireLease: true})
			if err == nil {
				activeInput.delivered = true
				return true
			}
			if isTerminalCommandRejected(err) {
				code := terminalCommandRejectionCode(err)
				if code == "LEASE_NOT_HELD" || code == "REQUEST_TOO_LARGE" {
					markInputDeliveryRejected()
					return false
				}
			}
			markInputFailed()
			return false
		}
		var failed bool
		forwardTerminalInput(rawConn, data, &failed)
		if activeInput != nil {
			if failed {
				activeInput.failed = true
			} else {
				activeInput.delivered = true
			}
		}
		return !failed
	}
	// Explicitly enabled Web Lead interception supports explicit provider
	// handoffs and Mission requests. Ordinary Web terminal sessions without
	// this label remain byte-transparent.
	interactiveLead := webInteractiveLeadEnabled(sess)
	if !interactiveLead {
		shadow.SetEnabled(false)
	}
	startPromotion := func(prompt string, fallbackToLead bool) {
		if activeAdmission != nil {
			markInputRejected()
			return
		}
		promotionID := activeInputID()
		if !broker.BeginMissionAdmission(agentID, ws) {
			markInputRejected()
			_ = safeWriteJSON(TerminalMessage{
				Type: "promotion", Role: "BLOCKED", Code: "MISSION_ADMISSION_BLOCKED",
				ID: promotionID, Data: "O controle do terminal mudou antes da admissão da Mission.", Prompt: prompt,
			})
			return
		}
		// Remove the intercepted line before Mission admission. The broker
		// reservation prevents another tab from submitting it to the Lead while
		// the dispatcher is deciding whether to start the Mission.
		if err := h.clearMissionPromptLine(sendHostInput, sess.ProviderID); err != nil {
			blockedMissionPromptCode = missionPromptBlockClearUnknown
			broker.MarkMissionPromptBlocked(agentID, runtimeID, blockedMissionPromptCode)
			inputMu.Unlock()
			broker.EndMissionAdmission(agentID, ws)
			inputMu.Lock()
			markInputFailed()
			_ = safeWriteJSON(TerminalMessage{
				Type: "promotion", Role: "BLOCKED", Code: missionPromptBlockClearUnknown,
				ID:     promotionID,
				Data:   "Não foi possível confirmar a limpeza do prompt interceptado. Use Ctrl+U para limpar a linha ou Ctrl+C para interrompê-la antes de continuar.",
				Prompt: prompt,
			})
			return
		}
		if activeInput != nil {
			activeInput.missionPromptCleared = true
		}
		// Prompt clearing precedes dispatch. Keep admission alive across an
		// ordinary WebSocket disconnect so a lost mobile network cannot cancel
		// the only copy of a Mission after its text has left the PTY. Explicit
		// user cancellation and session revocation still call requestCancel.
		ctx, cancelAdmission := context.WithTimeout(context.WithoutCancel(r.Context()), missionAdmissionTimeout)
		admission := &terminalMissionAdmission{
			done:           make(chan struct{}),
			cancel:         cancelAdmission,
			prompt:         prompt,
			fallbackToLead: fallbackToLead,
			inputID:        promotionID,
			delivery:       activeInput,
		}
		activeAdmission = admission
		admission.generation = broker.MissionAdmissionGeneration(agentID, ws)
		publishAdmissionStatus := func(message TerminalMessage) {
			broker.PublishMissionAdmissionStatus(agentID, admission.generation, message)
		}
		broadcastAdmissionMessage := func(message any) error {
			return broker.BroadcastTerminalMessage(agentID, message)
		}
		_ = broker.SetMissionAdmissionCancel(agentID, admission.generation, sessionID, func(restorePrompt bool) bool {
			inputMu.Lock()
			if activeAdmission != admission || admission.finishing {
				inputMu.Unlock()
				return false
			}
			admission.cancelRequested = true
			admission.cancelPrompt = admission.cancelPrompt || restorePrompt
			cancelFn := admission.cancel
			inputID := admission.inputID
			prompt := admission.prompt
			generation := admission.generation
			inputMu.Unlock()

			broker.PublishMissionAdmissionStatus(agentID, generation, TerminalMessage{
				Type: "promotion", Role: "STARTING", Code: terminalPromotionCancelRequestedCode,
				ID: inputID, Prompt: prompt,
			})
			if cancelFn != nil {
				cancelFn()
			}
			return true
		})
		finishAdmissionWithOutcomeLocked := func(outcome TerminalMessage) {
			// Record the terminal outcome and release the broker reservation
			// atomically so no runtime change or new admission can slip in
			// between EndMissionAdmission and PublishMissionAdmissionStatus.
			admission.finishing = true
			inputMu.Unlock()
			broker.EndMissionAdmissionWithOutcome(agentID, ws, admission.generation, outcome)
			inputMu.Lock()
			if activeAdmission == admission {
				activeAdmission = nil
			}
			close(admission.done)
		}
		watchTerminalAdmissionSession(admission.done, h.auth, sessionID, func() {
			sessionRevokedByServer.Store(true)
			inputMu.Lock()
			if activeAdmission == admission {
				activeAdmission.requestCancel(true)
			}
			inputMu.Unlock()
			stop()
		})
		if promotionID != "" {
			markInputDeferred()
		}
		progressStop := make(chan struct{})
		progressDone := make(chan struct{})
		inputMu.Unlock()
		publishAdmissionStatus(TerminalMessage{Type: "promotion", Role: "STARTING", ID: promotionID, Prompt: prompt})
		inputMu.Lock()
		go func() {
			defer close(progressDone)
			ticker := time.NewTicker(3 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-progressStop:
					return
				case <-ticker.C:
					inputMu.Lock()
					cancelRequested := admission.cancelRequested
					inputPaused := admission.inputPaused
					inputMu.Unlock()
					code := terminalMissionAdmissionProgressCode(cancelRequested, inputPaused)
					publishAdmissionStatus(TerminalMessage{
						Type: "promotion", Role: "STARTING", Code: code, ID: promotionID, Prompt: prompt,
					})
				}
			}
		}()
		go func() {
			accepted, startErr := h.startMissionAdmission(ctx, sess, prompt)
			close(progressStop)
			<-progressDone
			cancelAdmission()

			inputMu.Lock()
			if activeAdmission != admission {
				inputMu.Unlock()
				broker.EndMissionAdmission(agentID, ws)
				return
			}
			if admission.cancelRequested {
				// Stopping a provider worker can take several seconds. Keep the
				// admission reservation, but let the WebSocket reader continue to
				// reject ordinary input and observe further cancellation requests.
				inputMu.Unlock()
				cancelConfirmed := false
				if accepted != nil && accepted.Status == nexus.DispatchAccepted && accepted.RunID != "" {
					canceledRun, cancelErr := h.cancelMissionAdmission(context.Background(), accepted.RunID, "terminal promotion canceled by user")
					cancelConfirmed = cancelErr == nil && canceledRun != nil && canceledRun.State == runner.StateCanceledByUser
					if !cancelConfirmed {
						cancelDetail := "estado da run não retornado"
						if canceledRun != nil {
							cancelDetail = fmt.Sprintf("estado da run retornado: %s", canceledRun.State)
						}
						if cancelErr != nil {
							cancelDetail = cancelErr.Error()
						}
						inputMu.Lock()
						if activeAdmission == admission {
							finishAdmissionWithOutcomeLocked(TerminalMessage{
								Type: "promotion", Role: "BLOCKED", Code: "MISSION_ADMISSION_UNKNOWN",
								ID: admission.inputID, Data: fmt.Sprintf("A Mission %s foi admitida, mas o cancelamento não foi confirmado (%s).", accepted.RunID, cancelDetail), Prompt: admission.prompt,
							})
						}
						inputMu.Unlock()
						return
					}
				}
				knownRejection, _ := missionAdmissionOutcome(
					nexus.AdvancedFeatureEnabled(nexus.FeatureMissions), accepted,
				)
				inputMu.Lock()
				if activeAdmission != admission {
					inputMu.Unlock()
					broker.EndMissionAdmission(agentID, ws)
					return
				}
				if !cancelConfirmed && !knownRejection {
					finishAdmissionWithOutcomeLocked(TerminalMessage{
						Type: "promotion", Role: "BLOCKED", Code: "MISSION_ADMISSION_UNKNOWN",
						ID: admission.inputID, Data: "O pedido de cancelamento chegou, mas não foi possível confirmar se a Mission iniciou.", Prompt: admission.prompt,
					})
					inputMu.Unlock()
					return
				}
				restorePrompt := admission.cancelPrompt
				canceled := TerminalMessage{
					Type: "promotion", Role: terminalPromotionCanceledRole,
					Code: terminalPromotionCanceledCode, ID: admission.inputID,
				}
				if restorePrompt {
					canceled.Prompt = admission.prompt
				}
				finishAdmissionWithOutcomeLocked(canceled)
				inputMu.Unlock()
				if ack := terminalMissionInputAckKind(admission); ack != "" {
					h.acknowledgeTerminalInputDelivery(agentID, admission.delivery, ack, broadcastAdmissionMessage)
				}
				return
			}
			if startErr != nil {
				knownRejection, promotionCode := missionAdmissionOutcome(
					nexus.AdvancedFeatureEnabled(nexus.FeatureMissions), accepted,
				)
				if knownRejection {
					admission.inputRejected = true
				}
				safeFallback := admission.fallbackToLead && accepted != nil && accepted.FallbackSafe && broker.IsWriter(agentID, ws)
				if safeFallback && terminalPromptSafeForFallback(admission.prompt) {
					// The Enter goes apart from the text, or the program reads
					// both as a paste and does not submit.
					fallbackErr := sendHostInput(admission.prompt)
					textTyped := fallbackErr == nil
					if fallbackErr == nil {
						time.Sleep(submitEnterGap)
						fallbackErr = sendHostInput("\r")
					}
					if fallbackErr == nil {
						if admission.delivery != nil {
							admission.delivery.delivered = true
						}
						shadow.Reset()
						if strings.TrimSpace(accepted.PlanID) != "" {
							planID := accepted.PlanID
							finishAdmissionWithOutcomeLocked(TerminalMessage{
								Type: "promotion", Role: "FALLBACK", Code: "MISSION_ADMISSION_FALLBACK", ID: admission.inputID,
								Data: fmt.Sprintf("Mission não admitida (%v); continuando com o Lead.", startErr), Prompt: admission.prompt,
							})
							inputMu.Unlock()
							_ = h.nexus.DeleteWorkPlan(context.Background(), planID)
						} else {
							finishAdmissionWithOutcomeLocked(TerminalMessage{
								Type: "promotion", Role: "FALLBACK", Code: "MISSION_ADMISSION_FALLBACK", ID: admission.inputID,
								Data: fmt.Sprintf("Mission não admitida (%v); continuando com o Lead.", startErr), Prompt: admission.prompt,
							})
							inputMu.Unlock()
						}
						if ack := terminalMissionInputAckKind(admission); ack != "" {
							h.acknowledgeTerminalInputDelivery(agentID, admission.delivery, ack, broadcastAdmissionMessage)
						}
						return
					}
					definitelyRejected := fallbackDefinitelyRejected(textTyped, fallbackErr)
					if definitelyRejected {
						promotionCode = "MISSION_ADMISSION_BLOCKED"
					} else {
						promotionCode = "MISSION_ADMISSION_UNKNOWN"
					}
					startErr = fmt.Errorf("fallback delivery could not be confirmed: %w", fallbackErr)
					if admission.delivery != nil {
						if definitelyRejected {
							admission.delivery.rejectAfterMissionPromptClear()
						} else {
							admission.delivery.failed = true
						}
					}
				}
				detail := fmt.Sprintf("Promoção para Mission falhou antes da confirmação de admissão: %v. Fallback Direct desativado por segurança.", startErr)
				if accepted != nil && accepted.AdmissionBlocked {
					detail = fmt.Sprintf("Mission solicitada, mas a admissão foi bloqueada (etapa %s): %v", accepted.AdmissionStage, startErr)
				} else if accepted != nil && strings.TrimSpace(accepted.AdmissionStage) != "" {
					detail = fmt.Sprintf("Mission solicitada, mas a preparação falhou (etapa %s): %v. Fallback Direct desativado por segurança.", accepted.AdmissionStage, startErr)
				}
				finishAdmissionWithOutcomeLocked(TerminalMessage{
					Type: "promotion", Role: "BLOCKED", Code: promotionCode,
					ID: admission.inputID, Data: detail, Prompt: admission.prompt,
				})
				inputMu.Unlock()
				if promotionCode != "MISSION_ADMISSION_UNKNOWN" {
					if ack := terminalMissionInputAckKind(admission); ack != "" {
						h.acknowledgeTerminalInputDelivery(agentID, admission.delivery, ack, broadcastAdmissionMessage)
					}
				}
				return
			}
			finishAdmissionWithOutcomeLocked(TerminalMessage{
				Type: "promotion", Role: "PROMOTED", ID: admission.inputID,
				Data: fmt.Sprintf("Mission %s iniciada.", accepted.RunID), Prompt: admission.prompt,
			})
			inputMu.Unlock()
			if ack := terminalMissionInputAckKind(admission); ack != "" {
				h.acknowledgeTerminalInputDelivery(agentID, admission.delivery, ack, broadcastAdmissionMessage)
			}
			go waitPromotedMission(h.nexus, sess, admission.prompt, accepted)
		}()
	}

	// Only the explicit confirmation control can approve a pending Mission.
	// Navigation stays in the terminal; ordinary input and Ctrl+C cancel the
	// pending choice and continue to the Lead instead of being swallowed.
	answerPromotion := func(data string) bool {
		inputMu.Lock()
		defer inputMu.Unlock()
		if pendingPromotion == "" {
			return false
		}
		if acceptsTerminalPromotion(data) {
			prompt := pendingPromotion
			pendingPromotion = ""
			startPromotion(prompt, false)
			return true
		} else if declinesTerminalPromotion(data) {
			forwardInput("\r")
		} else {
			// Do not consume arbitrary composer text as an implicit refusal.
			// Keep the confirmation open and let the client retain the draft.
			markInputRejected()
			return true
		}
		pendingPromotion = ""
		return true
	}
	answerPromotionInput := func(data string) bool {
		inputMu.Lock()
		defer inputMu.Unlock()
		if pendingPromotion == "" {
			return false
		}
		switch pendingPromotionInputDisposition(data) {
		case promotionInputForward:
			forwardInput(data)
		case promotionInputInterrupt:
			pendingPromotion = ""
			promotionInputBypass = false
			shadow.Reset()
			forwardInput(data)
			_ = safeWriteJSON(TerminalMessage{Type: "promotion", Role: terminalPromotionCanceledRole})
		default:
			// Ordinary terminal input cancels the pending promotion and keeps
			// flowing to the Lead. Only promotion_answer can approve a Mission.
			pendingPromotion = ""
			shadow.Reset()
			promotionInputBypass = !promotionInputHasBoundary(data)
			forwardInput(data)
			_ = safeWriteJSON(TerminalMessage{Type: "promotion", Role: terminalPromotionCanceledRole})
		}
		return true
	}
	cancelPendingPromotion := func(cancelAcceptedMission bool) {
		inputMu.Lock()
		wasPending := pendingPromotion != ""
		pendingPromotion = ""
		if activeAdmission != nil {
			if cancelAcceptedMission {
				activeAdmission.requestCancel(true)
			}
		}
		promotionInputBypass = false
		shadow.Reset()
		inputMu.Unlock()
		if wasPending {
			_ = safeWriteJSON(TerminalMessage{Type: "promotion", Role: terminalPromotionCanceledRole})
		}
	}

	// Only the explicitly enabled interactive Lead needs a Web-side input
	// shadow/sequence coalescer. For direct provider input, do not add a second
	// stateful filter: SessionHost is the final PTY input authority. Stacking
	// timers across WebSocket and host caused delayed, reordered Escape/arrow
	// fragments that could interrupt an active Codex session.
	processTerminalInput := func(data string) {
		if data == "" {
			return
		}
		if (blockedMissionPromptCode != "" || activeAdmission != nil) && isTerminalFocusReport(data) {
			return
		}
		if blockedMissionPromptCode != "" {
			// The original full line is still in the provider PTY. Keep it from
			// being submitted to the Lead until the person explicitly clears or
			// interrupts it, then they can compose a smaller request.
			if data == "\x15" || data == "\x03" {
				blockedMissionPromptCode = ""
				broker.ClearMissionPromptBlocked(agentID, runtimeID)
				shadow.Reset()
				forwardInput(data)
			} else {
				markInputRejected()
				message := "O pedido de Mission continua bloqueado. Use Ctrl+U para limpar a linha ou Ctrl+C para interrompê-la antes de tentar um pedido menor."
				if blockedMissionPromptCode == missionPromptBlockClearUnknown {
					message = "A limpeza do prompt interceptado não foi confirmada. Use Ctrl+U para limpar a linha ou Ctrl+C para interrompê-la antes de continuar."
				}
				_ = safeWriteJSON(TerminalMessage{Type: "promotion", Role: "BLOCKED", Code: blockedMissionPromptCode, Data: message})
			}
			return
		}
		if activeAdmission != nil {
			if activeAdmission.finishing {
				markInputRejected()
				return
			}
			if data == "\x03" {
				activeAdmission.requestCancel(false)
				gen := activeAdmission.generation
				inputID := activeAdmission.inputID
				prompt := activeAdmission.prompt
				inputMu.Unlock()
				broker.PublishMissionAdmissionStatus(agentID, gen, TerminalMessage{
					Type: "promotion", Role: "STARTING", Code: terminalPromotionCancelRequestedCode,
					ID:     inputID,
					Prompt: prompt,
				})
				inputMu.Lock()
			} else {
				markInputRejected()
				activeAdmission.inputPaused = true
				if !activeAdmission.inputNoticeSent {
					activeAdmission.inputNoticeSent = true
					gen := activeAdmission.generation
					inputID := activeAdmission.inputID
					prompt := activeAdmission.prompt
					inputMu.Unlock()
					broker.PublishMissionAdmissionStatus(agentID, gen, TerminalMessage{
						Type: "promotion", Role: "STARTING", Code: "MISSION_ADMISSION_INPUT_PAUSED",
						ID: inputID, Prompt: prompt,
					})
					inputMu.Lock()
				}
			}
			return
		}
		if (h.nexus == nil && h.missionAdmissionStarter == nil) || sess.ProjectID == "" || sess.AgentID == "" || !shadow.Enabled() {
			forwardInput(data)
			return
		}
		if promotionInputBypass {
			forwardInput(data)
			if promotionInputHasBoundary(data) {
				promotionInputBypass = false
				shadow.Reset()
			}
			return
		}
		event := shadow.Consume([]byte(data))
		priorSubmitted := false
		for _, action := range event.Actions {
			wasPriorSubmitted := priorSubmitted
			if action.Submit {
				priorSubmitted = true
			}
			// One WebSocket frame can contain more input after the Enter that
			// started a Mission. Do not forward that tail into the Lead while
			// admission owns the input boundary.
			if activeAdmission != nil {
				shadow.Reset()
				if activeAdmission.inputID != "" && activeAdmission.inputID == activeInputID() {
					activeAdmission.inputRejected = true
				}
				markInputRejected()
				break
			}
			if blockedMissionPromptCode != "" {
				resetInput := string(action.Forward)
				if !action.Submit && (resetInput == "\x15" || resetInput == "\x03") {
					blockedMissionPromptCode = ""
					broker.ClearMissionPromptBlocked(agentID, runtimeID)
					shadow.Reset()
					if !forwardInput(resetInput) {
						break
					}
					continue
				}
				markInputRejected()
				break
			}
			if len(action.Forward) > 0 {
				if !forwardInput(string(action.Forward)) {
					break
				}
			}
			if !action.Submit {
				continue
			}
			line := action.Line
			if activeAdmission != nil {
				markInputRejected()
				break
			}
			if action.Truncated && promotion.IsExplicitMissionRequest(line) {
				if !nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
					if !forwardInput("\r") {
						break
					}
					continue
				}
				blockedMissionPromptCode = missionPromptBlockTooLarge
				broker.MarkMissionPromptBlocked(agentID, runtimeID, blockedMissionPromptCode)
				markInputRejected()
				_ = safeWriteJSON(TerminalMessage{
					Type: "promotion", Role: "BLOCKED", Code: missionPromptBlockTooLarge,
					ID:   activeInputID(),
					Data: "O pedido de Mission excede o limite de captura segura do terminal. O texto completo continua no terminal. Use Ctrl+U para limpar a linha ou Ctrl+C para interrompê-la antes de tentar um pedido menor.",
				})
				continue
			}
			if action.Truncated {
				// A partial shadow is never suitable for delegation or admission.
				// Preserve the exact full PTY line and submit it to its Lead.
				if !forwardInput("\r") {
					break
				}
				continue
			}
			if promotion.IsImmediateSubmitLine(line) {
				if !forwardInput("\r") {
					break
				}
				continue
			}
			if promotion.IsExplicitMissionRequest(line) {
				// With Mission support disabled, preserve ordinary terminal
				// semantics: the Lead still receives the prompt and Enter.
				if nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
					if activeInput != nil && !wasPriorSubmitted {
						activeInput.missionPromptOnly = true
					}
					startPromotion(line, false)
				} else {
					if !forwardInput("\r") {
						break
					}
				}
				continue
			}
			if webInteractiveDelegationMode(sess) == nexus.DelegationOff {
				provider, delegated, delegateErr := h.nexus.ResolveExplicitProviderDelegate(line, sess.ProviderID)
				if delegateErr != nil || !delegated {
					if !forwardInput("\r") {
						break
					}
					continue
				}
				if !forwardInput(clearLineSequence(sess.ProviderID)) {
					break
				}
				_ = safeWriteJSON(TerminalMessage{
					Type: "promotion", Role: "DELEGATED", Code: "PROVIDER_TURN_DELEGATED",
					Data: fmt.Sprintf("Delegando turno explícito para %s sem Mission.", provider),
				})
				go runPromotedSingleTurnDelegate(h.nexus, sess, line, provider)
				continue
			}
			decideCtx, cancelDecision := context.WithTimeout(r.Context(), promotion.InteractiveDecisionTimeout)
			decision, decideErr := promotion.NewPromoter(h.nexus, sess.ProviderID).Decide(decideCtx, sess.ProjectID, line, webInteractiveDelegationMode(sess))
			cancelDecision()
			if decideErr != nil || decision.Action == promotion.KeepWithLead {
				if !forwardInput("\r") {
					break
				}
				continue
			}
			if decision.Action == promotion.Delegate {
				if !forwardInput(clearLineSequence(sess.ProviderID)) {
					break
				}
				_ = safeWriteJSON(TerminalMessage{
					Type: "promotion", Role: "DELEGATED", Code: "PROVIDER_TURN_DELEGATED",
					Data: fmt.Sprintf("Delegando um turno para %s sem criar Mission.", decision.Intent.TaskRequirements.PreferProvider),
				})
				go runPromotedSingleTurnDelegate(h.nexus, sess, line, decision.Intent.TaskRequirements.PreferProvider)
				continue
			}
			if decision.Action == promotion.Ask {
				pendingPromotion = line
				_ = safeWriteJSON(TerminalMessage{Type: "promotion", Data: line, Role: "ASK"})
				continue
			}
			startPromotion(line, !decision.ExplicitMissionRequest)
		}
	}
	// The host is the final mouse gate: keep reports intact here so a TUI
	// that negotiated mouse tracking can receive clicks through xterm.
	inputStream := nexusruntime.NewTerminalInputScrubberAllowMouse(terminalInputCommandWriter(func(data []byte) (int, error) {
		nexusruntime.TraceTerminalBytes(runtimeID, "web.scrubber.output", data)
		inputMu.Lock()
		defer inputMu.Unlock()
		processTerminalInput(string(data))
		return len(data), nil
	}))
	// Never flush incomplete Escape/CSI input into a live provider when this
	// browser detaches. A late timer-generated byte can corrupt the next turn.
	defer func() { _ = inputStream.Close() }()

	// 1. Pump stdout from child process to browser.
	// Use Client.Reader so bytes read ahead while parsing the Attach response
	// are not stranded in its bufio buffer. Protocol frames may share reads with
	// PTY output or span several reads.
	outputQueue := newTerminalOutputQueue(stopChan, func(data string) error {
		return safeWriteJSON(TerminalMessage{Type: "output", Data: data})
	}, stop)
	go func() {
		buf := make([]byte, 2048)
		var parser terminalStreamParser
		var utf8Stream terminalUTF8Stream
		// WebSocket JSON carries strings rather than binary buffers. Reassemble
		// split UTF-8 runes before marshaling; xterm can assemble split ANSI
		// sequences itself, but cannot undo JSON's replacement of invalid UTF-8.
		sendOutput := func(data []byte) bool {
			if output := utf8Stream.Push(data); output != "" {
				return outputQueue.enqueue(output)
			}
			return true
		}
		for {
			select {
			case <-stopChan:
				return
			default:
				_ = rawConn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
				n, err := client.Reader().Read(buf)
				if n > 0 {
					if !dispatchTerminalStreamEvents(parser.push(buf[:n]), sendOutput, terminalControl.dispatchResponse) {
						return
					}
				}
				if err != nil && !strings.Contains(err.Error(), "timeout") {
					var finalOutput strings.Builder
					for _, event := range parser.flush() {
						if event.control {
							terminalControl.dispatchResponse(event.data)
							continue
						}
						if output := utf8Stream.Push(event.data); output != "" {
							finalOutput.WriteString(output)
						}
					}
					if rest := utf8Stream.Flush(); rest != "" {
						finalOutput.WriteString(rest)
					}
					_ = outputQueue.flush(finalOutput.String(), terminalOutputDrainTimeout)
					stop()
					return
				} else if err != nil {
					if !dispatchTerminalStreamEvents(parser.flushIdle(), sendOutput, terminalControl.dispatchResponse) {
						return
					}
				}
			}
		}
	}()
	close(controlReady)

	// Legacy SessionHosts ignore Observe on CmdAttach and hand the first
	// attached stream the implicit writer lease. A passive/VIEW_ONLY browser
	// stream must give that lease back explicitly; epoch 0 is a no-op on hosts
	// that honor Observe and clears only this connection's implicit lease on
	// older hosts. Keep this serialized with promotions through inputMu.
	if clientIdentity.Observe {
		inputMu.Lock()
		if !broker.IsWriter(agentID, ws) {
			if _, releaseErr := terminalControl.send(protocol.CmdLeaseRelease, terminalLeaseCommand{}); releaseErr != nil {
				inputMu.Unlock()
				stop()
				return
			}
		}
		inputMu.Unlock()
	}

	// A socket write only confirms that the request entered the pipe. Wait for
	// SessionHost's correlated response before showing CONTROL to the browser.
	inputMu.Lock()
	effectiveRole := "VIEW_ONLY"
	initialLeaseErr := false
	if broker.IsWriter(agentID, ws) {
		traceDocsCaptureTerminalStage("lease-acquire-pipe-start")
		unlockLease := lockTerminalLease(runtimeID)
		leaseAcquired := broker.IsWriter(agentID, ws)
		var leaseErr error
		if leaseAcquired {
			leaseErr = acquireHostLease()
		}
		unlockLease()
		if leaseAcquired && leaseErr != nil {
			broker.FailWriterAcquire(agentID, ws)
			initialLeaseErr = true
		} else if leaseAcquired && broker.IsWriter(agentID, ws) {
			// Detach or a competing promotion can replace the broker writer while
			// SessionHost is confirming this stream. Do not publish a stale lease.
			effectiveRole = "CONTROL"
		}
		traceDocsCaptureTerminalStage("lease-acquire-pipe-finished")
	}
	traceDocsCaptureTerminalStage("lease-websocket-write-start")
	if initialLeaseErr {
		broker.writeLeaseStatusIfCurrent(agentID, ws, false,
			TerminalMessage{Type: "lease", Role: "VIEW_ONLY"},
			TerminalMessage{
				Type: "error",
				Code: "HOST_LEASE_WRITE_FAILED",
				Data: "Terminal host lease could not be acquired; retry control.",
			},
		)
	} else {
		written := broker.writeLeaseStatusIfCurrent(agentID, ws, effectiveRole == "CONTROL",
			announce(effectiveRole))
		if written {
			traceDocsCaptureTerminalStage("lease-sent")
		} else {
			traceDocsCaptureTerminalStage("lease-write-suppressed-stale")
		}
	}
	inputMu.Unlock()
	if nexusruntime.TerminalTraceEnabled() {
		_ = safeWriteJSON(TerminalMessage{Type: "trace_config", Data: "enabled"})
	}

	// 2. Read WebSocket frames from browser
	alive, stopKeepalive := keepTerminalAlive(ws, terminalPingEvery, terminalPeerWait)
	defer stopKeepalive()
	for {
		alive()
		var msg TerminalMessage
		if err := ws.ReadJSON(&msg); err != nil {
			cancelPendingPromotion(sessionRevokedByServer.Load())
			stop()
			return
		}
		if h.auth != nil && !h.auth.TouchSession(sessionID) {
			cancelPendingPromotion(true)
			stop()
			return
		}
		if !broker.IsWriter(agentID, ws) {
			// Losing a lease clears an unconfirmed promotion choice, but does
			// not cancel a Mission whose input line has already been removed.
			cancelPendingPromotion(false)
		}

		switch msg.Type {
		case "mission_cancel":
			cancelCode := broker.RequestMissionAdmissionCancel(agentID, sessionID, h.auth.SameWebSocketSession)
			if cancelCode != "" {
				_ = safeWriteJSON(TerminalMessage{
					Type: "error", Code: cancelCode,
					Data: "Não há admissão de Mission em andamento para cancelar.",
				})
			}

		case "promotion_answer":
			if broker.IsWriter(agentID, ws) {
				if !answerPromotion(msg.Data) {
					_ = safeWriteJSON(TerminalMessage{
						Type: "promotion",
						Role: terminalPromotionCanceledRole,
						Code: "PROMOTION_EXPIRED",
					})
				}
			}

		case "input":
			// Only explicit interactive Lead promotion uses Web-side buffering.
			// Ordinary Codex input is forwarded unmodified to the host PTY.
			if broker.IsWriter(agentID, ws) && msg.Data != "" {
				receiptClaimed := false
				if msg.ID != "" && h.inputReceipts != nil {
					claim, claimErr := h.claimTerminalInput(r.Context(), agentID, msg.ID, msg.Data)
					if claimErr != nil {
						h.acknowledgeTerminalInput(agentID, msg.ID, "input_rejected", safeWriteJSON)
						continue
					}
					if h.handleTerminalInputReceiptClaim(agentID, msg.ID, claim, safeWriteJSON) {
						continue
					}
					receiptClaimed = claim == store.TerminalInputReceiptClaimed
				}
				nexusruntime.TraceTerminalBytes(runtimeID, "web.websocket.input", []byte(msg.Data))
				delivery := &terminalInputDelivery{id: msg.ID, receiptClaimed: receiptClaimed}
				inputMu.Lock()
				activeInput = delivery
				inputMu.Unlock()
				if answerPromotionInput(msg.Data) {
					inputMu.Lock()
					if activeInput == delivery {
						activeInput = nil
					}
					inputMu.Unlock()
					if ack := terminalInputAckKind(delivery.failed, delivery.rejected); ack != "" {
						h.acknowledgeTerminalInputDelivery(agentID, delivery, ack, safeWriteJSON)
					}
					continue
				}
				dispatchWebTerminalInput(msg.Data, shadow.Enabled(),
					func(raw string) {
						inputMu.Lock()
						defer inputMu.Unlock()
						processTerminalInput(raw)
					},
					func(raw string) { _, _ = inputStream.Write([]byte(raw)) },
				)
				inputMu.Lock()
				if activeInput == delivery {
					activeInput = nil
				}
				inputMu.Unlock()
				// Silence on failure: part of the text may have arrived.
				if ack := terminalInputAckKind(delivery.failed, delivery.rejected); ack != "" && !delivery.deferred {
					h.acknowledgeTerminalInputDelivery(agentID, delivery, ack, safeWriteJSON)
				}
			} else {
				h.acknowledgeTerminalInput(agentID, msg.ID, "input_rejected", safeWriteJSON)
			}

		case "trace":
			if broker.IsWriter(agentID, ws) && nexusruntime.TerminalTraceEnabled() {
				switch msg.Stage {
				case "xterm.ondata", "xterm.filtered":
					nexusruntime.TraceTerminalShape(runtimeID, "web."+msg.Stage, msg.Data, msg.Size)
				}
			}

		case "resize":
			queueTerminalResize(resizeRequests, broker.MayResize(agentID, ws, viewing), msg.Rows, msg.Cols)

		case "lease_acquire":
			inputMu.Lock()
			unlockLease := lockTerminalLease(runtimeID)
			// Checked and taken under the same lock: two devices asking at
			// once must not both find it free.
			if msg.IfFree && broker.HeldElsewhere(agentID, ws, h.auth.SameWebSocketSession) {
				unlockLease()
				inputMu.Unlock()
				broker.writeLeaseStatusIfCurrent(agentID, ws, false,
					TerminalMessage{Type: "lease", Role: "VIEW_ONLY"},
				)
				continue
			}
			if !broker.IsWriter(agentID, ws) {
				sizes.remember()
			}
			acquired, revokedWriter := broker.takeControl(agentID, ws)
			var leaseErr error
			if acquired {
				pendingPromotion = ""
				promotionInputBypass = false
				shadow.Reset()
				blockedMissionPromptCode = broker.MissionPromptBlockCode(agentID, runtimeID)
				leaseErr = acquireHostLease()
			}
			unlockLease()
			inputMu.Unlock()
			if !acquired {
				code := ""
				if broker.MissionAdmissionInProgress(agentID) {
					code = "MISSION_ADMISSION_IN_PROGRESS"
				}
				broker.writeLeaseStatusIfCurrent(agentID, ws, false,
					TerminalMessage{Type: "lease", Role: "VIEW_ONLY", Code: code},
				)
				continue
			}
			if acquired {
				// Write to the exact attached SessionHost stream before
				// granting browser input. The same mutex orders subsequent
				// bytes, so keystrokes cannot overtake this control frame.
				if leaseErr != nil {
					broker.FailWriterAcquire(agentID, ws)
					broker.writeLeaseStatusIfCurrent(agentID, ws, false,
						TerminalMessage{Type: "lease", Role: "VIEW_ONLY"},
						TerminalMessage{
							Type: "error",
							Code: "HOST_LEASE_WRITE_FAILED",
							Data: "Terminal host lease could not be acquired; retry control.",
						},
					)
					broker.notifyRevokedWriter(agentID, revokedWriter)
					continue
				}
				if !broker.IsWriter(agentID, ws) {
					broker.notifyRevokedWriter(agentID, revokedWriter)
					continue // a concurrent takeover superseded this acquisition
				}
				broker.writeLeaseStatusIfCurrent(agentID, ws, true,
					TerminalMessage{Type: "lease", Role: "CONTROL", Acks: true},
				)
				broker.notifyRevokedWriter(agentID, revokedWriter)
			}

		case "lease_release":
			// Releasing control is a transport/lease action, not Mission
			// cancellation. Ctrl+C is the explicit cancellation input; a phone
			// also releases control when it backgrounds or disposes its screen.
			inputMu.Lock()
			releaseEpoch := currentLeaseEpoch
			inputMu.Unlock()
			broker.ReleaseControl(agentID, ws)
			if broker.IsWriter(agentID, ws) {
				continue // this connection regained control while release promoted peers
			}
			if releaseEpoch > 0 {
				releaseErr := sendAttachedTerminalLeaseRelease(terminalControl, releaseEpoch)
				if releaseErr != nil && !isTerminalCommandRejected(releaseErr) {
					terminalControl.close()
				}
			}
			broker.writeLeaseStatusIfCurrent(agentID, ws, false,
				TerminalMessage{Type: "lease", Role: "VIEW_ONLY"},
			)
			sizes.restore(broker.Writer(agentID) != nil)
		}
	}
}

// acknowledgeInput answers only senders that asked by providing an ID. An
// input_ack confirms that Nexus accepted or definitively consumed the frame
// in its input pipeline. Bytes can remain in a scrubber or host input pipeline;
// the ACK does not prove that a provider PTY processed or executed them.
func acknowledgeInput(write func(interface{}) error, id, kind string) {
	if id == "" || len(id) > 64 {
		return
	}
	_ = write(TerminalMessage{Type: kind, ID: id})
}

func terminalInputAckKind(failed, rejected bool) string {
	if failed {
		return ""
	}
	if rejected {
		return "input_rejected"
	}
	return "input_ack"
}

func forwardTerminalInput(writer interface{ Write([]byte) (int, error) }, data string, failed *bool) {
	if writeAttachedTerminalInput(writer, data) != nil {
		*failed = true
	}
}

func missionAdmissionOutcome(featureEnabled bool, result *nexus.DispatchResult) (bool, string) {
	if !featureEnabled || (result != nil && (result.Status == nexus.DispatchRejected || result.FallbackSafe)) {
		return true, "MISSION_ADMISSION_BLOCKED"
	}
	return false, "MISSION_ADMISSION_UNKNOWN"
}

// dispatchWebTerminalInput keeps DIRECT/STICKY_LEAD bytes out of the extra
// Web-side coalescer. Explicit interactive Lead promotion is the only path
// allowed to hold/interpret input before the SessionHost scrubber.
func dispatchWebTerminalInput(data string, interactiveLead bool, direct, promotion func(string)) {
	if data == "" {
		return
	}
	if interactiveLead {
		promotion(data)
		return
	}
	direct(data)
}

func isTerminalFocusReport(data string) bool {
	return data == "\x1b[I" || data == "\x1b[O"
}

type terminalInputCommandWriter func([]byte) (int, error)

func (w terminalInputCommandWriter) Write(data []byte) (int, error) {
	return w(data)
}

func webInteractiveLeadEnabled(sess registry.RuntimeSession) bool {
	return strings.EqualFold(strings.TrimSpace(sess.Labels["nexus.interactive_lead"]), "true")
}

func webInteractiveDelegationMode(sess registry.RuntimeSession) nexus.DelegationMode {
	if !nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
		return nexus.DelegationOff
	}
	mode := nexus.DelegationOff
	if configured := strings.TrimSpace(sess.Labels["nexus.delegation_mode"]); configured != "" {
		mode = nexus.DelegationMode(configured)
	}
	if override := strings.TrimSpace(os.Getenv("NEXUS_DELEGATION_MODE")); override != "" {
		mode = nexus.DelegationMode(override)
	}
	return nexus.NormalizeInteractiveDelegationMode(mode)
}

func clearLineSequence(providerID string) string {
	if provider, ok := providerspec.Get(providerID); ok && provider.ClearLine != "" {
		return provider.ClearLine
	}
	return "\x15"
}

// writeAttachedTerminalInput mirrors the CLI attach path: bytes typed in
// xterm go directly to the attached PTY. CmdInput RPC envelopes on the same
// stream can interfere with the Windows pipe shell/ConPTY input and produce
// an invisible prompt even though the WebSocket remains connected.
// The SessionHost remains the single-writer and input-normalization authority.
func writeAttachedTerminalInput(conn interface{ Write([]byte) (int, error) }, data string) error {
	if data == "" {
		return nil
	}
	if deadlineConn, ok := conn.(interface{ SetWriteDeadline(time.Time) error }); ok {
		if err := deadlineConn.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
			return err
		}
		defer func() { _ = deadlineConn.SetWriteDeadline(time.Time{}) }()
	}
	written, err := conn.Write([]byte(data))
	if err == nil && written != len(data) {
		return io.ErrShortWrite
	}
	return err
}

func sendAttachedLeaseCommandWithRetry(conn *attachedTerminalControl, lease terminalLeaseCommand) error {
	const attempts = 3
	return sendAttachedLeaseCommandWithRetryTimeout(conn, lease, attempts, terminalControlResponseTimeout)
}

func sendAttachedTerminalLeaseRelease(conn *attachedTerminalControl, epoch uint64) error {
	if epoch == 0 {
		return nil
	}
	_, err := conn.send(protocol.CmdLeaseRelease, terminalLeaseCommand{Epoch: epoch})
	return err
}

func sendAttachedLeaseCommandWithRetryTimeout(
	conn *attachedTerminalControl,
	lease terminalLeaseCommand,
	attempts int,
	timeout time.Duration,
) error {
	if attempts < 1 {
		return fmt.Errorf("lease acquisition requires at least one attempt")
	}
	var err error
	for i := 0; i < attempts; i++ {
		_, err = conn.sendWithTimeout(protocol.CmdLeaseAcquire, lease, timeout)
		if err == nil {
			return nil
		}
		if isTerminalCommandRejected(err) {
			return err
		}
		if isTerminalControlUnavailable(err) {
			return err
		}
		if i+1 < attempts {
			time.Sleep(40 * time.Millisecond)
		}
	}
	if err != nil && !isTerminalCommandRejected(err) {
		// The host may process an earlier request after its response timer
		// expires. Closing the attached stream guarantees that any late lease is
		// released when SessionHost observes EOF.
		conn.close()
	}
	return err
}

type terminalLeaseCommand struct {
	Epoch uint64 `json:"epoch"`
}

// MaxProtocolPending bounds incomplete JSON held while waiting for a newline
// before treating the bytes as terminal output.
const MaxProtocolPending = 64 * 1024

// isProtocolControlFrame reports whether data is a Nexus Control RPC request
// or response that must not be shown in the agent terminal.
func isProtocolControlFrame(data []byte) bool {
	return protocol.IsWireControlFrame(data)
}

// scrubProtocolFramesFromOutput removes complete Nexus Control RPC lines from
// a PTY output blob (ring-buffer replay or mixed chunks). Non-protocol text is
// preserved byte-for-byte, including newlines.
func scrubProtocolFramesFromOutput(data string) string {
	if data == "" {
		return ""
	}
	raw := []byte(data)
	var out bytes.Buffer
	for len(raw) > 0 {
		idx := bytes.IndexByte(raw, '\n')
		if idx < 0 {
			if !isProtocolControlFrame(raw) {
				out.Write(raw)
			}
			break
		}
		line := raw[:idx+1]
		raw = raw[idx+1:]
		if isProtocolControlFrame(line) {
			continue
		}
		out.Write(line)
	}
	return out.String()
}

func acceptsTerminalPromotion(answer string) bool {
	answer = normalizeTerminalPromotionAnswer(answer)
	return strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes") ||
		strings.EqualFold(answer, "s") || strings.EqualFold(answer, "sim")
}

type promotionInputDisposition uint8

const (
	promotionInputCancelAndForward promotionInputDisposition = iota
	promotionInputForward
	promotionInputInterrupt
)

func pendingPromotionInputDisposition(data string) promotionInputDisposition {
	if data == "\x03" {
		return promotionInputInterrupt
	}
	if isTerminalNavigationInput(data) {
		return promotionInputForward
	}
	return promotionInputCancelAndForward
}

func isTerminalNavigationInput(data string) bool {
	switch data {
	case "\x1b", "\t", "\x1b[Z", "\x1b[A", "\x1b[B", "\x1b[C", "\x1b[D", "\x1bOA", "\x1bOB", "\x1bOC", "\x1bOD":
		return true
	}
	if len(data) < 3 || data[0] != 0x1b || data[1] != '[' {
		return false
	}
	for i := 2; i < len(data)-1; i++ {
		if data[i] < 0x20 || data[i] > 0x3f {
			return false
		}
	}
	final := data[len(data)-1]
	return final >= 0x40 && final <= 0x7e
}

func promotionInputHasBoundary(data string) bool {
	return strings.ContainsAny(data, "\r\n\x03")
}

func declinesTerminalPromotion(answer string) bool {
	answer = normalizeTerminalPromotionAnswer(answer)
	return strings.EqualFold(answer, "n") || strings.EqualFold(answer, "no") ||
		strings.EqualFold(answer, "nao") || strings.EqualFold(answer, "não")
}

func normalizeTerminalPromotionAnswer(answer string) string {
	answer = strings.TrimSpace(answer)
	answer = strings.TrimPrefix(answer, "\x1b[200~")
	answer = strings.TrimSuffix(answer, "\x1b[201~")
	return strings.TrimSpace(answer)
}
