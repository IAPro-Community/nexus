package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

func TestTerminalHubInputReceiptSuppressesAcknowledgedDuplicates(t *testing.T) {
	receipts, err := store.Open(filepath.Join(t.TempDir(), "terminal-input-receipts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer receipts.Close()

	hub := &TerminalHub{inputReceipts: receipts}
	claim, err := hub.claimTerminalInput(context.Background(), "agent-a", "prompt-1", "review this change")
	if err != nil {
		t.Fatal(err)
	}
	if claim != store.TerminalInputReceiptClaimed {
		t.Fatalf("first client claim=%q want %q", claim, store.TerminalInputReceiptClaimed)
	}

	var frame TerminalMessage
	hub.acknowledgeTerminalInput("agent-a", "prompt-1", "input_ack", func(value interface{}) error {
		frame = value.(TerminalMessage)
		return nil
	})
	if frame.Type != "input_ack" || frame.ID != "prompt-1" {
		t.Fatalf("acknowledgement frame=%+v", frame)
	}

	claim, err = hub.claimTerminalInput(context.Background(), "agent-a", "prompt-1", "review this change")
	if err != nil {
		t.Fatal(err)
	}
	if claim != store.TerminalInputReceiptAcknowledged {
		t.Fatalf("second client claim=%q want %q", claim, store.TerminalInputReceiptAcknowledged)
	}
	frame = TerminalMessage{}
	hub.acknowledgeTerminalInput("agent-a", "prompt-1", "input_ack", func(value interface{}) error {
		frame = value.(TerminalMessage)
		return nil
	})
	if frame.Type != "input_ack" {
		t.Fatalf("confirmed duplicate should acknowledge without writing: %+v", frame)
	}

	claim, err = hub.claimTerminalInput(context.Background(), "agent-a", "pending-1", "possibly partial input")
	if err != nil {
		t.Fatal(err)
	}
	if claim != store.TerminalInputReceiptClaimed {
		t.Fatalf("pending test claim=%q want %q", claim, store.TerminalInputReceiptClaimed)
	}
	claim, err = hub.claimTerminalInput(context.Background(), "agent-a", "pending-1", "possibly partial input")
	if err != nil {
		t.Fatal(err)
	}
	if claim != store.TerminalInputReceiptPending {
		t.Fatalf("ambiguous duplicate=%q want %q", claim, store.TerminalInputReceiptPending)
	}
}

func TestTerminalHubReleasesOnlyDefinitivelyRejectedInputReceipts(t *testing.T) {
	receipts, err := store.Open(filepath.Join(t.TempDir(), "terminal-input-receipts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer receipts.Close()
	hub := &TerminalHub{inputReceipts: receipts}
	ctx := context.Background()
	if _, err := receipts.ClaimTerminalInput(ctx, "agent-a", "rejected", "prompt"); err != nil {
		t.Fatal(err)
	}
	var frames []TerminalMessage
	hub.acknowledgeTerminalInputDelivery("agent-a", &terminalInputDelivery{
		id: "rejected", rejected: true, receiptClaimed: true,
	}, "input_rejected", func(value interface{}) error {
		frames = append(frames, value.(TerminalMessage))
		return nil
	})
	if len(frames) != 1 || frames[0].Type != "input_rejected" {
		t.Fatalf("definitive rejection frames=%+v, want one input_rejected", frames)
	}
	if claim, err := receipts.ClaimTerminalInput(ctx, "agent-a", "rejected", "prompt"); err != nil || claim != store.TerminalInputReceiptClaimed {
		t.Fatalf("definitively rejected receipt retry=(%q,%v), want claimed", claim, err)
	}
	if _, err := receipts.ClaimTerminalInput(ctx, "agent-a", "ambiguous", "partial prompt"); err != nil {
		t.Fatal(err)
	}
	hub.acknowledgeTerminalInputDelivery("agent-a", &terminalInputDelivery{
		id: "ambiguous", failed: true, delivered: true, rejected: true, receiptClaimed: true,
	}, "input_rejected", func(value interface{}) error {
		frames = append(frames, value.(TerminalMessage))
		return nil
	})
	if len(frames) != 1 {
		t.Fatalf("ambiguous delivery emitted an outcome: %+v", frames[1:])
	}
	if claim, err := receipts.ClaimTerminalInput(ctx, "agent-a", "ambiguous", "partial prompt"); err != nil || claim != store.TerminalInputReceiptPending {
		t.Fatalf("ambiguous receipt retry=(%q,%v), want pending", claim, err)
	}
	if _, err := receipts.ClaimTerminalInput(ctx, "agent-a", "cleared-mission", "run mission"); err != nil {
		t.Fatal(err)
	}
	hub.acknowledgeTerminalInputDelivery("agent-a", &terminalInputDelivery{
		id: "cleared-mission", rejected: true, delivered: true, receiptClaimed: true,
		missionPromptOnly: true, missionPromptCleared: true,
	}, "input_rejected", func(value interface{}) error {
		frames = append(frames, value.(TerminalMessage))
		return nil
	})
	if len(frames) != 2 || frames[1].Type != "input_rejected" {
		t.Fatalf("cleared Mission prompt outcome frames=%+v, want one new input_rejected", frames[1:])
	}
	if claim, err := receipts.ClaimTerminalInput(ctx, "agent-a", "cleared-mission", "run mission"); err != nil || claim != store.TerminalInputReceiptClaimed {
		t.Fatalf("cleared prompt receipt retry=(%q,%v), want claimed", claim, err)
	}
}

func TestTerminalMissionInputAckRequiresConfirmedPromptClearWhenFrameWasDelivered(t *testing.T) {
	for _, test := range []struct {
		name          string
		delivery      *terminalInputDelivery
		inputRejected bool
		want          string
	}{
		{
			name: "known rejection after clearing the only Mission line",
			delivery: &terminalInputDelivery{
				delivered: true, rejected: true, missionPromptOnly: true, missionPromptCleared: true,
			},
			inputRejected: true,
			want:          "input_rejected",
		},
		{
			name: "known fallback rejection after the Mission line was cleared",
			delivery: &terminalInputDelivery{
				delivered: true, rejected: true, missionPromptCleared: true,
				definitiveAfterPromptClear: true,
			},
			inputRejected: true,
			want:          "input_rejected",
		},
		{
			name:          "line clear not confirmed",
			delivery:      &terminalInputDelivery{delivered: true, rejected: true, missionPromptOnly: true},
			inputRejected: true,
		},
		{
			name:          "frame also delivered a prior submission",
			delivery:      &terminalInputDelivery{delivered: true, rejected: true},
			inputRejected: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			admission := &terminalMissionAdmission{delivery: test.delivery, inputRejected: test.inputRejected}
			if got := terminalMissionInputAckKind(admission); got != test.want {
				t.Fatalf("ack kind=%q want %q", got, test.want)
			}
		})
	}
}

func TestTerminalHubWithholdsOutcomeWhenAckPersistenceFails(t *testing.T) {
	receipts, err := store.Open(filepath.Join(t.TempDir(), "terminal-input-receipts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer receipts.Close()

	hub := &TerminalHub{inputReceipts: receipts}
	if _, err := hub.claimTerminalInput(context.Background(), "agent-a", "phone-session-1", "possibly delivered command"); err != nil {
		t.Fatal(err)
	}
	if _, err := receipts.DB().ExecContext(context.Background(), `CREATE TRIGGER fail_terminal_receipt_ack
		BEFORE UPDATE ON terminal_input_receipts BEGIN SELECT RAISE(FAIL, 'synthetic receipt persistence failure'); END`); err != nil {
		t.Fatal(err)
	}

	writeCalls := 0
	hub.acknowledgeTerminalInput("agent-a", "phone-session-1", "input_ack", func(interface{}) error {
		writeCalls++
		return nil
	})
	if writeCalls != 0 {
		t.Fatalf("sent %d outcome frames after durable acknowledgement failed", writeCalls)
	}

	claim, err := hub.claimTerminalInput(context.Background(), "agent-a", "phone-session-1", "possibly delivered command")
	if err != nil {
		t.Fatal(err)
	}
	if claim != store.TerminalInputReceiptPending {
		t.Fatalf("receipt after failed acknowledgement=%q want pending", claim)
	}
}

func TestTerminalHubReceiptClaimOutcomesAreConservative(t *testing.T) {
	hub := &TerminalHub{}
	for _, test := range []struct {
		name      string
		claim     store.TerminalInputReceiptClaim
		forward   bool
		wantFrame string
	}{
		{name: "new claim forwards", claim: store.TerminalInputReceiptClaimed, forward: true},
		{name: "acknowledged duplicate confirms", claim: store.TerminalInputReceiptAcknowledged, wantFrame: "input_ack"},
		{name: "pending duplicate stays ambiguous", claim: store.TerminalInputReceiptPending},
		{name: "different payload is definitely rejected", claim: store.TerminalInputReceiptPayloadChange, wantFrame: "input_rejected"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var frame *TerminalMessage
			handled := hub.handleTerminalInputReceiptClaim("agent-a", "input-1", test.claim, func(value interface{}) error {
				message := value.(TerminalMessage)
				frame = &message
				return nil
			})
			if forwarded := !handled; forwarded != test.forward {
				t.Fatalf("forward=%v want %v", forwarded, test.forward)
			}
			if test.wantFrame == "" && frame != nil {
				t.Fatalf("unexpected outcome frame: %+v", *frame)
			}
			if test.wantFrame != "" && (frame == nil || frame.Type != test.wantFrame || frame.ID != "input-1") {
				t.Fatalf("outcome frame=%+v want type=%q id=input-1", frame, test.wantFrame)
			}
		})
	}
}

func TestWebInteractiveLeadRequiresExplicitLabel(t *testing.T) {
	if webInteractiveLeadEnabled(registry.RuntimeSession{}) {
		t.Fatal("missing label must not enable Nexus Lead interception")
	}
	if webInteractiveLeadEnabled(registry.RuntimeSession{Labels: map[string]string{"nexus.interactive_lead": "false"}}) {
		t.Fatal("false label must keep provider-native terminal behavior")
	}
	if !webInteractiveLeadEnabled(registry.RuntimeSession{Labels: map[string]string{"nexus.interactive_lead": "TRUE"}}) {
		t.Fatal("explicit true label must enable the Lead promotion boundary")
	}
}

func TestWebInteractiveDelegationModeFailsClosed(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "")
	if got := webInteractiveDelegationMode(registry.RuntimeSession{}); got != nexus.DelegationOff {
		t.Fatalf("missing web delegation mode=%q want OFF", got)
	}
	if got := webInteractiveDelegationMode(registry.RuntimeSession{Labels: map[string]string{"nexus.delegation_mode": "garbage"}}); got != nexus.DelegationOff {
		t.Fatalf("invalid web delegation mode=%q want OFF", got)
	}
	if got := webInteractiveDelegationMode(registry.RuntimeSession{Labels: map[string]string{"nexus.delegation_mode": "AUTO"}}); got != nexus.DelegationAuto {
		t.Fatalf("explicit web AUTO=%q", got)
	}
}

func TestWebTerminalInputWriterCoalescesSplitSelectorKeys(t *testing.T) {
	var out bytes.Buffer
	stream := nexusruntime.NewTerminalInputScrubber(terminalInputCommandWriter(func(data []byte) (int, error) {
		return out.Write(data)
	}))

	for _, chunk := range [][]byte{
		{0x1b},
		[]byte("[A"),
		{0x1b},
		{'O'},
		{'B'},
	} {
		if _, err := stream.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.Flush(); err != nil {
		t.Fatal(err)
	}

	if got, want := out.String(), "\x1b[A\x1bOB"; got != want {
		t.Fatalf("selector input changed: got %q want %q", got, want)
	}
}

func TestWebTerminalDirectInputNeverEntersPromotionFilter(t *testing.T) {
	var direct bytes.Buffer
	var intercepted bytes.Buffer
	// Fragments include an arrow, Ctrl+C and Enter. Direct Web traffic must
	// reach the SessionHost unchanged; it alone handles PTY coalescing.
	chunks := []string{"\x1b", "[A", "codex", "\x03", "\r"}
	for _, chunk := range chunks {
		dispatchWebTerminalInput(chunk, false, func(raw string) {
			_, _ = direct.WriteString(raw)
		}, func(raw string) {
			_, _ = intercepted.WriteString(raw)
		})
	}
	if got, want := direct.String(), "\x1b[Acodex\x03\r"; got != want {
		t.Fatalf("raw Web input was changed: got %q want %q", got, want)
	}
	if intercepted.Len() != 0 {
		t.Fatal("direct Codex traffic must not reach the promotion path")
	}
}

func TestWebTerminalPromotionInputRequiresExplicitMode(t *testing.T) {
	var direct, promotion bytes.Buffer
	dispatchWebTerminalInput("test\r", true, func(raw string) {
		_, _ = direct.WriteString(raw)
	}, func(raw string) {
		_, _ = promotion.WriteString(raw)
	})
	if direct.Len() != 0 || promotion.String() != "test\r" {
		t.Fatalf("interactive promotion dispatch mismatch: direct=%q promoted=%q", direct.String(), promotion.String())
	}
}

func TestTerminalFocusReportsAreRecognizedWithoutTreatingKeysAsInput(t *testing.T) {
	for _, report := range []string{"\x1b[I", "\x1b[O"} {
		if !isTerminalFocusReport(report) {
			t.Errorf("focus report %q was not recognized", report)
		}
	}
	for _, input := range []string{"", "\x1b[A", "hello", "\x1b[Ihello"} {
		if isTerminalFocusReport(input) {
			t.Errorf("ordinary input %q was recognized as a focus report", input)
		}
	}
}

func TestTerminalInputAckKindKeepsAdmissionOutcomeTruthful(t *testing.T) {
	for _, tc := range []struct {
		name     string
		failed   bool
		rejected bool
		want     string
	}{
		{name: "delivered", want: "input_ack"},
		{name: "known admission rejection", rejected: true, want: "input_rejected"},
		{name: "partial or uncertain write", failed: true, want: ""},
		{name: "failed write takes precedence", failed: true, rejected: true, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := terminalInputAckKind(tc.failed, tc.rejected); got != tc.want {
				t.Fatalf("ack kind=%q want %q", got, tc.want)
			}
		})
	}
}

func TestPendingPromotionInputRequiresExplicitConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want promotionInputDisposition
	}{
		{name: "ordinary text cancels then forwards to the Lead", data: "please", want: promotionInputCancelAndForward},
		{name: "single affirmative letter is not approval", data: "s", want: promotionInputCancelAndForward},
		{name: "enter cannot approve", data: "\r", want: promotionInputCancelAndForward},
		{name: "arrow navigation is forwarded", data: "\x1b[A", want: promotionInputForward},
		{name: "bracketed paste is treated as text", data: "\x1b[200~please\x1b[201~", want: promotionInputCancelAndForward},
		{name: "alt-enter is treated as text", data: "\x1b\r", want: promotionInputCancelAndForward},
		{name: "tab navigation is forwarded", data: "\t", want: promotionInputForward},
		{name: "interrupt is forwarded and cancels the prompt", data: "\x03", want: promotionInputInterrupt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := pendingPromotionInputDisposition(tc.data); got != tc.want {
				t.Fatalf("pending input disposition=%d, want %d", got, tc.want)
			}
		})
	}
	if promotionInputHasBoundary("first character") {
		t.Fatal("ordinary fragments should remain in bypass mode until submission")
	}
	if !promotionInputHasBoundary("remaining text\r") {
		t.Fatal("Enter should finish promotion shadow bypass")
	}
}

