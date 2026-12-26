package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestTerminalKeepaliveDropsOnlyASilentPeer(t *testing.T) {
	for _, peer := range []string{"answering", "silent"} {
		t.Run(peer, func(t *testing.T) {
			ended := make(chan error, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err != nil {
					ended <- err
					return
				}
				defer ws.Close()
				alive, stop := keepTerminalAlive(ws, 20*time.Millisecond, 200*time.Millisecond)
				defer stop()
				for {
					alive()
					if _, _, err := ws.ReadMessage(); err != nil {
						ended <- err
						return
					}
				}
			}))
			defer server.Close()

			client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			// Pongs are only sent while the client reads.
			if peer == "answering" {
				go func() {
					for {
						if _, _, err := client.ReadMessage(); err != nil {
							return
						}
					}
				}()
			}

			select {
			case err := <-ended:
				if peer == "answering" {
					t.Fatalf("an answering peer was dropped: %v", err)
				}
			case <-time.After(time.Second):
				if peer == "silent" {
					t.Fatal("a silent peer kept the terminal")
				}
			}
		})
	}
}
