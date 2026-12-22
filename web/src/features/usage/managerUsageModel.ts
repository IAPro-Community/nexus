import type {
  AccountWindowInsight,
  ManagerProviderResource,
  ManagerTokenUsage,
  ManagerUsagePoint,
  ManagerUsageSeries,
} from '../../typeDefs/usage';
import { asArray } from '../../lib/safeArray';

export type ManagerUsageDays = 7 | 30 | 90;
export const managerUsagePeriods: readonly ManagerUsageDays[] = [7, 30, 90];

export interface ManagerUsageFilters {
  days: ManagerUsageDays;
  provider: string;
  /** "provider:profile", or empty for every account. */
  account: string;
  /** Window kind, or empty for the longest window of each account. */
  window: string;
}

const HOUR = 3_600_000;
const DAY = 24 * HOUR;
/** Recorded resets of one cycle may differ by a few minutes. */
const CYCLE_TOLERANCE = 10 * 60_000;

export const accountKey = (item: { provider: string; profile: string }): string =>
  `${item.provider}:${item.profile}`;

export const seriesKey = (series: ManagerUsageSeries): string =>
  [series.provider, series.profile, series.scope_key, series.group, series.kind].join('/');

/** Reads the filters from the page address, falling back to 30 days. */
export function readUsageFilters(search: string): ManagerUsageFilters {
  const params = new URLSearchParams(search);
  const days = managerUsagePeriods.find((value) => String(value) === params.get('days'));
  return {
    days: days ?? 30,
    provider: params.get('provider') ?? '',
    account: params.get('usage_account') ?? '',
    window: params.get('window') ?? '',
  };
}

export function writeUsageFilters(url: URL, filters: ManagerUsageFilters): URL {
  const next = new URL(url);
  const values: Array<[string, string]> = [
    ['days', filters.days === 30 ? '' : String(filters.days)],
    ['provider', filters.provider],
    ['usage_account', filters.account],
    ['window', filters.window],
  ];
  for (const [name, value] of values) {
    if (value) next.searchParams.set(name, value);
    else next.searchParams.delete(name);
  }
  return next;
}

/** Applies the filters; without a chosen window keeps the longest of each group. */
export function filterSeries(
  series: ManagerUsageSeries[],
  filters: ManagerUsageFilters,
): ManagerUsageSeries[] {
  const scoped = series.filter(
    (item) =>
      (!filters.provider || item.provider === filters.provider) &&
      (!filters.account || accountKey(item) === filters.account),
  );
  if (filters.window) return scoped.filter((item) => item.kind === filters.window);
  if (filters.account) return scoped;
  const longest = new Map<string, ManagerUsageSeries>();
  for (const item of scoped) {
    const key = [accountKey(item), item.scope_key, item.group].join('/');
    const current = longest.get(key);
    if (!current || (item.window_minutes ?? 0) > (current.window_minutes ?? 0)) {
      longest.set(key, item);
    }
  }
  return [...longest.values()];
}

export const peakOf = (series: ManagerUsageSeries): number =>
  asArray<ManagerUsagePoint>(series.points).reduce((peak, point) => Math.max(peak, point.used), 0);

export interface TimelinePoint {
  time: number;
  used: number;
  reset: number;
}

export interface Timeline {
  points: TimelinePoint[];
  /** Runs of readings with neither a reset nor a gap between them. */
  segments: TimelinePoint[][];
  /** Observed cycles, with the start derived from the window length. */
  cycles: Array<{ start: number | null; reset: number }>;
}

/**
 * Splits the readings where the window restarted or where nothing was
 * observed for a while, so that the line never invents a value.
 */
export function buildTimeline(series: ManagerUsageSeries, days: number): Timeline {
  const points = asArray<ManagerUsagePoint>(series.points)
    .map((point) => ({
      time: Date.parse(point.at),
      used: Math.min(100, Math.max(0, point.used)),
      reset: Date.parse(point.reset_at),
    }))
    .filter((point) => Number.isFinite(point.time) && Number.isFinite(point.reset))
    .sort((a, b) => a.time - b.time);
  const gap = Math.max(((days * DAY) / 400) * 3, 3 * HOUR);
  const segments: TimelinePoint[][] = [];
  const cycles: Timeline['cycles'] = [];
  points.forEach((point, index) => {
    const previous = points[index - 1];
    const sameCycle = previous && Math.abs(previous.reset - point.reset) <= CYCLE_TOLERANCE;
    if (!sameCycle) {
      const length = (series.window_minutes ?? 0) * 60_000;
      cycles.push({ start: length ? point.reset - length : null, reset: point.reset });
    }
    if (sameCycle && point.time - previous.time <= gap) segments[segments.length - 1].push(point);
    else segments.push([point]);
  });
  return { points, segments, cycles };
}

