package handoff

import (
	"encoding/json"
	"strings"
	"testing"
)

// The handoff pack crosses a storage boundary and can be hand-edited, so its
// decoder is an untrusted-input parser. The invariant is narrow and checkable:
// whatever decodes must either validate or be refused, and a validated pack
// must survive re-encoding unchanged.
func FuzzHandoffPackDecode(f *testing.F) {
	valid, err := json.Marshal(validPack())
	if err != nil {
		f.Fatalf("marshal fixture: %v", err)
	}
	f.Add(valid)
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"schema_version":1}`))
	f.Add([]byte(`{"schema_version":1,"pack_id":"p","objective":"o","must":["a"],"must_not":["a"]}`))
	f.Add([]byte(`{"schema_version":99,"pack_id":"p","objective":"o"}`))
	f.Add([]byte(`{"schema_version":1,"pack_id":"p","objective":"o","handoff_budget":-5}`))
	f.Add([]byte(`not json`))
	f.Add([]byte(nil))
	f.Add([]byte(strings.Repeat("a", 4096)))

	f.Fuzz(func(t *testing.T, raw []byte) {
		var pack HandoffPack
		if err := json.Unmarshal(raw, &pack); err != nil {
			return // refusal is a valid outcome for malformed input
		}
		if err := pack.Validate(); err != nil {
			return // refused: nothing else to prove
		}
		// A validated pack must round-trip: the decoder and encoder agree.
		decoded, err := pack.RoundTrip()
		if err != nil {
			t.Fatalf("validated pack failed its own round trip: %v", err)
		}
		if decoded.Objective != pack.Objective || decoded.SchemaVersion != pack.SchemaVersion {
			t.Fatalf("round trip changed the pack: %+v vs %+v", decoded, pack)
		}
		// The hash must be stable and never panic on odd content.
		first, err := decoded.ComputeHash()
		if err != nil {
			t.Fatalf("hash: %v", err)
		}
		second, err := decoded.ComputeHash()
		if err != nil || first != second {
			t.Fatalf("hash is not stable: %s vs %s (%v)", first, second, err)
		}
		// Rendering must be bounded even for adversarial field sizes.
		if rendered := decoded.RenderShort(); len(rendered) > 1<<20 {
			t.Fatalf("render grew to %d bytes", len(rendered))
		}
	})
}
