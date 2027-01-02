package host

import (
	"bytes"
	"sync/atomic"
)

var (
	enterAlternateScreen = []byte("\x1b[?1049h")
	leaveAlternateScreen = []byte("\x1b[?1049l")
)

// alternateScreen knows whether a program left the terminal on its second
// screen. The history cannot tell: it forgets the oldest output.
type alternateScreen struct {
	on   atomic.Bool
	tail []byte // end of the last chunk: a sequence may be cut in two
}

// follow is called with each output chunk, in order, by one goroutine.
func (a *alternateScreen) follow(chunk []byte) {
	seen := append(a.tail, chunk...)
	enter, leave := bytes.LastIndex(seen, enterAlternateScreen), bytes.LastIndex(seen, leaveAlternateScreen)
	if enter != leave {
		a.on.Store(enter > leave)
	}
	keep := min(len(seen), len(enterAlternateScreen)-1)
	a.tail = append(a.tail[:0:0], seen[len(seen)-keep:]...)
}
