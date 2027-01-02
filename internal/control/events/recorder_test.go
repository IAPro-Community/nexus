package events

import "testing"

// A process that supervises a terminal publishes its start before it opens the
// database; the start must still reach the durable timeline.
func TestRecorderReceivesWhatWasPublishedBeforeIt(t *testing.T) {
	bus := NewBus(10)
	bus.Publish(NewEvent("rt-1", "codex", "p", EventProcessStarted, "started", nil))

	var recorded []string
	bus.SetRecorder(func(e Event) { recorded = append(recorded, e.Summary) })
	bus.Publish(NewEvent("rt-1", "codex", "p", EventProcessStarted, "again", nil))

	if len(recorded) != 2 || recorded[0] != "started" || recorded[1] != "again" {
		t.Fatalf("recorded = %v", recorded)
	}
	bus.SetRecorder(func(e Event) { recorded = append(recorded, "replayed "+e.Summary) })
	if len(recorded) != 2 {
		t.Fatalf("a second recorder received what the first one kept: %v", recorded)
	}
}
