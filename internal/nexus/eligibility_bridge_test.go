package nexus

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// An explicit user choice (provider selector) on a provider that exposes no
// measurable quota must be routable as opaque evidence, never presented as
// "UNKNOWN quota" blocked. Auth/health/rate-limit/exhausted evidence stay
// hard gates, and automatic routing (non-explicit) remains fail-closed.
func TestExplicitSelectionAllowsOpaqueQuotaOnly(t *testing.T) {
	unknownWithPlaceholder := quota.QuotaView{
		Status:    string(model.UsageUnknown),
		Available: false,
		ModelGroups: []quota.ModelGroup{{
			Windows: []quota.Window{{Kind: "unknown", Status: string(model.UsageUnknown)}},
		}},
		AvailReasons: quota.AvailReasons{UnknownQuota: true},
	}
	acc := ProviderAccount{
		ID: "opencode:deepseek", Provider: "opencode", Profile: "deepseek",
		Authenticated: true, Health: "healthy", Available: false,
		QuotaView: &unknownWithPlaceholder,
	}

	// Automatic allocation stays blocked.
	if elig := quota.EvaluateEligibility(accountEligibilityInput(acc, false)); elig.Eligible {
		t.Fatalf("automatic routing must reject opaque unknown quota, got eligible=%v reason=%s", elig.Eligible, elig.Reason)
	}
	// Explicit selection is allowed.
	if elig := quota.EvaluateEligibility(accountEligibilityInput(acc, true)); !elig.Eligible {
		t.Fatalf("explicit selection must allow opaque quota, got reason=%s message=%s", elig.Reason, elig.Message)
	}

	// Measurable evidence with real exhaustion stays rejected even explicit.
	exhausted := quota.QuotaView{
		Status:    string(model.UsageLive),
		Available: false,
		ModelGroups: []quota.ModelGroup{{
			Windows: []quota.Window{{Kind: "5h", Remaining: 0, Status: string(model.UsageLive)}},
		}},
		AvailReasons: quota.AvailReasons{ExhaustedWindows: []string{"5h"}},
	}
	acc.QuotaView = &exhausted
	if elig := quota.EvaluateEligibility(accountEligibilityInput(acc, true)); elig.Eligible {
		t.Fatalf("explicit selection must not bypass measured exhaustion, got %v/%s", elig.Eligible, elig.Reason)
	}

	// Unauthenticated stays rejected even explicit.
	acc.QuotaView = &unknownWithPlaceholder
	acc.Authenticated = false
	if elig := quota.EvaluateEligibility(accountEligibilityInput(acc, true)); elig.Eligible {
		t.Fatalf("explicit selection must not bypass auth, got %v/%s", elig.Eligible, elig.Reason)
	}
}
