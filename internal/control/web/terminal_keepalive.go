package web

import (
	"time"

	"github.com/gorilla/websocket"
)

// A phone that loses its network sends no close frame. Without a deadline it
// would keep the terminal, and its size, until TCP gives up.
const (
	terminalPingEvery = 10 * time.Second
	terminalPeerWait  = 25 * time.Second
)

// keepTerminalAlive pings the browser until stop is called and returns alive,
// which the read loop calls before each read. A silent peer fails that read.
func keepTerminalAlive(ws *websocket.Conn, every, wait time.Duration) (alive func(), stop func()) {
	alive = func() { _ = ws.SetReadDeadline(time.Now().Add(wait)) }
	ws.SetPongHandler(func(string) error {
		alive()
		return nil
	})
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				// WriteControl is safe beside the other writers.
				if ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(every)) != nil {
					return
				}
			}
		}
	}()
	return alive, func() { close(done) }
}
