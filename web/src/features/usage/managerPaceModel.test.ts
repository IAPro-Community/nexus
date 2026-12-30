import { describe, expect, it } from 'vitest';
import type { AccountInsight, ManagerProviderResource } from '../../typeDefs/usage';
import type { ManagerAssignment } from '../../types';
import {
  byPace,
  freeCapacity,
  groupAccounts,
  mainProvider,
  paceAccounts,
  paceExhaustsAt,
  resetsWithin,
  usageBands,
  usageShare,
  weekCalendar,
} from './managerPaceModel';

const now = new Date(2026, 11, 30, 14, 34).getTime();
const HOUR = 3_600_000;

const row = (
  name: string,
  used: number,
  elapsed: number | null,
  options: {
    state?: AccountInsight['state'];
    resetIn?: number;
    provider?: string;
    team?: string;
    target?: number;
    authenticated?: boolean;
  } = {},
) => ({
  scope: name,
  windows: [],
  assignment:
    options.team !== undefined || options.target !== undefined
      ? ({ team: options.team ?? '', target_percent: options.target } as ManagerAssignment)
      : undefined,
  account: {
    id: name,
    provider: options.provider ?? 'claude',
    profile: name,
    display_name: name,
    authenticated: options.authenticated ?? true,
    rate_limited: false,
    insight: {
      state: options.state ?? 'ready',
      next_action: 'use',
      windows: [
        { kind: '5h', state: 'measured', remaining: 90, forecast: { status: 'lasts' } },
        {
          kind: 'weekly',
          state: 'measured',
          remaining: 100 - used,
          pace: elapsed === null ? undefined : used - elapsed,
          reset_at: new Date(now + (options.resetIn ?? 48) * HOUR).toISOString(),
          forecast: { status: 'lasts' },
        },
      ],
    },
  } as ManagerProviderResource,
});

const verdict = (...args: Parameters<typeof row>) => {
  const [{ status, reason }] = paceAccounts([row(...args)], now);
  return [status, reason];
};

describe('manager pace model', () => {
  it('separates slack from use that is ahead of time', () => {
    expect(verdict('a', 17, 79)).toEqual(['ok', undefined]);
    expect(verdict('b', 60, 47)).toEqual(['attention', 'fast']);
    expect(verdict('c', 56, 47)).toEqual(['ok', undefined]);
  });

  it('never reports slack without a current reading', () => {
    expect(verdict('a', 5, 50, { state: 'stale' })).toEqual(['unknown', 'stale']);
    expect(verdict('b', 5, 50, { state: 'no_data' })).toEqual(['unknown', 'stale']);
    expect(verdict('c', 5, 50, { state: 'login_required' })).toEqual(['unknown', 'login']);
    expect(verdict('d', 5, 50, { authenticated: false })).toEqual(['unknown', 'login']);
    const older = row('e', 5, 50);
    older.account.insight = undefined;
    expect(paceAccounts([older], now)[0].status).toBe('unknown');
  });

  it('explains limits, low quota and personal targets', () => {
    expect(verdict('a', 100, 50, { state: 'exhausted' })).toEqual(['attention', 'limited']);
    expect(verdict('b', 85, 90, { state: 'attention' })).toEqual(['attention', 'low']);
    expect(verdict('c', 40, 80, { target: 40 })).toEqual(['attention', 'target']);
  });

  it('uses the longest window and keeps an unknown pace unknown', () => {
    const [account] = paceAccounts([row('a', 1, null)], now);
    expect(account.main).toMatchObject({ kind: 'weekly', used: 1, pace: null, elapsed: null });
    expect(account.status).toBe('ok');
    const sorted = byPace(paceAccounts([row('a', 1, null), row('b', 10, 90)], now));
    expect(sorted.map((item) => item.name)).toEqual(['b', 'a']);
  });

  it('counts every measured account in exactly one band', () => {
    const accounts = paceAccounts(
      [0, 25, 25.5, 50, 75, 100].map((used) => row(`u${used}`, used, 50)),
      now,
    );
    expect(usageBands(accounts).map((band) => band.count)).toEqual([2, 2, 1, 1]);
  });

  it('leaves unread accounts out of capacity and share', () => {
    const accounts = paceAccounts(
      [row('a', 60, 47), row('b', 40, 50), row('c', 90, 10, { state: 'stale' })],
      now,
    );
    expect(freeCapacity(accounts)).toEqual({ free: 1, total: 2 });
    expect(usageShare(accounts, 'claude').map((item) => [item.name, item.share])).toEqual([
      ['a', 60],
      ['b', 40],
    ]);
    expect(usageShare(accounts, 'codex')).toEqual([]);
  });

  it('places only the resets of the next seven days in the calendar', () => {
    const accounts = paceAccounts(
      [
        row('today', 37, 97, { resetIn: 4 }),
        row('past', 10, 90, { resetIn: -1 }),
        row('sixth', 11, 22, { resetIn: 6 * 24 }),
        row('later', 2, 1, { resetIn: 8 * 24 }),
      ],
      now,
    );
    const days = weekCalendar(accounts, now);
    expect(days).toHaveLength(7);
    expect(days.map((day) => day.resets.map((item) => item.name))).toEqual([
      ['today'],
      [],
      [],
      [],
      [],
      [],
      ['sixth'],
    ]);
    expect(days[0].resets[0].free).toBe(63);
    expect(resetsWithin(accounts, now, 2)).toBe(1);
  });

  it('estimates the end of the quota only when it comes before the reset', () => {
    const half = { group: '', kind: 'weekly', reset: now + 50 * HOUR, pace: null };
    expect(paceExhaustsAt({ ...half, used: 80, elapsed: 50 }, now)).toBe(now + 12.5 * HOUR);
    expect(paceExhaustsAt({ ...half, used: 40, elapsed: 50 }, now)).toBeNull();
    expect(paceExhaustsAt({ ...half, used: 80, elapsed: null }, now)).toBeNull();
    expect(paceExhaustsAt({ ...half, used: 0, elapsed: 50 }, now)).toBeNull();
  });

  it('picks the provider with most accounts and survives an empty list', () => {
    const accounts = [row('a', 1, 5, { provider: 'codex' }), row('b', 1, 5), row('c', 1, 5)];
    expect(mainProvider(paceAccounts(accounts, now))).toBe('claude');
    expect(mainProvider([])).toBe('');
  });

  it('groups by team with the unassigned accounts last', () => {
    const accounts = paceAccounts(
      [
        row('a', 10, 50),
        row('b', 60, 47, { team: ' Suporte ' }),
        row('c', 20, 50, { team: 'Dev' }),
      ],
      now,
    );
    expect(groupAccounts(accounts, (item) => item.row.assignment?.team ?? '')).toEqual([
      { key: 'Dev', accounts: 1, attention: 0, used: 20 },
      { key: 'Suporte', accounts: 1, attention: 1, used: 60 },
      { key: '', accounts: 1, attention: 0, used: 10 },
    ]);
  });
});
