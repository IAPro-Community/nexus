package registry

import (
	"encoding/json"
	"os"
	"testing"
)

// The web interface runs the same table, so no screen disagrees with a notice.
func TestNeedsYouFollowsTheSharedTable(t *testing.T) {
	data, err := os.ReadFile("testdata/needs_you.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name    string         `json:"name"`
		Want    bool           `json:"want"`
		Session RuntimeSession `json:"session"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		if got := tc.Session.NeedsYou(); got != tc.Want {
			t.Errorf("%s: NeedsYou()=%v, want %v", tc.Name, got, tc.Want)
		}
	}
}
