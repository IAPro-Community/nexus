import React, { useCallback, useState } from 'react';
import { Copy, Globe, RefreshCw, Smartphone, Wifi, WifiOff } from 'lucide-react';
import QRCode from 'react-qr-code';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import { formatAccessCode, remoteAccessMode, tunnelOriginKind } from '../remoteAccessModel';
import styles from './RemoteTunnel.module.scss';
import { RemotePairedDevicesCard } from './RemotePairedDevicesCard';
import { RemoteRecoveryCard } from './RemoteRecoveryCard';
import { isLoopbackHostname } from '../../../app/remoteRecovery';
import type { TunnelConnection } from './useTunnelConnection';

type InviteRole = 'controller' | 'viewer' | 'manager';

/** Direct tunnel or private address, used when Nexus Connect is unavailable. */
export const RemoteTunnelAccess: React.FC<{ connection: TunnelConnection }> = ({ connection }) => {
  const { t } = useTranslation();
  const { status, active, starting, stopping, failure } = connection;
  const [loading, setLoading] = useState(false);
  const [inviteError, setError] = useState('');
  const [showQR, setShowQR] = useState(false);
  const [qrData, setQrData] = useState<{
    url: string;
    bootstrap_url: string;
    access_code: string;
    role: InviteRole;
    expires_in_seconds: number;
  } | null>(null);
  const [inviteRole, setInviteRole] = useState<InviteRole>('viewer');
  const [consentGiven, setConsentGiven] = useState(false);
  const busy = loading || stopping;
  const error =
    inviteError || (failure && (failure.detail || t(`settings.remote.errors.${failure.kind}`)));

  const generateInvite = useCallback(async () => {
    if (loading) return;
    // Full control requires an explicit consent acknowledgement; a read-only
    // invitation is the safe default.
    if (inviteRole === 'controller' && !consentGiven) {
      setError(t('settings.remote.errors.consentRequired'));
      return;
    }
    setLoading(true);
    setError('');
    try {
      setQrData(await nexus.createTunnelInvite(inviteRole));
      setShowQR(true);
    } catch (e) {
      setError(e instanceof Error ? e.message : t('settings.remote.errors.qr'));
    } finally {
      setLoading(false);
    }
  }, [t, loading, inviteRole, consentGiven]);

  const handleShowQR = () => {
    if (showQR) {
      setShowQR(false);
      setQrData(null);
      return;
    }
    void generateInvite();
  };

  const installed = status?.cloudflared_installed ?? true;
  // A published private origin (tailnet or private DNS) is a stable address
  // that needs no Cloudflare tunnel: the device pairs against it directly.
  const privateOrigin = status?.remote_origin?.trim() || '';
  const privateMode = remoteAccessMode(active, status?.remote_origin) === 'private';
  const pairable = active || privateMode;

  return (
    <>
      <Card className={`nx-settings-card ${styles.gridFullWidth}`} data-tour="remote-tunnel-card">
        <div className="nx-settings-card__title">
          <Globe size={17} />
          <div>
            <strong>{t('settings.remote.title')}</strong>
            <small>{t('settings.remote.description')}</small>
          </div>
        </div>

        <p className={`nx-muted-copy ${styles.mutedTextSmall}`}>{t('settings.remote.intro')}</p>
        <InlineAlert tone="info">{t('settings.remote.lanHttpsRequired')}</InlineAlert>

        {!installed && <InlineAlert tone="info">{t('settings.remote.downloadNotice')}</InlineAlert>}

        {error && <InlineAlert tone="danger">{error}</InlineAlert>}

        <div className={styles.tunnelControls}>
          {active ? (
            <>
              <div className={styles.tunnelStatus}>
                <Wifi size={15} className={styles.tunnelStatusIcon} />
                <span className={styles.tunnelStatusActive}>{t('settings.remote.active')}</span>
              </div>

              <div className={styles.tunnelUrl}>
                <code>{status?.url}</code>
              </div>

              <p className={styles.tunnelOriginHint}>
                {tunnelOriginKind(status?.stable_url) === 'stable' ? (
                  <>
                    <strong>{t('settings.remote.stableUrl')}</strong> —{' '}
                    {t('settings.remote.stableUrlHint')}
                  </>
                ) : (
                  <>
                    <strong>{t('settings.remote.ephemeralUrl')}</strong> —{' '}
                    {t('settings.remote.ephemeralUrlHint')}
                  </>
                )}
              </p>

              <div className={styles.tunnelActions}>
                <Button tone="brand" onClick={handleShowQR} disabled={busy}>
                  <Smartphone size={14} />
                  {showQR ? t('settings.remote.hideQR') : t('settings.remote.mobileQR')}
                </Button>

                <Button tone="danger" onClick={() => void connection.stop()} disabled={busy}>
                  <WifiOff size={14} />
                  {stopping ? t('settings.remote.stopping') : t('settings.remote.stop')}
                </Button>

                <Button
                  tone="ghost"
                  onClick={() => void connection.refresh()}
                  aria-label={t('settings.remote.refresh')}
                  disabled={busy}
                >
                  <RefreshCw size={14} />
                </Button>
              </div>
            </>
          ) : (
            <div className={styles.tunnelActions}>
              {privateMode && (
                <>
                  <div className={styles.tunnelUrl}>
                    <code>{privateOrigin}</code>
                  </div>

                  <p className={styles.tunnelOriginHint}>
                    <strong>{t('settings.remote.privateUrl')}</strong> —{' '}
                    {t('settings.remote.privateUrlHint')}
                  </p>
                </>
              )}

              {starting ? (
                <Button tone="danger" onClick={() => void connection.stop()} disabled={stopping}>
                  <WifiOff size={14} />
                  {stopping
                    ? t('settings.remote.stopping')
                    : t('settings.remote.sdk.presenceCancel')}
                </Button>
              ) : (
                <Button tone="brand" onClick={() => void connection.start()} disabled={busy}>
                  <Wifi size={14} />
                  {t('settings.remote.activate')}
                </Button>
              )}

              {privateMode && (
                <Button tone="brand" onClick={handleShowQR} disabled={busy}>
                  <Smartphone size={14} />
                  {showQR ? t('settings.remote.hideQR') : t('settings.remote.mobileQR')}
                </Button>
              )}

              <Button
                tone="ghost"
                onClick={() => void connection.refresh()}
                aria-label={t('settings.remote.refresh')}
                disabled={busy}
              >
                <RefreshCw size={14} />
              </Button>
            </div>
          )}
        </div>

        {pairable && (
          <fieldset className={styles.tunnelControls}>
            <legend className={styles.mutedTextSmall}>{t('settings.remote.role.legend')}</legend>
            <div className={styles.tunnelActions}>
              <label className={styles.mutedTextSmall}>
                <input
                  type="radio"
                  name="nexus-remote-role"
                  value="viewer"
                  checked={inviteRole === 'viewer'}
                  onChange={() => setInviteRole('viewer')}
                />{' '}
                {t('settings.remote.role.viewer')}
              </label>
              <label className={styles.mutedTextSmall}>
                <input
                  type="radio"
                  name="nexus-remote-role"
                  value="manager"
                  checked={inviteRole === 'manager'}
                  onChange={() => setInviteRole('manager')}
                />{' '}
                {t('settings.remote.role.manager')}
              </label>
              <label className={styles.mutedTextSmall}>
                <input
                  type="radio"
                  name="nexus-remote-role"
                  value="controller"
                  checked={inviteRole === 'controller'}
                  onChange={() => setInviteRole('controller')}
                />{' '}
                {t('settings.remote.role.controller')}
              </label>
            </div>
            {inviteRole === 'controller' && (
              <label className={styles.mutedTextSmall}>
                <input
                  type="checkbox"
                  checked={consentGiven}
                  onChange={(event) => setConsentGiven(event.target.checked)}
                />{' '}
                {t('settings.remote.role.consent')}
              </label>
            )}
          </fieldset>
        )}

        {status?.cloudflared_version && (
          <p className={`nx-muted-copy ${styles.mutedTextSmall}`}>
            {t('settings.remote.statusVersion', { version: status.cloudflared_version })}
          </p>
        )}
      </Card>

      {pairable && showQR && qrData && (
        <Card className={`nx-settings-card ${styles.gridFullWidth}`}>
          <div className="nx-settings-card__title">
            <Smartphone size={17} />
            <div>
              <strong>{t('settings.remote.connect')}</strong>
              <small>{t('settings.remote.scan')}</small>
            </div>
          </div>

          <div className={styles.qrContainer}>
            <div className={styles.qrCode}>
              {/* QR scanners need dark-on-light contrast regardless of the
                  app theme: light modules on a dark background fail on most
                  phone cameras. Force dark modules on opaque white. */}
              <QRCode
                value={qrData.bootstrap_url}
                size={200}
                level="M"
                fgColor="#1a1a1a"
                bgColor="#ffffff"
              />
            </div>

            <div className={styles.qrInfo}>
              <InlineAlert tone={qrData.role === 'viewer' ? 'info' : 'warning'}>
                {qrData.role === 'viewer'
                  ? t('settings.remote.viewerWarning')
                  : t('settings.remote.fullControlWarning')}
              </InlineAlert>
              <p className={styles.qrLabel}>{t('settings.remote.accessURL')}</p>
              <code className={styles.qrUrl}>{qrData.url}</code>

              {qrData.access_code && (
                <div className={styles.accessCodeBlock}>
                  <p className={styles.qrLabel}>{t('settings.remote.accessCode')}</p>
                  <div className={styles.accessCodeRow}>
                    <code className={styles.accessCodeValue}>
                      {formatAccessCode(qrData.access_code)}
                    </code>
                    <Button
                      tone="ghost"
                      onClick={() => {
                        void navigator.clipboard
                          .writeText(qrData.access_code)
                          .catch(() => setError(t('settings.remote.errors.copy')));
                      }}
                    >
                      <Copy size={14} />
                      {t('settings.remote.copyCode')}
                    </Button>
                  </div>
                  <p className={styles.mutedTextSmall}>{t('settings.remote.accessCodeHint')}</p>
                </div>
              )}

              <Button tone="ghost" onClick={() => void generateInvite()} disabled={busy}>
                <RefreshCw size={14} />
                {t('settings.remote.generateInvite')}
              </Button>
              <Button
                tone="brand"
                onClick={() => {
                  void navigator.clipboard
                    .writeText(qrData.bootstrap_url)
                    .catch(() => setError(t('settings.remote.errors.copy')));
                }}
              >
                <Copy size={14} />
                {t('settings.remote.copyInvite')}
              </Button>
              <p className={styles.mutedTextSmall}>
                {t('settings.remote.inviteExpiry', {
                  minutes: Math.round(qrData.expires_in_seconds / 60),
                })}
              </p>

              <p className={`nx-muted-copy ${styles.mutedTextSmall}`}>
                {t('settings.remote.tokenNotice')}
              </p>
            </div>
          </div>
        </Card>
      )}
      <RemotePairedDevicesCard />
      {typeof window !== 'undefined' && isLoopbackHostname(window.location.hostname) && (
        <RemoteRecoveryCard connection={connection} />
      )}

      <Card className={`nx-settings-card ${styles.gridFullWidth}`}>
        <div className="nx-settings-card__title">
          <Wifi size={17} />
          <div>
            <strong>{t('settings.remote.how')}</strong>
            <small>{t('settings.remote.limitations')}</small>
          </div>
        </div>

        <ul className={styles.tunnelInfoList}>
          {asArray<string>(t('settings.remote.facts', { returnObjects: true })).map((fact) => (
            <li key={fact}>{fact}</li>
          ))}
        </ul>
      </Card>
    </>
  );
};
