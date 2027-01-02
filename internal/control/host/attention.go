package host

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const (
	PromptKindNone     = "none"
	PromptKindYN       = "yn"
	PromptKindChoice   = "choice"
	PromptKindFreeText = "free_text"

	AttentionNeedsUser = "needs_user"
	AttentionWorking   = "working"
	AttentionCompleted = "completed"
	AttentionError     = "error"
	AttentionIdle      = "idle"
)

var (
	oscTitleRegex = regexp.MustCompile(`\x1b\][02];([^\x07\x1b]+)(?:\x07|\x1b\\)`)

	chromeLinePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^\?\s*for\s+shortcuts\s*$`),
		regexp.MustCompile(`(?i)^press\s+.+\s+for\s+shortcuts\s*$`),
		regexp.MustCompile(`(?i)^\[?[yn]/?[yn]\]?\s*$`),
		regexp.MustCompile(`(?i)^\([yn]/[yn]\)\s*$`),
	}

	ynTokenPattern = regexp.MustCompile(`(?i)(\[[yY]/[nN]\]|\([yY]/[nN]\)|\byes\s*/\s*no\b|\by\s*/\s*n\b)`)

	// The reply the terminal echoes next to a yes/no question. The line still
	// holds the question, but it is not another one.
	ynTypedReply = regexp.MustCompile(`(?i)(?:\[y/n|\(y/n|\byes\s*/\s*no|\by\s*/\s*n)[\s:?>\])]*(?:\([^()\r\n]{0,48}\)|default\s+[yn])?[\s:?>\])]*(?:yes|ye|y|no|não|nã|nao|na|n|sim|sí|si|s)(?:\s*(?:yes|ye|y|no|não|nã|nao|na|n|sim|sí|si|s))*$`)

	questionPhrasePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)do you want to proceed\?`),
		regexp.MustCompile(`(?i)por favor,?\s*revise o plano`),
		regexp.MustCompile(`(?i)artifact\s+to\s+review`),
		regexp.MustCompile(`(?i)select an option|escolha uma op[çc][ãa]o`),
		regexp.MustCompile(`(?i)waiting for (?:user )?input|aguardando (?:resposta|confirma[çc][ãa]o)`),
		regexp.MustCompile(`(?i)are you sure\?|tem certeza\?`),
		regexp.MustCompile(`(?i)approve\?|aprovar\?`),
		regexp.MustCompile(`(?i)deseja\s+.+\?`),
		regexp.MustCompile(`(?i)would you like\s+.+\?`),
		regexp.MustCompile(`(?i)continue\?\s*$`),
	}

	choicePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)choice\s*\[\d+-\d+\]:`),
		regexp.MustCompile(`(?i)enter\s+(?:a\s+)?(?:number|option)\s*[:=]`),
	}

	// AGY/Antigravity ask_question TUI (questionnaires), not generic shell prompts.
	questionnairePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bask_question\b`),
		regexp.MustCompile(`(?i)question\s+\d+\s+of\s+\d+`),
		regexp.MustCompile(`(?i)pergunta\s+\d+\s+de\s+\d+`),
		regexp.MustCompile(`(?i)question[aá]rio`),
		regexp.MustCompile(`(?i)select all that apply`),
		regexp.MustCompile(`(?i)press\s+(?:space|espaço).{0,40}toggle`),
		regexp.MustCompile(`(?i)space to (?:select|toggle)`),
		regexp.MustCompile(`(?i)^press (?:enter|return) to (?:select|confirm)\b`),
	}

	// Numbered bullets alone are agent narration, not a choice prompt.
	numberedOptionLine = regexp.MustCompile(`(?i)^\s*\d+[\).]\s+\S+`)

	taskCompletedPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^task\s+(?:completed|finished|conclu[ií]da)`),
		regexp.MustCompile(`(?i)^successfully\s+(?:created|updated|built|installed|completed|generated)\b`),
		regexp.MustCompile(`(?i)^all\s+\d+\s+tests?\s+pass`),
		regexp.MustCompile(`(?i)^tudo pronto!|^sucesso!|^finalizado com sucesso`),
	}

	workingPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)thinking\.\.\.|pensando\.\.\.`),
		regexp.MustCompile(`(?i)running command|executando ação`),
		regexp.MustCompile(`(?i)analyzing|analisando`),
		regexp.MustCompile(`(?i)generating|gerando`),
		regexp.MustCompile(`(?i)searching|pesquisando`),
	}

	// Live process failures only: anchored at start of the useful line so
	// agent narration quoting "CreateProcessW failed: …" or checklist rows
	// (FC-01 | … | STILL_PRESENT | CI run …) does not OS-notify.
	errorPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:error|fatal error|uncaught exception|panic):\s+\S+`),
		regexp.MustCompile(`(?i)^(?:failed|failure):\s+\S+`),
		regexp.MustCompile(`(?i)^(?:process )?exited with code [1-9]`),
	}

	errorCitationNoise = []*regexp.Regexp{
		regexp.MustCompile("`"),
		regexp.MustCompile(`\|`),
		regexp.MustCompile(`(?i)\bFC-\d+\b`),
		regexp.MustCompile(`(?i)\bSTILL_PRESENT\b`),
		regexp.MustCompile(`(?i)\bCI\s+run\b`),
	}
)

