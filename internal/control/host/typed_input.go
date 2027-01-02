package host

import (
	"strings"
	"time"
)

// typedInput tells text a person typed apart from what the terminal sends by
// itself (arrows, focus, mouse and query replies). It keeps its state between
// calls because an attached terminal delivers a sequence byte by byte.
type typedInput struct {
	state    int
	replies  string // bytes that may open the reply being read
	first    byte   // first parameter byte of a CSI sequence
	skip     int    // bytes left of a legacy mouse report
	escapeAt time.Time
}

const (
	typedPlain = iota
	typedEscape
	typedCSI         // ends at a final byte
	typedSS3         // one byte
	typedStringStart // ESC ] or ESC P: a reply, or Alt with that key
	typedString      // OSC or DCS, ends at BEL or ESC \
	typedMouse
)

// loneEscapeAfter is how long an Escape waits for the rest of a sequence
// before it counts as the key itself.
const loneEscapeAfter = 200 * time.Millisecond

func (t *typedInput) loneEscape() bool {
	return t.state == typedEscape && time.Since(t.escapeAt) > loneEscapeAfter
}

func (t *typedInput) holdsText(data []byte) bool {
	found := false
	if t.loneEscape() {
		found, t.state = true, typedPlain
	}
	for _, b := range data {
		switch t.state {
		case typedEscape:
			switch b {
			case '[':
				t.state, t.first = typedCSI, 0
			case 'O':
				t.state = typedSS3
			case ']':
				t.state, t.replies = typedStringStart, "0123456789lL"
			case 'P':
				t.state, t.replies = typedStringStart, "0123456789>!$"
			case '_':
				t.state, t.replies = typedStringStart, "G"
			case 0x1b:
				found = true // two Escapes: the first was the key
			case '\\':
				t.state = typedPlain // ends an OSC or DCS reply
			default:
				found, t.state = true, typedPlain // Alt with a key
			}
		case typedCSI:
			if t.first == 0 {
				t.first = b
				if b == 'M' {
					t.state, t.skip = typedMouse, 3
					continue
				}
			}
			if b >= 0x40 && b <= 0x7e {
				// Keys reported as CSI u by the kitty keyboard protocol.
				if b == 'u' && t.first >= '0' && t.first <= '9' {
					found = true
				}
				t.state = typedPlain
			}
		case typedSS3:
			// The application keypad types digits and Enter.
			if b == 'M' || (b >= 'p' && b <= 'y') {
				found = true
			}
			t.state = typedPlain
		case typedMouse:
			if t.skip--; t.skip == 0 {
				t.state = typedPlain
			}
		case typedStringStart:
			if strings.IndexByte(t.replies, b) >= 0 {
				t.state = typedString
				continue
			}
			found, t.state = true, typedPlain
			if b == 0x1b {
				t.state = typedEscape
			}
		case typedString:
			switch b {
			case 0x07:
				t.state = typedPlain
			case 0x1b:
				t.state = typedEscape
			}
		default:
			if b == 0x1b {
				t.state = typedEscape
			} else {
				found = true
			}
		}
	}
	if t.state == typedEscape {
		t.escapeAt = time.Now()
	}
	return found
}
