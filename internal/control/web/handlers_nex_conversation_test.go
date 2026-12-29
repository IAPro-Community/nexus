package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestNexConversationEndpointRequiresAuthCSRFAndScopes(t *testing.T) {
	nexus.ResetDefaultForTest()
	t.Cleanup(nexus.ResetDefaultForTest)
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	client, srv, csrf := csrfClient(t)
	base := srv.URL() + "/api/v1/nex/conversation"
	res, err := client.Get(base)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET status %d", res.StatusCode)
	}
	res.Body.Close()
	deleteReq, _ := http.NewRequest(http.MethodDelete, base, nil)
	res, err = client.Do(deleteReq)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("DELETE without csrf: %d", res.StatusCode)
	}
	deleteReq, _ = http.NewRequest(http.MethodDelete, base, nil)
	deleteReq.Header.Set("X-CSRF-Token", csrf)
	res, err = client.Do(deleteReq)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("DELETE with csrf: %d", res.StatusCode)
	}
	staleEdit, _ := http.NewRequest(http.MethodDelete, base+"?user_sequence=99", nil)
	staleEdit.Header.Set("X-CSRF-Token", csrf)
	res, err = client.Do(staleEdit)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("stale edit status: %d", res.StatusCode)
	}
	invalidEdit, _ := http.NewRequest(http.MethodDelete, base+"?user_sequence=bad", nil)
	invalidEdit.Header.Set("X-CSRF-Token", csrf)
	res, err = client.Do(invalidEdit)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid edit sequence status: %d", res.StatusCode)
	}
	unknown, err := client.Get(base + "?project_id=unknown_project")
	if err != nil {
		t.Fatal(err)
	}
	unknown.Body.Close()
	if unknown.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown scope status: %d", unknown.StatusCode)
	}
}

func TestNexAssistantDeterministicChatPersistsWhenOptedIn(t *testing.T) {
	nexus.ResetDefaultForTest()
	t.Cleanup(nexus.ResetDefaultForTest)
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	client, srv, csrf := csrfClient(t)
	body, _ := json.Marshal(map[string]any{
		"message": "status", "project_id": "", "persist": true,
		"request_id": "test-nex-request-0001",
	})
	lastUserSequence := int64(0)
	send := func() string {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, srv.URL()+"/api/v1/nex/assistant", bytes.NewReader(body))
		req.Header.Set("X-CSRF-Token", csrf)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("persist chat status %d", res.StatusCode)
		}
		var reply struct {
			Answer       string `json:"answer"`
			UserSequence int64  `json:"user_sequence"`
		}
		if err := json.NewDecoder(res.Body).Decode(&reply); err != nil {
			t.Fatal(err)
		}
		lastUserSequence = reply.UserSequence
		return reply.Answer
	}
	if a, b := send(), send(); a == "" || a != b {
		t.Fatalf("dedup response mismatch: %q %q", a, b)
	}
	statusRes, statusErr := client.Get(srv.URL() + "/api/v1/nex/conversation?request_id=test-nex-request-0001")
	if statusErr != nil {
		t.Fatal(statusErr)
	}
	var status struct {
		Status   string
		Answer   string
		Sequence int64 `json:"user_sequence"`
	}
	if err := json.NewDecoder(statusRes.Body).Decode(&status); err != nil || status.Status != "completed" || status.Answer == "" || status.Sequence != lastUserSequence {
		t.Fatal(status, err)
	}
	statusRes.Body.Close()
	if lastUserSequence <= 0 {
		t.Fatal("assistant response must expose the saved user sequence for editing")
	}
	res, err := client.Get(srv.URL() + "/api/v1/nex/conversation")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var data struct {
		Turns []struct {
			Sequence int64  `json:"sequence"`
			Role     string `json:"role"`
		} `json:"turns"`
	}
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil || len(data.Turns) != 2 {
		t.Fatalf("Nex conversation not persisted: len=%d err=%v", len(data.Turns), err)
	}
	if data.Turns[0].Sequence <= 0 {
		t.Fatal("persisted user turn must expose its sequence for safe editing")
	}
	if data.Turns[0].Sequence != lastUserSequence {
		t.Fatalf("chat response sequence %d does not match history %d", lastUserSequence, data.Turns[0].Sequence)
	}
	editReq, _ := http.NewRequest(http.MethodDelete, srv.URL()+"/api/v1/nex/conversation?user_sequence="+strconv.FormatInt(data.Turns[0].Sequence, 10), nil)
	editReq.Header.Set("X-CSRF-Token", csrf)
	res, err = client.Do(editReq)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("delete latest exchange status %d", res.StatusCode)
	}
	res, err = client.Get(srv.URL() + "/api/v1/nex/conversation")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil || len(data.Turns) != 0 {
		t.Fatalf("edited exchange should be removed: len=%d err=%v", len(data.Turns), err)
	}
}
