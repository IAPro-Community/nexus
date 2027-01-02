package web

import "testing"

func TestMaestroUpdateAvailable(t *testing.T) {
	for _, tc := range []struct {
		installed, status, latest string
		want                      bool
	}{
		{"1.2.1", "detected", "1.2.1", false},
		{"1.2.0", "detected", "1.2.1", true},
		{"1.3.0", "detected", "1.2.1", false},
		// The old code compared the protocol label with the registry version
		// and reported an update forever.
		{"unknown", "missing", "1.2.1", false},
		{"1.2.1", "detected", "", false},
	} {
		if got := maestroUpdateAvailable(tc.installed, tc.status, tc.latest); got != tc.want {
			t.Errorf("maestroUpdateAvailable(%q, %q, %q) = %v, want %v", tc.installed, tc.status, tc.latest, got, tc.want)
		}
	}
}
