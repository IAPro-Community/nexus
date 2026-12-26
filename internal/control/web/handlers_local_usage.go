package web

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// localTranscriptRequest refuses to turn on the reading of the server's
// private HOME from LAN/tunnel sessions. Authentication/CSRF are still required.
// This is an additional guard, not a substitute for session authorization.
func localTranscriptRequest(r *http.Request) bool {
	if r == nil || !clientIsLoopback(r) {
		return false
	}
	localHost := func(raw string) bool {
		host := raw
		if parsed, _, err := net.SplitHostPort(raw); err == nil {
			host = parsed
		}
		host = strings.Trim(host, "[]")
		if ip := net.ParseIP(host); ip != nil {
			return ip.IsLoopback()
		}
		return strings.EqualFold(host, "localhost") ||
			strings.EqualFold(host, "wails.localhost")
	}
	if !localHost(r.Host) {
		return false
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
			u.User != nil || !localHost(u.Host) {
			return false
		}
	}
	return true
}

// localUsageStatus is the preference and the totals of the last days.
type localUsageStatus struct {
	Enabled          bool       `json:"enabled"`
	CanEnable        bool       `json:"can_enable"`
	Days             int        `json:"days"`
	Messages         int64      `json:"messages"`
	InputTokens      int64      `json:"input_tokens"`
	OutputTokens     int64      `json:"output_tokens"`
	CacheReadTokens  int64      `json:"cache_read_tokens"`
	CacheWriteTokens int64      `json:"cache_write_tokens"`
	LastObservedAt   *time.Time `json:"last_observed_at,omitempty"`
}

// handleLocalUsage shows and controls the token counters read from the local
// Claude Code and Codex transcripts. The reading is on by default; anyone who
// is signed in can stop it, but only this device can start it again.
func (h *NexusHandler) handleLocalUsage(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "local usage store unavailable")
		return
	}
	st := h.nexus.Store()
	w.Header().Set("Cache-Control", "private, no-store")
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var payload struct {
			Enabled *bool `json:"enabled"`
		}
		decoder := json.NewDecoder(io.LimitReader(r.Body, 1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&payload); err != nil || payload.Enabled == nil {
			writeError(w, http.StatusBadRequest, "enabled is required")
			return
		}
		if *payload.Enabled && !localTranscriptRequest(r) {
			writeError(w, http.StatusForbidden, "local usage can only be enabled on this device")
			return
		}
		if err := st.SetLocalUsageEnabled(r.Context(), *payload.Enabled); err != nil {
			writeError(w, http.StatusInternalServerError, "unable to save local usage preference")
			return
		}
		if *payload.Enabled {
			h.nexus.WakeLocalUsage()
		}
	case http.MethodDelete:
		if err := st.ClearLocalUsage(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, "unable to clear local usage")
			return
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	status, err := localUsageSummary(r, st)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "local usage unavailable")
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func localUsageSummary(r *http.Request, st *store.Store) (localUsageStatus, error) {
	status := localUsageStatus{Days: 30, CanEnable: localTranscriptRequest(r)}
	var err error
	if status.Enabled, err = st.LocalUsageEnabled(r.Context()); err != nil {
		return status, err
	}
	buckets, err := st.ListLocalUsage(r.Context(), time.Now().Add(-time.Duration(status.Days)*24*time.Hour))
	if err != nil {
		return status, err
	}
	for i, b := range buckets {
		status.Messages += b.Messages
		status.InputTokens += b.InputTokens
		status.OutputTokens += b.OutputTokens
		status.CacheReadTokens += b.CacheReadTokens
		status.CacheWriteTokens += b.CacheWriteTokens
		status.LastObservedAt = &buckets[i].Start
	}
	return status, nil
}
