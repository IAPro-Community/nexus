import React from 'react';
import { MonitorDot, Smartphone } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import styles from './RemoteAccess.module.scss';

export type RouteState = 'off' | 'starting' | 'on' | 'failed';

interface RemoteRouteProps {
  state: RouteState;
  /** Words on the line itself; the drawing never carries the state alone. */
  label: string;
  /** Null on a paired phone, which cannot list the devices. */
  devices: number | null;
}

/** The path between this computer and the phones, drawn in its real state. */
export const RemoteRoute: React.FC<RemoteRouteProps> = ({ state, label, devices }) => {
  const { t } = useTranslation();
  return (
    <div className={styles.route} data-state={state}>
      <span className={styles.routeEnd}>
        <MonitorDot size={26} aria-hidden="true" />
        {devices === null
          ? t('settings.remote.sdk.computer')
          : t('settings.remote.sdk.thisComputer')}
      </span>
      <span className={styles.routeLink}>
        <strong role="status">{label}</strong>
        <span className={styles.routeLine} aria-hidden="true" />
      </span>
      <span className={styles.routeEnd}>
        <Smartphone size={26} aria-hidden="true" />
        {devices === null
          ? t('settings.remote.sdk.thisDevice')
          : t('settings.remote.sdk.deviceCount', { count: devices })}
      </span>
    </div>
  );
};
