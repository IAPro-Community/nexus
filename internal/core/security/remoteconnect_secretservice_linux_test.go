//go:build linux

package security

import (
	"context"
	"testing"
)

func cleanupRemoteIdentityTestItem(t *testing.T, account string) {
	t.Helper()
	cleanupCtx, cancel := context.WithTimeout(context.Background(), secretPromptTimeout)
	defer cancel()
	opened, err := openNativeIdentityKeyring(remoteIdentityKeyringService)
	if err != nil {
		t.Errorf("open secret service for cleanup: %v", err)
		return
	}
	defer func() {
		if err := opened.Close(); err != nil {
			t.Errorf("close secret service after cleanup: %v", err)
		}
	}()
	store, ok := opened.(*secretServiceKeyring)
	if !ok {
		t.Errorf("unexpected secret service type %T", opened)
		return
	}
	items, err := store.search(cleanupCtx, map[string]string{
		"service": remoteIdentityKeyringService,
		"account": account,
	})
	if err != nil {
		t.Errorf("search secret service test item: %v", err)
		return
	}
	for _, item := range items {
		if call := store.conn.Object(secretServiceName, item).CallWithContext(cleanupCtx, secretItemIface+".Delete", 0); call.Err != nil {
			t.Errorf("delete secret service test item: %v", call.Err)
		}
	}
}
