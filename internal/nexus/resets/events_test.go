package resets

import "testing"

func TestResetNoticeNamesTheAccount(t *testing.T) {
	for _, tc := range [][3]string{
		{"claude", "ia2", "Claude · ia2"},
		{"codex", "someone@example.com", "Codex · someone"},
	} {
		if got := accountTitle(tc[0], tc[1]); got != tc[2] {
			t.Errorf("accountTitle(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
	if got := accountTitle("", ""); got == "" || got == " · " {
		t.Errorf("a notice without an account needs a title, got %q", got)
	}
}