// ExtractOSCTitle finds the newest OSC 0/2 window title sequence in the raw chunk.
func ExtractOSCTitle(raw string) string {
	matches := oscTitleRegex.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 {
		return ""
	}
	last := matches[len(matches)-1]
	if len(last) > 1 {
		return strings.TrimSpace(last[1])
	}
	return ""
}

// AttentionDetector monitors stream chunks for a runtime session and emits dynamic updates.
// PTY regex is only a TERMINAL-mode fallback: when ControlLevel is EVENTS/CONTROL_API
// (structured provider events), ProcessChunk is a no-op for classification.
type AttentionDetector struct {
	mu                    sync.Mutex
	runtimeID             string
	providerID            string
	foreground            string // agent typed into this shell, if any
	profileID             string
	workspace             string
	projectID             string
	projectName           string
	agentID               string
	controlLevel          registry.ControlLevel
	structuredEvents      bool
	buffer                strings.Builder
	lastState             registry.RuntimeState
	lastReason            string
	lastKind              string
	lastPrompt            string
	lastTitle             string
	lastOSCTitle          string
	oscTail               string
	nativeStatus          bool
	nativeRoot            bool // a report about the agent itself, not a sub-task, was seen
	lastFingerprint       string
	lastYNBaseFingerprint string
	lastYNReaskCount      int
	lastYNConsumedInput   uint64
	ynInputSerial         uint64
	ynInputBuffer         string
	runtimeGeneration     string
	lastUpdateAt          time.Time
	registry              *registry.Registry
	onAttention           func(reason, context, dynamicTitle string, state registry.RuntimeState)
	// The person answering at the terminal closes the question for the phone.
	typing             typedInput
	typedSinceQuestion bool
	askedLine          string // the prompt of the current question
	askedYN            bool
	answered           bool // submitted with Enter, or gone from the screen
}

// NewAttentionDetector creates an attention detector for a session.
func NewAttentionDetector(runtimeID, providerID, profileID, workspace string, onAttention func(reason, context, dynamicTitle string, state registry.RuntimeState)) *AttentionDetector {
	return NewAttentionDetectorWithProject(runtimeID, providerID, profileID, workspace, "", "", onAttention)
}

// NewAttentionDetectorWithProject creates a detector with durable project identity.
func NewAttentionDetectorWithProject(runtimeID, providerID, profileID, workspace, projectID, projectName string, onAttention func(reason, context, dynamicTitle string, state registry.RuntimeState)) *AttentionDetector {
	name := strings.TrimSpace(projectName)
	if name == "" {
		name = filepath.Base(workspace)
	}
	if name == "" || name == "." || name == "/" {
		name = "Project"
	}

	return &AttentionDetector{
		runtimeID:    runtimeID,
		providerID:   providerID,
		profileID:    profileID,
		workspace:    workspace,
		projectID:    projectID,
		projectName:  name,
		controlLevel: registry.ControlLevelTerminal, // default: honest TERMINAL fallback
		lastState:    registry.StateRunning,
		lastKind:     AttentionIdle,
		lastPrompt:   PromptKindNone,
		onAttention:  onAttention,
	}
}

// SetControlPolicy configures whether PTY heuristics may emit agent attention events.
// StructuredEvents=true (or ControlLevel above TERMINAL) disables stdout scraping.
func (d *AttentionDetector) SetControlPolicy(level registry.ControlLevel, structuredEvents bool, agentID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if level != "" {
		d.controlLevel = level
	}
	d.structuredEvents = structuredEvents
	d.agentID = strings.TrimSpace(agentID)
}

// SetRegistry binds durable attention updates to the owning runtime registry.
// The constructor remains backwards-compatible for standalone detector tests;
// those callers fall back to the process registry when no owner is supplied.
func (d *AttentionDetector) SetRegistry(reg *registry.Registry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.registry = reg
}

// AnswerState tells whether someone typed at the terminal since the current
// question appeared, and which kind of question it is.
func (d *AttentionDetector) AnswerState() (typed bool, prompt string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	typed = d.typedSinceQuestion || (d.lastKind == AttentionNeedsUser && d.typing.loneEscape())
	return typed, d.lastPrompt
}

// questionShown and anotherQuestionSince tell whether a second question took
// the place of the one being answered.
func (d *AttentionDetector) questionShown() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.askedLine
}

func (d *AttentionDetector) anotherQuestionSince(asked string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.lastKind == AttentionNeedsUser && d.askedLine != asked
}

// promptLine is the line of a question that stays the same while it is answered.
func promptLine(context string) string {
	line, _, _ := strings.Cut(context, "\n")
	return strings.TrimSpace(strings.TrimSuffix(line, "..."))
}

// withoutEcho drops the lines where an answer was typed after the prompt: they
// are the question already answered, not a new one.
func withoutEcho(text, prompt string) string {
	lines := strings.Split(text, "\n")
	kept := lines[:0]
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) > len(prompt) && strings.HasPrefix(trimmed, prompt) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// ObserveTerminalInput records a complete yes/no answer without clearing the
// pending prompt. A later unanswered prompt can then be distinguished from a
// repaint of the already answered line, even after the output buffer rolls.
func (d *AttentionDetector) ObserveTerminalInput(data []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.typing.holdsText(data) && d.lastKind == AttentionNeedsUser {
		d.typedSinceQuestion = true
	}
	// Enter submits the answer: what is on screen is answered, and whatever the
	// program asks next is another question. Yes/no prompts keep their own count.
	if d.lastKind == AttentionNeedsUser && d.lastPrompt != PromptKindYN && bytes.IndexByte(data, '\r') >= 0 {
		d.answered = true
		d.buffer.Reset()
	}
	if d.lastKind != AttentionNeedsUser || d.lastPrompt != PromptKindYN {
		d.ynInputBuffer = ""
		return
	}

	for _, char := range string(data) {
		switch char {
		case '\r', '\n':
			if isYNAnswer(d.ynInputBuffer) {
				d.ynInputSerial++
			}
			d.ynInputBuffer = ""
		case '\b', 0x7f:
			runes := []rune(d.ynInputBuffer)
			if len(runes) > 0 {
				d.ynInputBuffer = string(runes[:len(runes)-1])
			}
		default:
			if unicode.IsPrint(char) && len([]rune(d.ynInputBuffer)) < 16 {
				d.ynInputBuffer += string(char)
			} else if unicode.IsControl(char) {
				d.ynInputBuffer = ""
			}
		}
	}
}