func TestMissionAdmissionOutcomeDistinguishesKnownRejectionFromAmbiguity(t *testing.T) {
	for _, tc := range []struct {
		name           string
		featureEnabled bool
		result         *nexus.DispatchResult
		wantRejected   bool
		wantCode       string
	}{
		{
			name:           "disabled feature",
			featureEnabled: false,
			wantRejected:   true,
			wantCode:       "MISSION_ADMISSION_BLOCKED",
		},
		{
			name:           "rejected dispatch",
			featureEnabled: true,
			result:         &nexus.DispatchResult{Status: nexus.DispatchRejected},
			wantRejected:   true,
			wantCode:       "MISSION_ADMISSION_BLOCKED",
		},
		{
			name:           "fallback safe proves no admission",
			featureEnabled: true,
			result:         &nexus.DispatchResult{Status: nexus.DispatchFailed, FallbackSafe: true},
			wantRejected:   true,
			wantCode:       "MISSION_ADMISSION_BLOCKED",
		},
		{
			name:           "unknown dispatch result",
			featureEnabled: true,
			wantRejected:   false,
			wantCode:       "MISSION_ADMISSION_UNKNOWN",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotRejected, gotCode := missionAdmissionOutcome(tc.featureEnabled, tc.result)
			if gotRejected != tc.wantRejected || gotCode != tc.wantCode {
				t.Fatalf("outcome=(%v, %q) want (%v, %q)", gotRejected, gotCode, tc.wantRejected, tc.wantCode)
			}
		})
	}
}

