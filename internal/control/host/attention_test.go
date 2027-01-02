package host

import (
	"bytes"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

func TestAttentionDetectorQuestions(t *testing.T) {
	var mu sync.Mutex
	var gotReason, gotContext, gotTitle string
	var gotState registry.RuntimeState

	detector := NewAttentionDetector("rt-123", "agy", "default", "/workspace/my-project", func(reason, context, dynamicTitle string, state registry.RuntimeState) {
		mu.Lock()
		defer mu.Unlock()
		gotReason = reason
		gotContext = context
		gotTitle = dynamicTitle
		gotState = state
	})

	promptChunk := []byte("\r\n\x1b[33mPor favor, revise o plano. Se estiver de acordo, aprove para iniciarmos a implementação imediata.\x1b[0m\r\n? for shortcuts\r\n")
	detector.ProcessChunk(promptChunk)

	mu.Lock()
	defer mu.Unlock()

	if gotReason != "QUESTION" {
		t.Fatalf("expected reason QUESTION, got %q", gotReason)
	}
	if gotContext == "" || !contains(gotContext, "revise o plano") {
		t.Fatalf("expected context with question phrase, got %q", gotContext)
	}
	if detector.lastPrompt != PromptKindFreeText {
		t.Fatalf("expected prompt_kind free_text, got %q", detector.lastPrompt)
	}
	if gotState != registry.StateWaiting {
		t.Fatalf("expected state WAITING, got %v", gotState)
	}
	if gotTitle == "" || !contains(gotTitle, "my-project") {
		t.Fatalf("expected dynamic title with project, got %q", gotTitle)
	}
}

func TestAttentionDetectorIgnoresShortcutHint(t *testing.T) {
	var gotReason string
	detector := NewAttentionDetector("rt-shortcuts", "codex", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})

	detector.ProcessChunk([]byte("\r\n? for shortcuts\r\n"))
	if gotReason == "QUESTION" {
		t.Fatal("terminal shortcut hint must not be treated as an agent question")
	}
}

func TestAttentionDetectorIgnoresIsolatedYN(t *testing.T) {
	var gotReason string
	detector := NewAttentionDetector("rt-yn-alone", "codex", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})
	detector.ProcessChunk([]byte("\r\n[y/n]\r\n"))
	if gotReason == "QUESTION" {
		t.Fatal("isolated [y/n] must not be treated as a question")
	}
}

func TestAttentionDetectorYNWithQuestion(t *testing.T) {
	var gotReason, gotContext string
	detector := NewAttentionDetector("rt-yn-q", "codex", "default", "/workspace/project", func(reason, context, _ string, _ registry.RuntimeState) {
		gotReason = reason
		gotContext = context
	})
	detector.ProcessChunk([]byte("\r\nDeseja executar a migração? [y/N]\r\n"))
	if gotReason != "QUESTION" {
		t.Fatalf("expected QUESTION, got %q", gotReason)
	}
	if detector.lastPrompt != PromptKindYN {
		t.Fatalf("expected yn, got %q", detector.lastPrompt)
	}
	if !contains(gotContext, "Deseja executar") {
		t.Fatalf("context must include the question, got %q", gotContext)
	}
}

func TestTerminalInputSubmissionRequiresProviderTransitionToClearAttention(t *testing.T) {
	detector := NewAttentionDetector("rt-confirm-input", "codex", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N]\r\n"))
	if detector.lastKind != AttentionNeedsUser {
		t.Fatal("expected a pending approval before operator input")
	}

	sendAttentionTerminalInput(t, detector, []byte("y"))
	if detector.lastKind != AttentionNeedsUser || detector.lastFingerprint == "" {
		t.Fatal("operator input alone must not resolve an approval without provider output")
	}

	detector.ProcessChunk([]byte("\r\nthinking...\r\n"))
	if detector.lastKind != AttentionWorking || detector.lastFingerprint != "" {
		t.Fatal("observed provider output should reconcile the submitted approval")
	}
}