func isYNAnswer(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "y", "ye", "yes", "n", "na", "nao", "não", "nã", "no", "s", "si", "sí", "sim":
		return true
	default:
		return false
	}
}

// SetRuntimeGeneration binds this detector to one SessionHost incarnation.
// Delayed events from an old host cannot rewrite an equivalent runtime ID.
func (d *AttentionDetector) SetRuntimeGeneration(hostGeneration, providerGeneration int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.runtimeGeneration = fmt.Sprintf("%d:%d", hostGeneration, providerGeneration)
}

// SetForeground names the agent now in front of a shell, or "" when it left.
// Whatever the previous one reported ends with it.
func (d *AttentionDetector) SetForeground(providerID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	reported := d.lastKind != AttentionIdle || d.lastReason != ""
	d.resetLocked()
	d.foreground = providerID
	d.lastState = registry.StateRunning
	if !reported {
		return
	}
	_ = d.ownerRegistry().UpdateAttentionMeta(d.runtimeID, registry.AttentionUpdate{
		State: registry.StateRunning, PromptKind: PromptKindNone, Kind: AttentionIdle,
		Generation: d.runtimeGeneration,
	})
	if d.onAttention != nil {
		d.onAttention("", "", "", registry.StateRunning)
	}
}

// agentLocked is whose reports count: the agent of this session or the one
// typed into this shell. Empty for a plain shell.
func (d *AttentionDetector) agentLocked() string {
	if isShellProvider(d.providerID) {
		return d.foreground
	}
	return d.providerID
}

func (d *AttentionDetector) ownerRegistry() *registry.Registry {
	if d.registry != nil {
		return d.registry
	}
	return registry.DefaultRegistry()
}

// isShellProvider reports Project Shell / non-agent PTYs that must not emit
// interactive attention (needs_user, completed toasts, OS notify).
func isShellProvider(providerID string) bool {
	switch strings.ToLower(strings.TrimSpace(providerID)) {
	case "shell", "project-shell", "project_shell":
		return true
	default:
		return false
	}
}

// ptyHeuristicAllowed is true only for AI agents supervised in TERMINAL mode
// without a structured event adapter. Shell and EVENTS/API levels never scrape.
func ptyHeuristicAllowed(providerID string, level registry.ControlLevel, structuredEvents bool) bool {
	if isShellProvider(providerID) || structuredEvents {
		return false
	}
	switch level {
	case "", registry.ControlLevelTerminal:
		return true
	default:
		return false
	}
}

