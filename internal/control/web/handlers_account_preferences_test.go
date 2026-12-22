package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

func accountPrefsRequest(h *APIHandler, method, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/accounts/preferences", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	h.handleAccountPreferences(rec, req)
	return rec
}

func TestAccountPreferencesRoundTrip(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	h := &APIHandler{}

	var got accountPreferences
	rec := accountPrefsRequest(h, http.MethodGet, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.AutomaticFallback || got.PreventiveSwitching || got.BindingMinRemaining != config.DefaultBindingMinRemaining {
		// Account fallback is opt-in by default (see NewDefaultConfig): a fresh
		// install must not switch accounts without explicit authorization.
		t.Fatalf("new config defaults = %+v", got)
	}

	rec = accountPrefsRequest(h, http.MethodPut, `{"automatic_fallback":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", rec.Code, rec.Body.String())
	}
	cfg, err := config.LoadConfig()
	if err != nil || cfg.AutomaticFallback {
		t.Fatalf("fallback was not persisted off: %+v err=%v", cfg.AutomaticFallback, err)
	}
	rec = accountPrefsRequest(h, http.MethodPut, `{"preventive_switching":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT preventive preference status = %d: %s", rec.Code, rec.Body.String())
	}
	cfg, err = config.LoadConfig()
	if err != nil || !cfg.PreventiveSwitching || cfg.AutomaticFallback {
		t.Fatalf("preventive preference was not independent: %+v err=%v", cfg, err)
	}

	rec = accountPrefsRequest(h, http.MethodPut, `{"binding_min_remaining":30}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT floor status = %d: %s", rec.Code, rec.Body.String())
	}
	cfg, _ = config.LoadConfig()
	if cfg.BindingMinRemaining != 30 || cfg.AutomaticFallback || !cfg.PreventiveSwitching {
		t.Fatalf("partial update must keep the other field: %+v", cfg)
	}
}

func TestAccountPreferencesRejectInvalidInput(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	h := &APIHandler{}
	for name, body := range map[string]string{
		"empty object":          `{}`,
		"floor too high":        `{"binding_min_remaining":150}`,
		"floor negative":        `{"binding_min_remaining":-1}`,
		"malformed json":        `{`,
		"wrong type":            `{"automatic_fallback":"yes"}`,
		"preventive wrong type": `{"preventive_switching":"yes"}`,
	} {
		if rec := accountPrefsRequest(h, http.MethodPut, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, rec.Code)
		}
	}
	if rec := accountPrefsRequest(h, http.MethodDelete, ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE status = %d, want 405", rec.Code)
	}
}

func TestAccountPreferencesSwitchThreshold(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	cfg := config.NewDefaultConfig()
	if got := accountPreferencesFrom(cfg).SwitchAtUsedPercent; got != config.DefaultSwitchAtUsedPercent {
		t.Fatalf("default=%v", got)
	}
	cfg.SwitchAtUsedPercent = 75
	if got := accountPreferencesFrom(cfg).SwitchAtUsedPercent; got != 75 {
		t.Fatalf("configured=%v", got)
	}
}
