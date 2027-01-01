package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IAPro-Community/nexus/internal/voice"
)

// Reading never installs or removes anything.
func TestVoiceLocalChangesOnlyOnWrites(t *testing.T) {
	engine := &voice.LocalEngine{
		Binary: func() string { return "" },
		Dir:    func() (string, error) { return t.TempDir(), nil },
		Model:  voice.LocalModel{Name: "m.bin", Bytes: 1},
	}
	service := voice.NewServiceWith(voice.NewStore(), nil)
	service.UseLocal(engine)
	h := &NexusHandler{voice: service}
	for method, want := range map[string]int{
		http.MethodGet:    http.StatusMethodNotAllowed,
		http.MethodPost:   http.StatusConflict, // no program in this installation
		http.MethodDelete: http.StatusOK,
	} {
		response := httptest.NewRecorder()
		h.handleVoiceLocal(response, httptest.NewRequest(method, "/api/v1/voice/local", nil))
		if response.Code != want {
			t.Errorf("%s: status=%d want=%d body=%s", method, response.Code, want, response.Body)
		}
	}
}