// ProcessChunk ingests terminal output chunk, analyzes state, and triggers updates when state changes.
func (d *AttentionDetector) ProcessChunk(chunk []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()

	raw := string(chunk)
	// Parse native program-status messages before any PTY heuristics.
	// A native status is a self-report, not a remote-approval contract.
	agent := d.agentLocked()
	if agent != "" {
		d.oscTail += raw
		if len(d.oscTail) > 4096 {
			d.oscTail = d.oscTail[len(d.oscTail)-4096:]
		}
		reports, consumed := parseOSC7501(d.oscTail)
		d.oscTail = d.oscTail[consumed:]
		applied := false
		for _, status := range reports {
			// A child process can also write program-status frames. Never
			// use a child's completion to mark the coding agent as done.
			app := strings.ToLower(status.App)
			provider := strings.ToLower(agent)
			ownsStatus := app == provider ||
				(provider == "agy" && (app == "antigravity" || app == "antigravity-cli")) ||
				(provider == "claude" && app == "claude-code")
			if !ownsStatus {
				continue
			}
			applied = true
			if status.ID == "" {
				d.nativeRoot = true
			} else if (d.nativeRoot || strings.Contains(status.ID, "/")) && status.State != "blocked" {
				// A sub-task that ends does not end the agent's turn. One that
				// asks something still needs the user.
				continue
			}
			d.applyNativeStatusLocked(status, "osc7501", "", nil)
		}
		if d.foreground == "" && (applied || d.nativeStatus) {
			return
		}
	}
	oscTitle := ExtractOSCTitle(raw)
	if oscTitle != "" && !isChromeLine(oscTitle) {
		d.applyOSCTitleLocked(oscTitle)
	}
	if d.foreground != "" {
		return // only what the typed agent reports counts, never its screen
	}

	heuristic := ptyHeuristicAllowed(d.providerID, d.controlLevel, d.structuredEvents)
	shellQuestionnaire := isShellProvider(d.providerID) && !d.structuredEvents
	if !heuristic && !shellQuestionnaire {
		return
	}

	d.buffer.WriteString(raw)

	if d.buffer.Len() > 8192 {
		s := d.buffer.String()
		retained := s[len(s)-4096:]
		d.buffer.Reset()
		d.buffer.WriteString(retained)
	}

	cleanText := stripANSIKeepNewlines(d.buffer.String())
	if d.typedSinceQuestion && d.askedLine != "" && !d.askedYN {
		cleanText = withoutEcho(cleanText, d.askedLine)
	}
	recentLines := recentUsefulLines(cleanText, 2)
	// AGY's ask_question UI redraws the prompt, options and key hints on
	// separate TUI lines, frequently with the actual question outside the
	// last two rows. Expand *only* the explicit questionnaire recognizer.
	// Do not broaden generic free-text/? detection (false positive risk).
	questionnaireLines := recentUsefulLines(cleanText, 14)
	lastLine := ""
	if len(recentLines) > 0 {
		lastLine = recentLines[len(recentLines)-1]
	}

	state := registry.StateRunning
	reason := ""
	kind := AttentionIdle
	promptKind := PromptKindNone
	attentionCtx := ""
	dynamicTitle := ""

	if shellQuestionnaire && !heuristic {
		if ctx, pk := classifyQuestionnaire(questionnaireLines); ctx != "" && pk != PromptKindNone {
			state = registry.StateWaiting
			reason = "QUESTION"
			kind = AttentionNeedsUser
			promptKind = pk
			attentionCtx = truncateRunes(ctx, 200)
			dynamicTitle = oscTitle
			if dynamicTitle == "" {
				dynamicTitle = truncateRunes(attentionCtx, 72)
			}
		} else {
			return
		}
	} else {
		// Newest line wins: working/error/completed clear stale wait prompts
		// still present in the short lookback window.
		if lastLine != "" {
			for _, p := range workingPatterns {
				if p.MatchString(lastLine) {
					state = registry.StateRunning
					reason = "WORKING"
					kind = AttentionWorking
					attentionCtx = lastLine
					dynamicTitle = d.projectName + " · " + truncateRunes(attentionCtx, 48)
					break
				}
			}
		}

		if reason == "" && lastLine != "" && isLiveErrorLine(lastLine) {
			// Printed text never proves that the process ended: see
			// applyNativeStatusLocked. waitProcess records a real exit.
			reason = "ERROR"
			kind = AttentionError
			attentionCtx = lastLine
			dynamicTitle = d.projectName + " · erro"
		}

		if reason == "" && lastLine != "" {
			for _, p := range taskCompletedPatterns {
				if p.MatchString(lastLine) {
					state = registry.StateRunning
					reason = "TASK_COMPLETED"
					kind = AttentionCompleted
					attentionCtx = lastLine
					dynamicTitle = d.projectName + " · concluído"
					break
				}
			}
		}

		if reason == "" {
			if ctx, pk := classifyQuestionnaire(questionnaireLines); ctx != "" && pk != PromptKindNone {
				state = registry.StateWaiting
				reason = "QUESTION"
				kind = AttentionNeedsUser
				promptKind = pk
				attentionCtx = truncateRunes(ctx, 200)
				dynamicTitle = d.projectName + " · " + truncateRunes(attentionCtx, 72)
			} else if ctx, pk := classifyNeedsUser(recentLines); ctx != "" && pk != PromptKindNone {
				state = registry.StateWaiting
				reason = "QUESTION"
				kind = AttentionNeedsUser
				promptKind = pk
				attentionCtx = truncateRunes(ctx, 200)
				dynamicTitle = d.projectName + " · " + truncateRunes(attentionCtx, 72)
			}
		}

		if dynamicTitle == "" {
			if oscTitle != "" && !isChromeLine(oscTitle) {
				dynamicTitle = oscTitle
				attentionCtx = oscTitle
				kind = AttentionWorking
			} else {
				dynamicTitle = d.projectName + " · " + strings.ToUpper(d.providerID)
				kind = AttentionIdle
			}
		}
	}

	fingerprint := ""
	if kind == AttentionNeedsUser || kind == AttentionError {
		episode := errorFingerprintContext(kind, attentionCtx, time.Now())
		if promptKind == PromptKindYN {
			baseFingerprint := attentionFingerprint(d.runtimeID, promptKind, episode)
			if baseFingerprint != d.lastYNBaseFingerprint {
				d.lastYNBaseFingerprint = baseFingerprint
				d.lastYNReaskCount = 0
				d.lastYNConsumedInput = d.ynInputSerial
			} else if d.ynInputSerial > d.lastYNConsumedInput && !ynTypedReply.MatchString(lastLine) {
				d.lastYNReaskCount += int(d.ynInputSerial - d.lastYNConsumedInput)
				d.lastYNConsumedInput = d.ynInputSerial
			}
			if d.lastYNReaskCount > 0 {
				episode += "|again " + strconv.Itoa(d.lastYNReaskCount)
			}
		} else {
			d.lastYNBaseFingerprint = ""
			d.lastYNReaskCount = 0
			d.lastYNConsumedInput = d.ynInputSerial
			d.ynInputBuffer = ""
		}
		fingerprint = attentionFingerprint(d.runtimeID, promptKind, episode)
	} else {
		d.lastYNBaseFingerprint = ""
		d.lastYNReaskCount = 0
		d.lastYNConsumedInput = d.ynInputSerial
		d.ynInputBuffer = ""
	}

	// Same honest wait/error fingerprint = one radar/toast/OS/title mention.
	if fingerprint != "" && fingerprint == d.lastFingerprint && kind == d.lastKind && (!d.answered || kind != AttentionNeedsUser) {
		return
	}
	askedAgain := promptKind == PromptKindYN && fingerprint != d.lastFingerprint
	if !askedAgain && !d.answered && state == d.lastState && reason == d.lastReason && kind == d.lastKind && promptKind == d.lastPrompt && dynamicTitle == d.lastTitle && time.Since(d.lastUpdateAt) < 3*time.Second {
		return
	}

	prevFingerprint := d.lastFingerprint
	if kind != AttentionNeedsUser && d.lastKind == AttentionNeedsUser {
		d.answered = true
	}
	if kind == AttentionNeedsUser && (fingerprint != prevFingerprint || d.answered) {
		// An input box under the question changes its text while the person
		// types: same prompt, same question, until Enter.
		if line := promptLine(attentionCtx); d.answered || line != d.askedLine || askedAgain {
			d.askedLine, d.answered, d.typedSinceQuestion = line, false, false
			d.askedYN = promptKind == PromptKindYN
			if d.typing.loneEscape() {
				d.typing.state = typedPlain
			}
		}
	}
	d.lastState = state
	d.lastReason = reason
	d.lastKind = kind
	d.lastPrompt = promptKind
	d.lastTitle = dynamicTitle
	if fingerprint != "" {
		d.lastFingerprint = fingerprint
	} else if kind != AttentionNeedsUser && kind != AttentionError {
		d.lastFingerprint = ""
	}
	d.lastUpdateAt = time.Now()

	_ = d.ownerRegistry().UpdateAttentionMeta(d.runtimeID, registry.AttentionUpdate{
		State:        state,
		Reason:       reason,
		Context:      attentionCtx,
		PromptKind:   promptKind,
		Kind:         kind,
		Fingerprint:  fingerprint,
		Source:       "INFERRED",
		Generation:   d.runtimeGeneration,
		ProjectID:    d.projectID,
		ProjectName:  d.projectName,
		TaskSummary:  attentionCtx,
		DynamicTitle: dynamicTitle,
	})

	if kind == AttentionNeedsUser && fingerprint != "" && fingerprint != prevFingerprint {
		// Browser/UI consume the bus + registry poll. Skip OS notify here to
		// avoid duplicate desktop + browser toasts for the same question.
		data := map[string]any{
			"project_id":       d.projectID,
			"project_name":     d.projectName,
			"attention_reason": reason,
			"attention_kind":   kind,
			"prompt_kind":      promptKind,
			"context":          attentionCtx,
			"dynamic_title":    dynamicTitle,
			"fingerprint":      fingerprint,
			"source":           "pty_heuristic",
		}
		if d.agentID != "" {
			data["agent_id"] = d.agentID
		}
		events.DefaultBus().Publish(events.NewEvent(
			d.runtimeID,
			d.providerID,
			d.profileID,
			events.EventApprovalRequired,
			"["+d.projectName+"] "+attentionCtx,
			data,
		))
	} else if kind == AttentionError && fingerprint != "" && fingerprint != prevFingerprint {
		_ = notify.Default().Notify(notify.Payload{
			Title:      "Nexus · " + d.projectName,
			Body:       "Erro no terminal: " + attentionCtx + " — Abra o Nexus para revisar.",
			Tag:        fingerprint,
			Category:   notify.CategoryCriticalFailure,
			EpisodeKey: fingerprint,
		})
	} else if reason == "TASK_COMPLETED" {
		data := map[string]any{
			"project_id":       d.projectID,
			"project_name":     d.projectName,
			"attention_reason": reason,
			"attention_kind":   kind,
			"context":          attentionCtx,
			"dynamic_title":    dynamicTitle,
			"source":           "pty_heuristic",
		}
		if d.agentID != "" {
			data["agent_id"] = d.agentID
		}
		events.DefaultBus().Publish(events.NewEvent(
			d.runtimeID,
			d.providerID,
			d.profileID,
			events.EventToolFinished,
			"["+d.projectName+"] "+attentionCtx,
			data,
		))
	}

	if d.onAttention != nil {
		d.onAttention(reason, attentionCtx, dynamicTitle, state)
	}
}

