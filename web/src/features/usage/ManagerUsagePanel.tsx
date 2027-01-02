import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Segmented, Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type {
  ManagerFleetUsage,
  ManagerProviderResource,
  ManagerTokenUsage,
  ManagerUsageReport,
  ManagerUsageSeries,
} from '../../typeDefs/usage';
import { PaceScatterCard } from './ManagerCharts';
import { ManagerOverviewForecastCard } from './ManagerOverviewForecastCard';
import type { ManagerOverviewForecastItem } from './managerOverviewModel';
import { ManagerTrendChart } from './ManagerTrendChart';
import type { ManagerTrendSeries } from './managerReportModel';
import { limitGroup, type PaceAccount } from './managerPaceModel';
import { ManagerCollectionNotice } from './ManagerCollectionNotice';
import { ManagerFleetCard } from './ManagerFleetCard';
import { ManagerTokensCard } from './ManagerTokensCard';
import { managerReadOnce } from './managerReadRequests';
import {
  accountKey,
  filterSeries,
  filterTokens,
  lastDays,
  managerUsagePeriods,
  peakOf,
  readUsageFilters,
  seriesKey,
  writeUsageFilters,
  type ManagerUsageDays,
  type ManagerUsageFilters,
} from './managerUsageModel';
import { UsageDailyHeatmap } from './UsageDailyHeatmap';
import { UsageTimelineChart } from './UsageTimelineChart';
import { useWindowKindLabel } from './useWindowKindLabel';
import styles from './ManagerUsagePanel.module.scss';

const VISIBLE_CHARTS = 6;
const VISIBLE_TRENDS = 4;

interface Props {
  accounts: ManagerProviderResource[];
  active: boolean;
  /** Changes when the address was edited outside, such as with "back". */
  search: string;
  /** Changes when the person asks for a new reading. */
  refresh?: number;
  pace: PaceAccount[];
  forecasts: ManagerOverviewForecastItem[];
  forecastState: 'loading' | 'ready' | 'error';
  trends: ManagerTrendSeries[];
  onOpenAccount: (accountId: string) => void;
}

