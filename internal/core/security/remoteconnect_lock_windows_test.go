package security

import "testing"

func TestWindowsRemoteIdentityVaultPresenceLock(t *testing.T) {
	dir := t.TempDir()
	release, err := LockRemotePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if second, err := LockRemotePresence(dir); err == nil {
		second()
		t.Fatal("concurrent presence owner accepted")
	}
	release()
	next, err := LockRemotePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer next()
	release()
	if second, err := LockRemotePresence(dir); err == nil {
		second()
		t.Fatal("stale release unlocked a newer owner")
	}
}
