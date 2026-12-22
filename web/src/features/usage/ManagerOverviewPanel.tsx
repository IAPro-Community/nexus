import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { ManagerAssignment, ManagerWindowMetric, ProviderAccount } from '../../types';
import { isRateLimitedStatus } from './usageModel';
import { managerMetric, managerRows } from './managerAccountsModel';
import {
  monthlyCostTotals,
  renewalState,
  type ManagerReport,
  type ManagerReportAccount,
} from './managerReportModel';
import { ManagerOverviewAttentionCard } from './ManagerOverviewAttentionCard';
import { ManagerOverviewCommitmentsCard } from './ManagerOverviewCommitmentsCard';
import { ManagerOverviewForecastCard } from './ManagerOverviewForecastCard';
import { ManagerOverviewUsageCard } from './ManagerOverviewUsageCard';
import type {
  ManagerOverviewAttentionItem,
  ManagerOverviewForecastItem,
  ManagerOverviewObservedItem,
} from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

interface Props {
  accounts: ProviderAccount[];
  now: number;
  onOpenAccounts: () => void;
}

const reportAccounts = (report: ManagerReport | undefined): ManagerReportAccount[] =>
  report
    ? [
        ...asArray<ManagerReportAccount>(report.accounts),
        ...asArray<ManagerReportAccount>(report.manual_accounts),
      ]
    : [];

