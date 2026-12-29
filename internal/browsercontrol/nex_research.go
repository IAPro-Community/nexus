package browsercontrol

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNexResearchUnavailable = errors.New("browser page unavailable for research")
	ErrNexResearchChanged     = errors.New("browser page changed since review")
)

const researchNetworkGuardTTL = 90 * time.Second

const researchDisableWebRTCScript = `(()=>{
 for (const name of ['RTCPeerConnection','webkitRTCPeerConnection']) {
  try { Object.defineProperty(globalThis, name, {configurable:false, enumerable:false, get:()=>undefined, set:()=>{}}); }
  catch { return false; }
 }
 return typeof globalThis.RTCPeerConnection === 'undefined' && typeof globalThis.webkitRTCPeerConnection === 'undefined';
})()`

const researchWebRTCBlockedExpression = `typeof globalThis.RTCPeerConnection === 'undefined' && typeof globalThis.webkitRTCPeerConnection === 'undefined'`

type researchDocumentResponse struct {
	frameID               string
	url                   string
	status                float64
	mimeType              string
	proxyTimingVerified   bool
	proxyEndpointVerified bool
	proxyVerified         bool
}

type researchUnsafeResponse struct {
	remote       string
	source       string
	unverifiable bool
}

type researchFrameTree struct {
	Frame       researchFrame       `json:"frame"`
	ChildFrames []researchFrameTree `json:"childFrames"`
}

var researchNonPublicRanges = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	// IANA Dummy IPv6 Prefix (RFC 9780); it is not valid as a destination.
	netip.MustParsePrefix("100:0:0:1::/64"),
	// Deprecated site-local unicast can still be routed by existing deployments (RFC 3879).
	netip.MustParsePrefix("fec0::/10"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:20::/28"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
	netip.MustParsePrefix("5f00::/16"),
	netip.MustParsePrefix("::/96"),
}

// IANA IPv6 Global Unicast Address Space allocations, snapshot 2025-10-10.
// IPv6 space not present in this registry is reserved, so Research fails closed.
var researchGloballyAllocatedIPv6Ranges = []netip.Prefix{
	netip.MustParsePrefix("2001:200::/23"),
	netip.MustParsePrefix("2001:400::/23"),
	netip.MustParsePrefix("2001:600::/23"),
	netip.MustParsePrefix("2001:800::/22"),
	netip.MustParsePrefix("2001:c00::/23"),
	netip.MustParsePrefix("2001:e00::/23"),
	netip.MustParsePrefix("2001:1200::/23"),
	netip.MustParsePrefix("2001:1400::/22"),
	netip.MustParsePrefix("2001:1800::/23"),
	netip.MustParsePrefix("2001:1a00::/23"),
	netip.MustParsePrefix("2001:1c00::/22"),
	netip.MustParsePrefix("2001:2000::/19"),
	netip.MustParsePrefix("2001:4000::/23"),
	netip.MustParsePrefix("2001:4200::/23"),
	netip.MustParsePrefix("2001:4400::/23"),
	netip.MustParsePrefix("2001:4600::/23"),
	netip.MustParsePrefix("2001:4800::/23"),
	netip.MustParsePrefix("2001:4a00::/23"),
	netip.MustParsePrefix("2001:4c00::/23"),
	netip.MustParsePrefix("2001:5000::/20"),
	netip.MustParsePrefix("2001:8000::/19"),
	netip.MustParsePrefix("2001:a000::/20"),
	netip.MustParsePrefix("2001:b000::/20"),
	netip.MustParsePrefix("2003::/18"),
	netip.MustParsePrefix("2400::/12"),
	netip.MustParsePrefix("2410::/12"),
	netip.MustParsePrefix("2600::/12"),
	netip.MustParsePrefix("2610::/23"),
	netip.MustParsePrefix("2620::/23"),
	netip.MustParsePrefix("2630::/12"),
	netip.MustParsePrefix("2800::/12"),
	netip.MustParsePrefix("2a00::/12"),
	netip.MustParsePrefix("2a10::/12"),
	netip.MustParsePrefix("2c00::/12"),
}

