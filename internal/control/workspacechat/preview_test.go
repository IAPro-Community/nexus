package workspacechat

import "testing"

func TestSafePreviewPrefix(t *testing.T) {
	cases := []struct{ input, want string }{
		{"first\nsecond", "first\n"},
		{"first\nsecond\n", "first\nsecond\n"},
		{"first\ntoken\n=partial\n", "first\n"},
		{"first\nBearer\nabc12345\n", "first\n"},
		{"first\n-----BEGIN PRIVATE KEY-----\nabc\n", "first\n"},
		{"first\nhttps://name:pass@example.org\n", "first\n"},
		{"first\napi_key", "first\n"},
		{"first\nsecret=something\nlast\n", "first\n"},
		{"first\n\xff", ""},
	}
	for _, tc := range cases {
		if got := safePreviewPrefix(tc.input); got != tc.want {
			t.Errorf("preview %q: got %q, want %q", tc.input, got, tc.want)
		}
	}
}