type failEnterWriter struct{}

func (failEnterWriter) Write(data []byte) (int, error) {
	if bytes.Equal(data, []byte("\r")) {
		return 0, io.ErrClosedPipe
	}
	return len(data), nil
}

func TestTerminalEnterWriteFailureDoesNotAcknowledgeInput(t *testing.T) {
	failed := false
	forwardTerminalInput(failEnterWriter{}, "prompt", &failed)
	forwardTerminalInput(failEnterWriter{}, "\r", &failed)
	if !failed {
		t.Fatal("Enter failure must be retained for the input acknowledgement")
	}
	if got := terminalInputAckKind(failed, false); got != "" {
		t.Fatalf("failed Enter must not be acknowledged, got %q", got)
	}
}

func TestWriteAttachedTerminalInputPreservesBytesWithoutRPCFraming(t *testing.T) {
	var out bytes.Buffer
	for _, chunk := range []string{"echo __NEXUS_DOCS_TERMINAL_OK__", "\r", "\x1b[A", "\x03"} {
		if err := writeAttachedTerminalInput(&out, chunk); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := out.String(), "echo __NEXUS_DOCS_TERMINAL_OK__\r\x1b[A\x03"; got != want {
		t.Fatalf("terminal input changed: got %q want %q", got, want)
	}
	if bytes.Contains(out.Bytes(), []byte(`"command":"input"`)) {
		t.Fatal("browser input must never be wrapped as CmdInput JSON")
	}
}

type shortTerminalWriter struct{}

func (shortTerminalWriter) Write(data []byte) (int, error) {
	return len(data) - 1, nil
}

func TestWriteAttachedTerminalInputRejectsShortWrite(t *testing.T) {
	if got := writeAttachedTerminalInput(shortTerminalWriter{}, "hello"); got != io.ErrShortWrite {
		t.Fatalf("short write must be reported, got %v", got)
	}
}

func TestWebMissionDelegationRequiresGlobalOptIn(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	t.Setenv("NEXUS_DELEGATION_MODE", "AUTO")
	if got := webInteractiveDelegationMode(registry.RuntimeSession{}); got != nexus.DelegationOff {
		t.Fatalf("disabled global gate must keep delegation OFF, got %q", got)
	}
}

func TestTerminalPromotionRequiresExactAffirmation(t *testing.T) {
	for _, answer := range []string{"y", "YES\r", " s ", "SiM\n", "\x1b[200~sim\x1b[201~"} {
		if !acceptsTerminalPromotion(answer) {
			t.Errorf("declined %q", answer)
		}
	}
	for _, answer := range []string{"", "n", "no", "simples", "yes\nexit", "sí"} {
		if acceptsTerminalPromotion(answer) {
			t.Errorf("unexpected approval %q", answer)
		}
	}
	for _, answer := range []string{"n", "NO\r", "não", "\x1b[200~nao\x1b[201~"} {
		if !declinesTerminalPromotion(answer) {
			t.Errorf("declined answer not recognized %q", answer)
		}
	}
	for _, answer := range []string{"", "maybe", "simples", "\x1b[200~anything\x1b[201~"} {
		if declinesTerminalPromotion(answer) {
			t.Errorf("unexpected decline %q", answer)
		}
	}
}

func TestTerminalMissionAdmissionCancelStopsDispatchContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	admission := &terminalMissionAdmission{cancel: cancel}
	admission.requestCancel(false)
	if !admission.cancelRequested {
		t.Fatal("cancellation request was not recorded")
	}
	if admission.cancelPrompt {
		t.Fatal("Ctrl+C cancellation should not request prompt recovery")
	}
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatalf("dispatch context was not canceled: %v", ctx.Err())
	}
}

