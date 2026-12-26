package app

import (
	"encoding/json"
	"strings"
	"testing"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/tui"
)

// `nexus usage --refresh --json` must report the live evidence it just probed.
// The snapshot is written to disk and read back as CACHED, so without the
// overlay a successful live refresh would look identical to a stale cache.
func TestFreshUsageOverlayKeepsLiveEvidence(t *testing.T) {
	outcomes := []sdkproviders.ProbeOutcome{
		{
			Code:     sdkproviders.ProbeOK,
			Snapshot: model.UsageSnapshot{ProviderID: "codex", ProfileID: "kiver", Status: model.UsageLive},
		},
		{
			Code:     sdkproviders.ProbeAuthExpired,
			Snapshot: model.UsageSnapshot{ProviderID: "claude", ProfileID: "claude", Status: model.UsageError, Error: "sessão expirada"},
		},
	}

	overlay := freshUsageOverlay(outcomes)
	if len(overlay) != 1 {
		t.Fatalf("only successful probes may overlay live evidence, got %d entries", len(overlay))
	}
	snap, ok := overlay[usageProfileKey("codex", "kiver")]
	if !ok {
		t.Fatal("successful probe is missing from the overlay")
	}
	if snap.Status != model.UsageLive {
		t.Fatalf("overlay downgraded live evidence to %s", snap.Status)
	}
	if _, ok := overlay[usageProfileKey("claude", "claude")]; ok {
		t.Fatal("failed probe must not shadow the cached snapshot")
	}
}

func TestFreshUsageOverlayFallsBackToAccountScope(t *testing.T) {
	outcomes := []sdkproviders.ProbeOutcome{{
		Code:    sdkproviders.ProbeOK,
		Account: sdkproviders.Account{Scope: model.AccountScope{ProviderID: "agy", ProfileID: "owner"}},
		Snapshot: model.UsageSnapshot{
			Status: model.UsageLive,
		},
	}}
	overlay := freshUsageOverlay(outcomes)
	if _, ok := overlay[usageProfileKey("agy", "owner")]; !ok {
		t.Fatalf("overlay must key by the account scope when the snapshot has no ids: %v", overlay)
	}
}

func TestFreshUsageOverlayEmptyForNoOutcomes(t *testing.T) {
	if overlay := freshUsageOverlay(nil); overlay != nil {
		t.Fatalf("want nil overlay without refresh outcomes, got %v", overlay)
	}
}

// An installed provider without any profile (e.g. OpenCode freshly installed)
// must stay visible in `nexus usage --json`: the Windows/Linux beta gates
// reject the run when an installed CLI is absent from the JSON surface.
func TestUnconfiguredUsageRowsKeepInstalledProviderVisible(t *testing.T) {
	rows := unconfiguredUsageRows([]tui.InstalledProviderInfo{{
		ID:        "opencode",
		Name:      "OpenCode",
		Version:   "1.2.3",
		Installed: true,
		Profiles:  0,
	}})
	if len(rows) != 1 {
		t.Fatalf("want 1 unconfigured row, got %d", len(rows))
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), "opencode") {
		t.Fatalf("payload hides the installed provider: %s", payload)
	}

	var decoded []map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	row := decoded[0]
	if row["provider_id"] != "opencode" {
		t.Fatalf("provider_id=%v", row["provider_id"])
	}
	if row["unconfigured"] != true {
		t.Fatalf("unconfigured=%v", row["unconfigured"])
	}
	if row["authenticated"] != false {
		t.Fatalf("authenticated=%v", row["authenticated"])
	}
	if row["status"] != "UNKNOWN" {
		t.Fatalf("status=%v", row["status"])
	}
	if row["windows"] == nil {
		t.Fatal("windows must serialize as an array, not null")
	}
	// The JSON payload is a machine contract: it must carry a stable token, not
	// the localized UI phrase ("sem perfil configurado" leaked here before).
	encoded := string(payload)
	for _, localized := range []string{"sem perfil configurado", "sem perfil", "configurado"} {
		if strings.Contains(encoded, localized) {
			t.Fatalf("machine payload leaked localized copy %q: %s", localized, encoded)
		}
	}
	if row["diagnostic_code"] != "PROFILE_NOT_CONFIGURED" {
		t.Fatalf("diagnostic_code=%v", row["diagnostic_code"])
	}
}

func TestUnconfiguredUsageRowsEmptyForNoCLIs(t *testing.T) {
	rows := unconfiguredUsageRows(nil)
	if len(rows) != 0 {
		t.Fatalf("want no rows, got %d", len(rows))
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != "[]" {
		t.Fatalf("empty rows must serialize as [], got %s", payload)
	}
}