func publicResearchIP(raw string) bool {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return false
	}
	return publicResearchAddr(addr)
}

func publicResearchAddr(addr netip.Addr) bool {
	if !addr.IsValid() || addr.Zone() != "" {
		return false
	}
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsUnspecified() || addr.IsMulticast() {
		return false
	}
	if addr.Is6() {
		globallyAllocated := false
		for _, prefix := range researchGloballyAllocatedIPv6Ranges {
			if prefix.Contains(addr) {
				globallyAllocated = true
				break
			}
		}
		if !globallyAllocated {
			return false
		}
	}
	for _, prefix := range researchNonPublicRanges {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}

func (s *Session) markResearchUnverifiableResponse(source string) {
	s.researchUnsafe = researchUnsafeResponse{source: source, unverifiable: true}
}

func isResearchUnverifiableNetworkEvent(method string) bool {
	switch method {
	case "Network.webSocketCreated", "Network.webTransportCreated", "Network.directTCPSocketCreated", "Network.directUDPSocketCreated":
		return true
	default:
		return false
	}
}

func isResearchUnverifiableTarget(s *Session, raw json.RawMessage) bool {
	return researchUnverifiableTargetType(s, raw) != ""
}

func researchUnverifiableTargetType(s *Session, raw json.RawMessage) string {
	var event struct {
		TargetInfo struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
			URL      string `json:"url"`
		} `json:"targetInfo"`
	}
	if json.Unmarshal(raw, &event) != nil {
		return "unparseable"
	}
	return researchUnverifiableTargetInfoForSession(s, event.TargetInfo.Type, event.TargetInfo.URL, event.TargetInfo.TargetID)
}

func researchUnverifiableTargetInfoForSession(s *Session, targetType, targetURL, targetID string) string {
	if targetType == "page" {
		if s != nil && s.researchMainTargetID != "" && targetID == s.researchMainTargetID {
			return ""
		}
		return "page:additional"
	}
	classified := researchUnverifiableTargetInfo(targetType, targetURL)
	// Chromium launches this profile with --disable-extensions. Component
	// extension targets may still be reported, but cannot inject into the page.
	if s != nil && s.researchExtensionsDisabled && strings.HasSuffix(classified, ":chrome-extension") {
		return ""
	}
	return classified
}

func researchUnverifiableTargetInfo(targetType, targetURL string) string {
	switch targetType {
	case "browser_ui":
		return ""
	case "worker", "shared_worker", "service_worker":
		parsed, err := url.Parse(targetURL)
		if err != nil || parsed.Scheme == "" {
			return targetType + ":unresolved"
		}
		if parsed.Scheme == "chrome" || parsed.Scheme == "devtools" {
			return ""
		}
		return targetType + ":" + parsed.Scheme
	case "iframe":
		return "iframe"
	default:
		if targetType == "" {
			return "target:unresolved"
		}
		return "target:" + targetType
	}
}

