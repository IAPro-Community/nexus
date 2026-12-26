import { createRemoteOwnerClient, RemoteOwnerPanel } from '@iapro/sdk-react';
import { useTranslation } from 'react-i18next';
import { request } from '../../api';

const client = createRemoteOwnerClient(
  (path, init) => request<unknown>(path, init, true),
  'https://connect.nexus.iapro.club',
);

// Fixture only: Nexus renders its own screen over the SDK client. This checks
// that the packaged SDK still works through the authenticated Nexus transport.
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
        title: 'title',
        unavailable: 'unavailable',
        refresh: t('settings.remote.refresh'),
        pair: t('settings.remote.connect'),
        scope: t('settings.remote.role.legend'),
        codeInput: 'codeInput',
        deviceLabel: 'deviceLabel',
        localOnly: 'localOnly',
        qrLabel: t('settings.remote.scan'),
        offerExpired: 'expired',
        error: 'error',
        pendingDecision: 'pendingDecision',
        devices: t('settings.remote.devices.title'),
        empty: t('settings.remote.devices.empty'),
        revoke: t('settings.remote.devices.revoke'),
        active: 'authorized',
        pairing: t('settings.remote.connect'),
        compare: 'compare',
        approve: 'approve',
        reject: 'reject',
        cancelPair: 'cancel',
        role: t('settings.remote.role.legend'),
        unknownDevice: 'unknownDevice',
      }}
    />
  );
}
