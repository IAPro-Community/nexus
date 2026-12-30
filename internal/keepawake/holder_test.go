package keepawake

import (
	"errors"
	"testing"
)

func TestHolderAcquiresOnceAndReleases(t *testing.T) {
	acquired, released := 0, 0
	h := &Holder{acquire: func(string) (func(), error) {
		acquired++
		return func() { released++ }, nil
	}}
	h.Set(false)
	h.Set(true)
	h.Set(true)
	h.Set(false)
	h.Set(false)
	if acquired != 1 || released != 1 {
		t.Fatalf("acquired=%d released=%d", acquired, released)
	}
}

func TestHolderSurvivesARefusalAndTriesAgain(t *testing.T) {
	calls := 0
	h := &Holder{acquire: func(string) (func(), error) {
		calls++
		return nil, errors.New("not available")
	}}
	h.Set(true)
	h.Set(true)
	h.Set(false)
	if calls != 2 {
		t.Fatalf("calls=%d", calls)
	}
	var none *Holder
	none.Set(true)
}