// recordResearchResponse binds reads to addresses observed by Chrome. Any
// unsafe response stays attached to the top-level navigation until it changes,
// including responses from workers or frames removed before extraction.
func (s *Session) recordResearchResponse(raw json.RawMessage) {
	var event struct {
		FrameID  string `json:"frameId"`
		LoaderID string `json:"loaderId"`
		Type     string `json:"type"`
		Response struct {
			URL               string  `json:"url"`
			Status            float64 `json:"status"`
			MIMEType          string  `json:"mimeType"`
			RemoteIPAddress   string  `json:"remoteIPAddress"`
			RemotePort        int     `json:"remotePort"`
			FromDiskCache     bool    `json:"fromDiskCache"`
			FromServiceWorker bool    `json:"fromServiceWorker"`
			FromPrefetchCache bool    `json:"fromPrefetchCache"`
			Timing            *struct {
				ProxyStart *float64 `json:"proxyStart"`
				ProxyEnd   *float64 `json:"proxyEnd"`
			} `json:"timing"`
		} `json:"response"`
	}
	if json.Unmarshal(raw, &event) != nil {
		s.markResearchUnverifiableResponse("invalid response event")
		return
	}
	parsed, parseErr := url.Parse(event.Response.URL)
	if parseErr != nil {
		s.markResearchUnverifiableResponse("invalid response URL")
		return
	}
	if parsed.Scheme == "about" || parsed.Scheme == "blob" || parsed.Scheme == "data" {
		return
	}
	if event.FrameID == "" {
		s.markResearchUnverifiableResponse("response without frame")
		return
	}
	remote := event.Response.RemoteIPAddress
	proxyTimingVerified := event.Response.Timing != nil && event.Response.Timing.ProxyStart != nil && event.Response.Timing.ProxyEnd != nil &&
		*event.Response.Timing.ProxyStart >= 0 && *event.Response.Timing.ProxyEnd >= 0
	proxyEndpointVerified := s.researchProxy != nil && s.researchProxy.routeMatches(remote, event.Response.RemotePort)
	// Chromium may report negative proxy timing values for requests that did
	// traverse a loopback CONNECT proxy. The per-session remote port is the
	// authoritative route check; an origin connection cannot match that socket.
	proxyVerified := proxyEndpointVerified
	if event.Type == "Document" && event.LoaderID != "" {
		if event.FrameID == s.researchMainFrameID && s.researchMainLoaderID != "" && event.LoaderID != s.researchMainLoaderID {
			s.researchUnsafe = researchUnsafeResponse{}
			s.researchMainLoaderID = event.LoaderID
		}
		if s.researchRemoteIPs == nil {
			s.researchRemoteIPs = make(map[string]researchDocumentResponse)
		}
		s.researchRemoteIPs[event.LoaderID] = researchDocumentResponse{
			frameID: event.FrameID, url: event.Response.URL, status: event.Response.Status, mimeType: event.Response.MIMEType,
			proxyTimingVerified:   proxyTimingVerified,
			proxyEndpointVerified: proxyEndpointVerified,
			proxyVerified:         proxyVerified,
		}
		if len(s.researchRemoteIPs) > 32 {
			for loader := range s.researchRemoteIPs {
				if loader != event.LoaderID {
					delete(s.researchRemoteIPs, loader)
				}
			}
		}
	}
	unsafe := false
	if event.Response.FromDiskCache || event.Response.FromServiceWorker || event.Response.FromPrefetchCache || !proxyVerified {
		unsafe = true
	}
	if unsafe && s.researchUnsafe == (researchUnsafeResponse{}) {
		s.researchUnsafe = researchUnsafeResponse{source: "response did not use the owned Research proxy", unverifiable: true}
	}
}

