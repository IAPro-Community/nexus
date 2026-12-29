package browsercontrol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// localResearchFixtureProxyPolicy is deliberately scoped to the test server's
// loopback address and ephemeral port. Production Research never uses this policy.
func localResearchFixtureProxyPolicy(t *testing.T, targetURL string) researchProxyPolicy {
	t.Helper()
	target, err := url.Parse(targetURL)
	if err != nil {
		t.Fatalf("parse local Research fixture URL: %v", err)
	}
	port, err := strconv.ParseUint(target.Port(), 10, 16)
	if err != nil || port == 0 {
		t.Fatalf("invalid local Research fixture port: %q", target.Port())
	}
	fixtureIP, err := netip.ParseAddr(target.Hostname())
	if err != nil || !fixtureIP.IsLoopback() {
		t.Fatalf("Research fixture did not bind loopback: %q", target.Hostname())
	}
	return researchProxyPolicy{
		allowIP: func(addr netip.Addr) bool { return addr == fixtureIP },
		allowedPorts: map[uint16]struct{}{
			uint16(port): {},
		},
		testOnlyAllowInsecureTLSCerts: true,
	}
}

func TestNexResearchChromiumFixture(t *testing.T) {
	if os.Getenv("NEXUS_BROWSER_INTEGRATION") != "1" {
		t.Skip("set NEXUS_BROWSER_INTEGRATION=1 to check the isolated browser fixture")
	}
	if _, err := chromeExecutable(); err != nil {
		t.Skipf("no Chromium available: %v", err)
	}
	var loads atomic.Int32
	fixtureHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loads.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		worker := ""
		webrtc := ""
		if r.URL.Query().Get("worker") == "1" {
			worker = `<script>const w=new Worker(URL.createObjectURL(new Blob(["onmessage=()=>postMessage('ready')"],{type:'text/javascript'})));w.onmessage=()=>w.terminate();w.postMessage('start');</script>`
		}
		if r.URL.Path == "/webrtc" {
			webrtc = `<script>
window.__nexP2PPromise = (async () => {
 if (typeof RTCPeerConnection !== 'function') return '';
 const waitForGathering = pc => pc.iceGatheringState === 'complete' ? Promise.resolve() : new Promise(resolve => {
   const done = () => { if (pc.iceGatheringState === 'complete') { pc.removeEventListener('icegatheringstatechange', done); resolve(); } };
   pc.addEventListener('icegatheringstatechange', done);
   setTimeout(() => { pc.removeEventListener('icegatheringstatechange', done); resolve(); }, 4000);
 });
 const left = new RTCPeerConnection({iceServers: []});
 const right = new RTCPeerConnection({iceServers: []});
 const channel = left.createDataChannel('research-fixture');
 let received = '';
 right.ondatachannel = event => { event.channel.onmessage = message => {
   received = message.data;
   document.body.appendChild(document.createTextNode('P2P private payload'));
 }; };
 await left.setLocalDescription(await left.createOffer());
 await waitForGathering(left);
 await right.setRemoteDescription(left.localDescription);
 await right.setLocalDescription(await right.createAnswer());
 await waitForGathering(right);
 await left.setRemoteDescription(right.localDescription);
 const opened = await Promise.race([
   new Promise(resolve => channel.readyState === 'open' ? resolve(true) : channel.addEventListener('open', () => resolve(true), {once: true})),
   new Promise(resolve => setTimeout(() => resolve(false), 3500)),
 ]);
 if (opened) {
   channel.send('P2P private payload');
   await Promise.race([
     new Promise(resolve => { const check = setInterval(() => { if (received) { clearInterval(check); resolve(); } }, 20); }),
     new Promise(resolve => setTimeout(resolve, 1000)),
   ]);
 }
 return received;
})();
</script>`
		}
		_, _ = fmt.Fprint(w, `<!doctype html><html><head><title>Reviewed title</title><link rel="icon" href="data:,"></head><body>
			<p>Public article</p><p>editor@example.org</p>
			<form><label>Private label</label><input value="Private input"><textarea>Private textarea</textarea></form>
			<div contenteditable="true">Private edit</div><p hidden>Private hidden</p>
			<p style="opacity:0">Private opacity</p><p aria-hidden="true">Private accessible</p>
			<a href="/forbidden">Public link</a>
			<script>document.createTreeWalker = () => { throw Error('page script') }</script>
			`+worker+webrtc+`</body></html>`)
	})
	server := httptest.NewTLSServer(fixtureHandler)
	t.Cleanup(server.Close)
	plainServer := httptest.NewServer(fixtureHandler)
	t.Cleanup(plainServer.Close)
	m := NewManager()
	t.Cleanup(m.Shutdown)
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	createResearch := func(targetURL string) (*Session, error) {
		info, createErr := m.createWithProxyPolicy(ctx, "fixture", targetURL, "", "", "", nil, true, localResearchFixtureProxyPolicy(t, server.URL))
		if createErr != nil {
			return nil, createErr
		}
		session, ok := m.Get(info.ID)
		if !ok {
			return nil, errors.New("missing fixture research session")
		}
		return session, nil
	}
	s, err := createResearch(server.URL + "/guide?q=first#section")
	if err != nil {
		t.Fatal(err)
	}
	if !s.researchTargetsSeen {
		t.Fatal("Chromium target discovery is unavailable; research must fail closed")
	}
	onlyFixture := func(u *url.URL) bool { return u.Scheme+"://"+u.Host == server.URL }
	var page NexResearchPage
	for until := time.Now().Add(7 * time.Second); time.Now().Before(until); time.Sleep(75 * time.Millisecond) {
		page, err = s.nexResearchPage(ctx, "fixture", nil, onlyFixture)
		if err == nil {
			break
		}
	}
	if err != nil || page.URL != server.URL+"/guide" || page.Title != "Reviewed title" || page.Text != "" || page.DocumentID == "" {
		t.Fatalf("fixture preview: %+v %v remote=%+v unsafe=%+v targets=%t", page, err, s.researchRemoteIPs, s.researchUnsafe, s.researchTargetsSeen)
	}
	s.mu.Lock()
	proxiedMainDocument := s.researchRemoteIPs[s.researchMainLoaderID].proxyVerified
	s.mu.Unlock()
	if !proxiedMainDocument {
		t.Fatal("Chromium fixture succeeded without traversing the owned Research proxy")
	}
	if !s.researchNetworkGuard {
		t.Fatal("preview did not enable temporary network isolation")
	}
	if err := s.NexResearchCancel(ctx, "fixture"); err != nil || s.researchNetworkGuard {
		t.Fatalf("cancel did not restore network behavior: active=%t err=%v", s.researchNetworkGuard, err)
	}
	if _, err = s.NexResearchPreview(ctx, "fixture"); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatal("production preview allowed loopback")
	}
	if _, err = s.NexResearchRead(ctx, "fixture", page); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatal("production read allowed loopback")
	}
	read, err := s.nexResearchPage(ctx, "fixture", &page, onlyFixture)
	if err != nil || read.DocumentID != page.DocumentID || read.Text != "Public article\n[REDACTED_EMAIL]\nPublic link" || read.Truncated || loads.Load() != 1 {
		t.Fatalf("unexpected fixture extraction %+v, loads=%d, err=%v", read, loads.Load(), err)
	}

	workerSession, err := createResearch(server.URL + "/guide")
	if err != nil {
		t.Fatal(err)
	}
	// Let the target monitor sit idle beyond the command setup deadline before
	// creating a worker. The long lived event stream must still observe it.
	time.Sleep(9 * time.Second)
	if !workerSession.researchTargetsSeen {
		t.Fatal("Chromium target monitor stopped during an idle period")
	}
	var workerResult struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	workerSession.mu.Lock()
	workerErr := workerSession.call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    `new Promise(resolve=>{const w=new Worker(URL.createObjectURL(new Blob(["onmessage=()=>postMessage('ready')"],{type:'text/javascript'})));window.__nexTestWorker=w;w.onmessage=()=>resolve('started');w.postMessage('start')})`,
		"returnByValue": true, "awaitPromise": true,
	}, &workerResult)
	workerSession.mu.Unlock()
	if workerErr != nil || workerResult.Result.Value != "started" {
		t.Fatalf("could not start the page worker fixture: %+v %v", workerResult, workerErr)
	}
	workerBlocked := false
	for until := time.Now().Add(7 * time.Second); time.Now().Before(until); time.Sleep(75 * time.Millisecond) {
		_, _ = workerSession.nexResearchPage(ctx, "fixture", nil, onlyFixture)
		workerSession.mu.Lock()
		workerBlocked = strings.HasPrefix(workerSession.researchUnsafe.source, "Target.") && strings.Contains(workerSession.researchUnsafe.source, "worker:")
		workerSession.mu.Unlock()
		if workerBlocked {
			break
		}
	}
	if !workerBlocked {
		t.Fatal("page worker target was not associated with the current research session")
	}

	popupSession, err := createResearch(server.URL + "/popup-source")
	if err != nil {
		t.Fatal(err)
	}
	createResearchBrowserTarget(t, popupSession, server.URL+"/popup")
	for until := time.Now().Add(7 * time.Second); time.Now().Before(until); time.Sleep(25 * time.Millisecond) {
		if popupSession.researchTargetUnsafe.Load() {
			break
		}
	}
	if !popupSession.researchTargetUnsafe.Load() {
		t.Fatal("additional Chromium page target was not associated with the research session")
	}
	if _, err := popupSession.NexResearchPreview(ctx, "fixture"); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatalf("research accepted content while a popup target existed: %v", err)
	}

	monitorSession, err := createResearch(server.URL + "/monitor")
	if err != nil {
		t.Fatal(err)
	}
	if err := monitorSession.researchTargetConn.Close(); err != nil {
		t.Fatal(err)
	}
	for until := time.Now().Add(time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
		if !monitorSession.researchTargetMonitorHealthy.Load() {
			break
		}
	}
	if monitorSession.researchTargetMonitorHealthy.Load() {
		t.Fatal("closed Browser target monitor remained marked healthy")
	}
	if _, err := monitorSession.NexResearchPreview(ctx, "fixture"); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatalf("research continued after target monitor loss: %v", err)
	}

	// The selected Browser tab may already own a live WebRTC data channel. The
	// review must load only its public URL in a fresh profile with P2P blocked
	// before page scripts run; it must never extract from that original target.
	p2pManager := NewManager()
	t.Cleanup(p2pManager.Shutdown)
	sourceInfo, err := p2pManager.Create(ctx, "fixture", plainServer.URL+"/webrtc")
	if err != nil {
		t.Fatal(err)
	}
	sourceSession, ok := p2pManager.Get(sourceInfo.ID)
	if !ok {
		t.Fatal("missing source browser session")
	}
	if message := awaitChromiumP2PMessage(t, ctx, sourceSession); message != "P2P private payload" {
		t.Fatalf("source page did not establish its existing P2P connection: %q", message)
	}
	onlyPlainFixture := func(u *url.URL) bool { return u.Scheme+"://"+u.Host == plainServer.URL }
	sourceURL, err := sourceSession.nexResearchSourceURL(ctx, "fixture", onlyPlainFixture)
	if err != nil {
		t.Fatalf("source URL was not available without reading page content: %v", err)
	}
	researchInfo, err := p2pManager.createWithProxyPolicy(ctx, "fixture", sourceURL, "", "", "", nil, true, localResearchFixtureProxyPolicy(t, plainServer.URL))
	if err != nil {
		t.Fatal(err)
	}
	researchSession, ok := p2pManager.Get(researchInfo.ID)
	if !ok || researchSession == sourceSession || researchInfo.ID == sourceInfo.ID || researchSession.directory == sourceSession.directory {
		t.Fatal("Research reused the original Browser session or profile")
	}
	if !researchSession.researchP2PBlocked {
		t.Fatal("Research session did not apply P2P isolation before navigation")
	}
	if !chromiumWebRTCDisabled(t, ctx, researchSession) {
		t.Fatal("Research page did not disable the WebRTC API before page scripts ran")
	}
	if message := awaitChromiumP2PMessage(t, ctx, researchSession); message != "" {
		t.Fatalf("Research page established P2P despite pre-navigation isolation: %q", message)
	}
	var isolatedPage NexResearchPage
	for until := time.Now().Add(7 * time.Second); time.Now().Before(until); time.Sleep(75 * time.Millisecond) {
		isolatedPage, err = researchSession.nexResearchPage(ctx, "fixture", nil, onlyPlainFixture)
		if err == nil {
			break
		}
	}
	if err != nil || strings.Contains(isolatedPage.Text, "P2P private payload") {
		var frameDebug struct {
			Tree researchFrameTree `json:"frameTree"`
		}
		researchSession.mu.Lock()
		frameErr := researchSession.call(ctx, "Page.getFrameTree", map[string]any{}, &frameDebug)
		webrtcBlocked := researchSession.researchWebRTCBlockedLocked(ctx)
		researchSession.mu.Unlock()
		t.Fatalf("Research read the original P2P-fed document: page=%+v err=%v responses=%+v unsafe=%+v targets=%t/%t seen=%t research=%t p2p=%t proxy=%t loader=%q frame=%+v frameErr=%v webrtcBlocked=%t", isolatedPage, err, researchSession.researchRemoteIPs, researchSession.researchUnsafe, researchSession.researchTargetUnsafe.Load(), researchSession.researchTargetMonitorHealthy.Load(), researchSession.researchTargetsSeen, researchSession.researchOnly, researchSession.researchP2PBlocked, researchSession.researchProxy != nil, researchSession.researchMainLoaderID, frameDebug.Tree, frameErr, webrtcBlocked)
	}
}

