package host

import "testing"

func TestDraftState(t *testing.T) {
	for _, tc := range []struct {
		current bool
		input   string
		want    bool
	}{
		{false, "h", true},
		{true, "\r", false},
		{true, "\x03", false},
		{false, "\x1b[I", false},
		{true, "\x1b[A", true},
		{false, "ls\rmore", true},
	} {
		if got := draftState(tc.current, []byte(tc.input)); got != tc.want {
			t.Errorf("draftState(%v, %q)=%v, want %v", tc.current, tc.input, got, tc.want)
		}
	}
}
