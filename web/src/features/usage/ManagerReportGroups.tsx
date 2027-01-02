import { useTranslation } from 'react-i18next';
import type { ManagerReportAggregate } from './managerReportModel';
import { limitGroup } from './managerPaceModel';
import { useWindowKindLabel } from './useWindowKindLabel';
import styles from './ManagerReportGroups.module.scss';

export function ManagerReportGroups({
  groups,
  showCosts = true,
}: {
  groups: ManagerReportAggregate[];
  showCosts?: boolean;
}) {
  const { t, i18n } = useTranslation();
  const kindLabel = useWindowKindLabel();
  const currency = (minor: number, code: string) =>
    new Intl.NumberFormat(i18n.language, { style: 'currency', currency: code }).format(minor / 100);
  const percent = (value: number) =>
    new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 1 }).format(
      value / 100,
    );

  if (groups.length === 0) return null;
  return (
    <section className={styles.root} aria-label={t('usage.managerReportGroups')}>
      <h3>{t('usage.managerReportGroups')}</h3>
      {groups.map((group) => (
        <article className={styles.group} key={`${group.dimension}:${group.value}`}>
          <header className={styles.header}>
            <strong>{group.value || t('usage.managerReportUnassignedGroup')}</strong>
            <span>
              {t('usage.managerReportAccounts')}: {group.accounts}
            </span>
          </header>
          {showCosts ? (
            <>
              <dl className={styles.metrics}>
                {group.monthly_costs.map((cost) => (
                  <div key={cost.currency}>
                    <dt>
                      {t('usage.managerReportMonthlyTotal')} · {cost.currency}
                    </dt>
                    <dd>{currency(cost.monthly_cost_minor, cost.currency)}</dd>
                    <dt>{t('usage.managerAnnualEstimate')}</dt>
                    <dd>{currency(cost.monthly_cost_minor * 12, cost.currency)}</dd>
                  </div>
                ))}
                {group.unknown_costs > 0 ? (
                  <div>
                    <dt>{t('usage.managerUnknownCost')}</dt>
                    <dd>{group.unknown_costs}</dd>
                  </div>
                ) : null}
              </dl>
              <p className={styles.note}>
                {t('usage.managerReportMeasuredCost')}:{' '}
                {t(
                  group.measured_cost_status === 'reported'
                    ? 'usage.managerCostStatusReported'
                    : group.measured_cost_status === 'partial'
                      ? 'usage.managerCostStatusPartial'
                      : 'usage.managerReportProviderCostUnavailable',
                )}
              </p>
              {group.cost_evidence?.reported_observations ? (
                <p className={styles.note}>
                  {t('usage.managerReportMeasuredTotal')}:{' '}
                  {currency(
                    group.cost_evidence.provider_reported_microusd / 10_000,
                    group.cost_evidence.currency,
                  )}{' '}
                  ·{' '}
                  {t('usage.managerReportMeasuredObservations', {
                    count: group.cost_evidence.reported_observations,
                  })}
                </p>
              ) : null}
            </>
          ) : null}
          {group.windows.map((window) => (
            <section
              className={styles.window}
              key={`${window.provider ?? ''}:${window.group}:${window.kind}`}
            >
              <strong>
                {[
                  window.provider,
                  limitGroup(
                    window.group,
                    group.windows.filter((item) => item.provider === window.provider),
                  ),
                  kindLabel(window.kind),
                ]
                  .filter(Boolean)
                  .join(' · ')}
              </strong>
              <p>
                {t('usage.managerReportMean')}:{' '}
                {window.mean_peak === null || window.mean_peak === undefined
                  ? t('usage.managerReportCoverageInsufficient')
                  : percent(window.mean_peak)}{' '}
                · {t('usage.managerReportCycles')}: {window.cycles}
              </p>
              <p>
                {t('usage.managerReportCoveredCycles')}: {window.coverage?.covered_cycles ?? 0}
              </p>
              {window.coverage?.idle_signal ? (
                <p role="status">
                  {t('usage.managerReportIdleSignal', {
                    count: window.coverage.idle_signal_cycles ?? window.coverage.covered_cycles,
                    accounts: window.coverage.idle_signal_accounts ?? 1,
                  })}
                </p>
              ) : (
                <p>{t('usage.managerReportIdleInsufficient')}</p>
              )}
              <small>{t('usage.managerReportIdleHint')}</small>
            </section>
          ))}
        </article>
      ))}
    </section>
  );
}
