import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import type { PublicServiceStatus } from '../../types';
import styles from './PublicProviderStatus.module.scss';

/** A provider's public incidents, read and shown independently of quotas. */
export const PublicProviderStatus: React.FC = () => {
  const { t } = useTranslation();
  const [services, setServices] = useState<PublicServiceStatus[] | null>([]);

  useEffect(() => {
    let active = true;
    nexus.getPublicServiceStatus().then(
      (rows) => active && setServices(rows),
      () => active && setServices(null),
    );
    return () => {
      active = false;
    };
  }, []);

  if (services?.length === 0) return null;
  return (
    <SettingsCard title={t('settings.publicStatus')} hint={t('settings.publicStatusHint')}>
      {services ? (
        services.map((item) => (
          <SettingsRow key={item.provider} label={item.provider}>
            <span
              className={styles.state}
              data-incident={!item.stale && item.indicator !== 'none' ? 'true' : undefined}
            >
              {item.stale
                ? t('settings.publicStatusUnknown')
                : item.indicator === 'none'
                  ? t('settings.publicStatusHealthy')
                  : item.detail || item.indicator}
            </span>
          </SettingsRow>
        ))
      ) : (
        <p>{t('settings.publicStatusFetchFailed')}</p>
      )}
    </SettingsCard>
  );
};
