import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { ManagerAssignment, ManagerWindowMetric } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import { isRateLimitedStatus } from './usageModel';
import { managerMetric, managerRows } from './managerAccountsModel';
import {
  managerTrendSeries,
  monthlyCostTotals,
  renewalState,
  type ManagerReport,
  type ManagerReportAccount,
} from './managerReportModel';
import { ManagerReadinessCard } from './ManagerReadinessCard';
import { ManagerOverviewAttentionCard } from './ManagerOverviewAttentionCard';
import { ManagerOverviewCommitmentsCard } from './ManagerOverviewCommitmentsCard';
import { ManagerTrendChart } from './ManagerTrendChart';
import { ManagerOverviewTeamsCard } from './ManagerOverviewTeamsCard';
import { managerReadOnce } from './managerReadRequests';
import { ManagerOverviewForecastCard } from './ManagerOverviewForecastCard';
import { ManagerOverviewUsageCard } from './ManagerOverviewUsageCard';
import type {
  ManagerOverviewAttentionItem,
  ManagerOverviewForecastItem,
  ManagerOverviewObservedItem,
  ManagerOverviewTeam,
} from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

interface Props {
  accounts: ManagerProviderResource[];
  now: number;
  active?: boolean;
  passive?: boolean;
  onOpenAccounts: (filter?: 'all' | 'risk' | 'unassigned' | 'unknown', query?: string) => void;
  onOpenAccount?: (accountId: string) => void;
  onRefreshAccounts?: () => void;
}

const VISIBLE_TRENDS = 4;

const reportAccounts = (report: ManagerReport | undefined): ManagerReportAccount[] =>
  report
    ? [
        ...asArray<ManagerReportAccount>(report.accounts),
        ...asArray<ManagerReportAccount>(report.manual_accounts),
      ]
    : [];

