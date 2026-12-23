import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Switch } from '../../design-system';
import { nexus } from '../../nexus/api';

interface RemoteAutoConnectSwitchProps {
  checked: boolean;
  onSaved: (enabled: boolean) => void;
  onError: (message: string) => void;
}

/** Keeps this computer reachable through Connect whenever Nexus is running. */
export const RemoteAutoConnectSwitch: React.FC<RemoteAutoConnectSwitchProps> = ({
  checked,
  onSaved,
  onError,
}) => {
  const { t } = useTranslation();
  const [saving, setSaving] = useState(false);

  const save = async (enabled: boolean) => {
    if (saving) return;
    setSaving(true);
    onError('');
    try {
      const saved = await nexus.setTunnelPreferences({ auto_connect: enabled });
      onSaved(saved.auto_connect);
    } catch (e) {
      onError(e instanceof Error ? e.message : t('settings.remote.sdk.autoConnectError'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Switch
      checked={checked}
      onChange={(enabled) => void save(enabled)}
      label={t('settings.remote.sdk.autoConnect')}
      description={t('settings.remote.sdk.autoConnectHint')}
    />
  );
};
