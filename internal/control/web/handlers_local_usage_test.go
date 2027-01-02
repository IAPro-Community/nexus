package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestLocalUsageIsOnByDefaultAndCanBeStoppedAndDeleted(t *testing.T) {
	nexus.ResetDefaultForTest()
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Cleanup(nexus.ResetDefaultForTest)
	client, srv, csrf := csrfClient(t)
	st := nexus.Default().Store()
	event := store.LocalUsageEvent{EventHash: "e", Model: "m", InputTokens: 10, OutputTokens: 5, ObservedAt: time.Now()}
	if err := st.SaveLocalUsage(t.Context(), "claude", "f", store.LocalUsageCursor{Offset: 9}, []store.LocalUsageEvent{event}); err != nil {
		t.Fatal(err)
	}
	call := func(method, body string, want int) localUsageStatus {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL()+"/api/v1/usage/local", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %s: status %d, want %d", method, body, resp.StatusCode, want)
		}
		var status localUsageStatus
		_ = json.NewDecoder(resp.Body).Decode(&status)
		return status
	}
	if got := call(http.MethodGet, "", 200); !got.Enabled || !got.CanEnable || got.Messages != 1 || got.InputTokens != 10 {
		t.Fatalf("default status: %+v", got)
	}
	call(http.MethodPut, "{}", 400)
	if got := call(http.MethodPut, `{"enabled":false}`, 200); got.Enabled || got.Messages != 1 {
		t.Fatalf("stopping must keep the data: %+v", got)
	}
	if got := call(http.MethodPut, `{"enabled":true}`, 200); !got.Enabled {
		t.Fatalf("not enabled again: %+v", got)
	}
	if got := call(http.MethodDelete, "", 200); got.Enabled || got.Messages != 0 {
		t.Fatalf("delete must also stop the reading: %+v", got)
	}
	agg, err := st.SummarizeCostObservations(store.CostObservationFilter{})
	if err != nil || agg.ObservationCount != 0 {
		t.Fatalf("cost ledger contaminated: %+v %v", agg, err)
	}
}

func TestLocalTranscriptRequestRejectsRemoteSessions(t *testing.T) {
	cases := []struct {
		name   string
		addr   string
		host   string
		origin string
		want   bool
	}{
		{"local web", "127.0.0.1:5000", "127.0.0.1:3000", "http://127.0.0.1:3000", true},
		{"local desktop", "[::1]:5000", "wails.localhost", "http://wails.localhost", true},
		{"remote LAN", "192.168.1.99:5500", "127.0.0.1:3000", "http://127.0.0.1:3000", false},
		{"remote tunnel host", "127.0.0.1:5000", "my-tunnel.example", "https://my-tunnel.example", false},
		{"remote tunnel origin", "127.0.0.1:5000", "127.0.0.1:3000", "https://my-tunnel.example", false},
		{"malformed origin", "127.0.0.1:5000", "localhost:3000", "not://local", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/v1/cost/external-claude", nil)
			req.RemoteAddr = tc.addr
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := localTranscriptRequest(req); got != tc.want {
				t.Fatalf("localTranscriptRequest()=%t, want %t", got, tc.want)
			}
		})
	}
}
