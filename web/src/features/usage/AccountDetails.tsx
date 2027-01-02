import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { translateStatus } from '../../i18n';
import { formatLocaleTime } from '../../lib/localeDate';
import type { CapacityResourceStatus, ProviderAccount } from '../../types';
import { capacityProjection } from './capacityProjectionModel';
import { capabilityLabelKey, displayLabelKey, quotaReadAt, relativeAge } from './usageModel';
import styles from './AccountLimitRow.module.scss';

/** The evidence behind the row, for whoever wants to check it. */
export const AccountDetails: React.FC<{
  account: ProviderAccount;
  monitorState?: CapacityResourceStatus | null;
  now: number;
  acking: boolean;
  onAcknowledge: () => void;
}> = ({ account, monitorState, now, acking, onAcknowledge }) => {
  const { t, i18n } = useTranslation();
  const view = account.quota_view;
  const planKey = displayLabelKey(view?.plan);
  const age = relativeAge(quotaReadAt(view), now);
  const projection = capacityProjection(monitorState, now);
  const capabilities = Object.entries(account.capabilities || {})
    .filter(([, value]) => value && value !== 'false')
    .map(([key]) => t(capabilityLabelKey(key), { defaultValue: key }));
  const alert = monitorState && monitorState.state !== 'UNKNOWN' ? monitorState : null;
  const facts: Array<[string, React.ReactNode]> = [
    ['plan', planKey ? t(planKey) : view?.plan],
    ['email', view?.account],
    [
      'reading',
      age
        ? t(`usage.freshness.${age.unit}`, {
            status: translateStatus(view?.status || 'UNKNOWN'),
            count: age.count,
          })
        : '',
    ],
    [
      'allocation',
      account.eligibility
        ? t(`resources.eligibility.${account.eligibility.reason}`, {
            defaultValue: account.eligibility.message || account.eligibility.reason,
          })
        : '',
    ],
    ['origin', account.auth_source?.origin === 'host' ? t('usage.linkedFromHostHint') : ''],
    ['pool', account.quota_projection?.auxiliary_only ? t('usage.auxiliaryFallbackBadge') : ''],
    [
      'cooldown',
      account.cooldown_until ? formatLocaleTime(account.cooldown_until, i18n.language) : '',
    ],
    [
      'monitor',
      alert ? (
        <>
          {t(`attention.capacityState_${alert.state}`, { defaultValue: alert.state })}{' '}
          {alert.acked ? (
            `(${t('settings.capacityAcked')})`
          ) : alert.fingerprint ? (
            <Button size="sm" disabled={acking} onClick={onAcknowledge}>
              {t('settings.capacityAck')}
            </Button>
          ) : null}
        </>
      ) : (
        ''
      ),
    ],
    [
      'projection',
      projection?.percent !== undefined
        ? new Intl.NumberFormat(i18n.language, {
            style: 'percent',
            maximumFractionDigits: 1,
          }).format(projection.percent / 100)
        : '',
    ],
    ['diagnostic', account.quota_projection?.diagnostic_code],
    ['capabilities', capabilities.join(', ')],
  ];

  return (
    <details className={styles.details}>
      <summary>{t('usage.details.toggle')}</summary>
      <dl>
        {facts
          .filter(([, value]) => value)
          .map(([key, value]) => (
            <div key={key}>
              <dt>{t(`usage.details.${key}`)}</dt>
              <dd>{value}</dd>
            </div>
          ))}
      </dl>
    </details>
  );
};
