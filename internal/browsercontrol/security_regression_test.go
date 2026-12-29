package browsercontrol

import (
	"math"
	"testing"
)

func TestNormalizeAndValidURLRejectsVBScriptAndUnsafeSchemes(t *testing.T) {
	cases := []string{
		"vbscript:alert(1)",
		"VBSCRIPT:msgbox(1)",
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"file:///etc/passwd",
		"about:blank",
	}
	for _, raw := range cases {
		norm := NormalizeURL(raw)
		if norm != raw {
			t.Fatalf("NormalizeURL(%q) = %q, want unchanged scheme", raw, norm)
		}
		if err := ValidURL(raw); err == nil {
			t.Fatalf("ValidURL(%q) = nil, want error", raw)
		}
	}
}

func TestStartTimeWithinGenerationOverflowGuards(t *testing.T) {
	const baseBoot = int64(1_700_000_000_000_000_000)
	if startTimeWithinGeneration(baseBoot, math.MaxUint64, baseBoot+1_000_000_000) {
		t.Fatal("expected overflow startTicks to return false")
	}
	if startTimeWithinGeneration(math.MaxInt64-100, 100, math.MaxInt64) {
		t.Fatal("expected bootNS+delta overflow to return false")
	}
	if !startTimeWithinGeneration(baseBoot, 10, baseBoot+100_000_000) {
		t.Fatal("expected matching generation within allowance to return true")
	}
}
