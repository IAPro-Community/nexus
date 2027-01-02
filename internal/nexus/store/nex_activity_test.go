package store

import (
	"context"
	"testing"
	"time"
)

func TestNexActivityScopeAndRange(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)
	seedEvent(t, s, "evt-1", "fp-1", now)
	seedEvent(t, s, "evt-2", "fp-2", now.Add(-time.Hour))
	for _, tc := range []struct {
		scope, kind string
		want        int
	}{{"", "alerts", 1}, {"", "resume", 1}, {"isolated", "resume", 0}, {"", "decisions", 0}, {"", "missions", 0}} {
		events, err := s.ListNexActivity(context.Background(), tc.scope, tc.kind, now, now.Add(time.Minute), 3)
		if err != nil || len(events) != tc.want || (len(events) > 0 && events[0].ID != "evt-1") {
			t.Fatal(tc, events, err)
		}
	}
}
