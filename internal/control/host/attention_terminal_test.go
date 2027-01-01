package host

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

// A question answered at the terminal must not take a second answer from the
// phone, which would be typed into whatever the program shows next. And an
// answer must not be glued to text the person has not sent.
func TestAttentionAnswerIsRefusedOnceTheTerminalHasMoved(t *testing.T) {
	for name, tc := range map[string]struct {
		prompt string
		draft  bool
		typed  string
		code   string
	}{
		"untouched":                  {PromptKindYN, false, "", "ATTENTION_RESPONSE_SUBMITTED"},
		"answered at the terminal":   {PromptKindYN, false, "n\r", "ATTENTION_ANSWERED_AT_TERMINAL"},
		"one key answered a menu":    {PromptKindChoice, false, "2", "ATTENTION_ANSWERED_AT_TERMINAL"},
		"only reports and arrows":    {PromptKindChoice, false, "\x1b[B", "ATTENTION_RESPONSE_SUBMITTED"},
		"draft before a free answer": {PromptKindFreeText, true, "", "ATTENTION_INPUT_DRAFT"},
		"draft before a dialog":      {PromptKindYN, true, "", "ATTENTION_RESPONSE_SUBMITTED"},
	} {
		t.Run(name, func(t *testing.T) {
			clientConn, hostConn := net.Pipe()
			defer clientConn.Close()
			defer hostConn.Close()
			writes := &timedWrites{}
			detector := &AttentionDetector{lastKind: AttentionNeedsUser, lastPrompt: tc.prompt}
			host := &SessionHost{
				clients:       map[net.Conn]bool{hostConn: true},
				clientIDs:     make(map[net.Conn]string),
				clientActors:  make(map[net.Conn]string),
				activeWriter:  hostConn,
				detector:      detector,
				inputDraft:    tc.draft,
				terminalInput: nexusruntime.NewTerminalInputScrubber(writes),
			}
			if tc.typed != "" {
				if err := host.writeTerminalInput([]byte(tc.typed)); err != nil {
					t.Fatal(err)
				}
			}
			before := len(writes.data)
			request, err := protocol.NewRequest(protocol.CmdRespondToAttention, protocol.AttentionResponsePayload{Text: "y"})
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() {
				host.handleRPCRequest(hostConn, request)
				close(done)
			}()
			frame, err := bufio.NewReader(clientConn).ReadBytes('\n')
			if err != nil {
				t.Fatal(err)
			}
			<-done
			var response protocol.Response
			if err := json.Unmarshal(frame, &response); err != nil {
				t.Fatal(err)
			}
			got := response.Code
			if !response.OK {
				got = response.Error
			}
			if got != tc.code {
				t.Fatalf("response=%+v, want %s", response, tc.code)
			}
			if !response.OK && len(writes.data) != before {
				t.Fatalf("a refused answer reached the terminal: %q", writes.data)
			}
		})
	}
}
