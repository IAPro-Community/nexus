package protocol

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
)

// IsWireControlFrame matches the Nexus IPC envelope without treating arbitrary
// provider output containing "command" or "ok" as a control message.
func IsWireControlFrame(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(trimmed, &fields) != nil {
		return false
	}
	var version int
	if json.Unmarshal(fields["version"], &version) != nil || version != ProtocolVersion {
		return false
	}
	var stamp string
	if json.Unmarshal(fields["timestamp"], &stamp) != nil {
		return false
	}
	if _, err := time.Parse(time.RFC3339Nano, stamp); err != nil {
		return false
	}
	if raw, exists := fields["command"]; exists {
		var command, id string
		if json.Unmarshal(raw, &command) != nil || command == "" ||
			json.Unmarshal(fields["id"], &id) != nil || !strings.HasPrefix(id, "req-") {
			return false
		}
		suffix := strings.TrimPrefix(id, "req-")
		if suffix == "" {
			return false
		}
		for _, c := range suffix {
			if c < '0' || c > '9' {
				return false
			}
		}
		return true
	}
	var success bool
	return json.Unmarshal(fields["ok"], &success) == nil
}

// MayBeWireControlPrefix decides whether to hold a partial stream frame.
// Provider JSON such as {"command":"npm test"} should render immediately,
// rather than being indefinitely buffered as a hypothetical control message.
func MayBeWireControlPrefix(data []byte) bool {
	var prefixes = [][]byte{
		[]byte(`{"version":1,"id":"req-`),
		[]byte(`{"version":1,"ok":`),
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return false
	}
	for _, prefix := range prefixes {
		if bytes.HasPrefix(prefix, trimmed) || bytes.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

// IsWireControlRequestPrefix recognizes the deterministic prefix emitted by
// json.Marshal(Request). It lets an attached stream discard a truncated or
// oversized RPC request instead of leaking its bytes into the provider PTY.
func IsWireControlRequestPrefix(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	const requestPrefix = `{"version":1,"id":"req-`
	return bytes.HasPrefix(trimmed, []byte(requestPrefix))
}
