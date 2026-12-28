package quota

import "testing"

func TestModelGroupCapacityFailsClosedForUnmappedModel(t *testing.T) {
	// Multi-group provider with unmapped model fails closed.
	avail, known := ModelGroupCapacity("agy", "unknown-future-model", QuotaView{})
	if avail || known {
		t.Fatalf("agy unmapped model got (%v, %v), want (false, false)", avail, known)
	}

	// Single-group provider with exhausted pool reports (false, true), not (true, true).
	exhaustedView := QuotaView{
		ModelGroups: []ModelGroup{
			{
				Key: "default",
				Windows: []Window{
					{Kind: "5h", Remaining: 0},
				},
			},
		},
	}
	avail, known = ModelGroupCapacity("claude", "unmapped-model-id", exhaustedView)
	if avail || !known {
		t.Fatalf("claude exhausted single-pool unmapped model got (%v, %v), want (false, true)", avail, known)
	}

	// Single-group provider with no measured pool fails closed (false, false).
	avail, known = ModelGroupCapacity("claude", "unmapped-model-id", QuotaView{})
	if avail || known {
		t.Fatalf("claude unmeasured single-pool unmapped model got (%v, %v), want (false, false)", avail, known)
	}
}
