package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestNexModelClaimSurvivesPruningRestartAndUncertainDelivery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "claims.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	thread := s.initialThread("")
	for _, id := range []string{"charge-1", "charge-2", "lost-reply"} {
		if err := thread.ReserveModelRequest(id, now); err != nil {
			t.Fatal(err)
		}
		if id != "lost-reply" {
			if _, err := thread.SaveExchange(id, "question", "answer", "configured_model", NexExchangeOptions{HistoryExchanges: 1}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	thread = s.initialThread("")
	if turns, err := thread.ListNexConversation(10); err != nil || len(turns) != 2 {
		t.Fatal(turns, err)
	}
	if err := thread.DeleteNexConversation(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"charge-1", "charge-2", "lost-reply"} {
		if err := thread.ReserveModelRequest(id, now.Add(time.Hour)); err != ErrNexConversationConflict {
			t.Fatal(id, err)
		}
	}
	other, err := s.ChangeNexThread("", "create", "", "Other")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.OpenNexThread("", other, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.ReserveModelRequest("charge-1", now); err != nil {
		t.Fatal(err)
	}
	if err := thread.ReserveModelRequest("charge-1", now.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM nex_model_requests").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