func TestSimultaneousRuntimeQuestionsRemainIndependentAfterAnswer(t *testing.T) {
	ownedRegistry := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	detectors := make([]*AttentionDetector, 0, 2)
	for _, runtimeID := range []string{"rt-attention-a", "rt-attention-b"} {
		if err := ownedRegistry.Register(registry.RuntimeSession{
			RuntimeID: runtimeID, ProviderID: "codex", ProfileID: "default",
			Workspace: "/workspace/project", State: registry.StateRunning,
			ControlLevel: registry.ControlLevelTerminal,
		}); err != nil {
			t.Fatalf("register %s: %v", runtimeID, err)
		}
		detector := NewAttentionDetector(runtimeID, "codex", "default", "/workspace/project", nil)
		detector.SetRegistry(ownedRegistry)
		detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N]\r\n"))
		detectors = append(detectors, detector)
	}

	for _, runtimeID := range []string{"rt-attention-a", "rt-attention-b"} {
		session, ok := ownedRegistry.Get(runtimeID)
		if !ok || session.AttentionKind != AttentionNeedsUser || session.AttentionFingerprint == "" {
			t.Fatalf("simultaneous question not projected for %s: %+v", runtimeID, session)
		}
	}

	sendAttentionTerminalInput(t, detectors[0], []byte("y"))
	first, _ := ownedRegistry.Get("rt-attention-a")
	second, _ := ownedRegistry.Get("rt-attention-b")
	if first.AttentionKind != AttentionNeedsUser || second.AttentionKind != AttentionNeedsUser {
		t.Fatalf("input alone changed simultaneous approvals: first=%+v second=%+v", first, second)
	}

	detectors[0].ProcessChunk([]byte("\r\nthinking...\r\n"))
	first, _ = ownedRegistry.Get("rt-attention-a")
	second, _ = ownedRegistry.Get("rt-attention-b")
	if first.AttentionKind != AttentionWorking || first.State != registry.StateRunning {
		t.Fatalf("provider response did not resolve answered runtime: %+v", first)
	}
	if second.AttentionKind != AttentionNeedsUser || second.State != registry.StateWaiting || second.AttentionFingerprint == "" {
		t.Fatalf("answer to runtime A resolved runtime B: %+v", second)
	}
}

func sendAttentionTerminalInput(t *testing.T, detector *AttentionDetector, input []byte) {
	t.Helper()
	var terminal bytes.Buffer
	host := &SessionHost{
		detector:      detector,
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminal),
	}
	if err := host.writeTerminalInput(input); err != nil {
		t.Fatalf("write operator input: %v", err)
	}
}

