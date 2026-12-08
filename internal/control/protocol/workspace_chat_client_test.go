package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

// A foreign error must never escape as definitive non-dispatch evidence.
func TestWorkspaceChatRPCResponseCorrelation(t *testing.T) {
	for _, tc := range []struct {
		name string
		cmd CommandType
		foreign bool
		version int
	}{
		{"matching", CmdWorkspaceChatTurn, false, ProtocolVersion},
		{"foreign", CmdWorkspaceChatTurn, true, ProtocolVersion},
		{"wrong-version", CmdWorkspaceChatTurn, false, ProtocolVersion+1},
		{"foreign-cancel", CmdWorkspaceChatCancel, true, ProtocolVersion},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer server.Close()
			c := &Client{conn: client, reader: bufio.NewReader(client)}
			defer c.Close()
			go func() {
				line, err := bufio.NewReader(server).ReadBytes('\n')
				if err != nil {
					return
				}
				var req Request
				if json.Unmarshal(line, &req) != nil {
					return
				}
				resp := NewErrorResponse("WORKSPACE_CHAT_ADMISSION_REJECTED")
				resp.Version = tc.version
				resp.CorrelationID = req.ID
				if tc.foreign {
					resp.CorrelationID = "foreign"
				}
				_ = json.NewEncoder(server).Encode(resp)
			}()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			resp, err := c.SendContext(ctx, tc.cmd, nil)
			if err == nil {
				t.Fatal("error reply accepted as success")
			}
			if tc.foreign || tc.version != ProtocolVersion {
				if resp.Code != "" {
					t.Fatal("uncorrelated response exposed rejection code")
				}
			} else if resp.Code != "WORKSPACE_CHAT_ADMISSION_REJECTED" {
				t.Fatalf("correlated error lost: %+v", resp)
			}
		})
	}
}
