package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func yesNoRuntime(id string, revision uint64) registry.RuntimeSession {
	sess := waitingRuntime(id, revision)
	sess.PromptKind, sess.AttentionSource = "yn", "INFERRED"
	sess.AttentionContext = "Apagar a pasta dist? [y/N]"
	sess.HostGeneration, sess.ProviderGeneration = 3, 7
	return sess
}

func TestOnlyAFullyShownYesNoQuestionGetsButtons(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(*registry.RuntimeSession)
		want bool
	}{
		"yes or no":     {func(*registry.RuntimeSession) {}, true},
		"with command":  {func(s *registry.RuntimeSession) { s.AttentionContext = "rm -rf dist Continue? [y/N]" }, true},
		"free text":     {func(s *registry.RuntimeSession) { s.PromptKind = "free_text" }, false},
		"approval":      {func(s *registry.RuntimeSession) { s.AttentionReason = "APPROVAL" }, false},
		"structured":    {func(s *registry.RuntimeSession) { s.AttentionSource = "AUTHORITATIVE" }, false},
		"answered":      {func(s *registry.RuntimeSession) { s.AttentionSubmittedRevision = 1 }, false},
		"too long":      {func(s *registry.RuntimeSession) { s.AttentionContext = strings.Repeat("a", 200) + "? [y/N]" }, false},
		"cut":           {func(s *registry.RuntimeSession) { s.AttentionContext = "Apagar dist e…" }, false},
		"vague":         {func(s *registry.RuntimeSession) { s.AttentionContext = "Do you want to proceed? [y/N]" }, false},
		"vague short":   {func(s *registry.RuntimeSession) { s.AttentionContext = "Continue anyway? (y/n):" }, false},
		"vague pt":      {func(s *registry.RuntimeSession) { s.AttentionContext = "Deseja continuar? [y/N]" }, false},
		"reply typed":   {func(s *registry.RuntimeSession) { s.AttentionContext = "Apagar dist? [y/N] n" }, false},
		"with a colon":  {func(s *registry.RuntimeSession) { s.AttentionContext = "Apagar dist? (y/n):" }, true},
		"only a prompt": {func(s *registry.RuntimeSession) { s.AttentionContext = "[y/N]" }, false},
	} {
		sess := yesNoRuntime("r", 1)
		tc.edit(&sess)
		if got := noticeAnswer(sess) != nil; got != tc.want {
			t.Errorf("%s: buttons = %v, want %v", name, got, tc.want)
		}
	}
}

func TestButtonsNeedTheChoiceOfTheDevice(t *testing.T) {
	item := snapshotFromRuntime(yesNoRuntime("r", 1))
	for name, tc := range map[string]struct {
		sub  PushSubscription
		want bool
	}{
		"default":          {PushSubscription{}, false},
		"question only":    {PushSubscription{IncludeQuestion: true}, false},
		"without question": {PushSubscription{AnswerFromNotice: true}, false},
		"chosen":           {PushSubscription{IncludeQuestion: true, AnswerFromNotice: true, Language: "es"}, true},
		"connect":          {PushSubscription{IncludeQuestion: true, AnswerFromNotice: true, PushOwner: PushOwner{ConnectDeviceID: "c", FixedAddress: true}}, false},
	} {
		var got struct {
			Waiting int `json:"waiting"`
			Answer  *struct {
				RuntimeID string                                `json:"runtime_id"`
				Yes       string                                `json:"yes"`
				Guard     registry.AttentionResponseExpectation `json:"guard"`
			} `json:"answer"`
		}
		// The number on the icon is added later and must keep the question intact.
		if err := json.Unmarshal(withWaiting(attentionPushPayload(item, tc.sub), 2), &got); err != nil {
			t.Fatal(err)
		}
		if (got.Answer != nil) != tc.want || got.Waiting != 2 {
			t.Fatalf("%s: payload = %+v", name, got)
		}
		if tc.want && (got.Answer.Guard != *item.answer || got.Answer.Yes != "Sí" || got.Answer.RuntimeID != "r") {
			t.Fatalf("%s: answer = %+v", name, got.Answer)
		}
	}
	item.finished = "done"
	if strings.Contains(string(attentionPushPayload(item, PushSubscription{IncludeQuestion: true, AnswerFromNotice: true})), "guard") {
		t.Fatal("finished work offers an answer")
	}
}

