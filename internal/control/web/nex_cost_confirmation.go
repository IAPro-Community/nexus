package web

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/intelligence"
)

// Only a digest survives between requests. In particular, a temporary chat
// never leaves a copy of its question or history in the confirmation store.
type nexCostConfirmations struct {
	mu      sync.Mutex
	pending map[[32]byte]nexCostConfirmation
}

type nexCostConfirmation struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (c *nexCostConfirmations) issue(binding [32]byte, now time.Time) *nexCostConfirmation {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pending == nil {
		c.pending = make(map[[32]byte]nexCostConfirmation)
	}
	for key, approval := range c.pending {
		if !now.Before(approval.ExpiresAt) {
			delete(c.pending, key)
		}
	}
	if _, exists := c.pending[binding]; !exists && len(c.pending) >= 256 {
		return nil
	}
	approval := nexCostConfirmation{Token: rand.Text(), ExpiresAt: now.UTC().Add(2 * time.Minute)}
	c.pending[binding] = approval
	return &approval
}

func (c *nexCostConfirmations) take(binding [32]byte, token string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	approval, ok := c.pending[binding]
	if !ok || token != approval.Token || !now.Before(approval.ExpiresAt) {
		return false
	}
	delete(c.pending, binding)
	return true
}

// A policy grant permits asking for consent. A fresh ledger decision and
// one explicit, session-bound approval are required before paid fallback.
func (h *NexusHandler) allowNexCost(w http.ResponseWriter, body nexAssistantChatRequest, quote nexus.NexSpendQuote, controller string) bool {
	token := body.CostConfirmationToken
	if quote.Decision.Allowed && !quote.Estimate.Fallback && token == "" {
		return true
	}
	w.Header().Set("Cache-Control", "no-store")
	if !quote.Decision.Allowed {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{"error": quote.Decision.Code, "detail": quote.Decision.Reason})
		return false
	}
	response := map[string]any{"error": "spend_confirmation_required"}
	if controller != "" && quote.Estimate.Fallback && quote.Estimate.Provider != "" && quote.Estimate.Profile != "" {
		body.CostConfirmationToken = ""
		terms, _ := json.Marshal(struct {
			Controller string
			Request    nexAssistantChatRequest
			Quote      nexus.NexSpendQuote
		}{controller, body, quote})
		binding := sha256.Sum256(terms)
		now := time.Now()
		if token != "" {
			if h.nexCosts.take(binding, token, now) {
				return true
			}
		} else if confirmation := h.nexCosts.issue(binding, now); confirmation != nil {
			response["cost_confirmation"] = confirmation
			response["cost_estimate"] = quote.Estimate
		}
	}
	writeJSON(w, http.StatusPaymentRequired, response)
	return false
}

// Preview the configured model route without reserving a request, opening a
// thread, invoking the provider, creating an action or authorizing a charge.
func (h *NexusHandler) previewNexCost(w http.ResponseWriter, r *http.Request, projectID, previousBinding string) {
	w.Header().Set("Cache-Control", "no-store")
	provider, _, _, route, err := h.nexus.ResolveNexChatProviderWithRoute(r.Context(), projectID)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "nex_model_unavailable"})
		return
	}
	service, _ := h.costService()
	quote := service.QuoteNexChatSpend(r.Context(), projectID, route)
	if !quote.Decision.Allowed {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{"error": quote.Decision.Code, "detail": quote.Decision.Reason})
		return
	}
	response := map[string]any{"cost_estimate": quote.Estimate}
	if r.URL.Path == nexWritingPath {
		// A CLI may inherit a working directory or select an alternate profile.
		if _, ok := provider.(*intelligence.OpenAIIntelligenceProvider); !ok {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "writing_isolation_unavailable"})
			return
		}
		sessionID := ""
		if h.auth != nil {
			session := h.auth.AuthenticateRequest(r)
			if session == nil {
				writeError(w, http.StatusForbidden, "writing requires session control")
				return
			}
			sessionID = session.ID
		}
		binding := h.nexWriting.authorize(previousBinding, sessionID, projectID, route, quote, false, time.Now())
		if binding == "" && previousBinding != "" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "writing_route_changed"})
			return
		}
		if binding == "" {
			writeError(w, http.StatusServiceUnavailable, "writing destination unavailable")
			return
		}
		response["writing_binding"] = binding
		response["writing_destination"] = route.DestinationLabel
	}
	writeJSON(w, http.StatusOK, response)
}
