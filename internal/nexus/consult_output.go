package nexus

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/security"
)

// consultProgressRunes bounds what is kept of a turn still running.
const consultProgressRunes = 16_000

var ansiSequence = regexp.MustCompile(`\x1b(\[[0-9;?]*[A-Za-z]|\][^\x07]*\x07)`)

// consultEvent is the part of the JSON lines of claude and codex used here.
type consultEvent struct {
	Type    string `json:"type"`
	IsError bool   `json:"is_error"`
	Result  string `json:"result"`
	Message any    `json:"message"`
	Error   struct {
		Message string `json:"message"`
	} `json:"error"`
	Event struct {
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
	Item struct {
		Type    string `json:"type"`
		Text    string `json:"text"`
		Command string `json:"command"`
	} `json:"item"`
}

func consultEvents(output string) []consultEvent {
	var events []consultEvent
	for _, line := range strings.Split(output, "\n") {
		var event consultEvent
		// A line still being written does not parse yet.
		if strings.HasPrefix(line, "{") && json.Unmarshal([]byte(line), &event) == nil {
			events = append(events, event)
		}
	}
	return events
}

// consultProgress is what a question still running has printed, in words.
func consultProgress(providerID, output string) string {
	text := &strings.Builder{}
	line := func(value string) {
		if text.Len() > 0 && !strings.HasSuffix(text.String(), "\n") {
			text.WriteByte('\n')
		}
		text.WriteString(value + "\n")
	}
	switch providerID {
	case "claude":
		for _, event := range consultEvents(output) {
			switch event.Type {
			case "stream_event":
				if event.Event.Delta.Type == "text_delta" {
					text.WriteString(event.Event.Delta.Text)
				}
			case "assistant":
				for _, used := range claudeToolUses(event.Message) {
					line("· " + used)
				}
			}
		}
	case "codex":
		for _, event := range consultEvents(output) {
			switch {
			case event.Type == "item.started" && event.Item.Type == "command_execution":
				line("$ " + event.Item.Command)
			case event.Type == "item.completed" && event.Item.Type == "agent_message":
				line(event.Item.Text)
			}
		}
	default:
		text.WriteString(ansiSequence.ReplaceAllString(output, ""))
	}
	// Before the cut: half a secret no longer looks like one.
	runes := []rune(strings.TrimSpace(security.Redact(text.String())))
	if len(runes) > consultProgressRunes {
		runes = runes[len(runes)-consultProgressRunes:]
	}
	return string(runes)
}

// claudeToolUses names what each tool call of a message reads.
func claudeToolUses(message any) []string {
	body, _ := message.(map[string]any)
	content, _ := body["content"].([]any)
	var uses []string
	for _, part := range content {
		block, _ := part.(map[string]any)
		if block["type"] != "tool_use" {
			continue
		}
		name, _ := block["name"].(string)
		input, _ := block["input"].(map[string]any)
		if file, _ := input["file_path"].(string); file != "" {
			name += " " + filepath.Base(file)
		} else if pattern, _ := input["pattern"].(string); pattern != "" {
			name += " " + pattern
		}
		uses = append(uses, name)
	}
	return uses
}

// consultAnswer is the answer of a finished question: the file codex writes, the
// closing event of claude, or what any other CLI printed.
func consultAnswer(providerID, output, answerFile string) string {
	if answerFile != "" {
		data, err := os.ReadFile(answerFile)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(data))
	}
	if providerID == "claude" {
		for _, event := range consultEvents(output) {
			if event.Type == "result" && !event.IsError {
				return strings.TrimSpace(event.Result)
			}
		}
		return ""
	}
	return strings.TrimSpace(output)
}

// consultSaid is what the CLI said about a failure. The events of claude and
// codex are never handed over: they carry what the turn read.
func consultSaid(providerID, output string) string {
	if providerID != "claude" && providerID != "codex" {
		return output
	}
	said := ""
	for _, event := range consultEvents(output) {
		switch {
		case event.Type == "result" && event.IsError:
			said = event.Result
		case event.Error.Message != "":
			said = event.Error.Message
		case event.Type == "error":
			if message, ok := event.Message.(string); ok {
				said = message
			}
		}
	}
	if said != "" {
		return said
	}
	var plain []string
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "{") && strings.TrimSpace(line) != "" {
			plain = append(plain, line)
		}
	}
	return strings.Join(plain, "\n")
}