// NexResearchPage contains untrusted display data. The Core must retain the
// preview server-side, bound to a single-use, session-scoped approval.
type NexResearchPage struct {
	URL        string `json:"url"`
	Title      string `json:"title"`
	Text       string `json:"text,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
	DocumentID string `json:"-"`
}

// NexResearchPreview reads live metadata only. Session.Info can be stale after
// redirects, script navigation or a page reload.
func (s *Session) NexResearchPreview(ctx context.Context, projectID string) (NexResearchPage, error) {
	return s.nexResearchPage(ctx, projectID, nil, publicResearchOrigin)
}

// NexResearchRead extracts rendered text only from the approved main document.
// It never follows links or changes the current tab, focus, scroll or lease.
func (s *Session) NexResearchRead(ctx context.Context, projectID string, expected NexResearchPage) (NexResearchPage, error) {
	return s.nexResearchPage(ctx, projectID, &expected, publicResearchOrigin)
}

// NexResearchSourceURL returns only the selected tab's current public address.
// Research content is fetched in a new empty-profile Chromium session instead
// of reading the original page, where live WebRTC connections may already exist.
func (s *Session) NexResearchSourceURL(ctx context.Context, projectID string) (string, error) {
	return s.nexResearchSourceURL(ctx, projectID, publicResearchOrigin)
}

func (s *Session) nexResearchSourceURL(ctx context.Context, projectID string, allowOrigin func(*url.URL) bool) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil || s.closed || s.info.ID == "" || strings.TrimSpace(projectID) == "" ||
		!s.researchTargetsSeen || !s.researchTargetMonitorHealthy.Load() ||
		s.info.ProjectID != projectID || s.info.OwnerRuntimeID != "" || s.previewOrigin != "" ||
		(s.controller != "" && time.Now().Before(s.controllerUntil)) ||
		(s.handoff.Status != "" && s.handoff.Status != "completed") {
		return "", ErrNexResearchUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if !s.researchTargetsAreSafeLocked(ctx) {
		return "", ErrNexResearchUnavailable
	}
	tree, err := s.researchFrameLocked(ctx)
	if err != nil {
		return "", err
	}
	clean := researchURL(tree.Frame.URL+tree.Frame.Fragment, allowOrigin)
	if clean == "" {
		return "", ErrNexResearchUnavailable
	}
	return clean, nil
}

func (s *Session) enableResearchNetworkGuardLocked(ctx context.Context) error {
	if s.researchNetworkGuard {
		if s.researchNetworkGuardReady {
			return nil
		}
		return ErrNexResearchUnavailable
	}
	// Mark cleanup as pending before sending either command. A transport error
	// does not tell us whether Chromium applied the command before disconnecting.
	s.researchNetworkGuard = true
	if err := s.call(ctx, "Network.setBypassServiceWorker", map[string]any{"bypass": true}, nil); err != nil {
		var protocolErr cdpProtocolError
		if errors.As(err, &protocolErr) {
			s.researchNetworkGuard = false
			return ErrNexResearchUnavailable
		}
		s.scheduleResearchNetworkGuardLocked(5 * time.Second)
		return ErrNexResearchUnavailable
	}
	if err := s.call(ctx, "Network.emulateNetworkConditionsByRule", map[string]any{
		"matchedNetworkConditions": []any{}, "blockP2P": true,
	}, nil); err != nil {
		var protocolErr cdpProtocolError
		if errors.As(err, &protocolErr) {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if s.call(cleanupCtx, "Network.setBypassServiceWorker", map[string]any{"bypass": false}, nil) == nil {
				s.researchNetworkGuard = false
				return ErrNexResearchUnavailable
			}
		}
		s.scheduleResearchNetworkGuardLocked(5 * time.Second)
		return ErrNexResearchUnavailable
	}
	s.researchNetworkGuardReady = true
	s.scheduleResearchNetworkGuardLocked(researchNetworkGuardTTL)
	return nil
}

func (s *Session) researchWebRTCBlockedLocked(ctx context.Context) bool {
	var out struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if err := s.call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    researchWebRTCBlockedExpression,
		"returnByValue": true,
	}, &out); err != nil {
		return false
	}
	return out.Result.Value
}

func (s *Session) disableResearchNetworkGuardLocked(ctx context.Context) error {
	if !s.researchNetworkGuard {
		return nil
	}
	s.researchNetworkGuardReady = false
	firstErr := s.call(ctx, "Network.setBypassServiceWorker", map[string]any{"bypass": false}, nil)
	var secondErr error
	if !s.researchP2PBlocked {
		secondErr = s.call(ctx, "Network.emulateNetworkConditionsByRule", map[string]any{
			"matchedNetworkConditions": []any{}, "blockP2P": false,
		}, nil)
	}
	if firstErr != nil || secondErr != nil {
		s.scheduleResearchNetworkGuardLocked(5 * time.Second)
		return ErrNexResearchUnavailable
	}
	s.researchNetworkGuard = false
	s.researchNetworkGuardReady = false
	if s.researchGuardTimer != nil {
		s.researchGuardTimer.Stop()
		s.researchGuardTimer = nil
	}
	s.researchGuardEpoch++
	return nil
}

func (s *Session) scheduleResearchNetworkGuardLocked(delay time.Duration) {
	if s.researchGuardTimer != nil {
		s.researchGuardTimer.Stop()
	}
	s.researchGuardEpoch++
	epoch := s.researchGuardEpoch
	s.researchGuardTimer = time.AfterFunc(delay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if epoch != s.researchGuardEpoch || !s.researchNetworkGuard {
			return
		}
		if s.done != nil {
			select {
			case <-s.done:
				s.researchNetworkGuard = false
				s.researchNetworkGuardReady = false
				s.researchGuardTimer = nil
				s.researchGuardEpoch++
				return
			default:
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.disableResearchNetworkGuardLocked(ctx)
	})
}

// NexResearchCancel restores Browser network behavior when a review is canceled.
func (s *Session) NexResearchCancel(ctx context.Context, projectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil || s.closed || s.info.ProjectID != projectID {
		return ErrNexResearchUnavailable
	}
	return s.disableResearchNetworkGuardLocked(ctx)
}

var (
	researchHost    = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)
	researchPrivate = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:localhost|localdomain|internal|local|intranet|corp|lan|onion|home|arpa|test|invalid|admin|private|auth|oauth2?|sso|log-?in|sign-?in|account[s]?|dashboard|password|checkout|payment[s]?|banking|billing|wallet|mail|webmail|inbox|session|token|secrets?|credentials?)(?:[^a-z0-9]|$)`)
	researchLink    = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s<>"']+`)
	researchOpaque  = regexp.MustCompile(`[A-Za-z0-9_-]{40,}|[[:cntrl:]\x{202a}-\x{202e}\x{2066}-\x{2069}]`)
)

