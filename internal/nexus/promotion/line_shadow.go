// Package promotion contains the terminal-side policy boundary that decides
// when an interactive Lead prompt may become a Nexus Mission.
package promotion

import (
	"bytes"
	"unicode/utf8"
)

// LineEvent is the result of consuming terminal bytes. Forward is always the
// exact byte stream that may be written to the provider PTY. Enter is held so
// the caller can decide whether to submit the line to the Lead or promote it.
type LineEvent struct {
	Forward             []byte
	Line                string
	Submit              bool
	Truncated           bool
	Submissions         []string
	SubmissionTruncated []bool
	Actions             []LineAction
}

// LineAction keeps PTY bytes in their original order relative to held Enter
// keys. A single WebSocket frame can contain multiple submitted lines.
type LineAction struct {
	Forward   []byte
	Line      string
	Submit    bool
	Truncated bool
}

// LineShadow keeps a byte-transparent terminal shadow. Escape/control
// sequences and bracketed paste are never copied into the logical line.
type LineShadow struct {
	enabled        bool
	line           []byte
	escape         []byte
	inPaste        bool
	pasteScan      []byte
	pasteBuf       []byte
	pasteTruncated bool
	lineTruncated  bool
}

func NewLineShadow() *LineShadow { return &LineShadow{enabled: true} }

const maxPasteBytes = 32 * 1024
const maxPasteLines = 200

func (s *LineShadow) SetEnabled(enabled bool) {
	if s == nil {
		return
	}
	s.enabled = enabled
}

func (s *LineShadow) Enabled() bool { return s != nil && s.enabled }

func (s *LineShadow) Line() string {
	if s == nil {
		return ""
	}
	return string(s.line)
}

func (s *LineShadow) Reset() {
	if s == nil {
		return
	}
	s.line = s.line[:0]
	s.escape = s.escape[:0]
	s.inPaste = false
	s.pasteScan = s.pasteScan[:0]
	s.pasteBuf = s.pasteBuf[:0]
	s.pasteTruncated = false
	s.lineTruncated = false
}

// Process and Feed are aliases kept convenient for stream adapters.
func (s *LineShadow) Process(input []byte) LineEvent { return s.Consume(input) }
func (s *LineShadow) Feed(input []byte) LineEvent    { return s.Consume(input) }

func (s *LineShadow) Consume(input []byte) LineEvent {
	event := LineEvent{}
	if len(input) == 0 {
		return event
	}
	if s == nil || !s.enabled {
		event.Forward = append([]byte(nil), input...)
		event.Actions = []LineAction{{Forward: append([]byte(nil), input...)}}
		return event
	}
	event.Forward = make([]byte, 0, len(input))
	actionForward := make([]byte, 0, len(input))
	forward := func(b byte) {
		event.Forward = append(event.Forward, b)
		actionForward = append(actionForward, b)
	}
	for _, b := range input {
		if s.inPaste {
			forward(b)
			s.capturePasteByte(b)
			s.consumePasteByte(b)
			continue
		}
		if len(s.escape) > 0 {
			if b < 0x20 && b != 0x07 {
				forward(b)
				s.line = s.line[:0]
				s.lineTruncated = false
				s.resetControlState()
				continue
			}
			forward(b)
			s.consumeEscapeByte(b)
			continue
		}
		if b != 0x1b && b != '\r' && b != '\n' && b < 0x20 {
			forward(b)
			if b == 0x08 {
				s.removeLastRune()
			} else {
				s.line = s.line[:0]
				s.lineTruncated = false
			}
			s.resetControlState()
			continue
		}
		// Enter is deliberately held for the caller's KEEP/PROMOTE/ASK
		// decision. Control keys remain byte-transparent but reset the shadow.
		if len(s.escape) == 0 {
			switch b {
			case 0x1b:
				forward(b)
				s.escape = append(s.escape[:0], b)
				continue
			case '\r', '\n':
				event.Submit = true
				line := string(s.line)
				truncated := s.lineTruncated
				event.Submissions = append(event.Submissions, line)
				event.SubmissionTruncated = append(event.SubmissionTruncated, truncated)
				event.Line = line
				event.Truncated = event.Truncated || truncated
				event.Actions = append(event.Actions, LineAction{
					Forward: actionForward, Line: line, Submit: true, Truncated: truncated,
				})
				actionForward = make([]byte, 0, len(input))
				s.line = s.line[:0]
				s.lineTruncated = false
				continue
			case 0x08, 0x7f:
				forward(b)
				s.removeLastRune()
				continue
			}
		}
		forward(b)
		switch b {
		case 0x1b:
			s.escape = append(s.escape[:0], b)
		default:
			s.appendLineByte(b)
		}
	}
	if len(actionForward) > 0 {
		event.Actions = append(event.Actions, LineAction{Forward: actionForward})
	}
	return event
}

