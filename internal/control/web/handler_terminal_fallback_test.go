package web

import "testing"

// A lease lost between the text and the Enter leaves the text in the agent's
// field: sending again would write it twice.
func TestFallbackRefusedOnlyWhenNothingWasTyped(t *testing.T) {
	lost := &terminalCommandRejectedError{code: "LEASE_NOT_HELD"}
	if !fallbackDefinitelyRejected(false, lost) {
		t.Fatal("nothing was written: this is a clean refusal")
	}
	if fallbackDefinitelyRejected(true, lost) {
		t.Fatal("the text is already there: delivery is unknown")
	}
}