func TestAttentionDetectorClearsOnWorkingOutput(t *testing.T) {
	detector := NewAttentionDetector("rt-clear", "codex", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nDeseja executar a migração? [y/N]\r\n"))
	if detector.lastReason != "QUESTION" {
		t.Fatalf("setup failed: %q", detector.lastReason)
	}
	detector.ProcessChunk([]byte("\r\nthinking...\r\n"))
	if detector.lastReason == "QUESTION" {
		t.Fatal("working output must clear QUESTION state")
	}
	if detector.lastKind != AttentionWorking {
		t.Fatalf("expected working kind, got %q", detector.lastKind)
	}
}

func TestAttentionDetectorTaskCompleted(t *testing.T) {
	var mu sync.Mutex
	var gotReason, gotContext, gotTitle string

	detector := NewAttentionDetector("rt-456", "codex", "default", "/workspace/backend-api", func(reason, context, dynamicTitle string, state registry.RuntimeState) {
		mu.Lock()
		defer mu.Unlock()
		gotReason = reason
		gotContext = context
		gotTitle = dynamicTitle
	})

	chunk := []byte("\r\n\x1b[32mTask completed: Authentication endpoints created and all 15 tests pass.\x1b[0m\r\n")
	detector.ProcessChunk(chunk)

	mu.Lock()
	defer mu.Unlock()

	if gotReason != "TASK_COMPLETED" {
		t.Fatalf("expected reason TASK_COMPLETED, got %q", gotReason)
	}
	if gotContext == "" {
		t.Fatal("expected non-empty context")
	}
	if gotTitle == "" || !contains(gotTitle, "backend-api") {
		t.Fatalf("expected dynamic title with project, got %q", gotTitle)
	}
}

func TestAttentionDetectorRecognizesAnchoredFatalFailures(t *testing.T) {
	cases := []string{
		"fatal error: provider crashed",
		"uncaught exception: boom",
		"panic: runtime failure",
		"failure: verification failed",
		"process exited with code 2",
	}
	for _, line := range cases {
		t.Run(line, func(t *testing.T) {
			detector := NewAttentionDetector("rt-fatal", "codex", "default", "/workspace/demo", nil)
			detector.ProcessChunk([]byte("\r\n" + line + "\r\n"))
			if detector.lastReason != "ERROR" || detector.lastKind != AttentionError {
				t.Fatalf("expected live fatal marker to classify as ERROR, got reason=%q kind=%q", detector.lastReason, detector.lastKind)
			}
		})
	}

	detector := NewAttentionDetector("rt-fatal-noise", "codex", "default", "/workspace/demo", nil)
	detector.ProcessChunk([]byte("\r\nThe log said `panic: runtime failure` yesterday\r\n"))
	if detector.lastReason == "ERROR" || detector.lastKind == AttentionError {
		t.Fatal("inline quoted fatal marker must remain narration, not a live error")
	}
}

func TestAttentionDetectorOSNotifyOnlyOnEvidence(t *testing.T) {
	rec := &notify.Recorder{}
	notify.SetDefault(rec)
	t.Cleanup(func() { notify.SetDefault(nil) })

	detector := NewAttentionDetector("rt-notify", "codex", "default", "/workspace/demo", nil)
	detector.ProcessChunk([]byte("\r\n? for shortcuts\r\n"))
	if len(rec.Payloads) != 0 {
		t.Fatalf("shortcut chrome must not OS-notify, got %#v", rec.Payloads)
	}

	detector.ProcessChunk([]byte("\r\nDeseja executar a migração? [y/N]\r\n"))
	if len(rec.Payloads) != 0 {
		t.Fatalf("needs_user must not OS-notify (bus/UI only), got %d payloads", len(rec.Payloads))
	}
	if detector.lastKind != AttentionNeedsUser {
		t.Fatalf("expected needs_user classification, got %q", detector.lastKind)
	}

	detector.ProcessChunk([]byte("\r\nerror: build failed hard\r\n"))
	if len(rec.Payloads) != 1 {
		t.Fatalf("expected one OS notify for agent error, got %d", len(rec.Payloads))
	}

	detector.ProcessChunk([]byte("\r\nerror: build failed hard\r\n"))
	if len(rec.Payloads) != 1 {
		t.Fatalf("same fingerprint must not re-notify, got %d", len(rec.Payloads))
	}
}

func TestAttentionDetectorIgnoresCitedCreateProcessWFailure(t *testing.T) {
	rec := &notify.Recorder{}
	notify.SetDefault(rec)
	t.Cleanup(func() { notify.SetDefault(nil) })

	detector := NewAttentionDetector("rt-fc01-cite", "codex", "default", "/workspace/ai-manager", nil)
	// Exact toast payload shape: agent narration quoting a CI/closure checklist,
	// not a live ConPTY failure on this host.
	chunk := []byte("\r\n15 +| FC-01 | Windows SessionHost / ConPTY startup | STILL_PRESENT | CI run 34646679957 Windows diagnostics includes `CreateProcessW failed: The parameter is incorrect`\r\n")
	detector.ProcessChunk(chunk)
	if detector.lastReason == "ERROR" || detector.lastKind == AttentionError {
		t.Fatalf("cited CreateProcessW failure must not be live ERROR, reason=%q kind=%q", detector.lastReason, detector.lastKind)
	}
	if len(rec.Payloads) != 0 {
		t.Fatalf("cited CI diagnostics must not OS-notify, got %#v", rec.Payloads)
	}

	detector.ProcessChunk([]byte("\r\nthinking...\r\n"))
	detector.ProcessChunk([]byte("\r\nWindows diagnostics includes `CreateProcessW failed: The parameter is incorrect`\r\n"))
	if len(rec.Payloads) != 0 {
		t.Fatalf("inline backtick citation must not OS-notify after fingerprint reset, got %#v", rec.Payloads)
	}
}

func TestAttentionDetectorShellIgnoresInteractivePrompts(t *testing.T) {
	rec := &notify.Recorder{}
	notify.SetDefault(rec)
	t.Cleanup(func() { notify.SetDefault(nil) })

	var gotReason string
	detector := NewAttentionDetector("rt-shell", "shell", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})
	detector.ProcessChunk([]byte("\r\nDo you want to continue? [Y/n]\r\n"))
	if gotReason == "QUESTION" || detector.lastKind == AttentionNeedsUser {
		t.Fatal("project shell must not classify apt/npm-style prompts as needs_user")
	}
	if len(rec.Payloads) != 0 {
		t.Fatalf("shell must not OS-notify, got %#v", rec.Payloads)
	}
	detector.ProcessChunk([]byte("\r\nerror: something broke\r\n"))
	if len(rec.Payloads) != 0 {
		t.Fatalf("shell must not OS-notify on error either, got %#v", rec.Payloads)
	}
}

