import { describe, expect, it } from 'vitest';
import type { AccountInsight, ManagerProviderResource } from '../../typeDefs/usage';
import type { ManagerAssignment } from '../../types';
import {
  accountAdvice,
  byPace,
  freeCapacity,
  filterAccounts,
  groupAccounts,
  mainProvider,
  paceAccounts,
  paceExhaustsAt,
  resetsWithin,
  sortAccounts,
  usageBands,
  usageShare,
  weekCalendar,
  windowAttention,
  windowPace,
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

const pace = (...args: Parameters<typeof row>) => paceAccounts([row(...args)], now)[0];

describe('what the manager should do', () => {
  it('gives one advice per situation', () => {
    const kind = (...args: Parameters<typeof row>) => accountAdvice(pace(...args), now).kind;
    expect(kind('a', 17, 30, { resetIn: 100 })).toBe('use');
    expect(kind('b', 60, 47)).toBe('slow');
    expect(kind('c', 85, 90, { state: 'attention' })).toBe('slow');
    expect(kind('d', 40, 80, { target: 40 })).toBe('target');
    expect(kind('e', 100, 50, { state: 'exhausted' })).toBe('wait');
    expect(kind('f', 5, 50, { state: 'stale' })).toBe('refresh');
    expect(kind('g', 5, 50, { state: 'login_required' })).toBe('login');
  });

  it('points at quota about to be lost only within 48 hours and from 30% free', () => {
    const kind = (used: number, resetIn: number) =>
      accountAdvice(pace('a', used, 90, { resetIn }), now).kind;
    expect(kind(70, 48)).toBe('opportunity');
    expect(kind(71, 48)).toBe('use');
    expect(kind(70, 48.1)).toBe('use');
    expect(accountAdvice(pace('a', 37, 97, { resetIn: 4 }), now)).toMatchObject({
      free: 63,
      reset: now + 4 * HOUR,
    });
  });

  it('forecasts the end only when there is a basis for it', () => {
    expect(accountAdvice(pace('a', 60, 50), now).endsAt).toBeGreaterThan(now);
    expect(accountAdvice(pace('b', 85, null, { state: 'attention' }), now).endsAt).toBeNull();
  });

  it('waits for the exhausted window, not for a later one', () => {
    const limited = row('a', 20, 50, { state: 'limited' });
    const [short] = limited.account.insight!.windows!;
    Object.assign(short, { remaining: 0, reset_at: new Date(now + HOUR).toISOString() });
    expect(accountAdvice(paceAccounts([limited], now)[0], now).reset).toBe(now + HOUR);
  });

  it('explains each window by itself', () => {
    const state = (used: number, elapsed: number | null) =>
      windowPace(pace('a', used, elapsed).windows[1]);
    expect(state(17, 79)).toBe('slack');
    expect(state(52, 47)).toBe('steady');
    expect(state(60, 47)).toBe('fast');
    expect(state(100, 50)).toBe('empty');
    expect(state(20, null)).toBe('unmeasured');
    const fast = pace('b', 60, 47);
    expect(fast.windows.map((window) => windowAttention(fast, window))).toEqual([false, true]);
    const calm = pace('c', 17, 79);
    expect(calm.windows.some((window) => windowAttention(calm, window))).toBe(false);
  });
});

describe('organizing the accounts', () => {
  const list = paceAccounts(
    [
      row('ia10', 60, 47, { team: 'Vendas' }),
      row('ia2', 17, 79, { resetIn: 4 }),
      row('ia1', 30, 40, { team: 'Suporte', provider: 'codex' }),
      row('ia3', 5, 50, { state: 'stale' }),
    ],
    now,
  );
  list[3].windows = [];
  list[3].main = null;
  const names = (...args: [Parameters<typeof sortAccounts>[1], 'asc' | 'desc']) =>
    sortAccounts(list, ...args).map((item) => item.name);

  it('sorts both ways and keeps accounts without data last', () => {
    expect(names('name', 'asc')).toEqual(['ia1', 'ia2', 'ia3', 'ia10']);
    expect(names('name', 'desc')).toEqual(['ia10', 'ia3', 'ia2', 'ia1']);
    expect(names('used', 'desc')).toEqual(['ia10', 'ia1', 'ia2', 'ia3']);
    expect(names('used', 'asc')).toEqual(['ia2', 'ia1', 'ia10', 'ia3']);
    expect(names('pace', 'desc')).toEqual(['ia10', 'ia1', 'ia2', 'ia3']);
    expect(names('reset', 'asc')[0]).toBe('ia2');
    expect(names('team', 'asc')).toEqual(['ia1', 'ia10', 'ia2', 'ia3']);
    expect(names('team', 'desc')).toEqual(['ia10', 'ia1', 'ia2', 'ia3']);
    expect(names('status', 'asc')).toEqual(['ia10', 'ia3', 'ia1', 'ia2']);
  });

  it('filters by situation, by missing owner, and never overlaps situations', () => {
    const count = (filter: Parameters<typeof filterAccounts>[1]) =>
      filterAccounts(list, filter).length;
    expect(count('all')).toBe(4);
    expect(count('ok') + count('risk') + count('unknown')).toBe(4);
    expect([count('ok'), count('risk'), count('unknown'), count('unassigned')]).toEqual([
      2, 1, 1, 4,
    ]);
  });
});
