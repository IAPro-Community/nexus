package nexus

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// The low-quota notice fires where the screens call an account close to its limit.
func TestLowQuotaNoticeUsesTheNearLimit(t *testing.T) {
	if got, want := DefaultLowQuotaThreshold*100, float64(quota.NearLimitPercent); got != want {
		t.Fatalf("notice at %v%%, screens at %v%%", got, want)
	}
}
