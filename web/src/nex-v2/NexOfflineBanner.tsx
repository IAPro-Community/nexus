import React from 'react';
import { useTranslation } from 'react-i18next';
import styles from './NexPresenceApp.module.scss';

export const NexOfflineBanner: React.FC<{ onRetry: () => void }> = ({ onRetry }) => {
  const { t } = useTranslation();
  return (
    <section className={styles.offlineBanner} role="alert" data-nex-offline-banner>
      <strong>{t('nexV2.offlineBannerTitle')}</strong>
      <p className={styles.offlineBody}>{t('nexV2.offlineBannerBody')}</p>
      <div className={styles.offlineActions}>
        <button
          type="button"
          className={styles.offlineRetryBtn}
          data-nex-offline-retry
          onClick={onRetry}
        >
          {t('nexV2.offlineRetryBtn')}
        </button>
      </div>
    </section>
  );
};
