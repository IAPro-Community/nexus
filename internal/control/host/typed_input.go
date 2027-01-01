package host

// typedInput tells text a person typed apart from what the terminal sends by
// itself (arrows, focus, mouse and query replies). It keeps its state between
// calls because an attached terminal delivers a sequence byte by byte.
type typedInput struct{ state int }

const (
	typedPlain = iota
	typedEscape
	typedControl // CSI or SS3, ends at a final byte
	typedString  // OSC or DCS, ends at BEL or ESC \
)

func (t *typedInput) holdsText(data []byte) bool {
	found := false
	for _, b := range data {
		switch t.state {
		case typedEscape:
			switch b {
			case '[', 'O':
				t.state = typedControl
			case ']', 'P':
				t.state = typedString
			default:
				t.state = typedPlain
			}
		case typedControl:
			if b >= 0x40 && b <= 0x7e {
				t.state = typedPlain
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
	return found
}
