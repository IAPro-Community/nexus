package quota

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// The accounts screen and what the computer says use the same line.
func TestNearLimitMatchesTheInterface(t *testing.T) {
	source, err := os.ReadFile("../../../web/src/features/usage/accountRowModel.ts")
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("export const NEAR_LIMIT_PERCENT = %d;", NearLimitPercent)
	if !strings.Contains(string(source), want) {
		t.Fatalf("the interface does not declare %q", want)
	}
}
