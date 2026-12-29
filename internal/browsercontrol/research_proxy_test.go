package browsercontrol

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func proxyRequest(t *testing.T, proxy *researchEgressProxy, target string) *httptest.ResponseRecorder {
	t.Helper()
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "http://research-proxy.local/", nil)
	request.URL = u
	request.Host = u.Host
	proxy.ServeHTTP(recorder, request)
	return recorder
}

func fixtureProxyPolicy(port uint16, resolve func(context.Context, string) ([]netip.Addr, error), dial func(context.Context, string, string) (net.Conn, error)) researchProxyPolicy {
	return researchProxyPolicy{
		resolve:      resolve,
		allowIP:      publicResearchAddr,
		dial:         dial,
		allowedPorts: map[uint16]struct{}{port: {}},
	}
}

func TestResearchProxyRejectsPrivateFixtureBeforeDial(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()
	u, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	port64, err := strconv.ParseUint(u.Port(), 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	var dials atomic.Int32
	proxy, err := newResearchEgressProxy(fixtureProxyPolicy(uint16(port64), func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}, func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, net.ErrClosed
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	recorder := proxyRequest(t, proxy, "http://fixture.example.org:"+u.Port()+"/private")
	if recorder.Code != http.StatusForbidden || targetHits.Load() != 0 || dials.Load() != 0 {
		t.Fatalf("private fixture reached destination: status=%d hits=%d dials=%d", recorder.Code, targetHits.Load(), dials.Load())
	}
}

func TestResearchProxyRejectsPrivateConnectBeforeTargetAccept(t *testing.T) {
	target, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	targetAddress := target.Addr().(*net.TCPAddr)
	var targetAccepts atomic.Int32
	go func() {
		for {
			conn, acceptErr := target.Accept()
			if acceptErr != nil {
				return
			}
			targetAccepts.Add(1)
			_ = conn.Close()
		}
	}()
	var dials atomic.Int32
	proxy, err := newResearchEgressProxy(fixtureProxyPolicy(uint16(targetAddress.Port), func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}, func(ctx context.Context, network, address string) (net.Conn, error) {
		dials.Add(1)
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	client, err := net.Dial("tcp", proxy.endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(time.Second))
	authority := "fixture.example.org:" + strconv.Itoa(targetAddress.Port)
	if _, err := io.WriteString(client, "CONNECT "+authority+" HTTP/1.1\r\nHost: "+authority+"\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(bufio.NewReader(client), &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	deadline := time.Now().Add(100 * time.Millisecond)
	for time.Now().Before(deadline) && targetAccepts.Load() == 0 && dials.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	if response.StatusCode != http.StatusForbidden || dials.Load() != 0 || targetAccepts.Load() != 0 {
		t.Fatalf("private CONNECT reached its target: status=%d dials=%d accepts=%d", response.StatusCode, dials.Load(), targetAccepts.Load())
	}
}

func TestResearchProxyRejectsMixedPublicPrivateAnswersAndRebinding(t *testing.T) {
	var dials atomic.Int32
	proxy, err := newResearchEgressProxy(fixtureProxyPolicy(80, func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("10.0.0.7")}, nil
	}, func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, net.ErrClosed
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	recorder := proxyRequest(t, proxy, "http://fixture.example.org/route")
	if recorder.Code != http.StatusForbidden || dials.Load() != 0 {
		t.Fatalf("mixed public/private resolution was dialed: status=%d dials=%d", recorder.Code, dials.Load())
	}
}

func TestResearchProxyPinsConnectionAgainstDNSRebinding(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fixture"))
	}))
	defer target.Close()
	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(targetURL.Port(), 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	var lookups atomic.Int32
	var dialed string
	dialer := &net.Dialer{}
	policy := fixtureProxyPolicy(uint16(port), func(context.Context, string) ([]netip.Addr, error) {
		if lookups.Add(1) == 1 {
			return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}, func(ctx context.Context, network, address string) (net.Conn, error) {
		dialed = address
		return dialer.DialContext(ctx, network, target.Listener.Addr().String())
	})
	proxy, err := newResearchEgressProxy(policy)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	recorder := proxyRequest(t, proxy, "http://fixture.example.org:"+targetURL.Port()+"/route")
	if recorder.Code != http.StatusOK || targetHits.Load() != 1 || recorder.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("pinned public route did not preserve the fixture response: status=%d hits=%d type=%q body=%q", recorder.Code, targetHits.Load(), recorder.Header().Get("Content-Type"), recorder.Body.String())
	}
	if dialed != "8.8.8.8:"+targetURL.Port() || lookups.Load() != 1 {
		t.Fatalf("DNS rebinding changed the pinned route: dial=%q lookups=%d", dialed, lookups.Load())
	}
}

func TestResearchProxyDialsPinnedVettedIP(t *testing.T) {
	var dialed string
	var lookups atomic.Int32
	proxy, err := newResearchEgressProxy(fixtureProxyPolicy(443, func(context.Context, string) ([]netip.Addr, error) {
		lookups.Add(1)
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}, func(_ context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" {
			t.Fatalf("dial network = %q", network)
		}
		dialed = address
		client, peer := net.Pipe()
		_ = peer.Close()
		return client, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	conn, err := proxy.dialTarget(context.Background(), "docs.example.org", "443")
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if dialed != "8.8.8.8:443" || lookups.Load() != 1 {
		t.Fatalf("dial was not pinned to the vetted address: dial=%q lookups=%d", dialed, lookups.Load())
	}
}

func TestResearchProxyResolvesAbsoluteHostname(t *testing.T) {
	for _, rawHost := range []string{"docs.example.org", "docs.example.org."} {
		t.Run(rawHost, func(t *testing.T) {
			var resolvedHost string
			proxy, err := newResearchEgressProxy(fixtureProxyPolicy(443, func(_ context.Context, host string) ([]netip.Addr, error) {
				resolvedHost = host
				return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
			}, func(context.Context, string, string) (net.Conn, error) {
				t.Fatal("hostname resolution test unexpectedly dialed")
				return nil, net.ErrClosed
			}))
			if err != nil {
				t.Fatal(err)
			}
			defer proxy.Close()

			if _, err := proxy.resolveTarget(context.Background(), rawHost); err != nil {
				t.Fatalf("resolveTarget(%q): %v", rawHost, err)
			}
			if resolvedHost != "docs.example.org." {
				t.Fatalf("resolver received %q, want absolute hostname docs.example.org.", resolvedHost)
			}
		})
	}
}

func TestResearchProxyRejectsIPv6LiteralBeforeDial(t *testing.T) {
	var lookups atomic.Int32
	var dials atomic.Int32
	proxy, err := newResearchEgressProxy(fixtureProxyPolicy(443, func(context.Context, string) ([]netip.Addr, error) {
		lookups.Add(1)
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}, func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, net.ErrClosed
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	if _, err := proxy.dialTarget(context.Background(), "2001:4860:4860::8888", "443"); err == nil {
		t.Fatal("IPv6 literal was accepted")
	}
	if lookups.Load() != 0 || dials.Load() != 0 {
		t.Fatalf("IPv6 literal reached resolver or dialer: lookups=%d dials=%d", lookups.Load(), dials.Load())
	}
}

func TestResearchProxyRejectsIPv6ResolverAnswerBeforeDial(t *testing.T) {
	var dials atomic.Int32
	proxy, err := newResearchEgressProxy(fixtureProxyPolicy(443, func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{
			netip.MustParseAddr("8.8.8.8"),
			netip.MustParseAddr("2001:4860:4860::8888"),
		}, nil
	}, func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, net.ErrClosed
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	if _, err := proxy.dialTarget(context.Background(), "fixture.example.org", "443"); err == nil {
		t.Fatal("resolver IPv6 answer was accepted")
	}
	if dials.Load() != 0 {
		t.Fatalf("resolver IPv6 answer reached dialer: dials=%d", dials.Load())
	}
}

func TestResearchProxyRejectsOtherProductionPorts(t *testing.T) {
	var lookups atomic.Int32
	proxy, err := newResearchEgressProxy(researchProxyPolicy{
		resolve: func(context.Context, string) ([]netip.Addr, error) {
			lookups.Add(1)
			return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	if _, err := proxy.dialTarget(context.Background(), "docs.example.org", "8443"); err == nil || lookups.Load() != 0 {
		t.Fatalf("nonstandard destination port was resolved or allowed: err=%v lookups=%d", err, lookups.Load())
	}
}
