package browsercontrol

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

type researchProxyPolicy struct {
	resolve                       func(context.Context, string) ([]netip.Addr, error)
	allowIP                       func(netip.Addr) bool
	dial                          func(context.Context, string, string) (net.Conn, error)
	allowedPorts                  map[uint16]struct{}
	testOnlyAllowInsecureTLSCerts bool
}

type researchEgressProxy struct {
	listener                      net.Listener
	server                        *http.Server
	endpoint                      string
	policy                        researchProxyPolicy
	testOnlyAllowInsecureTLSCerts bool

	mu     sync.Mutex
	closed bool
	active map[net.Conn]struct{}
	close  sync.Once
}

func newResearchEgressProxy(policy researchProxyPolicy) (*researchEgressProxy, error) {
	if policy.resolve == nil {
		policy.resolve = func(ctx context.Context, host string) ([]netip.Addr, error) {
			// IPv4-only egress avoids custom NAT64 prefixes translating a vetted
			// global IPv6 address into a private IPv4 destination.
			return net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
		}
	}
	if policy.allowIP == nil {
		policy.allowIP = publicResearchAddr
	}
	if policy.dial == nil {
		dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		policy.dial = dialer.DialContext
	}
	if len(policy.allowedPorts) == 0 {
		policy.allowedPorts = map[uint16]struct{}{80: {}, 443: {}}
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	proxy := &researchEgressProxy{
		listener:                      listener,
		endpoint:                      listener.Addr().String(),
		policy:                        policy,
		testOnlyAllowInsecureTLSCerts: policy.testOnlyAllowInsecureTLSCerts,
		active:                        make(map[net.Conn]struct{}),
	}
	proxy.server = &http.Server{Handler: proxy, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = proxy.server.Serve(listener) }()
	return proxy, nil
}

func (p *researchEgressProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.serveConnect(w, r)
		return
	}
	p.serveHTTP(w, r)
}

func (p *researchEgressProxy) serveConnect(w http.ResponseWriter, r *http.Request) {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil || r.Header.Get("Proxy-Authorization") != "" {
		http.Error(w, "Research proxy rejected destination", http.StatusForbidden)
		return
	}
	upstream, err := p.dialTarget(r.Context(), host, port)
	if err != nil {
		http.Error(w, "Research proxy rejected destination", http.StatusForbidden)
		return
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		_ = upstream.Close()
		http.Error(w, "Research proxy cannot tunnel this request", http.StatusInternalServerError)
		return
	}
	client, buffered, err := hijacker.Hijack()
	if err != nil {
		_ = upstream.Close()
		return
	}
	if !p.track(client) || !p.track(upstream) {
		p.untrack(client)
		p.untrack(upstream)
		_ = client.Close()
		_ = upstream.Close()
		return
	}
	defer p.untrack(client)
	defer p.untrack(upstream)
	defer client.Close()
	defer upstream.Close()
	if _, err := buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	if err := buffered.Flush(); err != nil {
		return
	}
	fromClientDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(upstream, buffered.Reader)
		if closeWriter, ok := upstream.(interface{ CloseWrite() error }); ok {
			_ = closeWriter.CloseWrite()
		}
		close(fromClientDone)
	}()
	_, _ = io.Copy(client, upstream)
	_ = client.Close()
	_ = upstream.Close()
	<-fromClientDone
}

