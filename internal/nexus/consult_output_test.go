package nexus

import (
	"strings"
	"testing"
)

const claudeStream = `{"type":"system","subtype":"init","tools":["Read"]}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"private"}}}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"/p/notes.txt"}}]}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"O valor "}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"é 4711."}}}
`

// A question without a terminal shows what the CLI is doing, in words: never
// the raw event lines, the thinking, or the prompt.
func TestConsultProgressReadsTheCLIsEvents(t *testing.T) {
	if got := consultProgress("claude", claudeStream+`{"type":"stream_ev`); got != "· Read notes.txt\nO valor é 4711." {
		t.Fatalf("claude progress = %q", got)
	}
	codex := `Reading additional input from stdin...
{"type":"thread.started","thread_id":"t"}
{"type":"item.started","item":{"type":"command_execution","command":"rg valor"}}
{"type":"item.completed","item":{"type":"command_execution","command":"rg valor","aggregated_output":"secret"}}
{"type":"item.completed","item":{"type":"reasoning","text":"private"}}
{"type":"item.completed","item":{"type":"agent_message","text":"É 4711."}}
`
	if got := consultProgress("codex", codex); got != "$ rg valor\nÉ 4711." {
		t.Fatalf("codex progress = %q", got)
	}
	if got := consultProgress("opencode", "\x1b[32mlendo\x1b[0m\n"); got != "lendo" {
		t.Fatalf("plain progress = %q", got)
	}
	long := consultProgress("opencode", strings.Repeat("ç", 40000))
	if len([]rune(long)) != consultProgressRunes {
		t.Fatalf("progress is not bounded: %d", len([]rune(long)))
	}
}

func TestConsultAnswerComesFromTheLastEvent(t *testing.T) {
	stream := claudeStream + `{"type":"result","subtype":"success","is_error":false,"result":"O valor é 4711."}` + "\n"
	if got := consultAnswer("claude", stream, ""); got != "O valor é 4711." {
		t.Fatalf("claude answer = %q", got)
	}
	// Without the closing event there is no answer to hand over.
	if got := consultAnswer("claude", claudeStream, ""); got != "" {
		t.Fatalf("unfinished answer = %q", got)
	}
	failed := `{"type":"result","is_error":true,"result":"API Error: 529 overloaded"}` + "\n"
	if got := consultAnswer("claude", failed, ""); got != "" {
		t.Fatalf("an error is not an answer: %q", got)
	}
	if got := consultSaid("claude", failed); got != "API Error: 529 overloaded" {
		t.Fatalf("claude error = %q", got)
	}
	codex := `{"type":"turn.failed","error":{"message":"stream disconnected"}}` + "\n"
	if got := consultSaid("codex", codex); got != "stream disconnected" {
		t.Fatalf("codex error = %q", got)
	}
	if got := consultSaid("codex", "Error: not logged in\n"); got != "Error: not logged in\n" {
		t.Fatalf("plain error = %q", got)
	}
}
