package store

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestNexArchiveProtectsAgainstStaleClear(t *testing.T) {
	s := openTestStore(t)
	id, err := s.ChangeNexThread("", "create", "", "saved conversation")
	if err != nil {
		t.Fatal(err)
	}
	thread, err := s.OpenNexThread("", id, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := thread.SaveExchange("request-01", "question", "answer", "nexus_snapshot", NexExchangeOptions{EvidenceIDs: []string{"mission-1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ChangeNexThread("", "archive", id, ""); err != nil {
		t.Fatal(err)
	}
	if err := thread.DeleteNexConversation(); !errors.Is(err, ErrNexConversationConflict) {
		t.Fatalf("stale clear of an archived conversation: %v", err)
	}
	turns, err := thread.ListNexConversation(10)
	if err != nil || len(turns) != 2 || len(turns[1].EvidenceIDs) != 1 {
		t.Fatalf("archived history or references lost: %+v, %v", turns, err)
	}
	if _, err := s.ChangeNexThread("", "restore", id, ""); err != nil {
		t.Fatal(err)
	}
	if err := thread.DeleteNexConversation(); err != nil {
		t.Fatal(err)
	}
	if turns, err := thread.ListNexConversation(10); err != nil || len(turns) != 0 {
		t.Fatalf("restored conversation could not be cleared: %+v, %v", turns, err)
	}
}

func TestNexIncompleteHistoryPreservesIntactPairs(t *testing.T) {
	s := openTestStore(t)
	thread := s.initialThread("")
	for _, id := range []string{"intact-01", "partial-02"} {
		if _, err := thread.SaveExchange(id, id, "answer", "nexus_snapshot", NexExchangeOptions{EvidenceIDs: []string{id}}); err != nil {
			t.Fatal(err)
		}
	}
	// Simulate a partial restore. A four-row cutoff after an append would
	// remove only the first question, corrupting the remaining intact pair.
	if _, err := s.db.Exec("DELETE FROM nex_conversation_turns WHERE request_id='partial-02' AND role='assistant'"); err != nil {
		t.Fatal(err)
	}
	before, err := thread.ListNexConversation(160)
	if err != nil || len(before) != 3 {
		t.Fatal(before, err)
	}
	if err := thread.ReserveModelRequest("request-03", time.Now()); !errors.Is(err, ErrNexConversationConflict) {
		t.Errorf("model dispatch must be blocked before a known save failure: %v", err)
	}
	_, err = thread.SaveExchange("request-03", "question", "answer", "nexus_snapshot", NexExchangeOptions{HistoryExchanges: 2})
	if !errors.Is(err, ErrNexConversationConflict) {
		t.Errorf("unsafe retention must fail: %v", err)
	}
	after, err := thread.ListNexConversation(160)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("partial restore lost messages or evidence: %+v, %v", after, err)
	}
	if answer, _, err := thread.NexCompletedReply("intact-01"); err != nil || answer != "answer" {
		t.Fatalf("intact result no longer recoverable: %q, %v", answer, err)
	}
	if err := thread.DeleteNexConversation(); err != nil {
		t.Fatal(err)
	}
	if err := thread.ReserveModelRequest("request-03", time.Now()); err != nil {
		t.Fatalf("failed preflight consumed the request: %v", err)
	}
}

func TestNexInterleavedRestoreBlocksOnlyDamagedThread(t *testing.T) {
	s := openTestStore(t)
	thread := s.initialThread("")
	for _, id := range []string{"restore-01", "restore-02"} {
		if _, err := thread.SaveExchange(id, id, "answer", "nexus_snapshot", NexExchangeOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	// Both requests still have two rows, but their answers are interleaved.
	if _, err := s.db.Exec("UPDATE nex_conversation_turns SET seq=seq+10 WHERE role='assistant'"); err != nil {
		t.Fatal(err)
	}
	if err := thread.ReserveModelRequest("request-03", time.Now()); !errors.Is(err, ErrNexConversationConflict) {
		t.Fatalf("interleaved requests must not be sent to the model: %v", err)
	}
	id, err := s.ChangeNexThread("", "create", "", "undamaged conversation")
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.OpenNexThread("", id, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := other.ReserveModelRequest("request-03", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := other.SaveExchange("request-03", "ok", "answer", "configured_model", NexExchangeOptions{}); err != nil {
		t.Fatal(err)
	}
}
