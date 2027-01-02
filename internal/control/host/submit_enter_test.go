package host

import (
	"bufio"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

type timedWrites struct {
	data []string
	at   []time.Time
}

func (w *timedWrites) Write(p []byte) (int, error) {
	w.data = append(w.data, string(p))
	w.at = append(w.at, time.Now())
	return len(p), nil
}

// A program that reads the text and the Enter at once takes the Enter as part
// of a paste and does not submit (observed with Codex 0.180). And the terminal
// Enter is a carriage return: a line feed only adds a line.
func TestSubmittedTextIsFollowedByASeparateEnter(t *testing.T) {
	prompt, err := protocol.NewRequest(protocol.CmdSubmitPrompt, protocol.SubmitPromptPayload{Prompt: "run the checks\n"})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := protocol.NewRequest(protocol.CmdRespondToAttention, protocol.AttentionResponsePayload{Text: "y"})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		request protocol.Request
		want    []string
	}{
		"prompt":           {prompt, []string{"run the checks", "\r"}},
		"attention answer": {answer, []string{"y", "\r"}},
	} {
		t.Run(name, func(t *testing.T) {
			clientConn, hostConn := net.Pipe()
			defer clientConn.Close()
			defer hostConn.Close()
			writes := &timedWrites{}
			host := &SessionHost{
				clients:       map[net.Conn]bool{hostConn: true},
				clientIDs:     make(map[net.Conn]string),
				clientActors:  make(map[net.Conn]string),
				activeWriter:  hostConn,
				terminalInput: nexusruntime.NewTerminalInputScrubber(writes),
			}
			done := make(chan struct{})
			go func() {
				host.handleRPCRequest(hostConn, tc.request)
				close(done)
			}()
			if _, err := bufio.NewReader(clientConn).ReadBytes('\n'); err != nil {
				t.Fatalf("read response: %v", err)
			}
			<-done
			if !reflect.DeepEqual(writes.data, tc.want) {
				t.Fatalf("written to the terminal: %q, want %q", writes.data, tc.want)
			}
			if gap := writes.at[1].Sub(writes.at[0]); gap < 120*time.Millisecond {
				t.Fatalf("Enter followed the text after %v", gap)
			}
		})
	}
}
