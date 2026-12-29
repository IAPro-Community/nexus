package nexus

import (
	"fmt"
	"testing"
	"time"
)

func TestNexEventStreamCursorDedupeAndNotificationPolicy(t *testing.T) {
	stream := NewNexEventStream(3)
	now := time.Date(2026, 11, 25, 12, 30, 0, 0, time.UTC)

	state := HUDState{
		Alerts: []HUDAlert{
			{Fingerprint: "fp-1", Severity: "WARNING", Provider: "claude", Reason: "Quota < 20%"},
			{Fingerprint: "fp-acked", Severity: "CRITICAL", Acked: true},
		},
		RuntimeAttention: []HUDRuntimeAttention{
			{RuntimeID: "rt-1", Provider: "codex", Reason: "Approval needed", Fingerprint: "att-1"},
		},
	}
	changes := []ModelCatalogChange{
		{Fingerprint: "mc-1", Kind: ModelChangeAdded, Provider: "claude", ModelID: "claude-sonnet-4"},
	}

	first := stream.IngestHUDState(state, changes, now)
	if first != 3 {
		t.Fatalf("expected 3 events recorded (acked alert excluded), got %d", first)
	}
	// Re-ingesting identical HUD state must produce 0 duplicates.
	second := stream.IngestHUDState(state, changes, now.Add(time.Second))
	if second != 0 {
		t.Fatalf("expected 0 duplicate events on repeat ingest, got %d", second)
	}

	page0 := stream.Since(0)
	if page0.ReplayTruncated || len(page0.Events) != 3 || page0.Revision != 3 {
		t.Fatalf("unexpected page0: %+v", page0)
	}

	// Exceed ring capacity (3) so earliest retained revision becomes 3 (> cursor 1 + 1).
	stream.Record(NexEventEnvelope{Fingerprint: "ev-4", Kind: "MODEL_CATALOG_ADDED"})
	if stillContiguous := stream.Since(1); stillContiguous.ReplayTruncated || len(stillContiguous.Events) != 3 {
		t.Fatalf("expected non-truncated contiguous tail from cursor=1, got %+v", stillContiguous)
	}
	stream.Record(NexEventEnvelope{Fingerprint: "ev-5", Kind: "MODEL_CATALOG_ADDED"})
	truncatedPage := stream.Since(1)
	if !truncatedPage.ReplayTruncated {
		t.Fatalf("expected ReplayTruncated when cursor=1 and earliest retained revision is 3: %+v", truncatedPage)
	}

	// Notification policy suppresses DND/quiet hours and caps bursts.
	if got := FilterForNotification(page0.Events, NexNotificationPolicy{DoNotDisturb: true}); len(got) != 0 {
		t.Fatalf("DND must suppress notifications, got %d", len(got))
	}
	if got := FilterForNotification(page0.Events, NexNotificationPolicy{QuietHoursActive: true}); len(got) != 0 {
		t.Fatalf("Quiet hours must suppress notifications, got %d", len(got))
	}
	batched := FilterForNotification(append(page0.Events, page0.Events[0]), NexNotificationPolicy{MaxBatch: 2})
	if len(batched) != 2 {
		t.Fatalf("expected deduplicated burst capped to 2, got %d", len(batched))
	}
}

func TestNexEventStreamBoundsDedupeFingerprintsToRetainedEvents(t *testing.T) {
	const maxEvents = 3
	stream := NewNexEventStream(maxEvents)

	for i := 0; i < 100; i++ {
		fingerprint := fmt.Sprintf("event-%d", i)
		if _, recorded := stream.Record(NexEventEnvelope{Fingerprint: fingerprint}); !recorded {
			t.Fatalf("event %q was unexpectedly deduplicated", fingerprint)
		}
		if len(stream.events) > maxEvents {
			t.Fatalf("retained events=%d, want <= %d", len(stream.events), maxEvents)
		}
		if len(stream.seenFingerprints) > maxEvents {
			t.Fatalf("dedupe fingerprints=%d, want <= %d", len(stream.seenFingerprints), maxEvents)
		}
	}

	if got, want := len(stream.seenFingerprints), maxEvents; got != want {
		t.Fatalf("dedupe fingerprints=%d, want %d", got, want)
	}
	for i := 97; i < 100; i++ {
		if _, ok := stream.seenFingerprints[fmt.Sprintf("event-%d", i)]; !ok {
			t.Errorf("retained fingerprint event-%d missing from dedupe set", i)
		}
	}
}

func TestNexEventStreamAllowsFingerprintAgainAfterEviction(t *testing.T) {
	stream := NewNexEventStream(2)

	for _, fingerprint := range []string{"event-a", "event-b"} {
		if _, recorded := stream.Record(NexEventEnvelope{Fingerprint: fingerprint}); !recorded {
			t.Fatalf("initial event %q was not recorded", fingerprint)
		}
	}

	if _, recorded := stream.Record(NexEventEnvelope{Fingerprint: "event-a"}); recorded {
		t.Fatal("duplicate fingerprint still in the buffer was recorded")
	}
	if got := stream.Since(0).Revision; got != 2 {
		t.Fatalf("revision after retained duplicate=%d, want 2", got)
	}

	if _, recorded := stream.Record(NexEventEnvelope{Fingerprint: "event-c"}); !recorded {
		t.Fatal("event-c was not recorded")
	}
	if _, recorded := stream.Record(NexEventEnvelope{Fingerprint: "event-b"}); recorded {
		t.Fatal("event-b duplicate still in the buffer was recorded")
	}
	if _, recorded := stream.Record(NexEventEnvelope{Fingerprint: "event-a"}); !recorded {
		t.Fatal("event-a recurrence was not recorded after eviction")
	}

	page := stream.Since(0)
	if page.Revision != 4 || len(page.Events) != 2 {
		t.Fatalf("unexpected post-eviction page: %+v", page)
	}
	if got := page.Events[0].Fingerprint; got != "event-c" {
		t.Errorf("first retained fingerprint=%q, want event-c", got)
	}
	if got := page.Events[1].Fingerprint; got != "event-a" {
		t.Errorf("recurrence fingerprint=%q, want event-a", got)
	}
}