func publicResearchOrigin(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && (u.Port() == "" || u.Port() == "443") &&
		len(host) <= 253 && researchHost.MatchString(host) && !researchPrivate.MatchString(host)
}

func researchURL(raw string, allowOrigin func(*url.URL) bool) string {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.User != nil || !allowOrigin(u) ||
		researchPrivate.MatchString(u.Path) || researchOpaque.MatchString(u.Path) ||
		strings.ContainsAny(u.Path, "%@?\\") || scrubBrowserText(u.Path) != u.Path {
		return ""
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || sensitiveURLParameter.MatchString(u.Fragment) {
		return ""
	}
	for key := range query {
		if sensitiveURLParameter.MatchString(key) {
			return ""
		}
	}
	u.RawQuery, u.Fragment, u.RawFragment, u.ForceQuery = "", "", "", false
	return u.String()
}

type researchFrame struct {
	ID          string `json:"id"`
	Loader      string `json:"loaderId"`
	URL         string `json:"url"`
	Fragment    string `json:"urlFragment"`
	Mime        string `json:"mimeType"`
	Unreachable string `json:"unreachableUrl"`
}

func (s *Session) researchFrameLocked(ctx context.Context) (researchFrameTree, error) {
	var result struct {
		Tree researchFrameTree `json:"frameTree"`
	}
	err := s.call(ctx, "Page.getFrameTree", map[string]any{}, &result)
	frame := result.Tree.Frame
	if err != nil || frame.Loader == "" || frame.ID == "" || frame.Mime != "text/html" || frame.Unreachable != "" {
		return researchFrameTree{}, ErrNexResearchUnavailable
	}
	if s.researchMainFrameID == "" {
		s.researchMainFrameID = frame.ID
		s.researchMainLoaderID = frame.Loader
	}
	return result.Tree, nil
}

func (s *Session) researchTargetsAreSafeLocked(ctx context.Context) bool {
	if !s.researchTargetsSeen || !s.researchTargetMonitorHealthy.Load() || s.researchTargetUnsafe.Load() {
		return false
	}
	var result struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
			URL      string `json:"url"`
		} `json:"targetInfos"`
	}
	if s.call(ctx, "Target.getTargets", map[string]any{}, &result) != nil {
		return false
	}
	for _, target := range result.TargetInfos {
		if targetType := researchUnverifiableTargetInfoForSession(s, target.Type, target.URL, target.TargetID); targetType != "" {
			s.researchTargetUnsafe.Store(true)
			s.markResearchUnverifiableResponse("Target.getTargets:" + targetType)
		}
	}
	return true
}