/** Executive entry point for the standalone Manager surface. */
export function ManagerOverviewPanel({ accounts, now, onOpenAccounts }: Props) {
  const { t, i18n } = useTranslation();
  const [report, setReport] = useState<ManagerReport>();
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [metrics, setMetrics] = useState<ManagerWindowMetric[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);

  const reload = useCallback(async () => {
    setBusy(true);
    const results = await Promise.allSettled([
      nexus.getManagerReport(30),
      nexus.listManagerAssignments(),
      nexus.listManagerMetrics(),
    ]);
    const failed = results.some((result) => result.status === 'rejected');
    if (results[0].status === 'fulfilled') setReport(results[0].value);
    if (results[1].status === 'fulfilled') setAssignments(asArray(results[1].value));
    if (results[2].status === 'fulfilled') setMetrics(asArray(results[2].value));
    setError(failed);
    setBusy(false);
  }, []);

  useEffect(() => {
    void reload();
    const timer = window.setInterval(() => void reload(), 60_000);
    return () => window.clearInterval(timer);
  }, [reload]);

  const rows = useMemo(
    () => managerRows(asArray(accounts), assignments, now),
    [accounts, assignments, now],
  );
  const forecasts = useMemo<ManagerOverviewForecastItem[]>(() => {
    const result: ManagerOverviewForecastItem[] = [];
    for (const { account, assignment, windows } of rows) {
      for (const window of windows) {
        const metric = managerMetric(
          metrics,
          account,
          window.group,
          window.kind,
          window.reset,
          now,
          assignment?.assigned_at,
        );
        const projected = metric?.forecast?.projected_used_at_reset;
        if (metric && projected != null && Number.isFinite(projected)) {
          result.push({ account, window, metric, projected });
        }
      }
    }
    return result.sort((a, b) => b.projected - a.projected);
  }, [metrics, now, rows]);

  const attention = useMemo<ManagerOverviewAttentionItem[]>(() => {
    const items: ManagerOverviewAttentionItem[] = [];
    for (const { account, assignment, windows } of rows) {
      const matched = windows.map((window) => ({
        window,
        metric: managerMetric(
          metrics,
          account,
          window.group,
          window.kind,
          window.reset,
          now,
          assignment?.assigned_at,
        ),
      }));
      const forecast = matched
        .map(({ metric }) => metric?.forecast?.projected_used_at_reset)
        .filter((value): value is number => value !== undefined && Number.isFinite(value));
      if (
        account.rate_limited ||
        isRateLimitedStatus(account.quota_view?.status) ||
        windows.some((window) => window.limited)
      ) {
        items.push({ account, reason: 'limited' });
        continue;
      }
      const target = assignment?.target_percent ?? 90;
      const reachedTarget = matched.some(
        ({ window }) => window.remaining !== null && 100 - window.remaining >= target,
      );
      if (reachedTarget) {
        items.push({
          account,
          reason: 'target',
          forecast: forecast.length ? Math.max(...forecast) : undefined,
        });
        continue;
      }
      const projected = forecast.length ? Math.max(...forecast) : undefined;
      if (projected !== undefined && projected >= 100) {
        items.push({ account, reason: 'forecast', forecast: projected });
      }
    }
    return items;
  }, [metrics, now, rows]);

  const noQuotaCount = rows.filter(
    ({ windows }) => !windows.some((window) => window.unlimited || window.remaining !== null),
  ).length;
  const connectedCount = rows.filter(({ account }) => account.authenticated).length;
  const financeRows = reportAccounts(report);
  const monthly = monthlyCostTotals(financeRows);
  const renewals = financeRows
    .flatMap((account) => {
      const date = account.subscription?.renewal_date;
      if (!date || renewalState(date, new Date(now)) !== 'upcoming') return [];
      return [{ account, date }];
    })
    .sort((a, b) => a.date.localeCompare(b.date))
    .slice(0, 5);

  const observed: ManagerOverviewObservedItem[] = rows
    .flatMap(({ account, windows }) =>
      windows.flatMap((window) =>
        window.remaining === null || window.unlimited
          ? []
          : [{ account, window, used: Math.max(0, Math.min(100, 100 - window.remaining)) }],
      ),
    )
    .sort((a, b) => b.used - a.used)
    .slice(0, 6);
  const percent = (value: number) =>
    new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 0 }).format(
      value / 100,
    );

  const reasonLabel = (item: ManagerOverviewAttentionItem) =>
    t(
      item.reason === 'limited'
        ? 'manager.overviewReasonLimited'
        : item.reason === 'target'
          ? 'manager.overviewReasonTarget'
          : 'manager.overviewReasonForecast',
      item.forecast === undefined ? undefined : { percent: percent(item.forecast) },
    );

  return (
    <section
      className={styles.root}
      data-tour="manager-executive-overview"
      aria-labelledby="manager-overview-title"
    >
      <header className={styles.titleRow}>
        <div>
          <p className={styles.eyebrow}>{t('manager.overviewEyebrow')}</p>
          <h1 id="manager-overview-title">{t('manager.overviewTitle')}</h1>
          <p>{t('manager.overviewSubtitle')}</p>
        </div>
        <Button onClick={() => void reload()} disabled={busy}>
          {busy ? t('common.loading') : t('manager.overviewRefresh')}
        </Button>
      </header>

      {error ? (
        <p className={styles.notice} role="status">
          {t('manager.overviewPartialData')}
        </p>
      ) : null}

      <div className={styles.summary} aria-label={t('manager.overviewSummary')}>
        <article>
          <strong>{rows.length}</strong>
          <span>{t('usage.managerTotal')}</span>
        </article>
        <article>
          <strong>{connectedCount}</strong>
          <span>{t('usage.managerConnected')}</span>
        </article>
        <article data-tone={attention.length > 0 ? 'risk' : 'default'}>
          <strong>{attention.length}</strong>
          <span>{t('usage.managerAtRisk')}</span>
        </article>
        <article data-tone={noQuotaCount > 0 ? 'unknown' : 'default'}>
          <strong>{noQuotaCount}</strong>
          <span>{t('usage.managerWithoutQuota')}</span>
        </article>
      </div>

      <div className={styles.grid}>
        <ManagerOverviewUsageCard observed={observed} percent={percent} />
        <ManagerOverviewForecastCard forecasts={forecasts} percent={percent} />
        <ManagerOverviewAttentionCard
          attention={attention}
          reasonLabel={reasonLabel}
          onOpenAccounts={onOpenAccounts}
        />
        <ManagerOverviewCommitmentsCard monthly={monthly} renewals={renewals} />
      </div>
      <p className={styles.footnote}>{t('manager.overviewEvidenceNote')}</p>
    </section>
  );
}
