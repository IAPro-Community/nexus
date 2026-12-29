package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestResourceRecommendCarriesTheEntryOrder(t *testing.T) {
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	h := &NexusHandler{resources: nexus.NewResourceApplicationService(emptyResources{})}
	rec := httptest.NewRecorder()
	h.handleResourceRecommend(rec, httptest.NewRequest(http.MethodPost, "/api/v1/resources/recommend", strings.NewReader(`{"requirements":{},"workspace":"/tmp/x"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"entry_order":[]`) {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

type emptyResources struct{ nexus.ResourceReader }

func (emptyResources) ListResources() ([]nexus.ProviderAccount, error) { return nil, nil }