func (s *Session) researchResponsesArePublic() bool {
	return s.researchProxy != nil && !s.researchTargetUnsafe.Load() && !s.researchUnsafe.unverifiable
}

type researchView struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
	Changed   bool   `json:"changed"`
}

func (s *Session) researchEvalLocked(ctx context.Context, world int, expression string) (researchView, error) {
	var out struct {
		Result struct {
			Value researchView `json:"value"`
		} `json:"result"`
		Exception json.RawMessage `json:"exceptionDetails"`
	}
	err := s.call(ctx, "Runtime.evaluate", map[string]any{
		"contextId": world, "expression": expression, "returnByValue": true, "awaitPromise": false,
		"silent": true, "timeout": 1500,
	}, &out)
	if err != nil || len(out.Exception) != 0 || ctx.Err() != nil {
		return researchView{}, ErrNexResearchUnavailable
	}
	if out.Result.Value.Changed {
		return researchView{}, ErrNexResearchChanged
	}
	return out.Result.Value, nil
}

// The isolated world prevents site scripts from replacing our DOM accessors.
// The preview checks sensitive markers without collecting body text or values.
const researchMetadata = `(()=>{
 if (window !== top || !document.body || document.readyState !== 'complete' ||
     location.href.length > 2048 || document.title.length > 200 ||
     document.querySelector('input[type="password" i], [autocomplete*="password" i], [autocomplete*="one-time-code" i], [autocomplete*="cc-" i], [data-private], [data-sensitive], [data-secret]')) return {};
 return {url: location.href, title: document.title};
})()`

// Examine only rendered text nodes, excluding forms, input surfaces, hidden
// regions, subdocuments and embedded content. Cap both traversal and output.
const researchText = `(expected=>{
 const meta = ` + researchMetadata + `;
 if (!meta.url || meta.url !== expected.url || meta.title !== expected.title) return {changed:true};
 const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
 const excluded = 'script,style,noscript,template,form,input,textarea,select,option,button,datalist,output,iframe,object,embed,svg,canvas,[hidden],[inert],[aria-hidden="true"],[contenteditable],[role="textbox"],[role="combobox"],[role="searchbox"]';
 let text = '', truncated = false, count = 0, node;
 while ((node = walker.nextNode())) {
   if (++count > 2000) { truncated = true; break; }
   const el = node.parentElement;
   if (!el || el.closest(excluded)) continue;
   if (!el.checkVisibility || !el.checkVisibility({checkOpacity:true, checkVisibilityCSS:true, contentVisibilityAuto:true})) continue;
   const range = document.createRange();
   range.selectNodeContents(node);
   const rect = range.getBoundingClientRect();
   if (!(rect.width > 0 && rect.height > 0 && rect.right > 0 && rect.left < innerWidth && rect.bottom + scrollY > 0)) continue;
   const value = node.data.slice(0, 12001).replace(/\s+/g,' ').trim();
   if (value) text += (text ? '\n' : '') + value;
   if (text.length > 12000 || node.length > 12000) { truncated = true; break; }
 }
 return {...meta, text:text.slice(0,12000), truncated};
})`

