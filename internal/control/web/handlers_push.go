package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

// pushService returns the per-server Web Push service, creating it on first
// use. Key generation and persistence are cheap and happen once.
func (s *Server) pushService() (*pushService, error) {
	s.pushInit.Do(func() {
		// Tests and embedded callers may provide a ready service before the
		// first request. Read that value only inside sync.Once so concurrent
		// first use remains race-free.
		if s.push != nil {
			return
		}
		s.push, s.pushErr = newPushService(loopbackAuthStoreDir())
	})
	return s.push, s.pushErr
}

// forgetPush drops the notifications of an access that ended. It never fails
// the revocation itself; the attention cycle prunes ended sessions again.
func (s *Server) forgetPush(ended func(PushOwner) bool) {
	svc, err := s.pushService()
	if err == nil {
		err = svc.removeWhere(ended)
	}
	if err != nil {
		slog.Warn("unable to forget push subscriptions of a revoked device", "error", err)
	}
}

// handlePushState reports whether a phone can subscribe and the VAPID public
// key the browser needs. The key is public by definition; no secret leaves.
func (s *Server) handlePushState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	svc, err := s.pushService()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "push service unavailable")
		return
	}
	sess := s.auth.AuthenticateRequest(r)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":       true,
		"public_key":    svc.PublicKey(),
		"subscriptions": svc.Count(),
		"role":          sessionRole(sess),
		// The phone came through Connect and may subscribe there, where the
		// address never changes, or already did.
		"connect_device":     sess != nil && sess.ConnectDeviceID != "",
		"connect_subscribed": sess != nil && svc.fixedAddressDevice(sess.ConnectDeviceID),
	})
}

// handlePushWaiting reports how many requests wait for the user, so an open app
// corrects the number on its icon. It is the same count the notices carry.
func (s *Server) handlePushWaiting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	pending, ok := s.waitingForUser(r.Context())
	if !ok {
		// Not zero: the app keeps the number it has.
		writeError(w, http.StatusServiceUnavailable, "attention state unavailable")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]int{"waiting": countWaiting(pending)})
}

type pushSubscriptionPayload struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Language        string `json:"language"`
	IncludeQuestion bool   `json:"include_question"`
	// AnswerFromNotice only counts together with IncludeQuestion.
	AnswerFromNotice bool `json:"answer_from_notice"`
}

// handlePushSubscribe stores one browser subscription. Both the host and a
// paired device may subscribe: the phone is usually the device that needs the
// notification when its tab is closed.
func (s *Server) handlePushSubscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	svc, err := s.pushService()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "push service unavailable")
		return
	}
	var payload pushSubscriptionPayload
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid subscription payload")
		return
	}
	sub := PushSubscription{
		Endpoint: payload.Endpoint, P256DH: payload.Keys.P256DH, Auth: payload.Keys.Auth,
		Language: payload.Language, IncludeQuestion: payload.IncludeQuestion,
		AnswerFromNotice: payload.AnswerFromNotice,
	}
	if sess := s.auth.AuthenticateRequest(r); sess != nil && sess.Remote {
		sub.PushOwner = PushOwner{DeviceID: sess.DeviceID, ConnectDeviceID: sess.ConnectDeviceID}
	}
	if err := svc.SubscribeDevice(sub); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"subscribed":    true,
		"subscriptions": svc.Count(),
	})
}

// handlePushUnsubscribe removes the subscription matching the endpoint so a
// user can opt out from the same device that registered it.
func (s *Server) handlePushUnsubscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	svc, err := s.pushService()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "push service unavailable")
		return
	}
	var payload struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if strings.TrimSpace(payload.Endpoint) == "" {
		writeError(w, http.StatusBadRequest, "endpoint is required")
		return
	}
	if err := svc.Unsubscribe(payload.Endpoint); err != nil {
		writeError(w, http.StatusInternalServerError, "unable to persist subscription state")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"subscribed":    false,
		"subscriptions": svc.Count(),
	})
}

// handlePushTest delivers one real notification to every subscription. It is
// limited to the host session so a paired device cannot use it to spam others.
func (s *Server) handlePushTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sess := s.auth.AuthenticateRequest(r)
	if sess == nil || sess.Remote {
		writeError(w, http.StatusForbidden, "push test requires the host session")
		return
	}
	svc, err := s.pushService()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "push service unavailable")
		return
	}
	payload, err := json.Marshal(map[string]any{
		"title": "Nexus",
		"body":  "Notificações remotas ativas neste dispositivo.",
		"url":   "/",
		"tag":   "nexus-push-test",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to build payload")
		return
	}
	writeJSON(w, http.StatusOK, svc.Notify(payload))
}