func TestAttentionDetectorEventsControlLevelDisablesPTYHeuristic(t *testing.T) {
	var gotReason string
	detector := NewAttentionDetector("rt-events", "codex", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})
	detector.SetControlPolicy(registry.ControlLevelEvents, false, "agent-1")
	detector.ProcessChunk([]byte("\r\nDeseja executar a migração? [y/N]\r\n"))
	if gotReason == "QUESTION" || detector.lastKind == AttentionNeedsUser {
		t.Fatal("EVENTS control level must not scrape PTY for needs_user")
	}
}

func TestAttentionDetectorStructuredEventsDisablesPTYHeuristic(t *testing.T) {
	var gotReason string
	detector := NewAttentionDetector("rt-struct", "codex", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})
	detector.SetControlPolicy(registry.ControlLevelTerminal, true, "agent-1")
	detector.ProcessChunk([]byte("\r\nDeseja executar a migração? [y/N]\r\n"))
	if gotReason == "QUESTION" || detector.lastKind == AttentionNeedsUser {
		t.Fatal("structured events adapter must own attention; PTY heuristic must stay off")
	}
}

func TestPtyHeuristicAllowed(t *testing.T) {
	if !ptyHeuristicAllowed("codex", registry.ControlLevelTerminal, false) {
		t.Fatal("codex TERMINAL without structured events should allow PTY fallback")
	}
	if ptyHeuristicAllowed("shell", registry.ControlLevelTerminal, false) {
		t.Fatal("shell must never allow PTY agent heuristic")
	}
	if ptyHeuristicAllowed("codex", registry.ControlLevelAPI, false) {
		t.Fatal("CONTROL_API must not scrape PTY")
	}
	if ptyHeuristicAllowed("codex", registry.ControlLevelTerminal, true) {
		t.Fatal("structured events must disable PTY heuristic")
	}
}

func TestAttentionDetectorIgnoresNumberedListAlone(t *testing.T) {
	var gotReason string
	detector := NewAttentionDetector("rt-list", "codex", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})
	detector.ProcessChunk([]byte("\r\n1. Implement auth middleware\r\n2. Add tests\r\n"))
	if gotReason == "QUESTION" {
		t.Fatal("numbered narration must not be treated as a choice prompt")
	}
}

func TestAttentionDetectorIgnoresReplacementGarbage(t *testing.T) {
	var gotReason string
	detector := NewAttentionDetector("rt-garbage", "codex", "default", "/workspace/project", func(reason, _, _ string, _ registry.RuntimeState) {
		gotReason = reason
	})
	detector.ProcessChunk([]byte("\r\n\uFFFD\uFFFD\uFFFD\uFFFD what next?\r\n"))
	// After sanitization-like filtering, diamond-heavy lines are garbage.
	// Even with a trailing question, majority garbage must not notify.
	detector.ProcessChunk([]byte("\r\n\uFFFD\uFFFD\uFFFD\uFFFD\uFFFD\uFFFD\uFFFD\uFFFD\r\n"))
	if gotReason == "QUESTION" {
		t.Fatal("UTF-8 replacement garbage must not be treated as needs_user")
	}
}