// attentionEvidenceSource describes whether lifecycle or response-submission
// evidence came from a provider, a correlated local adapter, or inference.
func attentionEvidenceSource(source string) string {
	switch source {
	case "acp", "pi_rpc":
		return "AUTHORITATIVE"
	case "acp_response_submitted", "pi_rpc_response_submitted":
		return "SIGNALLED"
	case "osc7501":
		return "SIGNALLED"
	default:
		return "INFERRED"
	}
}

// ApplyProviderSignal ingests a structured provider lifecycle update or a
// correlated response-submitted signal from a native interaction adapter.
func (d *AttentionDetector) ApplyProviderSignal(state, kind, summary, source, interactionID string) {
	d.ApplyProviderSignalWithOptions(state, kind, summary, source, interactionID, nil)
}

// ApplyProviderSignalWithOptions carries exact choices from a structured
// provider protocol. Text scraped from a terminal never enters this path.
func (d *AttentionDetector) ApplyProviderSignalWithOptions(state, kind, summary, source, interactionID string, options []registry.AttentionOption) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch source {
	case "acp", "pi_rpc", "acp_response_submitted", "pi_rpc_response_submitted":
	default:
		return
	}
	summary = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, summary)
	summary = truncateRunes(summary, 320)
	d.applyNativeStatusLocked(oscStatus{State: state, Kind: kind, Message: summary, App: d.providerID}, source, interactionID, options)
}

