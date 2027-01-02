package nexus

import (
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestApplyNativeNotificationPreferencesFromStore(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "preferences.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	prefs := store.DefaultCapacityPreferences()
	prefs.NotifyActionRequired = false
	prefs.NotifyQuotaLow = true
	if err := st.PutCapacityPreferences(prefs); err != nil {
		t.Fatal(err)
	}
	if err := ApplyNativeNotificationPreferencesFromStore(st); err != nil {
		t.Fatal(err)
	}
	if notify.CategoryEnabled(notify.CategoryActionRequired) {
		t.Fatal("saved action-required opt-out must reach the HUD process policy")
	}
	if !notify.CategoryEnabled(notify.CategoryQuotaLow) {
		t.Fatal("saved quota-low opt-in must reach the HUD process policy")
	}
	ApplyNativeNotificationPreferences(store.DefaultCapacityPreferences())
}