/** Executive entry point for the standalone Manager surface. */
export function ManagerOverviewPanel({
  accounts,
  now,
  active = true,
  passive,
  onOpenAccounts,
  onOpenAccount,
  onRefreshAccounts,
}: Props) {
  const { t, i18n } = useTranslation();
  const [report, setReport] = useState<ManagerReport>();
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [metrics, setMetrics] = useState<ManagerWindowMetric[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const [reportState, setReportState] = useState<'loading' | 'ready' | 'error'>('loading');
  const [assignmentsFailed, setAssignmentsFailed] = useState(false);
  const [metricsState, setMetricsState] = useState<'loading' | 'ready' | 'error'>('loading');

  const reload = useCallback(async () => {
    setBusy(true);
    const results = await Promise.allSettled([
      managerReadOnce('manager.report:30', () => nexus.getManagerReport(30)),
      managerReadOnce('manager.assignments', () => nexus.listManagerAssignments()),
      managerReadOnce('manager.metrics', () => nexus.listManagerMetrics()),
    ]);
    const failed = results.some((result) => result.status === 'rejected');
    if (results[0].status === 'fulfilled') {
      setReport(results[0].value);
      setReportState('ready');
    } else {
      setReportState('error');
    }
    if (results[1].status === 'fulfilled') setAssignments(asArray(results[1].value));
    setAssignmentsFailed(results[1].status === 'rejected');
    if (results[2].status === 'fulfilled') {
      setMetrics(asArray(results[2].value));
      setMetricsState('ready');
    } else {
      setMetricsState('error');
    }
    setError(failed);
    setBusy(false);
  }, []);

  useEffect(() => {
    if (!active) return;
    void reload();
    const timer = window.setInterval(() => void reload(), 60_000);
    return () => window.clearInterval(timer);
  }, [active, reload]);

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
        items.push({
          account,
          person: assignment?.assigned_to,
          team: assignment?.team,
          reason: 'limited',
        });
        continue;
      }
      const target = assignment?.target_percent ?? 90;
      const reachedTarget = matched.some(
        ({ window }) => window.remaining !== null && 100 - window.remaining >= target,
      );
      if (reachedTarget) {
        items.push({
          account,
          person: assignment?.assigned_to,
          team: assignment?.team,
          reason: 'target',
          forecast: forecast.length ? Math.max(...forecast) : undefined,
        });
        continue;
      }
      const projected = forecast.length ? Math.max(...forecast) : undefined;
      if (projected !== undefined && projected >= 100) {
        items.push({
          account,
          person: assignment?.assigned_to,
          team: assignment?.team,
          reason: 'forecast',
          forecast: projected,
        });
      }
    }
    const severity: Record<ManagerOverviewAttentionItem['reason'], number> = {
      limited: 0,
      forecast: 1,
      target: 2,
    };
    return items.sort((a, b) => severity[a.reason] - severity[b.reason]);
  }, [metrics, now, rows]);

  const noQuotaCount = rows.filter(
    ({ windows }) => !windows.some((window) => window.unlimited || window.remaining !== null),
  ).length;
  const connectedCount = rows.filter(({ account }) => account.authenticated).length;
  const financeRows = reportAccounts(report);
  const monthly = monthlyCostTotals(financeRows);
  const allRenewals = financeRows
    .flatMap((account) => {
      const date = account.subscription?.renewal_date;
      if (!date) return [];
      const state = renewalState(date, new Date(now));
      if (state !== 'past' && state !== 'upcoming') return [];
      return [{ account, date, state }];
    })
    .sort((a, b) => {
      if (a.state !== b.state) return a.state === 'past' ? -1 : 1;
      return a.state === 'past' ? b.date.localeCompare(a.date) : a.date.localeCompare(b.date);
    });
  const renewals = allRenewals.slice(0, 5);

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
  const teams = useMemo<ManagerOverviewTeam[]>(() => {
    const map = new Map<string, ManagerOverviewTeam>();
    for (const { assignment } of rows) {
      const team = assignment?.team ?? '';
      const entry = map.get(team) ?? { team, accounts: 0, attention: 0 };
      entry.accounts += 1;
      map.set(team, entry);
    }
    for (const item of attention) {
      const team = item.team ?? '';
      const entry = map.get(team);
      if (entry) entry.attention += 1;
    }
    return [...map.values()].sort((a, b) => {
      const normalized = a.team.trim().toLowerCase().localeCompare(b.team.trim().toLowerCase());
      return normalized || a.team.localeCompare(b.team);
    });
  }, [attention, rows]);
  const trends = useMemo(
    () => managerTrendSeries(reportAccounts(report), { maxSeries: Number.POSITIVE_INFINITY }),
    [report],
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
        <Button
          onClick={() => {
            onRefreshAccounts?.();
            void reload();
          }}
          disabled={busy}
        >
          {busy ? t('common.loading') : t('manager.overviewRefresh')}
        </Button>
      </header>

      {error ? (
        <p className={styles.notice} role="status">
          {t('manager.overviewPartialData')}
        </p>
      ) : null}

      {accounts.some((account) => account.insight) ? (
        <ManagerReadinessCard accounts={accounts} now={now} onOpenAccount={onOpenAccount} />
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
        <ManagerOverviewUsageCard
          observed={observed}
          percent={percent}
          now={now}
          passive={passive}
        />
        <ManagerOverviewForecastCard
          forecasts={forecasts}
          percent={percent}
          loading={metricsState === 'loading'}
          unavailable={metricsState === 'error'}
          loadingLabel={t('common.loading')}
          unavailableLabel={t('manager.overviewForecastUnavailable')}
        />
        <ManagerOverviewAttentionCard
          attention={attention}
          reasonLabel={reasonLabel}
          onOpenAccounts={onOpenAccounts}
          onOpenAccount={onOpenAccount}
          unavailable={
            (assignmentsFailed && assignments.length === 0) ||
            (metricsState === 'error' && metrics.length === 0)
          }
        />
        <ManagerOverviewCommitmentsCard
          monthly={monthly}
          renewals={renewals}
          totalRenewals={allRenewals.length}
          loading={reportState === 'loading'}
          unavailable={reportState === 'error' && !report}
          loadingLabel={t('common.loading')}
          unavailableLabel={t('manager.overviewCommitmentsUnavailable')}
        />
        <ManagerOverviewTeamsCard teams={teams} />
        <section className={styles.card} aria-labelledby="manager-trend-title">
          <header>
            <div>
              <h2 id="manager-trend-title">{t('manager.overviewTrendTitle')}</h2>
              <p>{t('manager.overviewTrendHint')}</p>
            </div>
          </header>
          {trends.length ? (
            <>
              {trends.slice(0, VISIBLE_TRENDS).map((series) => (
                <ManagerTrendChart key={series.key} series={series} />
              ))}
              {trends.length > VISIBLE_TRENDS ? (
                <p className={styles.empty}>
                  {t('manager.overviewTrendMore', { remaining: trends.length - VISIBLE_TRENDS })}
                </p>
              ) : null}
            </>
          ) : (
            <p className={styles.empty}>{t('manager.overviewTrendEmpty')}</p>
          )}
        </section>
      </div>
      <p className={styles.footnote}>{t('manager.overviewEvidenceNote')}</p>
    </section>
  );
}
