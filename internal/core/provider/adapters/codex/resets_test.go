package codex

import (
	"github.com/IAPro-Community/nexus/internal/core/reset"
	"testing"
	"time"
)

func TestResetAppServerBoundConsumption(t *testing.T) {
	p := gmailProfile(t, codexTestEnv(t))
	fakeAppServer(t, "reset-credit")
	s, outcome := ProbeResets(t.Context(), p, func(s reset.Snapshot) (string, string) {
		next := s.Next(time.Now())
		if next == nil || next.Key != reset.Hash("earlier") {
			t.Fatalf("wrong next grant %+v", s)
		}
		return next.Key, "attempt-1"
	})
	if s.Count != 2 || outcome != reset.Used {
		t.Fatalf("outcome=%s %+v", outcome, s)
	}
}
func TestResetMissingPartialAndUnknownTypes(t *testing.T) {
	for _, raw := range []string{
		`{"accountId":"abc"}`,
		`{"accountId":"other","rateLimitResetCredits":{"availableCount":1}}`,
		`{"accountId":"abc","rateLimitResetCredits":{"availableCount":1,"credits":null}}`,
		`{"accountId":"abc","rateLimitResetCredits":{"availableCount":1,"credits":[{"id":"one","grantedAt":123,"resetType":"unknown","status":"available"}]}}`,
	} {
		s, _ := codexCredits([]byte(raw), "abc", nil, time.Now())
		if s.Status == reset.Ready || s.Next(time.Now()) != nil {
			t.Fatal(s)
		}
	}
}
