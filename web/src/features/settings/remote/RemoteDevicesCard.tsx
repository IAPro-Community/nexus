import React, { useState } from 'react';
import { Plus, Smartphone } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Card, ConfirmDialog, InlineAlert } from '../../../design-system';
import type { OwnerDevice } from '../../../../vendor/sdk-react/remote-owner-client.mjs';
import { RemotePairingDialog } from './RemotePairingDialog';
import type { RemoteOwner } from './useRemoteOwner';
import styles from './RemoteAccess.module.scss';

interface RemoteDevicesCardProps {
  owner: RemoteOwner;
  origin: string;
  connected: boolean;
}

export const RemoteDevicesCard: React.FC<RemoteDevicesCardProps> = ({
  owner,
  origin,
  connected,
}) => {
  const { t, i18n } = useTranslation();
  const [pairing, setPairing] = useState(false);
  const [removing, setRemoving] = useState<OwnerDevice | null>(null);
  const devices = owner.state?.devices ?? [];
  const waiting = (owner.state?.pending.length ?? 0) > 0;
  const pairable = connected && owner.state?.pairable === true;
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium' });

  const open = () => {
    owner.clearFailure();
    setPairing(true);
  };

  return (
    <Card className={`nx-settings-card ${styles.card}`} data-tour="remote-devices-card">
      <div className={`nx-settings-card__title ${styles.titleRow}`}>
        <Smartphone size={17} aria-hidden="true" />
        <div>
          <strong>{t('settings.remote.sdk.devices.title')}</strong>
          <small className={styles.wrap}>{t('settings.remote.sdk.devices.subtitle')}</small>
        </div>
        {devices.length > 0 && (
          <Button size="sm" onClick={open} disabled={!pairable}>
            <Plus size={14} aria-hidden="true" />
            {t('settings.remote.sdk.devices.add')}
          </Button>
        )}
      </div>

      {owner.unavailable && (
        <InlineAlert tone="danger">{t('settings.remote.sdk.devices.unavailable')}</InlineAlert>
      )}
      {owner.failed && !pairing && (
        <InlineAlert tone="danger">{t('settings.remote.sdk.devices.failed')}</InlineAlert>
      )}
      {waiting && !pairing && (
        <div className={styles.request}>
          <strong>{t('settings.remote.sdk.devices.request')}</strong>
          <Button tone="brand" size="sm" onClick={open}>
            {t('settings.remote.sdk.devices.review')}
          </Button>
        </div>
      )}

      {devices.length > 0 ? (
        <ul className={styles.devices}>
          {devices.map((device) => (
            <li key={device.id}>
              <Smartphone size={18} aria-hidden="true" />
              <div>
                <strong>{device.label}</strong>
                <small>
                  {t('settings.remote.sdk.devices.since', {
                    date: date.format(new Date(device.created_at * 1000)),
                  })}
                </small>
              </div>
              <Badge tone={device.scope === 'controller' ? 'warning' : 'default'}>
                {t(`settings.remote.sdk.scope.${device.scope}.short`, {
                  defaultValue: device.scope,
                })}
              </Badge>
              <Button
                size="sm"
                onClick={() => setRemoving(device)}
                disabled={owner.busy}
                aria-label={t('settings.remote.sdk.devices.removeNamed', { name: device.label })}
              >
                {t('settings.remote.sdk.devices.remove')}
              </Button>
            </li>
          ))}
        </ul>
      ) : (
        owner.state && (
          <div className={styles.empty}>
            <p>
              {pairable
                ? t('settings.remote.sdk.devices.empty')
                : t('settings.remote.sdk.devices.emptyOffline')}
            </p>
            <Button tone={pairable ? 'brand' : 'default'} onClick={open} disabled={!pairable}>
              <Plus size={14} aria-hidden="true" />
              {t('settings.remote.sdk.devices.add')}
            </Button>
          </div>
        )
      )}

      {pairing && (
        <RemotePairingDialog owner={owner} origin={origin} onClose={() => setPairing(false)} />
      )}
      <ConfirmDialog
        open={removing !== null}
        title={t('settings.remote.sdk.devices.removeTitle', { name: removing?.label ?? '' })}
        description={t('settings.remote.sdk.devices.removeDescription')}
        confirmLabel={t('settings.remote.sdk.devices.remove')}
        onCancel={() => setRemoving(null)}
        onConfirm={() => {
          if (removing) void owner.revoke(removing.id);
          setRemoving(null);
        }}
      />
    </Card>
  );
};
