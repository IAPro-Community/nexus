import React, { useCallback, useEffect, useId, useState } from 'react';
import { Lock, Server, ShieldCheck } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Card, ConfirmDialog, InlineAlert, Input } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import type { SystemServiceStatus } from '../../../types';
import { CopyButton } from './CopyButton';
import type { TunnelConnection } from './useTunnelConnection';
import styles from './RemoteRecoveryCard.module.scss';

interface RemoteRecoveryCardProps {
  connection: TunnelConnection;
}

export const RemoteRecoveryCard: React.FC<RemoteRecoveryCardProps> = ({ connection }) => {
  const { t } = useTranslation();
  const hostInputId = useId();
  const tokenInputId = useId();
  const status = connection.status;

  const [serviceStatus, setServiceStatus] = useState<SystemServiceStatus | null>(null);
  const [serviceError, setServiceError] = useState('');
  const [hostname, setHostname] = useState(status?.named_hostname || '');
  const [token, setToken] = useState('');
  const [saving, setSaving] = useState(false);
  const [removing, setRemoving] = useState(false);
  const [confirmRemove, setConfirmRemove] = useState(false);
  const [feedback, setFeedback] = useState<{ tone: 'success' | 'danger'; text: string } | null>(
    null,
  );

  useEffect(() => {
    if (status?.named_hostname) {
      setHostname((current) => current || status.named_hostname || '');
    }
  }, [status?.named_hostname]);

  const loadServiceStatus = useCallback(async () => {
    try {
      setServiceError('');
      const res = await nexus.getSystemServiceStatus();
      setServiceStatus(res);
    } catch (err) {
      setServiceError(
        err instanceof Error ? err.message : t('settings.remote.recovery.serviceErr'),
      );
    }
  }, [t]);

  useEffect(() => {
    void loadServiceStatus();
  }, [loadServiceStatus]);

  const namedConfigured = status?.named_tunnel_configured === true;
  const namedSource = status?.named_tunnel_source || '';
  const managedByEnv = namedSource === 'env';

  const handleSave = async (event: React.FormEvent) => {
    event.preventDefault();
    const trimmedHost = hostname.trim();
    const trimmedToken = token.trim();
    if (!trimmedHost) {
      setFeedback({ tone: 'danger', text: t('settings.remote.recovery.hostnameRequired') });
      return;
    }
    if (!trimmedToken && !namedConfigured) {
      setFeedback({ tone: 'danger', text: t('settings.remote.recovery.tokenRequired') });
      return;
    }
    setSaving(true);
    setFeedback(null);
    try {
      const saved = await nexus.saveNamedTunnelConfig({
        hostname: trimmedHost,
        ...(trimmedToken ? { token: trimmedToken } : {}),
      });
      setHostname(saved.named_hostname);
      setToken('');
      setFeedback({ tone: 'success', text: t('settings.remote.recovery.saved') });
      await connection.refresh();
    } catch (err) {
      setFeedback({
        tone: 'danger',
        text: err instanceof Error ? err.message : t('settings.remote.recovery.saveErr'),
      });
    } finally {
      setSaving(false);
    }
  };

  const handleRemove = async () => {
    setConfirmRemove(false);
    setRemoving(true);
    setFeedback(null);
    try {
      await nexus.deleteNamedTunnelConfig();
      setHostname('');
      setToken('');
      setFeedback({ tone: 'success', text: t('settings.remote.recovery.removed') });
      await connection.refresh();
    } catch (err) {
      setFeedback({
        tone: 'danger',
        text: err instanceof Error ? err.message : t('settings.remote.recovery.removeErr'),
      });
    } finally {
      setRemoving(false);
    }
  };

  const warnings = asArray<string>(serviceStatus?.warnings);
  const installCmd = serviceStatus?.install_command || 'nexus service install --enable-remote';

  return (
    <Card className={`nx-settings-card ${styles.card}`} data-tour="remote-recovery-card">
      <div className="nx-settings-card__title">
        <ShieldCheck size={17} aria-hidden="true" />
        <div>
          <strong>{t('settings.remote.recovery.title')}</strong>
          <small className={styles.wrap}>{t('settings.remote.recovery.description')}</small>
        </div>
      </div>

      <section className={styles.section} aria-label={t('settings.remote.recovery.serviceTitle')}>
        <div className={styles.sectionHeader}>
          <h3>
            <Server size={15} aria-hidden="true" />
            {t('settings.remote.recovery.serviceTitle')}
          </h3>
          {serviceStatus && (
            <div className={styles.badges}>
              <Badge tone={serviceStatus.installed ? 'success' : 'default'}>
                {serviceStatus.installed
                  ? t('settings.remote.recovery.serviceInstalled')
                  : t('settings.remote.recovery.serviceNotInstalled')}
              </Badge>
              <Badge tone={serviceStatus.running ? 'success' : 'warning'}>
                {serviceStatus.running
                  ? t('settings.remote.recovery.serviceRunning')
                  : t('settings.remote.recovery.serviceStopped')}
              </Badge>
              {typeof serviceStatus.linger_enabled === 'boolean' && (
                <Badge tone={serviceStatus.linger_enabled ? 'success' : 'warning'}>
                  {serviceStatus.linger_enabled
                    ? t('settings.remote.recovery.lingerOn')
                    : t('settings.remote.recovery.lingerOff')}
                </Badge>
              )}
              <Badge tone={serviceStatus.headless_vault_sealed ? 'success' : 'default'}>
                {serviceStatus.headless_vault_sealed
                  ? t('settings.remote.recovery.vaultSealed')
                  : t('settings.remote.recovery.vaultKeyringOnly')}
              </Badge>
            </div>
          )}
        </div>

        <p className={styles.description}>{t('settings.remote.recovery.serviceHint')}</p>

        {serviceError && <InlineAlert tone="danger">{serviceError}</InlineAlert>}

        {warnings.length > 0 && (
          <div className={styles.warnings}>
            {warnings.map((warning) => (
              <InlineAlert key={warning} tone="warning">
                {warning}
              </InlineAlert>
            ))}
          </div>
        )}

        <div className={styles.commandRow}>
          <code>{installCmd}</code>
          <CopyButton value={installCmd} label={t('settings.remote.recovery.copyCommand')} />
        </div>
        <div className={styles.commandRow}>
          <code>nexus tunnel seal-headless</code>
          <CopyButton
            value="nexus tunnel seal-headless"
            label={t('settings.remote.recovery.copySealCommand')}
          />
        </div>
      </section>

      <section className={styles.section} aria-label={t('settings.remote.recovery.namedTitle')}>
        <div className={styles.sectionHeader}>
          <h3>
            <Lock size={15} aria-hidden="true" />
            {t('settings.remote.recovery.namedTitle')}
          </h3>
          <Badge tone={namedConfigured ? 'success' : 'default'}>
            {namedSource === 'env'
              ? t('settings.remote.recovery.namedSourceEnv')
              : namedSource === 'saved'
                ? t('settings.remote.recovery.namedSourceSaved')
                : t('settings.remote.recovery.namedSourceQuick')}
          </Badge>
        </div>

        <p className={styles.description}>{t('settings.remote.recovery.namedHint')}</p>

        {managedByEnv && (
          <InlineAlert tone="info">{t('settings.remote.recovery.namedEnvOverride')}</InlineAlert>
        )}

        {feedback && (
          <InlineAlert tone={feedback.tone === 'success' ? 'success' : 'danger'}>
            {feedback.text}
          </InlineAlert>
        )}

        <form className={styles.form} onSubmit={(e) => void handleSave(e)}>
          <div className={styles.fields}>
            <div className={styles.field}>
              <label htmlFor={hostInputId}>{t('settings.remote.recovery.hostnameLabel')}</label>
              <Input
                id={hostInputId}
                value={hostname}
                onChange={setHostname}
                placeholder="nexus.example.com"
                disabled={saving || removing || managedByEnv}
                mono
              />
              <small>{t('settings.remote.recovery.hostnameHint')}</small>
            </div>
            <div className={styles.field}>
              <label htmlFor={tokenInputId}>{t('settings.remote.recovery.tokenLabel')}</label>
              <Input
                id={tokenInputId}
                type="password"
                value={token}
                onChange={setToken}
                placeholder={
                  namedConfigured
                    ? t('settings.remote.recovery.tokenKeepPlaceholder')
                    : t('settings.remote.recovery.tokenPlaceholder')
                }
                disabled={saving || removing || managedByEnv}
                autoComplete="off"
                mono
              />
              <small>{t('settings.remote.recovery.tokenHint')}</small>
            </div>
          </div>

          <div className={styles.actions}>
            <Button type="submit" tone="brand" disabled={saving || removing || managedByEnv}>
              {saving ? t('settings.remote.recovery.saving') : t('settings.remote.recovery.save')}
            </Button>
            {namedSource === 'saved' && (
              <Button
                tone="danger"
                onClick={() => setConfirmRemove(true)}
                disabled={saving || removing}
              >
                {removing
                  ? t('settings.remote.recovery.removing')
                  : t('settings.remote.recovery.remove')}
              </Button>
            )}
          </div>
        </form>
      </section>

      <ConfirmDialog
        open={confirmRemove}
        title={t('settings.remote.recovery.removeConfirmTitle')}
        description={t('settings.remote.recovery.removeConfirmBody')}
        confirmLabel={t('settings.remote.recovery.remove')}
        onCancel={() => setConfirmRemove(false)}
        onConfirm={() => void handleRemove()}
      />
    </Card>
  );
};
