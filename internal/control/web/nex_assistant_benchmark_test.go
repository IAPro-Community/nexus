package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// BenchmarkNexAgentQuery measures a complete local handler call, including
// rebuilding the HUD projection from SQLite. No live accounts or agents.
// Run with -benchtime=100x for a comparable nearest-rank p95.
func BenchmarkNexAgentQuery(b *testing.B) {
	for _, size := range []int{0, 1, 27, 200} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.Setenv("NEXUS_CONFIG_DIR", b.TempDir())
			b.Setenv("NEXUS_DATA_DIR", b.TempDir())
			b.Setenv("HOME", b.TempDir())
			b.Setenv("NEXUS_REAL_HOME", "")
			st, err := nexus.OpenStore()
			if err != nil {
				b.Fatal(err)
			}
			defer st.Close()
			project, err := st.CreateProject(store.Project{Name: "Benchmark", CanonicalPath: b.TempDir()})
			if err != nil {
				b.Fatal(err)
			}
			for i := range size {
				if _, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: fmt.Sprintf("Agent %d", i), Status: "RUNNING"}); err != nil {
					b.Fatal(err)
				}
			}
			n := nexus.NewWithStoreAndExecutor(st, nil)
			body := fmt.Sprintf(`{"message":"Active agents","language":"en","project_id":%q}`, project.ID)
			var samples []time.Duration
			for b.Loop() {
				h := &NexusHandler{nexus: n, hud: nexus.NewHUDApplicationService(n)}
				req := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(body))
				response := httptest.NewRecorder()
				start := time.Now()
				h.handleNexAssistant(response, req)
				samples = append(samples, time.Since(start))
				var reply struct{ Answer, Query, Source string }
				if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &reply) != nil ||
					reply.Query != "agents" || reply.Source != "nexus_snapshot" ||
					!strings.Contains(reply.Answer, fmt.Sprintf("out of %d registered", size)) {
					b.Fatalf("unexpected result for %d agents: %d %s", size, response.Code, response.Body.String())
				}
			}
			slices.Sort(samples)
			b.ReportMetric(float64(samples[(95*len(samples)-1)/100])/float64(time.Millisecond), "ms/p95")
		})
	}
}
