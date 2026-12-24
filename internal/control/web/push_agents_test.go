package web

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func waitingRuntime(id string, revision uint64) registry.RuntimeSession {
	return registry.RuntimeSession{
		RuntimeID: id, Title: "Revisor", ProjectID: "loja", ProjectName: "Loja",
		State: registry.StateWaiting, AttentionKind: "needs_user", AttentionReason: "QUESTION",
		PromptKind: "free_text", AttentionContext: "Uso a senha s3nh4?", AttentionFingerprint: "f", AttentionRevision: revision,
	}
}

func testSubscription(t *testing.T, endpoint string) PushSubscription {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return PushSubscription{
		Endpoint: endpoint,
		P256DH:   base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	}
}

func testPushService(t *testing.T) *pushService {
	t.Helper()
	svc, err := newPushService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc.remoteClient = svc.client
	return svc
}

// The same rules as isHonestNeedsUser in web/src/app/documentTitle.ts.
func TestRuntimeNeedsUserMatchesTheInterface(t *testing.T) {
	change := func(edit func(*registry.RuntimeSession)) registry.RuntimeSession {
		sess := waitingRuntime("r", 1)
		edit(&sess)
		return sess
	}
	for name, tc := range map[string]struct {
		sess registry.RuntimeSession
		want bool
	}{
		"question":         {waitingRuntime("r", 1), true},
		"native status":    {change(func(s *registry.RuntimeSession) { s.PromptKind = "native_status" }), true},
		"legacy approval":  {change(func(s *registry.RuntimeSession) { s.AttentionKind, s.AttentionReason = "", "APPROVAL" }), true},
		"no known prompt":  {change(func(s *registry.RuntimeSession) { s.PromptKind = "none" }), false},
		"nothing asked":    {change(func(s *registry.RuntimeSession) { s.AttentionContext = "\uFFFD\x01 " }), false},
		"stopped":          {change(func(s *registry.RuntimeSession) { s.State = registry.StateStopped }), false},
		"working again":    {change(func(s *registry.RuntimeSession) { s.AttentionKind = "working" }), false},
		"already answered": {change(func(s *registry.RuntimeSession) { s.AttentionSubmittedRevision = 1 }), false},
	} {
		if got := runtimeNeedsUser(tc.sess); got != tc.want {
			t.Errorf("%s: needs user = %v, want %v", name, got, tc.want)
		}
	}
}

func TestLockScreenHidesTheQuestionUnlessAsked(t *testing.T) {
	item := snapshotFromRuntime(waitingRuntime("01RUNTIME", 1))
	read := func(sub PushSubscription) map[string]string {
		var got map[string]string
		if err := json.Unmarshal(attentionPushPayload(item, sub), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	quiet := read(PushSubscription{})
	if quiet["title"] != "Revisor" || quiet["body"] != "Loja · Fez uma pergunta" || quiet["url"] != "/p/loja/terminals/01RUNTIME" {
		t.Fatalf("payload = %v", quiet)
	}
	if got := read(PushSubscription{Language: "en"})["body"]; got != "Loja · Asked a question" {
		t.Fatalf("english body = %q", got)
	}
	if got := read(PushSubscription{IncludeQuestion: true})["body"]; got != "Loja · Uso a senha s3nh4?" {
		t.Fatalf("detailed body = %q", got)
	}
	item.approval = true
	if got := read(PushSubscription{})["body"]; got != "Loja · Pede aprovação" {
		t.Fatalf("approval body = %q", got)
	}
	item.projectID = ""
	if got := read(PushSubscription{})["url"]; got != pushAgentsRoute {
		t.Fatalf("route without a project = %q", got)
	}
}

func TestAgentQuestionIsAnnouncedOnceAndAgainWhenAskedAgain(t *testing.T) {
	var delivered int32
	var status atomic.Int32
	status.Store(http.StatusCreated)
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&delivered, 1)
		w.WriteHeader(int(status.Load()))
	}))
	defer endpoint.Close()
	svc := testPushService(t)
	if err := svc.SubscribeDevice(testSubscription(t, endpoint.URL)); err != nil {
		t.Fatal(err)
	}
	pending := []registry.RuntimeSession{waitingRuntime("a", 1)}
	srv := &Server{push: svc, runtimeAttention: func(context.Context) ([]registry.RuntimeSession, error) { return pending, nil }}
	tracker := newAttentionTracker()
	poll := func(want int, when string) {
		t.Helper()
		if got := srv.pollAttention(context.Background(), tracker); got != want {
			t.Fatalf("%s: delivered = %d, want %d", when, got, want)
		}
	}
	poll(1, "new question")
	poll(0, "same question")
	pending[0].AttentionRevision = 2
	poll(1, "asked again")
	pending[0].AttentionSubmittedRevision = 2
	poll(0, "answered")

	// Nobody reached: try again, but not forever.
	status.Store(http.StatusBadGateway)
	pending = []registry.RuntimeSession{waitingRuntime("b", 1)}
	before := atomic.LoadInt32(&delivered)
	for range 3 * pushAttentionMaxAttempts {
		poll(0, "unreachable")
	}
	if tries := atomic.LoadInt32(&delivered) - before; tries != pushAttentionMaxAttempts {
		t.Fatalf("attempts = %d", tries)
	}

	// Many at once ring once.
	status.Store(http.StatusCreated)
	pending = nil
	for _, id := range []string{"c", "d", "e", "f"} {
		pending = append(pending, waitingRuntime(id, 1))
	}
	poll(1, "many at once")
}