func TestFormatDesktopAttentionBodyFramesYN(t *testing.T) {
	got := formatDesktopAttentionBody(PromptKindYN, "Continue anyway? [y/N]:")
	want := "Um agente pede confirmação (Sim/Não): Continue anyway? [y/N]: — Abra o Nexus e responda no terminal."
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestExtractOSCTitleUsesNewestSequence(t *testing.T) {
	raw := "\x1b]0;first\x07work\x1b]2;Question 1 of 3\x1b\\"
	got := ExtractOSCTitle(raw)
	if got != "Question 1 of 3" {
		t.Fatalf("ExtractOSCTitle=%q, want newest OSC title", got)
	}
}

func TestAttentionDetectorShellAppliesOSCTitle(t *testing.T) {
	var gotTitle string
	detector := NewAttentionDetector("rt-shell-title", "shell", "default", "/workspace/project", func(_, _, dynamicTitle string, _ registry.RuntimeState) {
		gotTitle = dynamicTitle
	})
	detector.ProcessChunk([]byte("\x1b]0;agy · thinking\x07"))
	if gotTitle != "agy · thinking" {
		t.Fatalf("project shell must surface OSC settitle, got %q", gotTitle)
	}
}

func TestAttentionDetectorShellQuestionnaireIsNeedsUser(t *testing.T) {
	detector := NewAttentionDetector("rt-shell-q", "shell", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nQuestion 1 of 2\r\nSelect all that apply\r\n"))
	if detector.lastReason != "QUESTION" || detector.lastKind != AttentionNeedsUser {
		t.Fatalf("AGY questionnaire in project shell must be needs_user, reason=%q kind=%q", detector.lastReason, detector.lastKind)
	}
	if detector.lastPrompt != PromptKindChoice {
		t.Fatalf("expected choice prompt for questionnaire, got %q", detector.lastPrompt)
	}
}

func TestAttentionDetectorAGYQuestionnaireWithLongTUIMenu(t *testing.T) {
	detector := NewAttentionDetector("rt-agy-menu", "agy", "default", "/workspace/agy-project", nil)
	// The question counter can be several rows above the final keyboard
	// instructions, unlike line-based Codex and Claude prompts.
	detector.ProcessChunk([]byte("\r\nQuestion 1 of 3\r\nWhich plan should we implement?\r\n1. Small\r\n2. Medium\r\n3. Large\r\nUse arrow keys to move\r\nPress Enter to select\r\n"))
	if detector.lastKind != AttentionNeedsUser || detector.lastPrompt != PromptKindChoice ||
		detector.lastState != registry.StateWaiting {
		t.Fatalf("AGY multiline questionnaire was not detected: kind=%q prompt=%q state=%q",
			detector.lastKind, detector.lastPrompt, detector.lastState)
	}
	// Selection movement must never clear user attention.
	sendAttentionTerminalInput(t, detector, []byte("\x1b[B"))
	if detector.lastKind != AttentionNeedsUser {
		t.Fatal("arrow navigation cleared an unanswered AGY question")
	}
	sendAttentionTerminalInput(t, detector, []byte("\r"))
	if detector.lastKind != AttentionNeedsUser || detector.lastState != registry.StateWaiting ||
		detector.lastFingerprint == "" {
		t.Fatal("form submission alone must not clear AGY attention")
	}
	detector.ProcessChunk([]byte("\r\nthinking...\r\n"))
	if detector.lastKind != AttentionWorking || detector.lastState != registry.StateRunning || detector.lastFingerprint != "" {
		t.Fatal("provider output must settle the submitted AGY question")
	}
}

func TestAttentionDetectorAGYTTYLogMentionDoesNotTriggerQuestion(t *testing.T) {
	detector := NewAttentionDetector("rt-agy-log", "agy", "default", "/workspace/agy-project", nil)
	detector.ProcessChunk([]byte("\r\nThe task implements `ask_question` support.\r\nChanges pass all tests.\r\n"))
	if detector.lastKind == AttentionNeedsUser {
		t.Fatal("mere AGY API reference should not trigger a user notification")
	}
}

func TestAttentionDetectorYNAnswerWaitsForProviderOutput(t *testing.T) {
	detector := NewAttentionDetector("rt-confirm", "codex", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N]\r\n"))
	if detector.lastKind != AttentionNeedsUser {
		t.Fatal("expected a question")
	}
	sendAttentionTerminalInput(t, detector, []byte("y"))
	if detector.lastKind != AttentionNeedsUser || detector.lastFingerprint == "" {
		t.Fatal("yes/no input alone must not resolve provider approval")
	}
	detector.ProcessChunk([]byte("\r\nthinking...\r\n"))
	if detector.lastKind != AttentionWorking || detector.lastFingerprint != "" {
		t.Fatal("observed provider output should clear the answered prompt")
	}
}

func TestAttentionDetectorEchoedReplyIsNotANewQuestion(t *testing.T) {
	for _, prompt := range []string{"Apagar a pasta dist? [y/N] ", "Delete dist? (y/n): ", "Remove it? yes/no ", "Remove it? [y/N]"} {
		detector := NewAttentionDetector("rt-echo", "codex", "default", "/workspace/project", nil)
		detector.ProcessChunk([]byte("\r\n" + prompt))
		asked := detector.lastFingerprint
		if detector.lastPrompt != PromptKindYN || asked == "" {
			t.Fatalf("%q is not a question", prompt)
		}
		sendAttentionTerminalInput(t, detector, []byte("n\n"))
		detector.ProcessChunk([]byte("n\r\n"))
		if detector.lastFingerprint != asked {
			t.Fatalf("%q: echoing a submitted reply asked again", prompt)
		}
		// The same question right after the reply does need another one.
		detector.ProcessChunk([]byte(prompt))
		again := detector.lastFingerprint
		if detector.lastPrompt != PromptKindYN || again == asked || again == "" {
			t.Fatalf("%q asked again is not a new question", prompt)
		}
		sendAttentionTerminalInput(t, detector, []byte("y\n"))
		detector.ProcessChunk([]byte("y"))
		if detector.lastFingerprint != again {
			t.Fatalf("%q: the second reply asked again", prompt)
		}
		detector.ProcessChunk([]byte("\r\nremoved 3 files\r\n"))
		if detector.lastKind == AttentionNeedsUser {
			t.Fatalf("%q: still waits after the agent went on", prompt)
		}
	}
	detector := NewAttentionDetector("rt-phrase", "codex", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N] "))
	detector.ProcessChunk([]byte("y\r\nok\r\n"))
	if detector.lastKind == AttentionNeedsUser {
		t.Fatal("the answered question was asked again as free text")
	}
}

func TestAttentionDetectorNumberedListWithAskIsChoice(t *testing.T) {
	detector := NewAttentionDetector("rt-choice-ask", "codex", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nSelect an option:\r\n1. Continue\r\n"))
	if detector.lastReason != "QUESTION" {
		t.Fatalf("expected QUESTION for numbered choice under an ask, got %q", detector.lastReason)
	}
	if detector.lastPrompt != PromptKindChoice {
		t.Fatalf("expected choice, got %q", detector.lastPrompt)
	}
}

func TestAttentionDetectorPartialYNReplyDoesNotReviseQuestion(t *testing.T) {
	cases := []struct {
		name  string
		reply string
	}{
		{name: "english yes", reply: "yes"},
		{name: "english no", reply: "no"},
		{name: "portuguese nao", reply: "nao"},
		{name: "portuguese não", reply: "não"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtimeID := "rt-partial-" + strings.ReplaceAll(tc.name, " ", "-")
			ownedRegistry := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
			if err := ownedRegistry.Register(registry.RuntimeSession{
				RuntimeID: runtimeID, ProviderID: "codex", ProfileID: "default",
				Workspace: "/workspace/project", State: registry.StateRunning,
				ControlLevel: registry.ControlLevelTerminal,
			}); err != nil {
				t.Fatalf("register runtime: %v", err)
			}

			detector := NewAttentionDetector(runtimeID, "codex", "default", "/workspace/project", nil)
			detector.SetRegistry(ownedRegistry)
			detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N]"))
			before, ok := ownedRegistry.Get(runtimeID)
			if !ok || before.AttentionRevision == 0 || before.AttentionFingerprint == "" {
				t.Fatalf("question was not registered: %+v", before)
			}

			prefix := ""
			for _, char := range tc.reply {
				prefix += string(char)
				detector.ProcessChunk([]byte(string(char)))
				after, exists := ownedRegistry.Get(runtimeID)
				if !exists || after.AttentionRevision != before.AttentionRevision || after.AttentionFingerprint != before.AttentionFingerprint {
					t.Fatalf("partial reply %q changed the pending question: before=%+v after=%+v", prefix, before, after)
				}
			}
		})
	}
}

func TestAttentionDetectorRepaintAfterTrimKeepsFingerprint(t *testing.T) {
	runtimeID := "rt-repaint-trim"
	ownedRegistry := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	if err := ownedRegistry.Register(registry.RuntimeSession{
		RuntimeID: runtimeID, ProviderID: "codex", ProfileID: "default",
		Workspace: "/workspace/project", State: registry.StateRunning,
		ControlLevel: registry.ControlLevelTerminal,
	}); err != nil {
		t.Fatalf("register runtime: %v", err)
	}
	detector := NewAttentionDetector(runtimeID, "codex", "default", "/workspace/project", nil)
	detector.SetRegistry(ownedRegistry)
	question := "Do you want to proceed? [y/N]"
	detector.ProcessChunk([]byte("\r\n" + question))
	sendAttentionTerminalInput(t, detector, []byte("y\n"))
	detector.ProcessChunk([]byte(" y\r\n" + question))
	firstReask := detector.lastFingerprint
	if firstReask == "" {
		t.Fatal("repeated question did not receive a fingerprint")
	}
	first, _ := ownedRegistry.Get(runtimeID)
	if first.AttentionRevision != 2 {
		t.Fatalf("expected initial prompt and one re-ask, got revision %d", first.AttentionRevision)
	}

	for range 300 {
		detector.ProcessChunk([]byte("\r\n" + question))
	}
	after, _ := ownedRegistry.Get(runtimeID)
	if detector.lastFingerprint != firstReask || after.AttentionRevision != first.AttentionRevision {
		t.Fatalf("repaint/trim changed the pending episode: fingerprint=%q revision=%d", detector.lastFingerprint, after.AttentionRevision)
	}

	sendAttentionTerminalInput(t, detector, []byte("n\n"))
	detector.ProcessChunk([]byte(" n\r\n" + question))
	final, _ := ownedRegistry.Get(runtimeID)
	if detector.lastFingerprint == firstReask || final.AttentionRevision != first.AttentionRevision+1 {
		t.Fatalf("a new answer after buffer trim did not create a new episode: fingerprint=%q revision=%d", detector.lastFingerprint, final.AttentionRevision)
	}
}

func TestAttentionDetectorLongQuestionAndRepaintedHistory(t *testing.T) {
	ownedRegistry := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	runtimeID := "rt-long-repaint"
	if err := ownedRegistry.Register(registry.RuntimeSession{
		RuntimeID: runtimeID, ProviderID: "codex", ProfileID: "default",
		Workspace: "/workspace/project", State: registry.StateRunning,
		ControlLevel: registry.ControlLevelTerminal,
	}); err != nil {
		t.Fatalf("register runtime: %v", err)
	}
	detector := NewAttentionDetector(runtimeID, "codex", "default", "/workspace/project", nil)
	detector.SetRegistry(ownedRegistry)
	question := "Do you want to proceed? " + strings.Repeat("with this detailed operation ", 12) + "[y/N]"
	detector.ProcessChunk([]byte("\r\n" + question))
	initial, _ := ownedRegistry.Get(runtimeID)
	if detector.lastPrompt != PromptKindYN {
		t.Fatal("long prompt was not classified as yes/no")
	}

	sendAttentionTerminalInput(t, detector, []byte("y\n"))
	detector.ProcessChunk([]byte(" y\r\n" + question))
	firstReask := detector.lastFingerprint
	first, _ := ownedRegistry.Get(runtimeID)
	if first.AttentionRevision != initial.AttentionRevision+1 || firstReask == initial.AttentionFingerprint {
		t.Fatalf("long repeated prompt did not advance once: initial=%+v repeated=%+v", initial, first)
	}

	// A full-screen repaint can repeat the answered row but carries no new
	// terminal input event, so it cannot mint another attention revision.
	detector.ProcessChunk([]byte("\r\n" + question + " y\r\n" + question))
	repainted, _ := ownedRegistry.Get(runtimeID)
	if detector.lastFingerprint != firstReask || repainted.AttentionRevision != first.AttentionRevision {
		t.Fatalf("repainted answer history created a false episode: before=%+v after=%+v", first, repainted)
	}
}

func TestAttentionDetectorBackspaceCorrectsYNReply(t *testing.T) {
	detector := NewAttentionDetector("rt-backspace", "codex", "default", "/workspace/project", nil)
	detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N]"))
	question := detector.lastFingerprint
	if question == "" {
		t.Fatal("question was not detected")
	}
	sendAttentionTerminalInput(t, detector, []byte("y\b \bn\n"))
	detector.ProcessChunk([]byte("y\b \bn"))
	if detector.lastFingerprint != question {
		t.Fatalf("editing a reply changed the pending question: %q != %q", detector.lastFingerprint, question)
	}
	detector.ProcessChunk([]byte("\r\nDo you want to proceed? [y/N]"))
	if detector.lastFingerprint == question {
		t.Fatal("new prompt after a corrected answer did not start a new episode")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func TestAttentionDetectorRateLimitBannerDoesNotSpam(t *testing.T) {
	rec := &notify.Recorder{}
	notify.SetDefault(rec)
	t.Cleanup(func() { notify.SetDefault(nil) })

	detector := NewAttentionDetector("rt-ratelimit", "claude", "default", "/workspace/demo", nil)
	detector.ProcessChunk([]byte("\r\nError: 429 Too Many Requests. Try again in 37 minutes.\r\n"))
	if len(rec.Payloads) != 1 {
		t.Fatalf("expected one notification for the first rate-limit banner, got %d", len(rec.Payloads))
	}
	// The provider prints a fresh countdown on every retry of the same
	// episode; none of these may re-notify the user.
	detector.ProcessChunk([]byte("\r\nError: 429 Too Many Requests. Try again in 34 minutes.\r\n"))
	detector.ProcessChunk([]byte("\r\nError: Rate limit exceeded. Retrying automatically.\r\n"))
	if len(rec.Payloads) != 1 {
		t.Fatalf("retry countdown must stay in the same episode, got %d notifications", len(rec.Payloads))
	}
}

func TestAttentionRateLimitFingerprintUsesBucket(t *testing.T) {
	now := time.Date(2026, 12, 9, 18, 5, 0, 0, time.UTC)
	first := errorFingerprintContext(AttentionError, "Error: 429 Too Many Requests. Try again in 37 minutes.", now)
	second := errorFingerprintContext(AttentionError, "Error: 429 Too Many Requests. Try again in 12 minutes.", now.Add(20*time.Minute))
	if first != second {
		t.Fatalf("same bucket must share the fingerprint: %q != %q", first, second)
	}
	later := errorFingerprintContext(AttentionError, "Error: 429 Too Many Requests. Try again in 1 minute.", now.Add(31*time.Minute))
	if later == first {
		t.Fatal("a later bucket must notify again")
	}
	plain := errorFingerprintContext(AttentionError, "error: build failed hard", now)
	if plain != "error: build failed hard" {
		t.Fatalf("non-rate-limit errors keep their exact identity, got %q", plain)
	}
}
