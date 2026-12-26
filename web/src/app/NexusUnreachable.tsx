import React, { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { ThemeProvider } from '../design-system';
import styles from './NexusUnauthorized.module.scss';

const RETRY_MS = 5_000;

/** The computer did not answer. Asks again by itself; nothing has to be paired. */
export const NexusUnreachable: React.FC<{ onRetry: () => void }> = ({ onRetry }) => {
  const { t } = useTranslation();

  useEffect(() => {
    const whenVisible = () => {
      if (document.visibilityState === 'visible') onRetry();
    };
    const timer = window.setInterval(whenVisible, RETRY_MS);
    window.addEventListener('online', onRetry);
    document.addEventListener('visibilitychange', whenVisible);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener('online', onRetry);
      document.removeEventListener('visibilitychange', whenVisible);
    };
  }, [onRetry]);

  return (
    <ThemeProvider>
      <div className={styles.container}>
        <div className={styles.card} role="status">
          <span className="nx-brand-mark nx-brand-mark--hero">
            <img src="/nexus-icon.png" alt="Nexus" className="nx-brand-mark__img" />
          </span>
          <h2 className={styles.title}>{t('auth.unreachableTitle')}</h2>
          <p className={styles.hint}>{t('auth.unreachableHint')}</p>
          <button type="button" className="nx-button" data-tone="brand" onClick={onRetry}>
            {t('auth.retryConnection')}
          </button>
        </div>
      </div>
    </ThemeProvider>
  );
};