/** Local calendar day, matching the reader's own date. */
export const localDay = (time: number): string => {
  const date = new Date(time);
  const pad = (value: number) => String(value).padStart(2, '0');
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
};

export function lastDays(count: number, now: number): string[] {
  const today = new Date(now);
  return Array.from({ length: count }, (_, index) =>
    localDay(
      new Date(
        today.getFullYear(),
        today.getMonth(),
        today.getDate() - (count - 1 - index),
      ).getTime(),
    ),
  );
}

/** Highest use of each day; a missing day was not observed, which is not zero. */
export function dailyPeaks(series: ManagerUsageSeries): Map<string, number> {
  const peaks = new Map<string, number>();
  for (const point of asArray<ManagerUsagePoint>(series.points)) {
    const time = Date.parse(point.at);
    if (!Number.isFinite(time)) continue;
    const day = localDay(time);
    peaks.set(day, Math.max(peaks.get(day) ?? 0, point.used));
  }
  return peaks;
}

export interface TokenTotals {
  fresh: number;
  input: number;
  output: number;
  cacheRead: number;
  cacheWrite: number;
  messages: number;
}

const emptyTotals = (): TokenTotals => ({
  fresh: 0,
  input: 0,
  output: 0,
  cacheRead: 0,
  cacheWrite: 0,
  messages: 0,
});

/** Cache reads repeat the same context, so "fresh" leaves them out. */
function addTokens(totals: TokenTotals, row: ManagerTokenUsage): TokenTotals {
  totals.input += row.input_tokens;
  totals.output += row.output_tokens;
  totals.cacheRead += row.cache_read_tokens;
  totals.cacheWrite += row.cache_write_tokens;
  totals.fresh += row.input_tokens + row.output_tokens + row.cache_write_tokens;
  totals.messages += row.messages;
  return totals;
}

export function filterTokens(
  rows: ManagerTokenUsage[],
  filters: ManagerUsageFilters,
): ManagerTokenUsage[] {
  return rows.filter(
    (row) =>
      (!filters.provider || row.provider === filters.provider) &&
      (!filters.account ||
        (!!row.profile && accountKey({ ...row, profile: row.profile }) === filters.account)),
  );
}

export const sumTokens = (rows: ManagerTokenUsage[]): TokenTotals =>
  rows.reduce(addTokens, emptyTotals());

export type TokenDimension = 'model' | 'project' | 'account';

export interface TokenGroup extends TokenTotals {
  key: string;
}

/** Groups by one dimension, largest first. An empty key means "not known". */
export function groupTokens(rows: ManagerTokenUsage[], dimension: TokenDimension): TokenGroup[] {
  const groups = new Map<string, TokenGroup>();
  for (const row of rows) {
    const key =
      dimension === 'model'
        ? row.model
        : dimension === 'project'
          ? (row.project ?? '')
          : row.profile
            ? accountKey({ provider: row.provider, profile: row.profile })
            : '';
    const group = groups.get(key) ?? { key, ...emptyTotals() };
    addTokens(group, row);
    groups.set(key, group);
  }
  return [...groups.values()].sort((a, b) => b.fresh - a.fresh || a.key.localeCompare(b.key));
}

export interface AccountReadiness {
  ready: ManagerProviderResource[];
  running: ManagerProviderResource[];
  failing: ManagerProviderResource[];
  resets: Array<{ account: ManagerProviderResource; at: number }>;
}

/** Answers "which account now?" from the state shared with the terminal. */
export function accountReadiness(
  accounts: ManagerProviderResource[],
  now: number,
): AccountReadiness {
  const result: AccountReadiness = { ready: [], running: [], failing: [], resets: [] };
  for (const account of accounts) {
    const insight = account.insight;
    if (!insight) continue;
    if (insight.state === 'ready') result.ready.push(account);
    else if (insight.state === 'attention') result.running.push(account);
    else if (insight.state === 'exhausted' || insight.state === 'limited') {
      result.running.push(account);
    } else result.failing.push(account);
    const at = Date.parse(insight.next_reset ?? '');
    if (Number.isFinite(at) && at > now) result.resets.push({ account, at });
  }
  const room = (account: ManagerProviderResource) =>
    Math.min(
      ...asArray<AccountWindowInsight>(account.insight?.windows).map(
        (window) => window.remaining ?? 100,
      ),
      100,
    );
  result.ready.sort((a, b) => room(b) - room(a));
  result.running.sort((a, b) => room(a) - room(b));
  result.resets.sort((a, b) => a.at - b.at);
  return result;
}
