import { createRemoteOwnerClient, RemoteOwnerPanel } from '@iapro/sdk-react';
import { useTranslation } from 'react-i18next';
import { request } from '../../api';

const client = createRemoteOwnerClient(
  (path, init) => request<unknown>(path, init, true),
  'https://connect.nexus.iapro.club',
);

export function NexusPersistentOwnerPanel() {
  const { t } = useTranslation();
  return (
    <RemoteOwnerPanel
      client={client}
      scopes={[
        { value: 'viewer', label: t('settings.remote.role.viewer') },
        { value: 'controller', label: t('settings.remote.role.controller') },
      ]}
      labels={{
        title: t('settings.remote.persistent.title'),
        unavailable: t('settings.remote.persistent.unavailable'),
        refresh: t('settings.remote.refresh'),
        pair: t('settings.remote.connect'),
        scope: t('settings.remote.role.legend'),
        codeInput: t('settings.remote.persistent.codeInput'),
        deviceLabel: t('settings.remote.persistent.deviceLabel'),
        localOnly: t('settings.remote.persistent.localOnly'),
        qrLabel: t('settings.remote.scan'),
        offerExpired: t('settings.remote.persistent.expired'),
        error: t('settings.remote.persistent.error'),
        pendingDecision: t('settings.remote.persistent.pendingDecision'),
        devices: t('settings.remote.devices.title'),
        empty: t('settings.remote.devices.empty'),
        revoke: t('settings.remote.devices.revoke'),
        active: t('settings.remote.persistent.authorized'),
        pairing: t('settings.remote.connect'),
        compare: t('settings.remote.persistent.compare'),
        approve: t('settings.remote.persistent.approve'),
        reject: t('settings.remote.persistent.reject'),
        cancelPair: t('settings.remote.persistent.cancel'),
        role: t('settings.remote.role.legend'),
        unknownDevice: t('settings.remote.persistent.unknownDevice'),
      }}
    />
  );
}
