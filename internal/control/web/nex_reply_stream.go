package web

import (
	"encoding/json"
	"net/http"
	"strings"
)

type nexReplyStream struct {
	writer  http.ResponseWriter
	flusher http.Flusher
}

func newNexReplyStream(w http.ResponseWriter, r *http.Request) *nexReplyStream {
	flusher, ok := w.(http.Flusher)
	if !ok || !strings.Contains(strings.ToLower(r.Header.Get("Accept")), "application/x-ndjson") {
		return nil
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	return &nexReplyStream{w, flusher}
}

func (s *nexReplyStream) send(event map[string]any) error {
	if err := json.NewEncoder(s.writer).Encode(event); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}

func (s *nexReplyStream) delta(text string) error {
	return s.send(map[string]any{"type": "delta", "text": text})
}
