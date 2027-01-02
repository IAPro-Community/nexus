package profile

import (
	"strings"
	"testing"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestClassifySnapshotKeepsTheCauseOnAnOldReading(t *testing.T) {
	cases := map[string]sdkproviders.ProbeCode{
		"AUTH_REQUIRED":  sdkproviders.ProbeAuthExpired,
		"PROFILE_LOCKED": sdkproviders.ProbeProfileLocked,
		"RENEWAL_FAILED": sdkproviders.ProbeUnknownError,
		"NETWORK_ERROR":  sdkproviders.ProbeNetworkError,
		"TIMEOUT":        sdkproviders.ProbeTimeout,
	}
	for code, want := range cases {
		snap := model.UsageSnapshot{Status: model.UsageEstimated, DiagnosticCode: code, Error: "live usage refresh failed"}
		if got := classifySnapshotProbeCode(snap, nil); got != want {
			t.Errorf("%s: got %q want %q", code, got, want)
		}
	}
	if got := classifySnapshotProbeCode(model.UsageSnapshot{Status: model.UsageLive}, nil); got != sdkproviders.ProbeOK {
		t.Errorf("live reading classified as %q", got)
	}
}

func TestStaleUsageMessageCarriesTheCause(t *testing.T) {
	got := staleUsageMessage("login expired", time.Now().Add(-time.Hour))
	if !strings.Contains(got, "last known observation") || !strings.HasSuffix(got, ": login expired") {
		t.Fatalf("message=%q", got)
	}
}
