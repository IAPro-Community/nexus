package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestNexConversationPreviewExportAndRestore(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h := &NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	call := func(query string, body any, status int) *httptest.ResponseRecorder {
		t.Helper()
		method := http.MethodGet
		var data []byte
		if body != nil {
			method = http.MethodPost
			data, err = json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
		}
		w := httptest.NewRecorder()
		h.handleNexConversation(w, httptest.NewRequest(method, "/api/v1/nex/conversation?"+query, bytes.NewReader(data)))
		if w.Code != status {
			t.Fatalf("%s %s = %d: %s", method, query, w.Code, w.Body.String())
		}
		return w
	}
	thread, err := st.OpenNexThread("", "", true)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		_, err := thread.SaveExchange(fmt.Sprintf("request-%d", i), fmt.Sprintf("question-%d", i), strings.Repeat("界", 700), "nexus_snapshot", store.NexExchangeOptions{EvidenceIDs: []string{"mission-1"}})
		if err != nil {
			t.Fatal(err)
		}
	}
	w := call("preview=true", nil, http.StatusOK)
	var preview struct {
		Summary  []nexSummaryEntry
		Context  []nexAssistantTurn
		Recovery store.NexRecoveryState
	}
	if err := json.Unmarshal(w.Body.Bytes(), &preview); err != nil || len(preview.Summary) != 5 || len(preview.Context) != 8 ||
		preview.Context[0].Content != "question-1" || len(preview.Context[1].Content) > 1000 || !utf8.ValidString(preview.Context[1].Content) ||
		len(preview.Context[1].EvidenceIDs) != 0 || preview.Recovery.Enabled || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("invalid history projection: %v", err)
	}
	item := preview.Summary[0]
	if item.UserSequence == 0 || item.AssistantSequence <= item.UserSequence || len(item.EvidenceIDs) != 1 ||
		utf8.RuneCountInString(item.Answer) != 160 || !strings.Contains(w.Body.String(), `"external_sent":false`) {
		t.Fatal(item)
	}
	call("recovery=true", map[string]any{"operation": "enable"}, http.StatusBadRequest)
	call("recovery=true", map[string]any{"operation": "enable", "confirmed": true}, http.StatusOK)
	w = call("preview=true", nil, http.StatusOK)
	if err := json.Unmarshal(w.Body.Bytes(), &preview); err != nil || len(preview.Recovery.Points) != 1 {
		t.Fatal(preview.Recovery, err)
	}
	restore := map[string]any{"operation": "restore", "confirmed": true, "title": "copy", "sequence": preview.Recovery.Points[0].Sequence}
	call("recovery=true", restore, http.StatusCreated)
	call("recovery=true", map[string]any{"operation": "disable", "confirmed": true}, http.StatusOK)
	call("recovery=true", restore, http.StatusNotFound)
	w = call("export=true", nil, http.StatusOK)
	var backup store.NexConversationBackup
	if err := json.Unmarshal(w.Body.Bytes(), &backup); err != nil || len(backup.Turns) != 10 ||
		!backup.Persisted || backup.Checksum == "" || w.Header().Get("Content-Disposition") == "" {
		t.Fatal(err)
	}
	body := map[string]any{"title": "import", "backup": backup}
	call("import=true", body, http.StatusBadRequest)
	body["confirmed"] = true
	call("import=true&conversation_id=target", body, http.StatusBadRequest)
	call("import=true", body, http.StatusCreated)
	cfg := coreconfig.NewDefaultConfig()
	cfg.NexHistoryExchanges = 1
	if err := coreconfig.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	call("import=true", body, http.StatusBadRequest)
	w = call("preview=true", nil, http.StatusOK)
	if strings.Contains(w.Body.String(), "question-3") || !strings.Contains(w.Body.String(), "question-4") {
		t.Fatal("preview bypassed retention")
	}
}

func TestNexConversationRecoveryRejectsOversizedUpload(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"title":"`+strings.Repeat("x", nexBackupBodyLimit)+`"}`))
	w := httptest.NewRecorder()
	if decodeNexRecoveryRequest(w, r, nexBackupBodyLimit, &struct{ Title string }{}) || w.Code != http.StatusRequestEntityTooLarge {
		t.Fatal(w.Code, w.Body.String())
	}
}