func TestPhoneRingsOnceAndRevocationEndsIt(t *testing.T) {
	srv := connectTestServer(t)
	srv.push = testPushService(t)
	link := testSubscription(t, "https://push.example/link")
	link.PushOwner = PushOwner{DeviceID: "session", ConnectDeviceID: "phone"}
	if err := srv.push.SubscribeDevice(link); err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{"https://push.example/old", "https://push.example/fixed"} {
		if err := srv.SubscribeConnectPush("phone", testSubscription(t, address)); err != nil {
			t.Fatal(err)
		}
	}
	if err := srv.SubscribeConnectPush("other", testSubscription(t, "https://push.example/other")); err != nil {
		t.Fatal(err)
	}
	var reached []string
	srv.push.NotifyEach(func(sub PushSubscription) []byte {
		reached = append(reached, strings.TrimPrefix(sub.Endpoint, "https://push.example/"))
		return nil
	})
	if got := strings.Join(reached, " "); got != "fixed other" {
		t.Fatalf("notified %q", got)
	}

	owner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	request := httptest.NewRequest(http.MethodPost, remoteConnectOwnerPath+"revoke", strings.NewReader(`{"device_id":"phone"}`))
	srv.serveRemoteConnectOwner(owner, httptest.NewRecorder(), request)
	if srv.push.fixedAddressDevice("phone") || !srv.push.fixedAddressDevice("other") || srv.push.Count() != 1 {
		t.Fatalf("subscriptions after revocation = %d", srv.push.Count())
	}

	// A link subscription also ends with its web session.
	link.PushOwner = PushOwner{DeviceID: "expired"}
	if err := srv.push.SubscribeDevice(link); err != nil {
		t.Fatal(err)
	}
	srv.pruneEndedPushDevices(srv.push)
	if srv.push.Count() != 1 {
		t.Fatal("subscription outlived its session")
	}
}

func TestDevicesCannotAimNotificationsAtTheLocalNetwork(t *testing.T) {
	var hits atomic.Int32
	local := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer local.Close()
	svc, err := newPushService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sub := testSubscription(t, local.URL)
	sub.PushOwner = PushOwner{ConnectDeviceID: "phone", FixedAddress: true}
	if err := svc.SubscribeDevice(sub); err != nil {
		t.Fatal(err)
	}
	_, err = svc.deliver(sub, []byte("x"))
	if err == nil || !strings.Contains(err.Error(), errPrivatePushAddress.Error()) || hits.Load() != 0 {
		t.Fatalf("local delivery error = %v, hits = %d", err, hits.Load())
	}
	sub.Endpoint = "http://push.example/plain"
	if svc.SubscribeDevice(sub) == nil {
		t.Fatal("plain address was accepted from a device")
	}
}

func TestConnectPushOperations(t *testing.T) {
	srv := connectTestServer(t)
	srv.push = testPushService(t)
	call := func(name string, grant remoteconnect.DeviceGrant, payload string) (string, error) {
		t.Helper()
		for _, operation := range remoteConnectPushOperations(srv) {
			if operation.Name == name {
				raw, err := operation.Handle(context.Background(), grant, json.RawMessage(payload))
				return string(raw), err
			}
		}
		t.Fatalf("missing operation %s", name)
		return "", nil
	}
	viewer := remoteconnect.DeviceGrant{Scope: RoleViewer, DeviceID: "phone"}
	sub := testSubscription(t, "https://push.example/1")
	request, _ := json.Marshal(connectPushRequest{Endpoint: sub.Endpoint, P256DH: sub.P256DH, Auth: sub.Auth, Language: "es"})
	if raw, err := call("push.subscribe", viewer, string(request)); err != nil || raw != `{"subscribed":true}` {
		t.Fatalf("subscribe = %s, %v", raw, err)
	}
	if raw, err := call("push.state", viewer, "null"); err != nil || raw != `{"public_key":"`+srv.push.PublicKey()+`","subscribed":true}` {
		t.Fatalf("state = %s, %v", raw, err)
	}
	if _, err := call("push.unsubscribe", viewer, "null"); err != nil || srv.push.Count() != 0 {
		t.Fatalf("unsubscribe: %v, %d left", err, srv.push.Count())
	}
	for name, grant := range map[string]remoteconnect.DeviceGrant{
		"revoked": {Scope: RoleViewer, DeviceID: "phone", RevokedAt: 1},
		"manager": {Scope: RoleManager, DeviceID: "phone"},
		"nobody":  {Scope: RoleViewer},
	} {
		if _, err := call("push.subscribe", grant, string(request)); err == nil {
			t.Fatalf("%s subscribed", name)
		}
	}
	if _, err := call("push.subscribe", viewer, `{"connect_device_id":"other"}`); err == nil {
		t.Fatal("a device chose the owner of a subscription")
	}
}
