package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"

	sdkexternal "github.com/IAPro-Community/IAPro-SDK/externalusage"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	// ccusageRef is the size cap of the ccusage JSON document itself.
	ccusageReportLimit = 4 << 20
	// The envelope adds a small consent/agent wrapper around the report.
	ccusageEnvelopeLimit = ccusageReportLimit + (64 << 10)
)

// ccusageAgents mirrors the SDK parser allowlist so an unsupported agent is
// rejected before any document is parsed.
var ccusageAgents = map[string]struct{}{
	"all": {}, "claude": {}, "codex": {}, "gemini": {}, "opencode": {},
}

// Serialize manual imports and explicit deletion so a completed deletion cannot
// be repopulated by a concurrent import.
var externalCCUsageMu sync.Mutex

// handleExternalCCUsage is the manual ccusage JSON import. It never runs
// ccusage, npm or any local scanner: the caller supplies the document. Every
// import requires explicit one-time consent, is size-bounded and is keyed by
// (agent, day), so repeating the same document is idempotent. Imported rows
// stay outside the canonical cost ledger and are reported as unattributed
// external usage.
func (h *NexusHandler) handleExternalCCUsage(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "external usage store unavailable")
		return
	}
	st := h.nexus.Store()
	w.Header().Set("Cache-Control", "private, no-store")
	switch r.Method {
	case http.MethodGet:
		days, ok := ccusageDays(r.URL.Query().Get("days"))
		if !ok {
			writeError(w, http.StatusBadRequest, "days must be between 1 and 365")
			return
		}
		summary, err := st.SummarizeExternalCCUsage(r.Context(), days)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "external usage summary unavailable")
			return
		}
		writeJSON(w, http.StatusOK, summary)
	case http.MethodDelete:
		if !externalCCUsageMu.TryLock() {
			writeError(w, http.StatusConflict, "external usage operation already running")
			return
		}
		defer externalCCUsageMu.Unlock()
		if err := st.ClearExternalCCUsage(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, "unable to clear external usage")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"cleared": true})
	case http.MethodPost:
		if !externalCCUsageMu.TryLock() {
			writeError(w, http.StatusConflict, "external usage operation already running")
			return
		}
		defer externalCCUsageMu.Unlock()
		var payload struct {
			Consent bool            `json:"consent"`
			Agent   string          `json:"agent"`
			Report  json.RawMessage `json:"report"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, ccusageEnvelopeLimit))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&payload); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeError(w, http.StatusRequestEntityTooLarge, "external usage report too large")
				return
			}
			writeError(w, http.StatusBadRequest, "invalid external usage request")
			return
		}
		if !payload.Consent {
			writeError(w, http.StatusBadRequest, "explicit one-time consent is required")
			return
		}
		agent := strings.TrimSpace(payload.Agent)
		if _, ok := ccusageAgents[agent]; !ok {
			writeError(w, http.StatusBadRequest, "unsupported external usage agent")
			return
		}
		if len(payload.Report) == 0 {
			writeError(w, http.StatusBadRequest, "external usage report is required")
			return
		}
		if len(payload.Report) > ccusageReportLimit {
			writeError(w, http.StatusRequestEntityTooLarge, "external usage report too large")
			return
		}
		parsed, err := sdkexternal.ParseCCUsageDaily(payload.Report, agent)
		if err != nil {
			writeError(w, http.StatusBadRequest, "external daily usage report rejected")
			return
		}
		rows := make([]store.ExternalCCUsageDaily, 0, len(parsed))
		for _, row := range parsed {
			rows = append(rows, store.ExternalCCUsageDaily{
				Agent:            row.Agent,
				Day:              row.Date,
				InputTokens:      row.InputTokens,
				OutputTokens:     row.OutputTokens,
				CacheReadTokens:  row.CacheReadTokens,
				CacheWriteTokens: row.CacheCreationTokens,
				ReasoningTokens:  row.ReasoningTokens,
				TotalTokens:      row.TotalTokens,
			})
		}
		imported, err := st.SaveExternalCCUsage(r.Context(), rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "unable to persist external usage")
			return
		}
		days, _ := ccusageDays(r.URL.Query().Get("days"))
		summary, err := st.SummarizeExternalCCUsage(r.Context(), days)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "external usage summary unavailable")
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Imported int64                        `json:"imported"`
			Summary  store.ExternalCCUsageSummary `json:"summary"`
		}{Imported: imported, Summary: summary})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ccusageDays accepts 1..365 and defaults to 7.
func ccusageDays(raw string) (int, bool) {
	if strings.TrimSpace(raw) == "" {
		return 7, true
	}
	days, err := strconv.Atoi(raw)
	if err != nil || days < 1 || days > 365 {
		return 0, false
	}
	return days, true
}
