package update

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceRollbackSwapsVersionsAndKeepsReceiptsInTheDataFolder(t *testing.T) {
	data, dir := t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	binary := filepath.Join(dir, "nexus")
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(binary, "new")
	svc := NewService(ServiceConfig{CurrentVer: "1.1.0", ExecPath: binary, Method: MethodStandalone})
	if _, err := svc.Rollback(); !errors.Is(err, ErrNoBackup) {
		t.Fatalf("rollback without a backup = %v", err)
	}
	write(binary+".bak", "old")
	for _, want := range []string{"old", "new"} {
		receipt, err := svc.Rollback()
		if err != nil || receipt.Status != StatusRolledBack {
			t.Fatalf("rollback = %+v, %v", receipt, err)
		}
		if got, _ := os.ReadFile(binary); string(got) != want {
			t.Fatalf("binary = %q, want %q", got, want)
		}
	}
	if receipts, _ := filepath.Glob(filepath.Join(data, "receipts", "update-*.json")); len(receipts) != 2 {
		t.Fatalf("receipts = %v", receipts)
	}
	managed := NewService(ServiceConfig{CurrentVer: "1.1.0", ExecPath: binary, Method: MethodDEB})
	if _, err := managed.Rollback(); err == nil || !strings.Contains(err.Error(), "package") {
		t.Fatalf("package-managed rollback = %v", err)
	}
}

// The clock of Windows is coarse enough to give two receipts the same time.
func TestReceiptsOfTheSameInstantAreBothKept(t *testing.T) {
	dir := t.TempDir()
	for _, content := range []string{"first", "second"} {
		if err := writeReceipt(dir, 1, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if receipts, _ := filepath.Glob(filepath.Join(dir, "update-*.json")); len(receipts) != 2 {
		t.Fatalf("receipts = %v", receipts)
	}
}
