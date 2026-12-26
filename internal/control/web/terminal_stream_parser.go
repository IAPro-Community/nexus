package web

import (
	"bytes"
)

var terminalControlFramePrefix = []byte(`{"version":1`)
var terminalControlResponsePrefix = []byte(`{"version":1,"ok":`)

type terminalStreamEvent struct {
	control bool
	data    []byte
}

// dispatchTerminalStreamEvents keeps control responses moving even when
// terminal output is queued for a slow WebSocket consumer.
func dispatchTerminalStreamEvents(
	events []terminalStreamEvent,
	sendOutput func([]byte) bool,
	dispatchControl func([]byte),
) bool {
	for _, event := range events {
		if event.control {
			if dispatchControl != nil {
				dispatchControl(event.data)
			}
			continue
		}
		if sendOutput != nil && !sendOutput(event.data) {
			return false
		}
	}
	return true
}

// terminalStreamParser preserves terminal output while extracting Nexus
// control frames that may be adjacent to arbitrary PTY bytes or split across
// socket reads.
type terminalStreamParser struct {
	pending []byte
}

func (p *terminalStreamParser) push(data []byte) []terminalStreamEvent {
	buffer := make([]byte, 0, len(p.pending)+len(data))
	buffer = append(buffer, p.pending...)
	buffer = append(buffer, data...)
	p.pending = nil
	var events []terminalStreamEvent

	emit := func(control bool, value []byte) {
		if len(value) == 0 {
			return
		}
		copyOfValue := append([]byte(nil), value...)
		events = append(events, terminalStreamEvent{control: control, data: copyOfValue})
	}
	for len(buffer) > 0 {
		marker := bytes.Index(buffer, terminalControlFramePrefix)
		if marker < 0 {
			keep := longestTerminalControlPrefixSuffix(buffer)
			if keep > 0 {
				emit(false, buffer[:len(buffer)-keep])
				p.pending = append(p.pending[:0], buffer[len(buffer)-keep:]...)
				break
			}
			emit(false, buffer)
			break
		}
		if marker > 0 {
			emit(false, buffer[:marker])
			buffer = buffer[marker:]
		}

		newline := bytes.IndexByte(buffer, '\n')
		if nextMarkerOffset := bytes.Index(buffer[len(terminalControlFramePrefix):], terminalControlFramePrefix); nextMarkerOffset >= 0 {
			nextMarker := len(terminalControlFramePrefix) + nextMarkerOffset
			if newline < 0 || nextMarker < newline {
				// Provider output can begin with protocol-looking JSON and omit
				// a newline. A later real response must start a fresh candidate.
				emit(false, buffer[:nextMarker])
				buffer = buffer[nextMarker:]
				continue
			}
		}
		if newline < 0 {
			if len(buffer) <= MaxProtocolPending {
				p.pending = append(p.pending[:0], buffer...)
				break
			}
			emit(false, buffer)
			break
		}
		frame := buffer[:newline+1]
		emit(isProtocolControlFrame(frame), frame)
		buffer = buffer[newline+1:]
	}
	return events
}

// flushIdle releases only a short, ambiguous marker suffix after the stream
// has been quiet. Complete control prefixes remain buffered for framing.
func (p *terminalStreamParser) flushIdle() []terminalStreamEvent {
	if len(p.pending) == 0 ||
		(len(p.pending) >= len(terminalControlResponsePrefix) && mayBeTerminalControlResponse(p.pending)) {
		return nil
	}
	return p.flush()
}

func mayBeTerminalControlResponse(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return false
	}
	return bytes.HasPrefix(terminalControlResponsePrefix, trimmed) ||
		bytes.HasPrefix(trimmed, terminalControlResponsePrefix)
}

func (p *terminalStreamParser) flush() []terminalStreamEvent {
	if len(p.pending) == 0 {
		return nil
	}
	data := append([]byte(nil), p.pending...)
	p.pending = nil
	return []terminalStreamEvent{{data: data}}
}

func longestTerminalControlPrefixSuffix(data []byte) int {
	limit := len(data)
	if limit >= len(terminalControlFramePrefix) {
		limit = len(terminalControlFramePrefix) - 1
	}
	for size := limit; size > 0; size-- {
		if bytes.Equal(data[len(data)-size:], terminalControlFramePrefix[:size]) {
			return size
		}
	}
	return 0
}
