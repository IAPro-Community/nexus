import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ThemeProvider } from '../design-system';
import { ConnectReturn } from '../shared/ConnectReturn';
import { isLoopbackHostname, shouldEscalateQuickTunnel } from './remoteRecovery';
import styles from './NexusUnauthorized.module.scss';

const RETRY_MS = 5_000;

/** The computer did not answer. Asks again by itself; remote hosts also offer Connect recovery. */
export const NexusUnreachable: React.FC<{ onRetry: () => void }> = ({ onRetry }) => {
  const { t } = useTranslation();
  const [attempts, setAttempts] = useState(0);
  const hostname = typeof window === 'undefined' ? '' : window.location.hostname;
  const remoteHost = Boolean(hostname) && !isLoopbackHostname(hostname);
  const escalateQuickTunnel = shouldEscalateQuickTunnel(hostname, attempts);

  const handleRetry = useCallback(() => {
    setAttempts((prev) => prev + 1);
    onRetry();
  }, [onRetry]);

  useEffect(() => {
    const whenVisible = () => {
      if (document.visibilityState === 'visible') handleRetry();
    };
    const timer = window.setInterval(whenVisible, RETRY_MS);
    window.addEventListener('online', handleRetry);
    document.addEventListener('visibilitychange', whenVisible);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener('online', handleRetry);
      document.removeEventListener('visibilitychange', whenVisible);
    };
  }, [handleRetry]);

  return (
    <ThemeProvider>
      <div className={styles.container}>
        <div className={styles.card} role="status">
          <span className="nx-brand-mark nx-brand-mark--hero">
            <img src="/nexus-icon.png" alt="Nexus" className="nx-brand-mark__img" />
          </span>
          <h2 className={styles.title}>{t('auth.unreachableTitle')}</h2>
          <p className={styles.hint}>{t('auth.unreachableHint')}</p>
          {escalateQuickTunnel && (
            <div className={styles.recoveryNotice} role="note">
              <strong>{t('auth.quickTunnelRotatedTitle')}</strong>
              <p>{t('auth.quickTunnelRotatedHint')}</p>
            </div>
          )}
          {attempts > 0 && (
            <p className={styles.attemptStatus}>{t('auth.retryingAttempt', { count: attempts })}</p>
          )}
          <div className={styles.actions}>
            {escalateQuickTunnel ? (
              <>
                <ConnectReturn
                  message={{ type: 'remoteconnect:reconnect' }}
                  className={`nx-button ${styles.actionLink}`}
                  tone="brand"
                >
                  {t('auth.reopenViaConnect')}
                </ConnectReturn>
                <button type="button" className="nx-button" onClick={handleRetry}>
                  {t('auth.retryConnection')}
                </button>
              </>
            ) : (
              <>
                <button type="button" className="nx-button" data-tone="brand" onClick={handleRetry}>
                  {t('auth.retryConnection')}
                </button>
                {remoteHost && (
                  <ConnectReturn
                    message={{ type: 'remoteconnect:reconnect' }}
                    className={`nx-button ${styles.actionLink}`}
                  >
                    {t('auth.reopenViaConnect')}
                  </ConnectReturn>
                )}
              </>
            )}
          </div>
        </div>
      </div>
    </ThemeProvider>
  );
};
