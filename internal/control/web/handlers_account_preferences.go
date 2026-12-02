package web

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// accountPreferences is the account-balancing slice of the persisted config
// that the Accounts screen lets the user change.
type accountPreferences struct {
	AutomaticFallback   bool    `json:"automatic_fallback"`
	BindingMinRemaining float64 `json:"binding_min_remaining"`
}

func accountPreferencesFrom(cfg config.Config) accountPreferences {
	floor := cfg.BindingMinRemaining
	if floor <= 0 {
		floor = config.DefaultBindingMinRemaining
	}
	return accountPreferences{AutomaticFallback: cfg.AutomaticFallback, BindingMinRemaining: floor}
}

// handleAccountPreferences serves GET/PUT /api/v1/accounts/preferences.
// PUT changes only the fields present in the body.
func (h *APIHandler) handleAccountPreferences(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg, err := config.LoadConfig()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, accountPreferencesFrom(cfg))
	case http.MethodPut:
		var body struct {
			AutomaticFallback   *bool    `json:"automatic_fallback"`
			BindingMinRemaining *float64 `json:"binding_min_remaining"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}
		if body.AutomaticFallback == nil && body.BindingMinRemaining == nil {
			writeError(w, http.StatusBadRequest, "no preference provided")
			return
		}
		if body.BindingMinRemaining != nil && (*body.BindingMinRemaining < 0 || *body.BindingMinRemaining > 100) {
			writeError(w, http.StatusBadRequest, "binding_min_remaining must be between 0 and 100")
			return
		}
		cfg, err := config.LoadConfig()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if body.AutomaticFallback != nil {
			cfg.AutomaticFallback = *body.AutomaticFallback
		}
		if body.BindingMinRemaining != nil {
			cfg.BindingMinRemaining = *body.BindingMinRemaining
		}
		if err := config.SaveConfig(cfg); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, accountPreferencesFrom(cfg))
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
