package nexus

import (
	"fmt"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// ApplyNativeNotificationPreferences keeps native delivery aligned with the
// singleton preferences persisted by the local Nexus installation.
func ApplyNativeNotificationPreferences(preferences store.CapacityPreferences) {
	notify.SetCategoryPolicy(notify.Policy{
		Categories: map[notify.Category]bool{
			notify.CategoryActionRequired:     preferences.NotifyActionRequired,
			notify.CategoryAuthPermission:     preferences.NotifyAuthPermission,
			notify.CategoryCriticalFailure:    preferences.NotifyCriticalFailure,
			notify.CategoryQuotaExhausted:     preferences.NotifyQuotaExhausted,
			notify.CategoryQuotaLow:           preferences.NotifyQuotaLow,
			notify.CategoryCompletionRecovery: preferences.NotifyCompletionRecovery,
			notify.CategoryRuntimeConnection:  preferences.NotifyRuntimeConnection,
		},
		QuietHoursEnabled:         preferences.QuietHoursEnabled,
		QuietHoursStartUTC:        preferences.QuietHoursStartUTC,
		QuietHoursEndUTC:          preferences.QuietHoursEndUTC,
		ExhaustedBypassQuietHours: preferences.ExhaustedBypassQuietHours,
	})
}

// ApplyNativeNotificationPreferencesFromStore refreshes the process-local
// policy from the shared durable preferences. The standalone HUD uses this
// when it attaches to a Core owned by another process.
func ApplyNativeNotificationPreferencesFromStore(st *store.Store) error {
	if st == nil {
		return fmt.Errorf("notification preference store is unavailable")
	}
	preferences, err := st.GetCapacityPreferences()
	if err != nil {
		return err
	}
	ApplyNativeNotificationPreferences(preferences)
	return nil
}