func (d *AttentionDetector) applyNativeStatusLocked(status oscStatus, source, interactionID string, options []registry.AttentionOption) {
	state := registry.StateRunning
	reason := "WORKING"
	kind := AttentionWorking
	promptKind := PromptKindNone
	context := status.Message
	switch status.State {
	case "blocked":
		state = registry.StateWaiting
		kind = AttentionNeedsUser
		// OSC 7501 signals that an interaction exists, but provides no
		// correlated response protocol: show the question, open the terminal.
		promptKind = "native_status"
		if source != "osc7501" && len(options) > 0 {
			promptKind = PromptKindChoice
		}
		switch status.Kind {
		case "permission":
			reason = "APPROVAL"
		case "auth":
			reason = "AUTH"
		default:
			reason = "QUESTION"
		}
		if context == "" {
			context = "Agent requires your attention in the terminal"
		}
	case "done":
		reason, kind = "TASK_COMPLETED", AttentionCompleted
	case "cancelled":
		reason, kind = "CANCELLED", AttentionIdle
	case "error":
		// The turn failed, not the process. FAILED is final in the registry and
		// would silence every later question of a session that is still open.
		reason, kind = "ERROR", AttentionError
	case "idle":
		reason, kind = "IDLE", AttentionIdle
	}
	agent := d.agentLocked()
	title := d.projectName + " · " + strings.ToUpper(agent)
	if context != "" {
		title = d.projectName + " · " + truncateRunes(context, 72)
	}
	if d.foreground != "" {
		title = "" // the terminal keeps the name it has
	}
	fingerprint := ""
	if kind == AttentionNeedsUser || kind == AttentionError {
		fingerprint = attentionFingerprint(d.runtimeID, promptKind, errorFingerprintContext(kind, context, time.Now()))
		if source != "osc7501" && interactionID != "" {
			fingerprint = attentionFingerprint(d.runtimeID, promptKind, interactionID)
		}
	}
	if fingerprint != "" && fingerprint == d.lastFingerprint && kind == d.lastKind {
		return
	}
	if status.State == "working" && d.lastKind == AttentionWorking && d.nativeStatus {
		return
	}
	previous := d.lastFingerprint
	if kind == AttentionNeedsUser && fingerprint != previous {
		d.typedSinceQuestion = false
	}
	d.nativeStatus = true
	d.lastState, d.lastReason, d.lastKind = state, reason, kind
	d.lastPrompt, d.lastTitle, d.lastFingerprint = promptKind, title, fingerprint
	d.lastUpdateAt = time.Now()
	_ = d.ownerRegistry().UpdateAttentionMeta(d.runtimeID, registry.AttentionUpdate{
		State: state, Reason: reason, Kind: kind, Context: context,
		PromptKind: promptKind, Fingerprint: fingerprint,
		Source: attentionEvidenceSource(source), InteractionID: interactionID,
		Options:    options,
		Generation: d.runtimeGeneration,
		ProjectID:  d.projectID, ProjectName: d.projectName, DynamicTitle: title,
	})
	if kind == AttentionNeedsUser && fingerprint != previous {
		data := map[string]any{
			"project_id":          d.projectID,
			"project_name":        d.projectName,
			"attention_reason":    reason,
			"attention_kind":      kind,
			"prompt_kind":         promptKind,
			"context":             context,
			"dynamic_title":       title,
			"fingerprint":         fingerprint,
			"interaction_id":      interactionID,
			"source":              source,
			"response_capability": "focus_terminal",
		}
		if d.agentID != "" {
			data["agent_id"] = d.agentID
		}
		events.DefaultBus().Publish(events.NewEvent(
			d.runtimeID, agent, d.profileID, events.EventApprovalRequired,
			"["+d.projectName+"] "+context, data,
		))
	}
	if d.onAttention != nil {
		d.onAttention(reason, context, title, state)
	}
}

// applyOSCTitleLocked records the raw terminal settitle (OSC 0/2) without
// scraping agent narration or clearing an active wait/error.
func (d *AttentionDetector) applyOSCTitleLocked(title string) {
	if title == "" || title == d.lastOSCTitle {
		return
	}
	d.lastOSCTitle = title
	_ = d.ownerRegistry().UpdateTitle(d.runtimeID, title)
	if d.onAttention != nil && d.lastKind != AttentionNeedsUser && d.lastKind != AttentionError {
		d.onAttention(d.lastReason, title, title, d.lastState)
	}
}

// Clear resets all internal attention state, buffers, and prompts.
func (d *AttentionDetector) Clear() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.resetLocked()
	d.lastState = registry.StateStopped
}

func (d *AttentionDetector) resetLocked() {
	d.buffer.Reset()
	d.oscTail = ""
	d.lastReason = ""
	d.lastKind = AttentionIdle
	d.lastPrompt = PromptKindNone
	d.lastFingerprint = ""
	d.lastYNBaseFingerprint = ""
	d.lastYNReaskCount = 0
	d.lastYNConsumedInput = d.ynInputSerial
	d.ynInputBuffer = ""
	d.ynInputSerial = 0
	d.nativeStatus = false
	d.nativeRoot = false
	d.typing = typedInput{}
	d.typedSinceQuestion, d.answered, d.askedLine = false, false, ""
}

