import { useTranslation } from 'react-i18next';
import { formatMonthlyCost, formatRenewalDate } from './managerReportModel';
import type { ManagerOverviewRenewal } from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewCommitmentsCard({
  monthly,
  renewals,
  totalRenewals,
  loading,
  unavailable,
  loadingLabel,
  unavailableLabel,
}: {
  monthly: { totals: Array<[string, number]>; unknown: number };
  renewals: ManagerOverviewRenewal[];
  totalRenewals: number;
  loading?: boolean;
  unavailable?: boolean;
  loadingLabel?: string;
  unavailableLabel?: string;
}) {
  const { t, i18n } = useTranslation();
  return (
    <section className={styles.card} aria-labelledby="manager-cost-title">
      <header>
        <div>
          <h2 id="manager-cost-title">{t('manager.overviewCommitmentsTitle')}</h2>
          <p>{t('manager.overviewCommitmentsHint')}</p>
        </div>
      </header>
      {loading ? (
        <p className={styles.empty}>{loadingLabel}</p>
      ) : unavailable ? (
        <p className={styles.empty}>{unavailableLabel}</p>
      ) : monthly.totals.length ? (
        <dl className={styles.costs}>
          {monthly.totals.map(([currency, minor]) => (
            <div key={currency}>
              <dt>{currency}</dt>
              <dd>
                {new Intl.NumberFormat(i18n.language, {
                  style: 'currency',
                  currency,
                }).format(minor / 100)}
              </dd>
            </div>
          ))}
        </dl>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoCommitments')}</p>
      )}
      {!loading && !unavailable && monthly.unknown ? (
        <small>
          {t('usage.managerUnknownCost')}: {monthly.unknown}
        </small>
      ) : null}
      <h3>{t('manager.overviewRenewalsTitle')}</h3>
      <p className={styles.renewalsHint}>{t('manager.overviewRenewalsHint')}</p>
      {loading || unavailable ? null : renewals.length ? (
        <ul className={styles.renewals}>
          {renewals.map(({ account, date, state }) => (
            <li key={`${account.provider}:${account.name}:${date}`}>
              <div>
                <strong>{account.name}</strong>
                <small>{account.provider}</small>
              </div>
              <div className={styles.renewalDetails}>
                <span>{formatRenewalDate(date, i18n.language)}</span>
                <small>{t(`usage.renewalState.${state}`)}</small>
                {account.subscription ? (
                  <small>{formatMonthlyCost(account.subscription, i18n.language) ?? ''}</small>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoRenewals')}</p>
      )}
      {!loading && !unavailable && totalRenewals > renewals.length ? (
        <small className={styles.renewalsMore}>
          {t('manager.overviewRenewalsMore', { remaining: totalRenewals - renewals.length })}
        </small>
      ) : null}
    </section>
  );
}
