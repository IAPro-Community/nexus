import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Switch } from '../../design-system';
import { nexus } from '../../nexus/api';

export type RemotePreference = 'auto_connect' | 'keep_awake';

const COPY = {
  auto_connect: ['settings.remote.sdk.autoConnect', 'settings.remote.sdk.autoConnectHint'],
  keep_awake: ['settings.remote.sdk.keepAwake', 'settings.remote.sdk.keepAwakeHint'],
} as const;

interface RemotePreferenceSwitchProps {
  preference: RemotePreference;
  checked: boolean;
  onSaved: (preference: RemotePreference, enabled: boolean) => void;
  onError: (message: string) => void;
}

/** One remote access preference, saved as soon as it is flipped. */
export const RemotePreferenceSwitch: React.FC<RemotePreferenceSwitchProps> = ({
  preference,
  checked,
  onSaved,
  onError,
}) => {
  const { t } = useTranslation();
  const [saving, setSaving] = useState(false);
  const [label, hint] = COPY[preference];

  const save = async (enabled: boolean) => {
    if (saving) return;
    setSaving(true);
    onError('');
    try {
      const saved = await nexus.setTunnelPreferences({ [preference]: enabled });
      onSaved(preference, saved[preference]);
    } catch (e) {
      onError(e instanceof Error ? e.message : t('settings.remote.sdk.preferenceError'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Switch
      checked={checked}
      onChange={(enabled) => void save(enabled)}
      label={t(label)}
      description={t(hint)}
    />
  );
};