func classifyQuestionnaire(lines []string) (context string, promptKind string) {
	if len(lines) == 0 {
		return "", PromptKindNone
	}
	// A questionnaire must be visible in the CURRENT terminal repaint,
	// not merely mentioned in a long log or older scrollback. In the
	// fallback PTY path we require an interactive marker within the final
	// 6 useful lines (question counter, selection instructions, or footer).
	// Generic text "ask_question" alone is not a sufficient signal.
	latest := len(lines) - 1
	for i := latest; i >= 0 && latest-i < 6; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || isChromeLine(line) || isGarbageAttentionText(line) {
			continue
		}
		for _, p := range questionnairePatterns {
			if !p.MatchString(line) {
				continue
			}
			// Avoid treating generated prose, code blocks and terminal
			// logs that only *mention* ask_question as live prompts.
			if strings.Contains(line, "`") || strings.Contains(line, "|") {
				continue
			}
			// Prefer the actual numbered question over a "Select all"
			// footer. Both are bounded, sanitized display metadata.
			for j := i; j >= 0 && i-j < 8; j-- {
				candidate := strings.TrimSpace(lines[j])
				if candidate == "" || isGarbageAttentionText(candidate) {
					continue
				}
				if strings.HasPrefix(strings.ToLower(candidate), "question ") ||
					strings.HasPrefix(strings.ToLower(candidate), "pergunta ") {
					return candidate, PromptKindChoice
				}
			}
			return line, PromptKindChoice
		}
	}
	return "", PromptKindNone
}

func withoutTypedReply(line string) string {
	line = strings.TrimSpace(line)
	markers := ynTokenPattern.FindAllStringIndex(line, -1)
	if len(markers) == 0 {
		return line
	}
	marker := markers[len(markers)-1]
	if strings.TrimSpace(line[marker[1]:]) == "" {
		return line
	}
	return strings.TrimSpace(line[:marker[1]])
}

func classifyNeedsUser(lines []string) (context string, promptKind string) {
	if ctx, pk := classifyQuestionnaire(lines); ctx != "" {
		return ctx, pk
	}
	if len(lines) == 0 {
		return "", PromptKindNone
	}
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if isChromeLine(line) || isGarbageAttentionText(line) {
			continue
		}
		filtered = append(filtered, line)
	}
	if len(filtered) == 0 {
		return "", PromptKindNone
	}

	last := filtered[len(filtered)-1]
	prev := ""
	if len(filtered) > 1 {
		prev = filtered[len(filtered)-2]
	}
	last = withoutTypedReply(last)
	if withoutTypedReply(prev) != prev {
		prev = "" // answered: what follows is the agent's reaction
	}

	// yn only when a real question phrase shares the line or the line above.
	if ynTokenPattern.MatchString(last) {
		ask := last
		if !hasQuestionContent(last) && prev != "" && hasQuestionContent(prev) {
			ask = prev + " " + last
		}
		if hasQuestionContent(ask) && !isGarbageAttentionText(ask) {
			return strings.TrimSpace(ask), PromptKindYN
		}
		return "", PromptKindNone
	}

	for _, p := range choicePatterns {
		if p.MatchString(last) || (prev != "" && p.MatchString(prev)) {
			ctx := last
			if prev != "" && !hasQuestionContent(last) {
				ctx = prev + "\n" + last
			}
			if isGarbageAttentionText(ctx) {
				return "", PromptKindNone
			}
			return strings.TrimSpace(ctx), PromptKindChoice
		}
	}

	// Numbered list only counts as choice when paired with an explicit ask above.
	if numberedOptionLine.MatchString(last) {
		if prev != "" && (strings.Contains(prev, "?") || looksLikeChoicePrompt(prev) || matchesQuestionPhrase(prev)) {
			ctx := strings.TrimSpace(prev + "\n" + last)
			if !isGarbageAttentionText(ctx) {
				return ctx, PromptKindChoice
			}
		}
		return "", PromptKindNone
	}

	for _, p := range questionPhrasePatterns {
		if p.MatchString(last) {
			if isGarbageAttentionText(last) {
				return "", PromptKindNone
			}
			return last, PromptKindFreeText
		}
		if prev != "" && p.MatchString(prev) {
			ctx := strings.TrimSpace(prev + "\n" + last)
			if isGarbageAttentionText(ctx) {
				return "", PromptKindNone
			}
			return ctx, PromptKindFreeText
		}
	}

	// Free-text wait only when the last useful line is a clear interrogative sentence.
	if looksLikeQuestionSentence(last) && !isGarbageAttentionText(last) {
		return last, PromptKindFreeText
	}
	return "", PromptKindNone
}

func looksLikeChoicePrompt(line string) bool {
	trimmed := strings.TrimSpace(line)
	for _, p := range choicePatterns {
		if p.MatchString(trimmed) {
			return true
		}
	}
	lower := strings.ToLower(trimmed)
	return strings.Contains(lower, "select") ||
		strings.Contains(lower, "escolha") ||
		strings.Contains(lower, "choose") ||
		strings.Contains(lower, "option")
}

func matchesQuestionPhrase(line string) bool {
	for _, p := range questionPhrasePatterns {
		if p.MatchString(line) {
			return true
		}
	}
	return false
}