func (p *researchEgressProxy) serveHTTP(w http.ResponseWriter, r *http.Request) {
	target := r.URL
	if target == nil || !target.IsAbs() || target.Scheme != "http" || target.User != nil || target.Host == "" || target.Opaque != "" ||
		r.Header.Get("Proxy-Authorization") != "" || (r.Host != "" && !strings.EqualFold(r.Host, target.Host)) {
		http.Error(w, "Research proxy rejected destination", http.StatusForbidden)
		return
	}
	host := target.Hostname()
	port := target.Port()
	if port == "" {
		port = "80"
	}
	portNum, ok := proxyPortNumber(port)
	if !ok {
		http.Error(w, "Research proxy rejected destination", http.StatusForbidden)
		return
	}
	if _, ok := p.policy.allowedPorts[portNum]; !ok {
		http.Error(w, "Research proxy rejected destination", http.StatusForbidden)
		return
	}
	pinnedAddr, err := p.resolveTarget(r.Context(), host)
	if err != nil {
		http.Error(w, "Research proxy rejected destination", http.StatusForbidden)
		return
	}
	transport := &http.Transport{
		Proxy:             nil,
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialHost, dialPort, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			if !strings.EqualFold(strings.TrimSuffix(dialHost, "."), strings.TrimSuffix(host, ".")) || dialPort != strconv.Itoa(int(portNum)) {
				return nil, errors.New("Research proxy request destination changed")
			}
			return p.policy.dial(ctx, network, net.JoinHostPort(pinnedAddr.String(), dialPort))
		},
	}
	defer transport.CloseIdleConnections()
	forwarded := r.Clone(r.Context())
	forwarded.RequestURI = ""
	forwarded.Header = r.Header.Clone()
	forwarded.Header.Del("Proxy-Authorization")
	forwarded.Header.Del("Proxy-Connection")
	forwarded.Close = true
	response, err := transport.RoundTrip(forwarded)
	if err != nil {
		http.Error(w, "Research proxy could not reach destination", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	for name, values := range response.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}

func (p *researchEgressProxy) dialTarget(ctx context.Context, host, port string) (net.Conn, error) {
	portNum, ok := proxyPortNumber(port)
	if !ok {
		return nil, errors.New("invalid Research destination port")
	}
	if _, ok := p.policy.allowedPorts[portNum]; !ok {
		return nil, errors.New("Research destination port is blocked")
	}
	addr, err := p.resolveTarget(ctx, host)
	if err != nil {
		return nil, err
	}
	return p.policy.dial(ctx, "tcp", net.JoinHostPort(addr.String(), strconv.Itoa(int(portNum))))
}

func (p *researchEgressProxy) resolveTarget(ctx context.Context, rawHost string) (netip.Addr, error) {
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(rawHost)), ".")
	if host == "" || strings.ContainsAny(host, "%/\\\x00") || researchPrivate.MatchString(host) {
		return netip.Addr{}, errors.New("Research destination host is blocked")
	}
	addresses := make([]netip.Addr, 0, 4)
	if addr, err := netip.ParseAddr(host); err == nil {
		// Never let a literal IPv6 destination reach a network-specific Pref64.
		if !addr.Is4() {
			return netip.Addr{}, errors.New("Research proxy rejected IPv6 destination")
		}
		addresses = append(addresses, addr)
	} else {
		if !researchHost.MatchString(host) {
			return netip.Addr{}, errors.New("Research destination host is invalid")
		}
		// Keep the name absolute so the system resolver cannot append local
		// search domains and route this request into a split-horizon zone.
		resolved, err := p.policy.resolve(ctx, host+".")
		if err != nil {
			return netip.Addr{}, err
		}
		addresses = append(addresses, resolved...)
	}
	if len(addresses) == 0 {
		return netip.Addr{}, errors.New("Research destination host had no addresses")
	}
	var selected netip.Addr
	seen := make(map[netip.Addr]struct{}, len(addresses))
	for _, addr := range addresses {
		if !addr.Is4() {
			return netip.Addr{}, errors.New("Research resolver returned a non-IPv4 address")
		}
		if !p.policy.allowIP(addr) {
			return netip.Addr{}, errors.New("Research destination resolved to a non-public address")
		}
		if _, ok := seen[addr]; ok {
			continue
		}
		seen[addr] = struct{}{}
		if !selected.IsValid() {
			selected = addr
		}
	}
	if !selected.IsValid() {
		return netip.Addr{}, errors.New("Research destination host had no usable address")
	}
	return selected, nil
}

func proxyPortNumber(raw string) (uint16, bool) {
	number, err := strconv.ParseUint(raw, 10, 16)
	return uint16(number), err == nil && number > 0
}

func (p *researchEgressProxy) routeMatches(remoteIP string, remotePort int) bool {
	if p == nil || remotePort <= 0 {
		return false
	}
	proxyHost, proxyPort, err := net.SplitHostPort(p.endpoint)
	if err != nil || proxyPort != strconv.Itoa(remotePort) {
		return false
	}
	remote, err := netip.ParseAddr(strings.Trim(remoteIP, "[]"))
	if err != nil {
		return false
	}
	proxy, err := netip.ParseAddr(strings.Trim(proxyHost, "[]"))
	return err == nil && remote.Unmap() == proxy.Unmap()
}

func (p *researchEgressProxy) track(conn net.Conn) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return false
	}
	p.active[conn] = struct{}{}
	return true
}

func (p *researchEgressProxy) untrack(conn net.Conn) {
	p.mu.Lock()
	delete(p.active, conn)
	p.mu.Unlock()
}

func (p *researchEgressProxy) Close() {
	if p == nil {
		return
	}
	p.close.Do(func() {
		p.mu.Lock()
		p.closed = true
		connections := make([]net.Conn, 0, len(p.active))
		for conn := range p.active {
			connections = append(connections, conn)
		}
		p.mu.Unlock()
		for _, conn := range connections {
			_ = conn.Close()
		}
		_ = p.server.Close()
	})
}
