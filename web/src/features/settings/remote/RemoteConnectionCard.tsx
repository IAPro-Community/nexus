import React, { useEffect, useState } from 'react';
import { Globe } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Card, ConfirmDialog, InlineAlert } from '../../../design-system';
import { RemotePreferenceSwitch } from '../RemotePreferenceSwitch';
import { CopyButton } from './CopyButton';
import { RemoteRoute, type RouteState } from './RemoteRoute';
import { nowSeconds } from './useRemoteOwner';
import type { TunnelConnection } from './useTunnelConnection';
import styles from './RemoteAccess.module.scss';

interface RemoteConnectionCardProps {
  connection: TunnelConnection;
  origin: string;
  devices: number;
  /** False on a paired phone, which can use Nexus but not manage the access. */
  manageable: boolean;
}

/** Whole minutes since the server began preparing the address. */
const useMinutesSince = (since: number | undefined): number => {
  const [now, setNow] = useState(nowSeconds);
  useEffect(() => {
    if (!since) return undefined;
    setNow(nowSeconds());
    const timer = window.setInterval(() => setNow(nowSeconds()), 10000);
    return () => window.clearInterval(timer);
  }, [since]);
  return since ? Math.max(0, Math.floor((now - since) / 60)) : 0;
};

export const RemoteConnectionCard: React.FC<RemoteConnectionCardProps> = ({
  connection,
  origin,
  devices,
  manageable,
}) => {
  const { t } = useTranslation();
  const { status, active, starting, stopping, failure } = connection;
  const [confirmStop, setConfirmStop] = useState(false);
  const [preferenceError, setPreferenceError] = useState('');
  const minutes = useMinutesSince(starting ? status?.starting_since : undefined);

  const route: RouteState = active
    ? 'on'
    : starting
      ? 'starting'
      : failure && failure.kind !== 'stop'
        ? 'failed'
        : 'off';
  const label =
    route === 'starting' && minutes > 0
      ? t('settings.remote.sdk.state.startingFor', { minutes })
      : t(`settings.remote.sdk.state.${route}`);

  return (
    <Card className={`nx-settings-card ${styles.card}`} data-tour="remote-tunnel-card">
      <div className="nx-settings-card__title">
        <Globe size={17} aria-hidden="true" />
        <div>
          <strong>{t('settings.remote.sdk.title')}</strong>
          <small className={styles.wrap}>{t('settings.remote.sdk.description')}</small>
        </div>
      </div>

      <RemoteRoute state={route} label={label} devices={manageable ? devices : null} />

      {failure && (
        <InlineAlert tone="danger" title={t(`settings.remote.sdk.failure.${failure.kind}`)}>
          {t(`settings.remote.sdk.failure.${failure.kind}Hint`)}
          {failure.detail && (
            <details className={styles.details}>
              <summary>{t('settings.remote.sdk.failure.details')}</summary>
              <code>{failure.detail}</code>
            </details>
          )}
        </InlineAlert>
      )}

      <div className={styles.action}>
        <p>
          {manageable
            ? t(`settings.remote.sdk.explain.${route}`)
            : t('settings.remote.sdk.explain.remote')}
        </p>
        {manageable &&
          (active ? (
            <Button onClick={() => setConfirmStop(true)} disabled={stopping}>
              {stopping ? t('settings.remote.stopping') : t('settings.remote.sdk.presenceStop')}
            </Button>
          ) : starting ? (
            <Button onClick={() => void connection.stop()} disabled={stopping}>
              {stopping ? t('settings.remote.stopping') : t('settings.remote.sdk.presenceCancel')}
            </Button>
          ) : (
            <Button
              tone="brand"
              onClick={() => void connection.start()}
              disabled={!status || stopping}
            >
              {t('settings.remote.sdk.presenceStart')}
            </Button>
          ))}
      </div>

      {manageable && (
        <>
          <div className={styles.address}>
            <div>
              <strong>{t('settings.remote.sdk.originLabel')}</strong>
              <code>{origin.replace('https://', '')}</code>
              <small>{t('settings.remote.sdk.originHint')}</small>
            </div>
            <CopyButton value={origin} label={t('settings.remote.sdk.copyAddress')} />
          </div>
          {status && (
            <>
              <RemotePreferenceSwitch
                preference="auto_connect"
                checked={status.auto_connect === true}
                onSaved={connection.setPreference}
                onError={setPreferenceError}
              />
              <RemotePreferenceSwitch
                preference="keep_awake"
                checked={status.keep_awake === true}
                onSaved={connection.setPreference}
                onError={setPreferenceError}
              />
            </>
          )}
          {preferenceError && <InlineAlert tone="danger">{preferenceError}</InlineAlert>}
        </>
      )}

      <ConfirmDialog
        open={confirmStop}
        title={t('settings.remote.sdk.stopConfirm.title')}
        description={t('settings.remote.sdk.stopConfirm.description')}
        confirmLabel={t('settings.remote.sdk.presenceStop')}
        onCancel={() => setConfirmStop(false)}
        onConfirm={() => {
          setConfirmStop(false);
          void connection.stop();
        }}
      />
    </Card>
  );
};
