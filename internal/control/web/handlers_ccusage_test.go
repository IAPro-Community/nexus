package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func ccusageTestReport() string {
	now := time.Now().UTC()
	day1 := now.AddDate(0, 0, -3).Format("2006-01-02")
	day2 := now.AddDate(0, 0, -2).Format("2006-01-02")
	return fmt.Sprintf(`{"daily":[
	{"date":%q,"inputTokens":10,"outputTokens":5,"totalTokens":15},
	{"date":%q,"inputTokens":0,"outputTokens":0}
]}`, day1, day2)
}

func TestCCUsageConsentAndDeduplication(t *testing.T) {
	nexus.ResetDefaultForTest()
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	t.Cleanup(nexus.ResetDefaultForTest)
	client, srv, csrf := csrfClient(t)

	post := func(body string) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, srv.URL()+"/api/v1/cost/external-ccusage", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	get := func(query string) store.ExternalCCUsageSummary {
		t.Helper()
		resp, err := client.Get(srv.URL() + "/api/v1/cost/external-ccusage" + query)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET status %d", resp.StatusCode)
		}
		var summary store.ExternalCCUsageSummary
		if err := json.NewDecoder(resp.Body).Decode(&summary); err != nil {
			t.Fatal(err)
		}
		return summary
	}
	importBody := func(agent, report string) string {
		encoded, err := json.Marshal(map[string]any{
			"consent": true,
			"agent":   agent,
			"report":  json.RawMessage(report),
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(encoded)
	}

	report := ccusageTestReport()

	// No consent, nothing persisted.
	without := post(`{"consent":false,"agent":"codex","report":` + report + `}`)
	without.Body.Close()
	if without.StatusCode != http.StatusBadRequest {
		t.Fatalf("must require consent, got %d", without.StatusCode)
	}
	if got := get(""); got.Rows != 0 {
		t.Fatalf("import without consent persisted rows: %+v", got)
	}

	// Explicit consent imports the document once.
	first := post(importBody("codex", report))
	if first.StatusCode != http.StatusOK {
		first.Body.Close()
		t.Fatalf("import status %d", first.StatusCode)
	}
	var imported struct {
		Imported int64                        `json:"imported"`
		Summary  store.ExternalCCUsageSummary `json:"summary"`
	}
	if err := json.NewDecoder(first.Body).Decode(&imported); err != nil {
		t.Fatal(err)
	}
	first.Body.Close()
	if imported.Imported != 2 || imported.Summary.Rows != 2 || !imported.Summary.Unattributed {
		t.Fatalf("import contract invalid: %+v", imported)
	}

	// The same document again must not duplicate rows.
	repeat := post(importBody("codex", report))
	repeat.Body.Close()
	if repeat.StatusCode != http.StatusOK {
		t.Fatalf("repeat import status %d", repeat.StatusCode)
	}
	again := get("")
	if again.Rows != 2 || again.InputTokens != 10 || again.OutputTokens != 5 {
		t.Fatalf("repeat import changed totals: %+v", again)
	}

	// A different agent keeps its own rows.
	if resp := post(importBody("claude", report)); resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		t.Fatalf("second agent status %d", resp.StatusCode)
	} else {
		resp.Body.Close()
	}
	if got := get(""); got.Rows != 4 || got.Agents != 2 {
		t.Fatalf("agent separation invalid: %+v", got)
	}

	// Window filtering: rows from the fixture fall outside a 1-day window.
	if got := get("?days=1"); got.Rows != 0 {
		t.Fatalf("1-day window included old rows: %+v", got)
	}

	// Invalid, duplicated and unsupported documents are rejected without
	// changing the stored totals.
	for name, body := range map[string]string{
		"invalid date":      importBody("codex", `{"daily":[{"date":"2026-02-31","inputTokens":-1}]}`),
		"duplicate date":    importBody("codex", `{"daily":[{"date":"2026-12-18","inputTokens":1},{"date":"2026-12-18","outputTokens":2}]}`),
		"unsupported agent": importBody("cursor", report),
		"empty report":      importBody("codex", `{}`),
		"missing report":    `{"consent":true,"agent":"codex"}`,
	} {
		resp := post(body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s: status %d, want 400", name, resp.StatusCode)
		}
	}
	if got := get(""); got.Rows != 4 {
		t.Fatalf("rejected imports changed totals: %+v", got)
	}

	// Oversized envelope is refused before parsing.
	huge := strings.Repeat(" ", ccusageEnvelopeLimit+1)
	over := post(huge)
	over.Body.Close()
	if over.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status %d, want 413", over.StatusCode)
	}

	// External usage never contaminates the canonical cost ledger.
	agg, err := nexus.Default().Store().SummarizeCostObservations(store.CostObservationFilter{})
	if err != nil || agg.ObservationCount != 0 {
		t.Fatalf("ledger contaminated: %+v %v", agg, err)
	}

	// Consent revocation clears every imported row.
	del, err := http.NewRequest(http.MethodDelete, srv.URL()+"/api/v1/cost/external-ccusage", nil)
	if err != nil {
		t.Fatal(err)
	}
	del.Header.Set("X-CSRF-Token", csrf)
	delResp, err := client.Do(del)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("clear status %d", delResp.StatusCode)
	}
	if got := get(""); got.Rows != 0 {
		t.Fatalf("clear left rows: %+v", got)
	}
}
