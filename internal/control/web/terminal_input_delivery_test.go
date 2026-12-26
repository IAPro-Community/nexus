package web

import "testing"

func TestTerminalInputDeliveryKeepsPartialWriteUnconfirmed(t *testing.T) {
	delivery := &terminalInputDelivery{delivered: true}
	delivery.reject()
	if !delivery.failed {
		t.Fatal("a rejected later segment must make an earlier partial delivery unconfirmed")
	}
	if delivery.rejected {
		t.Fatal("partially delivered input must not be reported as definitely rejected")
	}
}

func TestTerminalInputDeliveryCanRejectBeforeAnyBytesArrive(t *testing.T) {
	delivery := &terminalInputDelivery{}
	delivery.reject()
	if delivery.failed || !delivery.rejected {
		t.Fatalf("delivery outcome failed=%v rejected=%v, want definite rejection", delivery.failed, delivery.rejected)
	}
}

func TestTerminalInputRequestRejectedAfterEarlierDeliveryStaysUnconfirmed(t *testing.T) {
	delivery := &terminalInputDelivery{delivered: true}
	delivery.rejectRequest()
	if !delivery.failed || delivery.rejected {
		t.Fatalf("delivery outcome failed=%v rejected=%v, want failed and not definitely rejected", delivery.failed, delivery.rejected)
	}
	if got := terminalInputAckKind(delivery.failed, delivery.rejected); got != "" {
		t.Fatalf("input outcome=%q, want no outcome after partial delivery", got)
	}
}

func TestTerminalMissionAdmissionWithholdsOutcomeAfterPartialDelivery(t *testing.T) {
	delivery := &terminalInputDelivery{id: "input-1", delivered: true, deferred: true}
	delivery.reject()
	admission := &terminalMissionAdmission{inputID: delivery.id, inputRejected: true, delivery: delivery}
	if got := terminalMissionInputAckKind(admission); got != "" {
		t.Fatalf("mission outcome=%q, want no acknowledgement after partial delivery", got)
	}
}
