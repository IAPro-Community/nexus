package security

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNamedTunnelTokenStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if HasNamedTunnelToken(dir) {
		t.Fatal("expected no token initially")
	}
	if err := SaveNamedTunnelToken(dir, "short"); err == nil {
		t.Fatal("expected short token to be rejected")
	}
	const sample = "eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ"
	if err := SaveNamedTunnelToken(dir, sample); err != nil {
		t.Fatalf("save: %v", err)
	}
	if !HasNamedTunnelToken(dir) {
		t.Fatal("expected token to exist")
	}
	got, err := LoadNamedTunnelToken(dir)
	if err != nil || got != sample {
		t.Fatalf("load got %q err=%v", got, err)
	}
	if runtime.GOOS != "windows" {
		p := filepath.Join(dir, namedTunnelTokenDir, namedTunnelTokenFile)
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("token file mode %o must be private", info.Mode().Perm())
		}
	}
	if err := DeleteNamedTunnelToken(dir); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if HasNamedTunnelToken(dir) {
		t.Fatal("expected token to be deleted")
	}
}
