package web

import (
	"sync"

	"github.com/gorilla/websocket"
)

// AttachViewer registers a person who opened the terminal to read it and takes
// the keyboard only when they type. Like any passive client it is never
// promoted; unlike one that only observes, it is told when the keyboard is free.
func (b *AgentTerminalBroker) AttachViewer(agentID string, conn *websocket.Conn, writeMu *sync.Mutex) {
	b.attach(agentID, conn, false, true, writeMu)
	b.mu.Lock()
	defer b.mu.Unlock()
	if state := b.agents[agentID]; state != nil {
		if observer, attached := state.connections[conn]; attached {
			observer.viewer = true
			state.connections[conn] = observer
		}
	}
}

// announceFreeKeyboard tells every viewer that typing would take the keyboard
// from nobody. A viewer that attached while it was in use only learns it here.
func (b *AgentTerminalBroker) announceFreeKeyboard(agentID string) {
	b.mu.Lock()
	var viewers []*websocket.Conn
	if state := b.agents[agentID]; state != nil && state.writerConn == nil && state.missionConn == nil {
		for conn, observer := range state.connections {
			if observer.viewer {
				viewers = append(viewers, conn)
			}
		}
	}
	b.mu.Unlock()
	for _, conn := range viewers {
		b.writeLeaseStatusIfCurrent(agentID, conn, false,
			TerminalMessage{Type: "lease", Role: "VIEW_ONLY", Code: leaseFreeCode},
		)
	}
}

// MayResize reports whether this client's window sets the terminal size: the one
// that types, or the only viewer while nobody does. With two viewers neither
// resizes what the other is reading.
func (b *AgentTerminalBroker) MayResize(agentID string, conn *websocket.Conn, viewing bool) bool {
	if b.IsWriter(agentID, conn) {
		return true
	}
	if !viewing {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.agents[agentID]
	if state == nil || state.writerConn != nil || !state.connections[conn].viewer {
		return false
	}
	for other, observer := range state.connections {
		if other != conn && observer.viewer {
			return false
		}
	}
	return true
}