func (s *LineShadow) consumeEscapeByte(b byte) {
	s.escape = append(s.escape, b)
	if len(s.escape) == 2 {
		switch b {
		case '[', ']', 'O':
			// CSI, OSC and SS3 (application cursor/function keys) keep their
			// bytes out of the logical prompt while remaining byte-transparent.
			return
		default:
			s.escape = s.escape[:0]
			return
		}
	}
	if len(s.escape) == 3 && s.escape[1] == '[' && b == '2' {
		return
	}
	if len(s.escape) >= 3 && s.escape[1] == 'O' {
		// SS3 has a single final byte for the cursor/function-key sequences
		// emitted by TUIs in application cursor mode.
		if b >= 0x40 && b <= 0x7e {
			s.escape = s.escape[:0]
		}
		return
	}
	if len(s.escape) >= 3 && s.escape[1] == '[' {
		// CSI final bytes are 0x40–0x7e. Recognize bracketed paste before
		// clearing the sequence so its body remains opaque to the shadow.
		if b >= 0x40 && b <= 0x7e {
			if bytes.Equal(s.escape[1:], []byte("[200~")) {
				s.inPaste = true
				s.pasteScan = s.pasteScan[:0]
			}
			s.escape = s.escape[:0]
		}
		return
	}
	// OSC terminates at BEL or ST (ESC backslash).
	if s.escape[1] == ']' {
		if b == 0x07 || (len(s.escape) >= 2 && b == '\\' && s.escape[len(s.escape)-2] == 0x1b) {
			s.escape = s.escape[:0]
		}
	}
}

func (s *LineShadow) consumePasteByte(b byte) {
	s.pasteScan = append(s.pasteScan, b)
	const end = "\x1b[201~"
	if len(s.pasteScan) > len(end) {
		s.pasteScan = s.pasteScan[len(s.pasteScan)-len(end):]
	}
	if bytes.Equal(s.pasteScan, []byte(end)) {
		s.inPaste = false
		s.pasteScan = s.pasteScan[:0]
		s.flushPasteBuf()
	}
}

func (s *LineShadow) capturePasteByte(b byte) {
	if len(s.pasteBuf) >= maxPasteBytes {
		s.pasteTruncated = true
		return
	}
	switch {
	case b == '\r' || b == '\n':
		s.pasteBuf = append(s.pasteBuf, '\n')
	case b == '\t':
		s.pasteBuf = append(s.pasteBuf, '\t')
	case b >= 0x20 && b != 0x7f:
		s.pasteBuf = append(s.pasteBuf, b)
	case b >= 0x80:
		s.pasteBuf = append(s.pasteBuf, b)
	}
}

func (s *LineShadow) flushPasteBuf() {
	if s.pasteTruncated {
		s.lineTruncated = true
	}
	if len(s.pasteBuf) == 0 {
		s.pasteTruncated = false
		return
	}
	if bytes.HasSuffix(s.pasteBuf, []byte("\x1b[201~")) {
		s.pasteBuf = s.pasteBuf[:len(s.pasteBuf)-len("\x1b[201~")]
	} else if bytes.HasSuffix(s.pasteBuf, []byte(" [201~")) {
		s.pasteBuf = s.pasteBuf[:len(s.pasteBuf)-len(" [201~")]
	} else if bytes.HasSuffix(s.pasteBuf, []byte("[201~")) {
		s.pasteBuf = s.pasteBuf[:len(s.pasteBuf)-len("[201~")]
	}
	lines := 1
	for _, b := range s.pasteBuf {
		if b == '\n' {
			lines++
		}
	}
	if lines > maxPasteLines {
		s.lineTruncated = true
		cut := 0
		seen := 0
		for i, b := range s.pasteBuf {
			if b == '\n' {
				seen++
				if seen == maxPasteLines {
					cut = i + 1
					break
				}
			}
		}
		if cut > 0 {
			s.pasteBuf = s.pasteBuf[:cut]
		}
	}
	for _, b := range s.pasteBuf {
		s.appendLineByte(b)
	}
	s.pasteBuf = s.pasteBuf[:0]
	s.pasteTruncated = false
}

func (s *LineShadow) appendLineByte(b byte) {
	if len(s.line) >= maxPasteBytes {
		s.lineTruncated = true
		return
	}
	s.line = append(s.line, b)
}

func (s *LineShadow) removeLastRune() {
	if len(s.line) == 0 {
		return
	}
	_, size := utf8.DecodeLastRune(s.line)
	if size <= 0 || size > len(s.line) {
		s.line = s.line[:len(s.line)-1]
		return
	}
	s.line = s.line[:len(s.line)-size]
}

func (s *LineShadow) resetControlState() {
	s.escape = s.escape[:0]
	s.inPaste = false
	s.pasteScan = s.pasteScan[:0]
	s.pasteBuf = s.pasteBuf[:0]
	s.pasteTruncated = false
}
