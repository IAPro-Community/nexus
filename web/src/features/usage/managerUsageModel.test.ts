import { describe, expect, it } from 'vitest';
import type {
  AccountState,
  ManagerProviderResource,
  ManagerTokenUsage,
  ManagerUsageSeries,
} from '../../typeDefs/usage';
import {
  accountReadiness,
  buildTimeline,
  dailyPeaks,
  filterSeries,
  groupTokens,
  lastDays,
  localDay,
  readUsageFilters,
  writeUsageFilters,
} from './managerUsageModel';

const HOUR = 3_600_000;
const start = Date.parse('2026-12-10T12:00:00Z');
const iso = (time: number) => new Date(time).toISOString();

const series = (
  points: Array<[number, number, number]>,
  extra: Partial<ManagerUsageSeries> = {},
): ManagerUsageSeries => ({
  provider: 'claude',
  profile: 'ia1',
  scope_key: 's',
  group: '',
  kind: '5h',
  window_minutes: 300,
  points: points.map(([hour, used, reset]) => ({
    at: iso(start + hour * HOUR),
    used,
    reset_at: iso(start + reset * HOUR),
  })),
  ...extra,
});

describe('manager usage model', () => {
  it('breaks the line at resets and gaps instead of inventing values', () => {
    const jitter = 5 / 60; // the same cycle, reported five minutes apart
    const timeline = buildTimeline(
      series([
        [0, 10, 5],
        [1, 20, 5 + jitter],
        [6, 5, 11],
        [10.5, 60, 11],
      ]),
      7,
    );
    expect(timeline.segments.map((segment) => segment.length)).toEqual([2, 1, 1]);
    expect(timeline.cycles).toHaveLength(2);
    expect(timeline.cycles[0].start).toBe(start);
  });

  it('keeps the longest window per account until one is chosen', () => {
    const all = [
      series([[0, 1, 5]]),
      series([[0, 1, 5]], { kind: 'weekly', window_minutes: 10080 }),
      series([[0, 1, 5]], { profile: 'ia2' }),
    ];
    const filters = readUsageFilters('');
    expect(filterSeries(all, filters).map((item) => item.kind)).toEqual(['weekly', '5h']);
    expect(filterSeries(all, { ...filters, window: '5h' })).toHaveLength(2);
    expect(filterSeries(all, { ...filters, account: 'claude:ia1' })).toHaveLength(2);
  });

  it('round-trips the filters through the address and keeps other parameters', () => {
    const filters = { days: 90 as const, provider: 'claude', account: 'claude:ia1', window: '5h' };
    const url = writeUsageFilters(new URL('http://x/manager?view=usage'), filters);
    expect(url.searchParams.get('view')).toBe('usage');
    expect(readUsageFilters(url.search)).toEqual(filters);
    expect(readUsageFilters('?days=8').days).toBe(30);
  });

  it('distinguishes a day without readings from zero use', () => {
    const peaks = dailyPeaks(
      series([
        [0, 0, 5],
        [48, 30, 53],
        [48.5, 40, 53],
      ]),
    );
    expect(peaks.get(localDay(start))).toBe(0);
    expect(peaks.get(localDay(start + 48 * HOUR))).toBe(40);
    expect(peaks.has(localDay(start + 24 * HOUR))).toBe(false);
    expect(lastDays(7, start)).toHaveLength(7);
    expect(lastDays(7, start)[6]).toBe(localDay(start));
  });

  it('never shares unattributed tokens among accounts', () => {
    const row = (profile: string | undefined, input: number): ManagerTokenUsage => ({
      day: '2026-12-10',
      provider: 'claude',
      model: 'm',
      profile,
      messages: 1,
      input_tokens: input,
      output_tokens: 1,
      cache_read_tokens: 1000,
      cache_write_tokens: 2,
    });
    const groups = groupTokens([row(undefined, 10), row('ia1', 5), row(undefined, 1)], 'account');
    expect(groups.map((group) => [group.key, group.fresh])).toEqual([
      ['', 17],
      ['claude:ia1', 8],
    ]);
  });

  it('sorts accounts into what can be used and what needs an action', () => {
    const account = (id: string, state: AccountState, remaining: number, reset?: number) =>
      ({
        id,
        provider: 'claude',
        profile: id,
        insight: {
          state,
          next_action: 'use',
          next_reset: reset === undefined ? undefined : iso(start + reset * HOUR),
          windows: [
            { kind: '5h', state: 'measured', remaining, forecast: { status: 'insufficient' } },
          ],
        },
      }) as unknown as ManagerProviderResource;
    const result = accountReadiness(
      [
        account('a', 'ready', 40, 5),
        account('b', 'ready', 90, 2),
        account('c', 'attention', 10, -1),
        account('d', 'login_required', 0),
        account('e', 'stale', 100),
      ],
      start,
    );
    expect(result.ready.map((item) => item.id)).toEqual(['b', 'a']);
    expect(result.running.map((item) => item.id)).toEqual(['c']);
    expect(result.failing.map((item) => item.id)).toEqual(['d', 'e']);
    expect(result.resets.map((item) => item.account.id)).toEqual(['b', 'a']);
  });
});