func TestTerminalMissionAdmissionCancellationCanPreservePromptForRecovery(t *testing.T) {
	admission := &terminalMissionAdmission{prompt: "continue the migration"}
	admission.requestCancel(true)
	if !admission.cancelRequested || !admission.cancelPrompt {
		t.Fatalf("explicit control cancellation did not preserve the prompt: %#v", admission)
	}
}

func TestTerminalMissionAdmissionProgressRetainsInputPauseAndPrioritizesCancel(t *testing.T) {
	if got := terminalMissionAdmissionProgressCode(false, false); got != "" {
		t.Fatalf("idle admission progress code=%q", got)
	}
	if got := terminalMissionAdmissionProgressCode(false, true); got != "MISSION_ADMISSION_INPUT_PAUSED" {
		t.Fatalf("paused admission progress code=%q", got)
	}
	if got := terminalMissionAdmissionProgressCode(true, true); got != terminalPromotionCancelRequestedCode {
		t.Fatalf("cancellation must stay visible while input is paused: %q", got)
	}
}

func TestTerminalPromptFallbackRejectsInteractiveControls(t *testing.T) {
	for _, prompt := range []string{"run the current checks", "echo safe"} {
		if !terminalPromptSafeForFallback(prompt) {
			t.Errorf("plain prompt rejected from fallback: %q", prompt)
		}
	}
	for _, prompt := range []string{"complete\tcommand", "first\nsecond", "first\rsecond"} {
		if terminalPromptSafeForFallback(prompt) {
			t.Errorf("interactive or multiline prompt accepted for fallback: %q", prompt)
		}
	}
}