// isGarbageAttentionText rejects TUI noise that is not a readable human prompt
// (UTF-8 replacement diamonds, box-drawing chrome). Readable short prompts
// (e.g. "OK? [y/N]") are left for the other classifiers.
func isGarbageAttentionText(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return true
	}
	letters := 0
	garbage := 0
	for _, r := range trimmed {
		switch {
		case unicode.IsLetter(r):
			letters++
		case r == '\uFFFD':
			garbage++
		case r >= 0x2500 && r <= 0x257F: // box drawing
			garbage++
		case r >= 0x2580 && r <= 0x259F: // block elements
			garbage++
		case r >= 0x25A0 && r <= 0x25FF: // geometric shapes often used as TUI chrome
			garbage++
		}
	}
	if garbage == 0 {
		return false
	}
	if letters < 8 {
		return true
	}
	if garbage >= letters/2 {
		return true
	}
	return false
}

func recentUsefulLines(cleanText string, limit int) []string {
	lines := strings.Split(cleanText, "\n")
	out := make([]string, 0, limit)
	for i := len(lines) - 1; i >= 0 && len(out) < limit; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || isChromeLine(trimmed) {
			continue
		}
		out = append([]string{trimmed}, out...)
	}
	return out
}

func isChromeLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return true
	}
	for _, p := range chromeLinePatterns {
		if p.MatchString(trimmed) {
			return true
		}
	}
	return false
}

// isLiveErrorLine reports whether the last useful PTY line is a real process
// failure (error:/failed:/exited with code N) rather than agent narration that
// quotes those tokens inside backticks, markdown tables, or CI checklist rows.
func isLiveErrorLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	for _, p := range errorCitationNoise {
		if p.MatchString(trimmed) {
			return false
		}
	}
	for _, p := range errorPatterns {
		if p.MatchString(trimmed) {
			return true
		}
	}
	return false
}

func hasQuestionContent(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}
	withoutYN := ynTokenPattern.ReplaceAllString(trimmed, " ")
	withoutYN = strings.TrimSpace(withoutYN)
	if withoutYN == "" {
		return false
	}
	letters := 0
	for _, r := range withoutYN {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 8 || strings.Contains(withoutYN, "?")
}

func looksLikeQuestionSentence(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasSuffix(trimmed, "?") {
		return false
	}
	if isChromeLine(trimmed) {
		return false
	}
	letters := 0
	for _, r := range trimmed {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 12
}

func truncateRunes(s string, max int) string {
	runes := []rune(strings.TrimSpace(s))
	if max <= 0 || len(runes) <= max {
		return string(runes)
	}
	if max <= 3 {
		return string(runes[:max])
	}
	return string(runes[:max-3]) + "..."
}

func attentionFingerprint(runtimeID, promptKind, context string) string {
	norm := strings.ToLower(strings.Join(strings.Fields(context), " "))
	sum := sha256.Sum256([]byte(runtimeID + "|" + promptKind + "|" + norm))
	return hex.EncodeToString(sum[:8])
}

// rateLimitBannerPattern detects provider rate-limit banners. Their text
// carries a volatile retry countdown or reset clock ("Try again in 37
// minutes"), so hashing the exact line would mint a new fingerprint on every
// retry and re-notify the user for the same episode.
var rateLimitBannerPattern = regexp.MustCompile(`(?i)\b429\b|too many requests|rate limit`)

// rateLimitFingerprintBucket coalesces one provider rate-limit episode into a
// bounded window: repeats inside the bucket stay silent, and a real recurrence
// after it notifies again.
const rateLimitFingerprintBucket = 30 * time.Minute

// errorFingerprintContext replaces a rate-limit banner with a stable bucket
// key. The notification body still shows the honest line; only the dedupe
// identity is canonicalized.
func errorFingerprintContext(kind, context string, now time.Time) string {
	if kind != AttentionError || !rateLimitBannerPattern.MatchString(context) {
		return context
	}
	bucket := now.Unix() / int64(rateLimitFingerprintBucket/time.Second)
	return "rate-limit-bucket-" + strconv.FormatInt(bucket, 10)
}

func formatDesktopAttentionBody(promptKind, context string) string {
	ctx := strings.Join(strings.Fields(strings.TrimSpace(context)), " ")
	if ctx == "" {
		return ""
	}
	lead := "Um agente espera sua resposta"
	switch promptKind {
	case PromptKindYN:
		lead = "Um agente pede confirmação (Sim/Não)"
	case PromptKindChoice:
		lead = "Um agente pede uma escolha"
	}
	return lead + ": " + ctx + " — Abra o Nexus e responda no terminal."
}

// stripANSIKeepNewlines removes CSI/OSC chrome but keeps line breaks so the
// classifier can inspect only the last useful lines fail-closed.
func stripANSIKeepNewlines(str string) string {
	out := make([]byte, 0, len(str))
	inEsc := false
	for i := 0; i < len(str); i++ {
		c := str[i]
		if c == 0x1b {
			inEsc = true
			continue
		}
		if inEsc {
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '~' {
				inEsc = false
			}
			continue
		}
		switch c {
		case '\n', '\t':
			out = append(out, c)
		case '\r':
			if i+1 < len(str) && str[i+1] == '\n' {
				continue
			}
			if lineStart := bytes.LastIndexByte(out, '\n') + 1; lineStart < len(out) {
				out = out[:lineStart]
			}
		case '\b':
			if lineStart := bytes.LastIndexByte(out, '\n') + 1; lineStart < len(out) {
				_, size := utf8.DecodeLastRune(out[lineStart:])
				out = out[:len(out)-size]
			}
		default:
			if c >= 32 {
				out = append(out, c)
			}
		}
	}
	return string(out)
}