func (s *Session) nexResearchPage(ctx context.Context, projectID string, expected *NexResearchPage, allowOrigin func(*url.URL) bool) (NexResearchPage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil || s.closed || s.info.ID == "" || strings.TrimSpace(projectID) == "" ||
		!s.researchOnly || !s.researchP2PBlocked ||
		!s.researchTargetsSeen || !s.researchTargetMonitorHealthy.Load() ||
		s.info.ProjectID != projectID || s.info.OwnerRuntimeID != "" || s.previewOrigin != "" ||
		(s.controller != "" && time.Now().Before(s.controllerUntil)) ||
		(s.handoff.Status != "" && s.handoff.Status != "completed") {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.enableResearchNetworkGuardLocked(ctx); err != nil {
		return NexResearchPage{}, err
	}
	keepNetworkGuard := false
	defer func() {
		if !keepNetworkGuard {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cleanupCancel()
			_ = s.disableResearchNetworkGuardLocked(cleanupCtx)
		}
	}()
	if !s.researchTargetsAreSafeLocked(ctx) {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	if !s.researchWebRTCBlockedLocked(ctx) {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	tree, err := s.researchFrameLocked(ctx)
	if err != nil {
		return NexResearchPage{}, err
	}
	frame := tree.Frame
	response, ok := s.researchRemoteIPs[frame.Loader]
	if !ok || response.frameID != frame.ID || response.url != frame.URL || !response.proxyVerified || !s.researchResponsesArePublic() {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	raw := frame.URL + frame.Fragment
	clean := researchURL(raw, allowOrigin)
	if clean == "" {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	var world struct {
		ID int `json:"executionContextId"`
	}
	if s.call(ctx, "Page.createIsolatedWorld", map[string]any{"frameId": frame.ID, "worldName": "nexus-research"}, &world) != nil || world.ID <= 0 {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	meta, err := s.researchEvalLocked(ctx, world.ID, researchMetadata)
	if err != nil || meta.URL != raw || strings.TrimSpace(meta.Title) == "" || utf8.RuneCountInString(meta.Title) > 200 ||
		researchOpaque.MatchString(meta.Title) || scrubBrowserText(meta.Title) != meta.Title || researchLink.MatchString(meta.Title) {
		return NexResearchPage{}, ErrNexResearchUnavailable
	}
	identity, _ := json.Marshal([]string{s.info.ID, projectID, frame.ID, frame.Loader, raw, meta.Title})
	page := NexResearchPage{URL: clean, Title: meta.Title, DocumentID: fmt.Sprintf("%x", sha256.Sum256(identity))}
	if expected != nil {
		if expected.DocumentID != page.DocumentID || expected.URL != page.URL || expected.Title != page.Title {
			return NexResearchPage{}, ErrNexResearchChanged
		}
		match, _ := json.Marshal(map[string]string{"url": raw, "title": meta.Title})
		view, err := s.researchEvalLocked(ctx, world.ID, researchText+"("+string(match)+")")
		if err != nil {
			return NexResearchPage{}, err
		}
		if view.URL != raw || view.Title != meta.Title {
			return NexResearchPage{}, ErrNexResearchChanged
		}
		page.Text = strings.TrimSpace(scrubBrowserText(researchLink.ReplaceAllString(view.Text, "[link]")))
		if page.Text == "" || utf8.RuneCountInString(page.Text) > 12000 {
			return NexResearchPage{}, ErrNexResearchUnavailable
		}
		page.Truncated = view.Truncated
	}
	last, err := s.researchFrameLocked(ctx)
	if err != nil || !reflect.DeepEqual(last, tree) || !s.researchTargetMonitorHealthy.Load() || !s.researchResponsesArePublic() || ctx.Err() != nil {
		return NexResearchPage{}, ErrNexResearchChanged
	}
	if expected == nil {
		s.scheduleResearchNetworkGuardLocked(researchNetworkGuardTTL)
		keepNetworkGuard = true
	}
	return page, nil
}