/** Recorded quota use, fleet size and local tokens over time. */
export function ManagerUsagePanel({
  accounts,
  active,
  search,
  refresh,
  pace,
  forecasts,
  forecastState,
  trends,
  onOpenAccount,
}: Props) {
  const { t, i18n } = useTranslation();
  const windowLabel = useWindowKindLabel();
  const [filters, setFilters] = useState<ManagerUsageFilters>(() => readUsageFilters(search));
  const [report, setReport] = useState<ManagerUsageReport>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [showAll, setShowAll] = useState(false);

  useEffect(() => setFilters(readUsageFilters(search)), [search]);

  const change = (next: Partial<ManagerUsageFilters>) => {
    const merged = { ...filters, ...next };
    setFilters(merged);
    window.history.replaceState(null, '', writeUsageFilters(new URL(window.location.href), merged));
  };

  const { days } = filters;
  const load = useCallback(async () => {
    setBusy(true);
    try {
      const next = await managerReadOnce(`manager.usage:${days}`, () =>
        nexus.getManagerUsage(days),
      );
      setReport(next);
      setError('');
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  }, [days]);

  useEffect(() => {
    if (!active) return;
    void load();
    const timer = window.setInterval(() => {
      if (!document.hidden) void load();
    }, 60_000);
    return () => window.clearInterval(timer);
  }, [active, load, refresh]);

  const names = useMemo(
    () => new Map(accounts.map((item) => [accountKey(item), item.display_name || item.profile])),
    [accounts],
  );
  const accountName = (key: string) => names.get(key) ?? key;

  const series = asArray<ManagerUsageSeries>(report?.series);
  const tokens = asArray<ManagerTokenUsage>(report?.tokens);
  const visible = filterSeries(series, filters).sort((a, b) => peakOf(b) - peakOf(a));
  const fleet = asArray<ManagerFleetUsage>(report?.fleet).filter(
    (item) =>
      (!filters.provider || item.provider === filters.provider) &&
      (!filters.window || item.kind === filters.window),
  );
  const visibleTokens = filterTokens(tokens, filters);
  const seriesLabel = (item: ManagerUsageSeries) =>
    [
      accountName(accountKey(item)),
      limitGroup(
        item.group,
        series.filter((other) => accountKey(other) === accountKey(item)),
      ),
    ]
      .filter(Boolean)
      .join(' · ');

  const matches = (item: PaceAccount) =>
    (!filters.provider || item.provider === filters.provider) &&
    (!filters.account || accountKey(item.row.account) === filters.account);
  const providers = [...new Set([...accounts, ...series, ...tokens].map((item) => item.provider))];
  const known = [...new Set([...accounts.map(accountKey), ...series.map(accountKey)])]
    .filter((key) => !filters.provider || key.startsWith(`${filters.provider}:`))
    .sort((a, b) => a.localeCompare(b));
  const windows = [...new Set(series.map((item) => item.kind))];
  const until = report ? Date.parse(report.generated_at) : 0;
  const calendar = report ? lastDays(report.days, until) : [];

  return (
    <section
      className={styles.root}
      data-tour="manager-usage"
      aria-label={t('manager.usage.title')}
      aria-busy={busy}
    >
      <PaceScatterCard accounts={pace.filter(matches)} onOpenAccount={onOpenAccount} />

      <div className={styles.filters} role="search">
        <Segmented
          ariaLabel={t('manager.usage.period')}
          value={String(filters.days)}
          onChange={(value) => change({ days: Number(value) as ManagerUsageDays })}
          options={managerUsagePeriods.map((value) => ({
            value: String(value),
            label: t('manager.usage.lastDays', { count: value }),
          }))}
        />
        <Select
          aria-label={t('manager.usage.filterProvider')}
          value={filters.provider}
          onChange={(provider) => change({ provider, account: '' })}
          options={[
            { value: '', label: t('manager.usage.allProviders') },
            ...providers.map((value) => ({ value, label: value })),
          ]}
        />
        <Select
          aria-label={t('manager.usage.account')}
          value={filters.account}
          onChange={(account) => change({ account })}
          options={[
            { value: '', label: t('manager.usage.allAccounts') },
            ...known.map((key) => ({
              value: key,
              label: `${key.split(':', 1)[0]} · ${accountName(key)}`,
            })),
          ]}
        />
        <Select
          aria-label={t('manager.usage.filterWindow')}
          value={filters.window}
          onChange={(value) => change({ window: value })}
          options={[
            { value: '', label: t('manager.usage.longestWindow') },
            ...windows.map((value) => ({ value, label: windowLabel(value) })),
          ]}
        />
      </div>

      {error ? (
        <p className={styles.notice} role="alert">
          {t('manager.usage.loadError')}: {error}
        </p>
      ) : null}
      {!report && !error ? <p role="status">{t('common.loading')}</p> : null}

      {report ? (
        <>
          <ManagerCollectionNotice report={report} onChanged={() => void load()} />
          {visible.length > 0 ? (
            <section className={styles.card} aria-labelledby="manager-timeline-title">
              <h2 id="manager-timeline-title">{t('manager.usage.timelineTitle')}</h2>
              <ul className={styles.legend}>
                <li data-mark="line">{t('manager.usage.legendUse')}</li>
                <li data-mark="pace">{t('manager.usage.legendPace')}</li>
                <li data-mark="reset">{t('manager.usage.legendReset')}</li>
              </ul>
              <p className={styles.hint}>{t('manager.usage.timelineHint')}</p>
              <div className={styles.charts}>
                {(showAll ? visible : visible.slice(0, VISIBLE_CHARTS)).map((item) => (
                  <UsageTimelineChart
                    key={seriesKey(item)}
                    series={item}
                    title={`${seriesLabel(item)} · ${windowLabel(item.kind)}`}
                    since={Date.parse(report.since)}
                    until={until}
                    days={report.days}
                  />
                ))}
              </div>
              {visible.length > VISIBLE_CHARTS ? (
                <Button tone="ghost" onClick={() => setShowAll((value) => !value)}>
                  {showAll
                    ? t('manager.usage.showFewer')
                    : t('manager.usage.showAll', { count: visible.length })}
                </Button>
              ) : null}
            </section>
          ) : (
            <p className={styles.notice} role="status">
              {t('manager.usage.noSeries')}
            </p>
          )}
          {visible.length > 0 ? (
            <section className={styles.card} aria-labelledby="manager-heatmap-title">
              <h2 id="manager-heatmap-title">{t('manager.usage.heatmapTitle')}</h2>
              <p className={styles.hint}>{t('manager.usage.heatmapHint')}</p>
              <UsageDailyHeatmap
                series={visible}
                days={calendar}
                label={(item) => `${seriesLabel(item)} · ${windowLabel(item.kind)}`}
              />
            </section>
          ) : null}
          {fleet.length > 0 && !filters.account ? <ManagerFleetCard fleet={fleet} /> : null}
          <div className={styles.charts}>
            <ManagerOverviewForecastCard
              forecasts={forecasts}
              percent={(value) =>
                new Intl.NumberFormat(i18n.language, {
                  style: 'percent',
                  maximumFractionDigits: 0,
                }).format(value / 100)
              }
              loading={forecastState === 'loading'}
              unavailable={forecastState === 'error'}
              loadingLabel={t('common.loading')}
              unavailableLabel={t('manager.overviewForecastUnavailable')}
            />
            <section className={styles.card} aria-labelledby="manager-trend-title">
              <h2 id="manager-trend-title">{t('manager.overviewTrendTitle')}</h2>
              <p className={styles.hint}>{t('manager.overviewTrendHint')}</p>
              {trends.length ? (
                trends.slice(0, VISIBLE_TRENDS).map((item) => (
                  <ManagerTrendChart
                    key={item.key}
                    series={item}
                    group={limitGroup(
                      item.group,
                      trends.filter(
                        (other) =>
                          other.account === item.account && other.provider === item.provider,
                      ),
                    )}
                  />
                ))
              ) : (
                <p className={styles.hint}>{t('manager.overviewTrendEmpty')}</p>
              )}
              {trends.length > VISIBLE_TRENDS ? (
                <p className={styles.hint}>
                  {t('manager.overviewTrendMore', { remaining: trends.length - VISIBLE_TRENDS })}
                </p>
              ) : null}
            </section>
          </div>
          <ManagerTokensCard
            rows={visibleTokens}
            days={calendar}
            enabled={report.tokens_enabled}
            projectsHidden={report.projects_hidden}
            accountName={accountName}
          />
        </>
      ) : null}
    </section>
  );
}
