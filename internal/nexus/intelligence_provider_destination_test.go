package nexus

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus/intelligence"
)

func TestNexDestinationRejectsCrossOriginReplay(t *testing.T) {
	setupIsolatedNexIntelligenceEnv(t, "")
	t.Setenv("OPENAI_API_KEY", "fixture-only")
	var sourceCalls, forwarded atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		forwarded.Add(1)
	}))
	t.Cleanup(other.Close)
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sourceCalls.Add(1)
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(source.Close)
	n := NewWithStoreAndExecutor(nil, nil)
	cfg := coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: source.URL, Model: "fixture"}
	if err := n.SetIntelligenceConfig(cfg); err != nil {
		t.Fatal(err)
	}
	provider, _, _, route, err := n.ResolveNexChatProviderWithRoute(t.Context(), "")
	if err != nil || route.DestinationLabel != source.Listener.Addr().String() || sourceCalls.Load() != 0 {
		t.Fatal("resolving the preview must not dispatch the request", err)
	}
	chat, ok := provider.(intelligence.NexChatProvider)
	if !ok {
		t.Fatal("missing chat provider")
	}
	if _, err := chat.NexReply(t.Context(), "edit", "private draft"); err == nil || sourceCalls.Load() != 1 || forwarded.Load() != 0 {
		t.Fatal("a writing POST must stop at the approved origin")
	}
}

func TestNexDestinationHTTPUsesResolvedEndpoint(t *testing.T) {
	setupIsolatedNexIntelligenceEnv(t, "")
	t.Setenv("OPENAI_MODEL", "resolved-model")
	t.Setenv("OPENAI_API_KEY", "fixture-only")
	n := NewWithStoreAndExecutor(nil, nil)
	resolve := func(baseURL string) NexChatRoute {
		t.Helper()
		cfg := coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: baseURL}
		if err := n.SetIntelligenceConfig(cfg); err != nil {
			t.Fatal(err)
		}
		provider, _, _, route, err := n.ResolveNexChatProviderWithRoute(t.Context(), "")
		if err != nil {
			t.Fatal(err)
		}
		client, ok := provider.(*intelligence.OpenAIIntelligenceProvider)
		if !ok || route.Model != client.Model {
			t.Fatal("destination is not the effective model")
		}
		return route
	}
	const original = "https://one.invalid:8443/tenant-a/v1"
	first := resolve(original)
	if data, err := hex.DecodeString(first.DestinationID); err != nil || len(data) != 32 || first.DestinationLabel != "one.invalid:8443" || first.Model != "resolved-model" {
		t.Fatal("expected a server-side identity and a credential-free display host")
	}
	if resolve(original+"/").DestinationID != first.DestinationID {
		t.Fatal("the provider normalizes the trailing slash")
	}
	for _, changed := range []string{"https://two.invalid:8443/tenant-a/v1", "https://one.invalid:8443/tenant-b/v1", "https://one.invalid/tenant-a/v1"} {
		if resolve(changed).DestinationID == first.DestinationID {
			t.Fatal("host, path and port must each invalidate the destination")
		}
	}
	t.Setenv("OPENAI_MODEL", "replacement-model")
	changed := resolve(original)
	if changed.Model != "replacement-model" || changed.DestinationID == first.DestinationID {
		t.Fatal("a changed effective model must invalidate the destination")
	}
}

func TestNexDestinationKeepsURLAndDigestPrivate(t *testing.T) {
	route := NexChatRoute{Provider: "openai-compatible", Model: "fixture"}
	const baseURL = "https://user:pass@host.invalid:9443/private/path?key=sensitive"
	bound := route.withDestination(coreconfig.IntelligenceOpenAICompatible, baseURL)
	if bound.DestinationLabel != "host.invalid:9443" || bound.DestinationID == "" {
		t.Fatal("expected just the host and port")
	}
	encoded, err := json.Marshal(bound)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"user", "pass", "private", "sensitive", bound.DestinationID, bound.DestinationLabel} {
		if strings.Contains(string(encoded), part) {
			t.Fatal("route included private destination data in JSON")
		}
	}
	if route.withDestination(coreconfig.IntelligenceOpenAICompatible, baseURL+"2").DestinationID == bound.DestinationID {
		t.Fatal("the full endpoint must be bound, even when the label does not change")
	}
	for _, invalid := range []string{"", "relative/path", "https://", "file:///tmp/fixture", "https://%"} {
		got := bound.withDestination(coreconfig.IntelligenceOpenAICompatible, invalid)
		if got.DestinationID != "" || got.DestinationLabel != "" {
			t.Fatal("an invalid endpoint retained a destination")
		}
	}
}

func TestNexDestinationBindsSelectedCLIAndFallback(t *testing.T) {
	original := NexChatRoute{Provider: "codex", Profile: "selected", Model: "fixture", AllowPaidFallback: true}
	first := original.withDestination(coreconfig.IntelligenceCLI, "")
	if first.DestinationID == "" || first.DestinationLabel != "codex/selected" {
		t.Fatal("missing CLI identity")
	}
	for _, mutate := range []func(*NexChatRoute){
		func(r *NexChatRoute) { r.Provider = "alternative" },
		func(r *NexChatRoute) { r.Profile = "replacement" },
		func(r *NexChatRoute) { r.Model = "changed" },
		func(r *NexChatRoute) { r.Fallback = true },
		func(r *NexChatRoute) { r.AllowPaidFallback = false },
	} {
		next := original
		mutate(&next)
		if next.withDestination(coreconfig.IntelligenceCLI, "").DestinationID == first.DestinationID {
			t.Fatal("changed CLI route retained its identity")
		}
	}
}
