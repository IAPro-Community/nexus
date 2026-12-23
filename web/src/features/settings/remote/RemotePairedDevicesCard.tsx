import React, { useCallback, useEffect, useState } from 'react';
import { Smartphone } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import type { RemoteDevice } from '../../../nexus/api';
import styles from '../SettingsSurface.module.scss';

const formatDeviceSeen = (value: string, language: string): string => {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  return new Intl.DateTimeFormat(language, { dateStyle: 'short', timeStyle: 'short' }).format(date);
};

/** Devices paired directly through the tunnel, without Nexus Connect. */
export const RemotePairedDevicesCard: React.FC = () => {
  const { t, i18n } = useTranslation();
  const [error, setError] = useState('');
  const [devices, setDevices] = useState<RemoteDevice[]>([]);
  const [devicesManagedHere, setDevicesManagedHere] = useState(true);
  const [revokingDeviceId, setRevokingDeviceId] = useState('');

  const loadDevices = useCallback(async () => {
    try {
      const data = await nexus.listRemoteDevices();
      setDevices(asArray<RemoteDevice>(data?.devices));
      setDevicesManagedHere(true);
    } catch {
      // A paired device cannot manage devices; the server answers 403.
      setDevices([]);
      setDevicesManagedHere(false);
    }
  }, []);

  const handleRevokeDevice = useCallback(
    async (deviceId: string) => {
      if (!deviceId || revokingDeviceId) return;
      setRevokingDeviceId(deviceId);
      setError('');
      try {
        await nexus.revokeRemoteDevice(deviceId);
        setDevices((prev) => prev.filter((device) => device.device_id !== deviceId));
      } catch (e) {
        setError(e instanceof Error ? e.message : t('settings.remote.devices.revokeError'));
      } finally {
        setRevokingDeviceId('');
      }
    },
    [revokingDeviceId, t],
  );

  useEffect(() => {
    void loadDevices();
  }, [loadDevices]);

  return (
    <Card className={`nx-settings-card ${styles.gridFullWidth}`} data-tour="remote-devices-card">
      <div className="nx-settings-card__title">
        <Smartphone size={17} />
        <div>
          <strong>{t('settings.remote.devices.title')}</strong>
          <small>{t('settings.remote.devices.subtitle')}</small>
        </div>
      </div>

      {error && <InlineAlert tone="danger">{error}</InlineAlert>}
      {!devicesManagedHere ? (
        <InlineAlert tone="info">{t('settings.remote.devices.hostOnly')}</InlineAlert>
      ) : devices.length === 0 ? (
        <p className={`nx-muted-copy ${styles.mutedTextSmall}`}>
          {t('settings.remote.devices.empty')}
        </p>
      ) : (
        <ul className={styles.tunnelInfoList}>
          {devices.map((device) => (
            <li key={device.device_id} className={styles.accessCodeRow}>
              <span>
                <strong>{device.label}</strong>
                {device.last_seen_at && (
                  <small className={styles.mutedTextSmall}>
                    {' · '}
                    {t('settings.remote.devices.lastSeen', {
                      when: formatDeviceSeen(device.last_seen_at, i18n.language),
                    })}
                  </small>
                )}
              </span>
              <Button
                tone="danger"
                onClick={() => void handleRevokeDevice(device.device_id)}
                disabled={revokingDeviceId === device.device_id}
              >
                {revokingDeviceId === device.device_id
                  ? t('settings.remote.devices.revoking')
                  : t('settings.remote.devices.revoke')}
              </Button>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
};
