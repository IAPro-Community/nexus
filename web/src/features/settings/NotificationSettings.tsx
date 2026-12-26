import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert, Switch } from '../../design-system';
import {
  loadNotificationPrefs,
  saveNotificationPrefs,
  type NotificationPrefs,
} from '../../notifications/notificationPrefs';
import { pushNotifications } from '../../notifications/PushNotificationManager';
import { SettingsCard } from '../../shared/SettingsCard';
import { NotificationCategorySettings } from './NotificationCategorySettings';

export const NotificationSettings: React.FC = () => {
  const { t } = useTranslation();
  const [prefs, setPrefs] = useState<NotificationPrefs>(loadNotificationPrefs);
  const [permission, setPermission] = useState(() =>
    pushNotifications.isSupported() ? pushNotifications.getPermission() : 'unsupported',
  );

  const update = (patch: Partial<NotificationPrefs>) => {
    // Categories are cached by their own section; start from what is stored now.
    const next = { ...loadNotificationPrefs(), ...patch };
    setPrefs(next);
    saveNotificationPrefs(next);
    window.dispatchEvent(new CustomEvent('nexus:notification-prefs'));
    if (patch.notificationsEnabled && permission !== 'unsupported') {
      void pushNotifications.requestPermission().then((answer) => {
        setPermission(answer);
        if (answer === 'granted') pushNotifications.confirmEnabled();
      });
    }
  };

  return (
    <>
      <SettingsCard title={t('settings.alerts')}>
        <Switch
          checked={prefs.notificationsEnabled}
          onChange={(notificationsEnabled) => update({ notificationsEnabled })}
          label={t('settings.notificationsToggle')}
          description={t('settings.notificationsToggleDescription')}
        />
        {prefs.notificationsEnabled && (permission === 'denied' || permission === 'unsupported') ? (
          <div>
            <InlineAlert tone="warning">
              {t(
                permission === 'denied'
                  ? 'settings.remote.push.blocked'
                  : 'settings.notificationsUnsupported',
              )}
            </InlineAlert>
          </div>
        ) : null}
        <Switch
          checked={prefs.soundEnabled}
          onChange={(soundEnabled) => update({ soundEnabled })}
          label={t('settings.soundToggle')}
          description={t('settings.soundToggleDescription')}
        />
      </SettingsCard>
      <NotificationCategorySettings />
    </>
  );
};