func TestAnswerFromNotice(t *testing.T) {
	const phoneEndpoint, otherEndpoint = "https://push.example/phone", "https://push.example/other"
	question := yesNoRuntime("r", 4)
	type sent struct{ runtime, input string }
	var got []sent
	var failure error
	auth, _, err := NewAuthManager("127.0.0.1", "http://127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{auth: auth, push: testPushService(t)}
	srv.runtimeAttention = func(context.Context) ([]registry.RuntimeSession, error) {
		return []registry.RuntimeSession{question}, nil
	}
	srv.answerAttention = func(_ context.Context, id string, guard registry.AttentionResponseExpectation, input string) error {
		if failure != nil {
			return failure
		}
		got = append(got, sent{id, input})
		question.AttentionSubmittedRevision = guard.Revision
		return nil
	}
	now := time.Now()
	session := func(id, role string) *Session {
		sess := &Session{ID: id, CSRFToken: "csrf", CreatedAt: now, ExpiresAt: now.Add(time.Hour), LastActiveAt: now, Remote: true, DeviceID: "device-" + id, Role: role}
		srv.auth.sessions[id] = sess
		return sess
	}
	phone, other, viewer := session("phone", RoleController), session("other", RoleController), session("viewer", RoleViewer)
	subscribe := func(endpoint, device string, answer bool) {
		sub := testSubscription(t, endpoint)
		sub.IncludeQuestion, sub.AnswerFromNotice, sub.DeviceID = true, answer, device
		if err := srv.push.SubscribeDevice(sub); err != nil {
			t.Fatal(err)
		}
	}
	subscribe(phoneEndpoint, phone.DeviceID, true)
	subscribe(otherEndpoint, other.DeviceID, false)

	guard := *noticeAnswer(question)
	stale := guard
	stale.Revision--
	restarted := guard
	restarted.Generation = "3:8"
	post := func(sess *Session, csrf, endpoint, answer string, guard registry.AttentionResponseExpectation) int {
		body, _ := json.Marshal(map[string]any{"endpoint": endpoint, "runtime_id": "r", "answer": answer, "guard": guard})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/push/answer", bytes.NewReader(body))
		if sess != nil {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sess.ID})
		}
		req.Header.Set(csrfHeaderName, csrf)
		rec := httptest.NewRecorder()
		srv.authMiddleware(srv.handlePushAnswer)(rec, req)
		if rec.Code == http.StatusAccepted && !strings.Contains(rec.Body.String(), `"waiting":0`) {
			t.Fatalf("answer does not update the number: %s", rec.Body)
		}
		return rec.Code
	}
	for name, tc := range map[string]struct {
		code, want int
	}{
		"signed out":         {post(nil, "csrf", phoneEndpoint, "yes", guard), http.StatusUnauthorized},
		"forged request":     {post(phone, "", phoneEndpoint, "yes", guard), http.StatusForbidden},
		"viewer":             {post(viewer, "csrf", phoneEndpoint, "yes", guard), http.StatusForbidden},
		"choice is off":      {post(other, "csrf", otherEndpoint, "yes", guard), http.StatusForbidden},
		"another device":     {post(other, "csrf", phoneEndpoint, "yes", guard), http.StatusForbidden},
		"unknown device":     {post(phone, "csrf", "https://push.example/x", "yes", guard), http.StatusForbidden},
		"anything else":      {post(phone, "csrf", phoneEndpoint, "rm -rf /", guard), http.StatusBadRequest},
		"previous question":  {post(phone, "csrf", phoneEndpoint, "yes", stale), http.StatusConflict},
		"restarted terminal": {post(phone, "csrf", phoneEndpoint, "yes", restarted), http.StatusConflict},
	} {
		if tc.code != tc.want {
			t.Errorf("%s: status = %d, want %d", name, tc.code, tc.want)
		}
	}
	failure = errors.New("pipe closed")
	if code := post(phone, "csrf", phoneEndpoint, "no", guard); code != http.StatusBadGateway {
		t.Fatalf("uncertain delivery = %d", code)
	}
	failure = nil
	if len(got) != 0 {
		t.Fatalf("a refused answer reached the agent: %v", got)
	}
	if code := post(phone, "csrf", phoneEndpoint, "no", guard); code != http.StatusAccepted {
		t.Fatalf("answer = %d", code)
	}
	if code := post(phone, "csrf", phoneEndpoint, "yes", guard); code != http.StatusConflict {
		t.Fatalf("second answer = %d", code)
	}
	if len(got) != 1 || got[0] != (sent{"r", "n"}) {
		t.Fatalf("sent = %v", got)
	}
	// Turning it off also stops the notices already on the phone.
	question = yesNoRuntime("r", 5)
	subscribe(phoneEndpoint, phone.DeviceID, false)
	if code := post(phone, "csrf", phoneEndpoint, "yes", *noticeAnswer(question)); code != http.StatusForbidden {
		t.Fatalf("answer after turning it off = %d", code)
	}
}
