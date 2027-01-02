package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestDatabaseCheckTellsDamageFromANewInstallation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	file := filepath.Join(dir, "nexus.db")
	if got := checkDatabase(); got.Status != Warn {
		t.Fatalf("new installation = %+v", got)
	}
	s, err := store.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if got := checkDatabase(); got.Status != Pass {
		t.Fatalf("healthy database = %+v", got)
	}
	if err := os.WriteFile(file, []byte(strings.Repeat("damaged ", 500)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := checkDatabase(); got.Status != Fail || !strings.Contains(got.Remediation, "no automatic copy") {
		t.Fatalf("damaged database = %+v", got)
	}
	backup := file + ".before-v0101.bak"
	if err := os.WriteFile(backup, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := checkDatabase(); !strings.Contains(got.Remediation, backup) {
		t.Fatalf("damaged database with a copy = %+v", got)
	}
}
