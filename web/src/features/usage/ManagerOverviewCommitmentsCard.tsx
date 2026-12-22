import { useTranslation } from 'react-i18next';
import { formatMonthlyCost, formatRenewalDate } from './managerReportModel';
import type { ManagerOverviewRenewal } from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewCommitmentsCard({
  monthly,
  renewals,
}: {
  monthly: { totals: Array<[string, number]>; unknown: number };
  renewals: ManagerOverviewRenewal[];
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
      {monthly.totals.length ? (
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
      {monthly.unknown ? (
        <small>
          {t('usage.managerUnknownCost')}: {monthly.unknown}
        </small>
      ) : null}
      <h3>{t('manager.overviewRenewalsTitle')}</h3>
      {renewals.length ? (
        <ul className={styles.renewals}>
          {renewals.map(({ account, date }, index) => (
            <li key={`${account.provider}:${account.name}:${date}:${index}`}>
              <div>
                <strong>{account.name}</strong>
                <small>{account.provider}</small>
              </div>
              <span>
                {formatRenewalDate(date, i18n.language)}
                {account.subscription
                  ? ` · ${formatMonthlyCost(account.subscription, i18n.language) ?? ''}`
                  : ''}
              </span>
            </li>
          ))}
        </ul>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoRenewals')}</p>
      )}
    </section>
  );
}
