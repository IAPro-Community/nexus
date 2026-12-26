import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert, Switch } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { CapacityPreferences } from '../../types';
import { cacheCapacityNotificationCategories } from '../../notifications/notificationPrefs';
import { useNexHubStatus } from '../../notifications/nexHubRouting';
import { SettingsCard } from '../../shared/SettingsCard';

const categoryFields = [
  ['notify_action_required', 'settings.notificationActionRequired'],
  ['notify_auth_permission', 'settings.notificationAuthPermission'],
  ['notify_critical_failure', 'settings.notificationCriticalFailure'],
  ['notify_quota_exhausted', 'settings.notificationQuotaExhausted'],
  ['notify_quota_low', 'settings.notificationQuotaLow'],
  ['notify_completion_recovery', 'settings.notificationCompletionRecovery'],
  ['notify_runtime_connection', 'settings.notificationRuntimeConnection'],
] as const;

type CategoryField = (typeof categoryFields)[number][0];

export const NotificationCategorySettings: React.FC = () => {
  const { t } = useTranslation();
  const nexHubStatus = useNexHubStatus();
  const [preferences, setPreferences] = useState<CapacityPreferences | null>(null);
  const [error, setError] = useState('');
  const [savingField, setSavingField] = useState<CategoryField | null>(null);

  const refresh = useCallback(async () => {
    try {
      setError('');
      const loaded = await nexus.getCapacityPreferences();
      setPreferences(loaded);
      cacheCapacityNotificationCategories(loaded);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const update = async (field: CategoryField, checked: boolean) => {
    if (!preferences || savingField) return;
    setSavingField(field);
    setError('');
    try {
      const saved = await nexus.patchNotificationCategories({ [field]: checked });
      setPreferences(saved);
      cacheCapacityNotificationCategories(saved);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setSavingField(null);
    }
  };

  return (
    <div data-tour="notification-category-settings">
      <SettingsCard
        title={t('settings.notificationCategoriesTitle')}
        hint={t('settings.notificationCategoriesDescription')}
        busy={savingField !== null}
      >
        <div>
          <InlineAlert
            tone="info"
            title={t(
              nexHubStatus.active
                ? 'settings.notificationNexHubActiveTitle'
                : 'settings.notificationNexHubFallbackTitle',
            )}
          >
            {t(
              nexHubStatus.active
                ? 'settings.notificationNexHubActiveBody'
                : 'settings.notificationNexHubFallbackBody',
            )}
          </InlineAlert>
        </div>
        {error ? (
          <div>
            <InlineAlert tone="danger" title={t('settings.notificationCategoriesError')}>
              {error}
            </InlineAlert>
          </div>
        ) : null}
        {preferences
          ? categoryFields.map(([field, key]) => (
              <Switch
                key={field}
                checked={preferences[field]}
                onChange={(checked) => void update(field, checked)}
                label={t(key)}
              />
            ))
          : null}
      </SettingsCard>
    </div>
  );
};