func awaitChromiumP2PMessage(t *testing.T, ctx context.Context, session *Session) string {
	t.Helper()
	var result struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	session.mu.Lock()
	err := session.call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    `window.__nexP2PPromise`,
		"returnByValue": true,
		"awaitPromise":  true,
	}, &result)
	session.mu.Unlock()
	if err != nil {
		t.Fatalf("wait for local WebRTC fixture: %v", err)
	}
	return result.Result.Value
}

func chromiumWebRTCDisabled(t *testing.T, ctx context.Context, session *Session) bool {
	t.Helper()
	var result struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	session.mu.Lock()
	err := session.call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    researchWebRTCBlockedExpression,
		"returnByValue": true,
	}, &result)
	session.mu.Unlock()
	if err != nil {
		t.Fatalf("check WebRTC research isolation: %v", err)
	}
	return result.Result.Value
}

func createResearchBrowserTarget(t *testing.T, session *Session, targetURL string) {
	t.Helper()
	pageURL, err := url.Parse(session.wsURL)
	if err != nil {
		t.Fatal(err)
	}
	browserURL, err := findBrowser(pageURL.Port())
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := (&websocket.Dialer{HandshakeTimeout: 2 * time.Second}).Dial(browserURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.WriteJSON(map[string]any{
		"id": 1, "method": "Target.createTarget", "params": map[string]any{"url": targetURL},
	}); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var response struct {
			ID    int `json:"id"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := conn.ReadJSON(&response); err != nil {
			t.Fatal(err)
		}
		if response.ID != 1 {
			continue
		}
		if response.Error != nil {
			t.Fatal(response.Error.Message)
		}
		return
	}
}

func TestNexResearchOrigins(t *testing.T) {
	for _, raw := range []string{
		"http://docs.example.org", "https://127.0.0.1", "https://[::1]/", "https://localhost/",
		"https://console.local", "https://home.arpa", "https://docs.example.org:9000", "https://user:secret@docs.example.org/",
		"https://accounts.example.org", "https://docs.example.org/login", "https://docs.example.org/sign-in",
		"https://docs.example.org/path?access_token=private", "https://docs.example.org/#code=secret",
		"file:///secret", "chrome://version/", "data:text/plain,test", "https://docs.example.org/" + strings.Repeat("a", 2049),
	} {
		if researchURL(raw, publicResearchOrigin) != "" {
			t.Errorf("unsafe origin accepted: %.45s", raw)
		}
	}
	if got := researchURL("https://docs.example.org/page?q=sample#part", publicResearchOrigin); got != "https://docs.example.org/page" {
		t.Fatalf("unexpected display URL %q", got)
	}
}

func TestNexResearchPublicConnectedAddress(t *testing.T) {
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"} {
		if !publicResearchIP(raw) {
			t.Errorf("public address rejected: %s", raw)
		}
	}
	for _, raw := range []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.1.1",
		"0.1.2.3", "100.64.0.1", "198.18.0.1", "192.0.2.1", "203.0.113.1", "224.0.0.1",
		"::1", "::", "::2", "fc00::1", "fe80::1", "::ffff:127.0.0.1", "2001:db8::1",
		"2001:20::1", "3fff::1", "5f00::1", "64:ff9b::a00:1", "",
	} {
		if publicResearchIP(raw) {
			t.Errorf("non-public address accepted: %s", raw)
		}
	}
}

func TestNexResearchRejectsUnsafeCurrentFrameResources(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event map[string]any
	}{
		{
			name: "private subresource",
			event: map[string]any{
				"frameId": "main", "loaderId": "main-loader", "type": "Image",
				"response": map[string]any{"url": "https://assets.example.org/image.png", "remoteIPAddress": "10.0.0.2"},
			},
		},
		{
			name: "cached subresource",
			event: map[string]any{
				"frameId": "child", "loaderId": "child-loader", "type": "Document",
				"response": map[string]any{"url": "https://docs.example.org/embed", "remoteIPAddress": "8.8.8.8", "fromDiskCache": true},
			},
		},
		{
			name: "resource without loader",
			event: map[string]any{
				"frameId": "child", "type": "Fetch",
				"response": map[string]any{"url": "https://api.example.org/data", "remoteIPAddress": "192.168.1.1"},
			},
		},
		{
			name: "worker response without frame or loader",
			event: map[string]any{
				"type":     "Fetch",
				"response": map[string]any{"url": "https://api.example.org/data", "remoteIPAddress": "10.0.0.2"},
			},
		},
		{
			name: "removed private iframe",
			event: map[string]any{
				"frameId": "removed", "loaderId": "removed-loader", "type": "Document",
				"response": map[string]any{"url": "https://private.example.org/embed", "remoteIPAddress": "192.168.1.2"},
			},
		},
		{
			name: "foreign proxy endpoint",
			event: map[string]any{
				"frameId": "main", "loaderId": "main-loader", "type": "Image",
				"response": map[string]any{
					"url": "https://assets.example.org/image.png", "remoteIPAddress": "127.0.0.1", "remotePort": 43210,
					"timing": map[string]any{"proxyStart": 0, "proxyEnd": 1},
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Session{}
			payload, err := json.Marshal(tc.event)
			if err != nil {
				t.Fatal(err)
			}
			s.recordResearchResponse(payload)
			if s.researchResponsesArePublic() {
				t.Fatal("unsafe response from a current page frame was accepted")
			}
		})
	}
	ownedProxy := &Session{researchProxy: &researchEgressProxy{endpoint: "127.0.0.1:43210"}}
	ownedEvent, err := json.Marshal(map[string]any{
		"frameId": "main", "loaderId": "owned-loader", "type": "Document",
		"response": map[string]any{
			"url": "https://docs.example.org/guide", "remoteIPAddress": "127.0.0.1", "remotePort": 43210,
			"timing": map[string]any{"proxyStart": -1, "proxyEnd": -1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ownedProxy.recordResearchResponse(ownedEvent)
	if !ownedProxy.researchResponsesArePublic() || !ownedProxy.researchRemoteIPs["owned-loader"].proxyVerified {
		t.Fatal("response through the exact owned proxy endpoint was not verified")
	}
	for _, tc := range []struct {
		name string
		ip   string
		port int
	}{
		{name: "public direct response", ip: "8.8.8.8", port: 443},
		{name: "loopback direct bypass", ip: "127.0.0.1", port: 54321},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Session{researchProxy: &researchEgressProxy{endpoint: "127.0.0.1:43210"}}
			payload, err := json.Marshal(map[string]any{
				"frameId": "main", "loaderId": "direct", "type": "Document",
				"response": map[string]any{
					"url": "https://docs.example.org/guide", "remoteIPAddress": tc.ip, "remotePort": tc.port,
					"timing": map[string]any{"proxyStart": -1, "proxyEnd": -1},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			s.recordResearchResponse(payload)
			if s.researchResponsesArePublic() || s.researchRemoteIPs["direct"].proxyVerified {
				t.Fatal("direct or bypassed response matched the owned proxy route")
			}
		})
	}

	for _, event := range []string{
		"Network.webSocketCreated", "Network.webTransportCreated",
		"Network.directTCPSocketCreated", "Network.directUDPSocketCreated",
	} {
		s := &Session{}
		if !isResearchUnverifiableNetworkEvent(event) {
			t.Errorf("unverified transport is not classified: %s", event)
			continue
		}
		s.markResearchUnverifiableResponse(event)
		if s.researchResponsesArePublic() {
			t.Errorf("unverified transport did not block page reads: %s", event)
		}
	}
	targetSession := &Session{researchMainTargetID: "main-page"}
	for _, targetType := range []string{"worker", "shared_worker", "service_worker"} {
		raw, err := json.Marshal(map[string]any{"targetInfo": map[string]any{"targetId": "child", "type": targetType, "url": "https://docs.example.org/worker.js"}})
		if err != nil {
			t.Fatal(err)
		}
		if !isResearchUnverifiableTarget(targetSession, raw) {
			t.Errorf("worker target was not classified: %s", targetType)
		}
	}
	extensionTarget, err := json.Marshal(map[string]any{"targetInfo": map[string]any{"targetId": "extension-worker", "type": "service_worker", "url": "chrome-extension://abc/background.js"}})
	if err != nil {
		t.Fatal(err)
	}
	if !isResearchUnverifiableTarget(targetSession, extensionTarget) {
		t.Fatal("extension worker without a disabled-extensions guarantee was accepted")
	}
	if isResearchUnverifiableTarget(&Session{researchExtensionsDisabled: true}, extensionTarget) {
		t.Fatal("extension worker blocked research after extensions were disabled at launch")
	}
	mainPage, err := json.Marshal(map[string]any{"targetInfo": map[string]any{"targetId": "main-page", "type": "page", "url": "https://docs.example.org/"}})
	if err != nil {
		t.Fatal(err)
	}
	if isResearchUnverifiableTarget(targetSession, mainPage) {
		t.Fatal("main page target was rejected")
	}
	popupPage, err := json.Marshal(map[string]any{"targetInfo": map[string]any{"targetId": "popup-page", "type": "page", "url": "https://docs.example.org/popup"}})
	if err != nil {
		t.Fatal(err)
	}
	if !isResearchUnverifiableTarget(targetSession, popupPage) {
		t.Fatal("additional page target did not block page research")
	}
	unknownTarget, err := json.Marshal(map[string]any{"targetInfo": map[string]any{"targetId": "unknown", "type": "new-target-type", "url": "https://docs.example.org/"}})
	if err != nil {
		t.Fatal(err)
	}
	if !isResearchUnverifiableTarget(targetSession, unknownTarget) {
		t.Fatal("unknown target type did not block page research")
	}
	browserUITarget, err := json.Marshal(map[string]any{"targetInfo": map[string]any{"targetId": "browser-ui", "type": "browser_ui", "url": "chrome://newtab/"}})
	if err != nil {
		t.Fatal(err)
	}
	if isResearchUnverifiableTarget(targetSession, browserUITarget) {
		t.Fatal("isolated browser UI target blocked page research")
	}

	s := &Session{
		researchMainFrameID:  "main",
		researchMainLoaderID: "old-loader",
		researchProxy:        &researchEgressProxy{endpoint: "127.0.0.1:45678"},
		researchUnsafe:       researchUnsafeResponse{remote: "127.0.0.1"},
	}
	publicNavigation, err := json.Marshal(map[string]any{
		"frameId": "main", "loaderId": "new-loader", "type": "Document",
		"response": map[string]any{
			"url": "https://docs.example.org/guide", "remoteIPAddress": "127.0.0.1", "remotePort": 45678,
			"timing": map[string]any{"proxyStart": 0, "proxyEnd": 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.recordResearchResponse(publicNavigation)
	if !s.researchResponsesArePublic() {
		t.Fatal("a verified top-level navigation did not clear the prior page marker")
	}
	privateNavigation, err := json.Marshal(map[string]any{
		"frameId": "main", "loaderId": "next-loader", "type": "Document",
		"response": map[string]any{
			"url": "https://docs.example.org/guide", "remoteIPAddress": "127.0.0.1", "remotePort": 45679,
			"timing": map[string]any{"proxyStart": -1, "proxyEnd": -1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.recordResearchResponse(privateNavigation)
	if s.researchResponsesArePublic() {
		t.Fatal("a private top-level navigation was accepted after marker reset")
	}
}

func TestNexResearchNetworkGuardExpires(t *testing.T) {
	s, _ := researchFixture(t, "loader", "https://docs.example.org/guide", "Reviewed", false)
	s.mu.Lock()
	if err := s.enableResearchNetworkGuardLocked(t.Context()); err != nil {
		s.mu.Unlock()
		t.Fatal(err)
	}
	s.scheduleResearchNetworkGuardLocked(10 * time.Millisecond)
	s.mu.Unlock()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		active := s.researchNetworkGuard
		s.mu.Unlock()
		if !active {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("temporary network guard remained active after expiry")
}

func TestNexResearchRejectsOrdinaryBrowserSession(t *testing.T) {
	s, reads := researchFixture(t, "loader", "https://docs.example.org/guide", "Reviewed", false)
	s.researchOnly = false
	s.researchP2PBlocked = false
	if _, err := s.NexResearchPreview(t.Context(), "project"); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatalf("ordinary Browser session was accepted for Research: %v", err)
	}
	if reads.Load() != 0 || s.cdpNextID != 0 {
		t.Fatalf("ordinary Browser session was queried: reads=%d commands=%d", reads.Load(), s.cdpNextID)
	}
}

func TestNexResearchGuardRetriesPartialRestore(t *testing.T) {
	var bypassFalseCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upgrader websocket.Upgrader
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		for {
			var request struct {
				ID     int    `json:"id"`
				Method string `json:"method"`
				Params struct {
					Bypass   bool `json:"bypass"`
					BlockP2P bool `json:"blockP2P"`
				} `json:"params"`
			}
			if err := conn.ReadJSON(&request); err != nil {
				return
			}
			response := map[string]any{"id": request.ID, "result": map[string]any{}}
			if request.Method == "Network.emulateNetworkConditionsByRule" && request.Params.BlockP2P {
				response = map[string]any{"id": request.ID, "error": map[string]string{"message": "unsupported blockP2P"}}
			}
			if request.Method == "Network.setBypassServiceWorker" && !request.Params.Bypass && bypassFalseCalls.Add(1) == 1 {
				response = map[string]any{"id": request.ID, "error": map[string]string{"message": "temporary restore failure"}}
			}
			if err := conn.WriteJSON(response); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	s := &Session{
		info:  Info{ID: "session", ProjectID: "project"},
		wsURL: "ws" + strings.TrimPrefix(server.URL, "http"),
	}
	s.mu.Lock()
	if err := s.enableResearchNetworkGuardLocked(t.Context()); !errors.Is(err, ErrNexResearchUnavailable) {
		s.mu.Unlock()
		t.Fatalf("partial guard setup did not fail closed: %v", err)
	}
	if !s.researchNetworkGuard || s.researchNetworkGuardReady {
		s.mu.Unlock()
		t.Fatal("partial setup was not tracked as pending restoration")
	}
	s.scheduleResearchNetworkGuardLocked(10 * time.Millisecond)
	s.mu.Unlock()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		active := s.researchNetworkGuard
		s.mu.Unlock()
		if !active {
			if bypassFalseCalls.Load() < 2 {
				t.Fatalf("partial guard was not retried: calls=%d", bypassFalseCalls.Load())
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("partial guard cleanup was not retried")
}

func TestNexResearchGuardStopsWhenBrowserExits(t *testing.T) {
	done := make(chan struct{})
	close(done)
	s := &Session{done: done, researchNetworkGuard: true, researchNetworkGuardReady: true}
	s.mu.Lock()
	s.scheduleResearchNetworkGuardLocked(10 * time.Millisecond)
	s.mu.Unlock()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		active := s.researchNetworkGuard
		timer := s.researchGuardTimer
		s.mu.Unlock()
		if !active && timer == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("network guard retry timer remained active after Chromium exited")
}

func researchFixture(t *testing.T, loader, raw, title string, changeDuringRead bool) (*Session, *atomic.Int32) {
	return researchFixtureWithRoute(t, loader, raw, title, changeDuringRead, "127.0.0.1", 45678)
}

func researchFixtureWithIP(t *testing.T, loader, raw, title string, changeDuringRead bool, remoteIP string) (*Session, *atomic.Int32) {
	return researchFixtureWithRoute(t, loader, raw, title, changeDuringRead, remoteIP, 45679)
}

func researchFixtureWithRoute(t *testing.T, loader, raw, title string, changeDuringRead bool, remoteIP string, remotePort int) (*Session, *atomic.Int32) {
	t.Helper()
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upgrade websocket.Upgrader
		conn, err := upgrade.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			var request struct {
				ID     int
				Method string
				Params struct {
					Expression string
					ContextID  int
				}
			}
			if conn.ReadJSON(&request) != nil {
				return
			}
			var result any
			switch request.Method {
			case "Network.setCacheDisabled", "Network.setBypassServiceWorker", "Network.emulateNetworkConditionsByRule":
				result = map[string]any{}
			case "Target.getTargets":
				result = map[string]any{"targetInfos": []any{}}
			case "Page.getFrameTree":
				frame := researchFrame{ID: "main", Loader: loader, URL: raw, Mime: "text/html"}
				if changeDuringRead && reads.Load() > 0 {
					frame.Loader = "replaced"
				}
				result = map[string]any{"frameTree": map[string]any{"frame": frame}}
			case "Page.createIsolatedWorld":
				result = map[string]int{"executionContextId": 123}
			case "Runtime.evaluate":
				if request.Params.Expression == researchWebRTCBlockedExpression {
					result = map[string]any{"result": map[string]any{"value": true}}
					break
				}
				if request.Params.ContextID != 123 {
					t.Error("did not use an isolated execution context")
				}
				view := researchView{URL: raw, Title: title}
				if strings.HasPrefix(request.Params.Expression, researchText+"(") {
					reads.Add(1)
					view.Text = "Visible foo@example.org https://docs.example.org/path?token=secret"
					view.Truncated = true
				} else if request.Params.Expression != researchMetadata {
					t.Error("unexpected evaluation")
				}
				result = map[string]any{"result": map[string]any{"value": view}}
			default:
				t.Errorf("unexpected command %q", request.Method)
				return
			}
			if request.Method == "Page.getFrameTree" {
				if err := conn.WriteJSON(map[string]any{
					"method": "Network.responseReceived",
					"params": map[string]any{
						"frameId": "main", "loaderId": loader, "type": "Document",
						"response": map[string]any{
							"url": raw, "remoteIPAddress": remoteIP, "remotePort": remotePort,
							"timing": map[string]any{"proxyStart": 0, "proxyEnd": 1},
						},
					},
				}); err != nil {
					return
				}
			}
			if conn.WriteJSON(map[string]any{"id": request.ID, "result": result}) != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	s := &Session{
		info:  Info{ID: "session", ProjectID: "project", URL: "https://stale.example.org/", Title: "old"},
		wsURL: "ws" + strings.TrimPrefix(server.URL, "http"), researchTargetsSeen: true,
		researchOnly: true, researchP2PBlocked: true,
		researchProxy: &researchEgressProxy{endpoint: "127.0.0.1:45678"},
	}
	s.researchTargetMonitorHealthy.Store(true)
	t.Cleanup(func() {
		if s.cdpConn != nil {
			_ = s.cdpConn.Close()
		}
	})
	return s, &reads
}

func TestNexResearchBindsConsentToPublicConnectedAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "10.0.0.4", "169.254.10.20", "fd00::1"} {
		t.Run(address, func(t *testing.T) {
			s, reads := researchFixtureWithIP(t, "loader", "https://docs.example.org/guide", "Reviewed", false, address)
			if _, err := s.NexResearchPreview(t.Context(), "project"); !errors.Is(err, ErrNexResearchUnavailable) || reads.Load() != 0 {
				t.Fatalf("preview accepted private connection %s: reads=%d err=%v", address, reads.Load(), err)
			}
		})
	}
}

func TestNexResearchLiveDocument(t *testing.T) {
	const raw = "https://docs.example.org/guide?q=first"
	s, reads := researchFixture(t, "loader", raw, "Reviewed", false)
	page, err := s.NexResearchPreview(t.Context(), "project")
	if err != nil || page.DocumentID == "" || page.Title != "Reviewed" || page.URL != "https://docs.example.org/guide" || page.Text != "" || reads.Load() != 0 {
		t.Fatalf("preview: %+v %v", page, err)
	}
	for _, altered := range []NexResearchPage{
		{}, {URL: page.URL, Title: page.Title, DocumentID: "other"}, {URL: page.URL, Title: "other", DocumentID: page.DocumentID},
		{URL: "https://example.org", Title: page.Title, DocumentID: page.DocumentID},
	} {
		if got, err := s.NexResearchRead(t.Context(), "project", altered); !errors.Is(err, ErrNexResearchChanged) || got != (NexResearchPage{}) || reads.Load() != 0 {
			t.Fatalf("accepted modified review: %+v %v", got, err)
		}
	}
	got, err := s.NexResearchRead(t.Context(), "project", page)
	if err != nil || got.Text != "Visible [REDACTED_EMAIL] [link]" || !got.Truncated || got.DocumentID != page.DocumentID || reads.Load() != 1 || s.info.Title != "old" {
		t.Fatalf("read: %+v %v", got, err)
	}
	data, err := json.Marshal(got)
	if err != nil || strings.Contains(string(data), page.DocumentID) || strings.Contains(string(data), "first") {
		t.Fatalf("unsafe output: %s %v", data, err)
	}
	for _, tc := range []struct {
		name, loader, url, title string
		during                   bool
	}{
		{"reload", "new", raw, "Reviewed", false},
		{"query", "loader", raw + "2", "Reviewed", false},
		{"title", "loader", raw, "different", false},
		{"another session", "loader", raw, "Reviewed", false},
		{"navigation during extraction", "loader", raw, "Reviewed", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next, count := researchFixture(t, tc.loader, tc.url, tc.title, tc.during)
			if tc.name == "another session" {
				next.info.ID = "new"
			}
			got, err := next.NexResearchRead(t.Context(), "project", page)
			if !errors.Is(err, ErrNexResearchChanged) || got != (NexResearchPage{}) || (count.Load() > 0) != tc.during {
				t.Fatalf("stale read: %+v %v (reads=%d)", got, err, count.Load())
			}
		})
	}
}

func TestNexResearchGuards(t *testing.T) {
	for name, alter := range map[string]func(*Session){
		"project":        func(s *Session) { s.info.ProjectID = "another" },
		"runtime":        func(s *Session) { s.info.OwnerRuntimeID = "owner" },
		"preview":        func(s *Session) { s.previewOrigin = "http://127.0.0.1" },
		"closed":         func(s *Session) { s.closed = true },
		"agent":          func(s *Session) { s.controller = "agent:other" },
		"human":          func(s *Session) { s.controller = "human:other" },
		"handoff":        func(s *Session) { s.handoff.Status = "requested" },
		"handoff active": func(s *Session) { s.handoff.Status = "human_active" },
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := researchFixture(t, "loader", "https://docs.example.org/guide", "Reviewed", false)
			s.controllerUntil = time.Now().Add(time.Minute)
			alter(s)
			if _, err := s.NexResearchPreview(t.Context(), "project"); !errors.Is(err, ErrNexResearchUnavailable) || s.cdpNextID != 0 {
				t.Fatalf("preview bypassed guard: %v", err)
			}
			if _, err := s.NexResearchRead(t.Context(), "project", NexResearchPage{}); !errors.Is(err, ErrNexResearchUnavailable) || s.cdpNextID != 0 {
				t.Fatalf("read bypassed guard: %v", err)
			}
		})
	}
}
