package agy

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestParseAgyQuotaOutputSkipsNaNAndInf(t *testing.T) {
	out := "Gemini\tFive Hour\tNaN%\t2h\nGemini\tWeekly\tInf%\t3d\nGemini\tFive Hour\t42%\t2h\n"
	windows, ok := parseAgyQuotaOutput(out)
	if !ok || len(windows) != 1 {
		t.Fatalf("got (%v, %v), want 1 valid window", windows, ok)
	}
	if windows[0].RemainingPercent == nil || math.IsNaN(*windows[0].RemainingPercent) || *windows[0].RemainingPercent != 42 {
		t.Fatalf("unexpected remaining percent: %+v", windows[0].RemainingPercent)
	}
}

func TestReadCachedQuotaFilesLegacyOmitsAbsentFieldsAndRejectsMismatch(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_DATA_DIR", dataDir)

	root, err := config.ProfileRoot("agy", "legacy-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	cacheFile := filepath.Join(root, "quota.json")
	payload := `{"account":"owner@example.com","five_hour":{"resets_in":"1h"},"weekly":{"percent_left":75}}`
	if err := os.WriteFile(cacheFile, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}

	home, err := config.ProfileHome("agy", "legacy-test")
	if err != nil {
		t.Fatal(err)
	}
	writeActive := func(email string) {
		t.Helper()
		dir := filepath.Join(home, ".gemini")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "google_accounts.json"), []byte(`{"active":"`+email+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	adapter := New()
	p := model.Profile{Provider: "agy", Name: "legacy-test"}
	writeActive("other@example.com")
	if _, ok := adapter.readCachedQuotaFiles(p); ok {
		t.Fatal("expected legacy cache with mismatched authEmail to be rejected")
	}

	writeActive("owner@example.com")
	snap, ok := adapter.readCachedQuotaFiles(p)
	if !ok || len(snap.Windows) != 2 {
		t.Fatalf("got (%+v, %v), want 2 legacy windows", snap, ok)
	}
	for _, w := range snap.Windows {
		if w.Kind == "5h" && w.RemainingPercent != nil {
			t.Fatalf("absent legacy five_hour percent must stay nil, got %v", *w.RemainingPercent)
		}
		if w.Kind == "weekly" && (w.RemainingPercent == nil || *w.RemainingPercent != 75) {
			t.Fatalf("expected weekly 75%%, got %+v", w.RemainingPercent)
		}
	}
}
