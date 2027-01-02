package host

import (
	"bytes"
	"sync"
)

// Agents ask the terminal whether it understands program status (OSC 7501)
// and stay silent without an answer. Nexus is the one that reads the status,
// so the SessionHost answers, whatever terminal the user has open.
const osc7501Support = "\x1b]7501;?:states=idle,working,done,blocked,error:kinds=permission,question,auth\x1b\\"

var osc7501Queries = [][]byte{[]byte("\x1b]7501;?\x07"), []byte("\x1b]7501;?\x1b\\")}

type statusProbe struct {
	mu   sync.Mutex
	tail []byte
}

// asked reports whether a complete query ended in this chunk. A query may be
// split between two reads.
func (p *statusProbe) asked(chunk []byte) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	data := append(p.tail, chunk...)
	end := -1
	for _, query := range osc7501Queries {
		if at := bytes.LastIndex(data, query); at >= 0 {
			end = max(end, at+len(query))
		}
	}
	if end >= 0 {
		data = data[end:]
	}
	keep := len(osc7501Queries[1]) - 1
	p.tail = append([]byte(nil), data[max(0, len(data)-keep):]...)
	return end >= 0
}

func (sh *SessionHost) answerStatusProbe(chunk []byte) {
	if !sh.statusProbe.asked(chunk) {
		return
	}
	// A plain shell reads no status: only an agent typed into it gets an answer.
	if isShellProvider(sh.session.ProviderID) && !sh.hasForegroundAgent() {
		return
	}
	// Not in the reading loop: a full input buffer would stop the output that
	// the agent must drain first.
	go func() { _ = sh.writeTerminalInput([]byte(osc7501Support)) }()
}
