import { describe, expect, it } from 'vitest';
import type { ProviderAccount } from '../../types';
import { buildAccountRows, countAccountRows, filterAccountRows } from './accountRowModel';

const now = Date.parse('2026-12-25T12:00:00Z');
const account = (
  provider: string,
  windows: Array<Record<string, unknown>> | null,
  extra: Record<string, unknown> = {},
) =>
  ({
    id: `${provider}:work`,
    provider,
    profile: 'work',
    display_name: '',
    authenticated: true,
    available: true,
    health: 'healthy',
    quota_view: {
      status: 'LIVE',
      fetched_at: new Date(now - 60_000).toISOString(),
      model_groups: windows && [{ windows }],
    },
    ...extra,
  }) as unknown as ProviderAccount;
const status = (item: ProviderAccount) => buildAccountRows([item], undefined, now)[0].status;

describe('account row status', () => {
  it('warns by the tightest window, not by the roomiest one', () => {
    const windows = [
      { kind: '5h', remaining: 80 },
      { kind: 'weekly', remaining: 18 },
    ];
    expect(status(account('codex', windows))).toBe('nearLimit');
    expect(status(account('codex', [{ kind: '5h', remaining: 80 }]))).toBe('available');
  });

  it('never calls an account available without a current reading', () => {
    expect(status(account('codex', null))).toBe('unknown');
    const old = account('codex', [{ kind: '5h', remaining: 80 }]);
    old.quota_view!.fetched_at = new Date(now - 3_600_000).toISOString();
    expect(status(old)).toBe('unknown');
  });

  it('puts what blocks the account ahead of its percentage', () => {
    const full = [{ kind: '5h', remaining: 80 }];
    expect(status(account('codex', full, { authenticated: false }))).toBe('signIn');
    expect(status(account('codex', full, { monitoring_only: true }))).toBe('reserved');
    expect(status(account('codex', full, { rate_limited: true }))).toBe('limited');
    expect(status(account('codex', full, { health: 'unhealthy' }))).toBe('degraded');
    expect(status(account('codex', full, { available: false }))).toBe('unavailable');
  });
});

describe('account list', () => {
  const recommended = account('claude', [{ kind: '5h', remaining: 20 }]);
  const rows = buildAccountRows(
    [
      account('agy', [], { authenticated: false }),
      account('codex', [{ kind: '5h', remaining: 80 }]),
      recommended,
    ],
    recommended,
    now,
  );

  it('starts with the recommendation and ends with who needs a login', () => {
    expect(rows.map((row) => row.account.provider)).toEqual(['claude', 'codex', 'agy']);
    expect(rows.map((row) => row.recommended)).toEqual([true, false, false]);
  });

  it('counts every account once and filters by status and text', () => {
    expect(countAccountRows(rows)).toMatchObject({ all: 3, usable: 2, signIn: 1, limited: 0 });
    expect(filterAccountRows(rows, 'signIn', '')).toHaveLength(1);
    expect(filterAccountRows(rows, 'all', ' CODEX ')).toHaveLength(1);
  });

  it('names the quota pool only when there is more than one', () => {
    const item = account('agy', [{ kind: '5h', remaining: 50 }]);
    expect(buildAccountRows([item], undefined, now)[0].meters[0].group).toBe('');
    item.quota_view!.model_groups = [
      { name: 'A', windows: [{ kind: '5h', remaining: 50 }] },
      { name: 'B', windows: [{ kind: '5h', remaining: 10 }] },
    ] as never;
    expect(buildAccountRows([item], undefined, now)[0].meters.map((m) => m.group)).toEqual([
      'A',
      'B',
    ]);
  });
});

describe('entry order', () => {
  const windows = [{ kind: '5h', remaining: 80 }];
  const named = (provider: string, profile: string) =>
    account(provider, windows, { id: `${provider}:${profile}`, profile });
  const accounts = [
    named('codex', 'z'),
    named('claude', 'a'),
    named('claude', 'b'),
    named('claude', 'c'),
  ];
  const item = (provider: string, profile: string, position: number, reason_code = '') => ({
    provider,
    profile,
    position,
    open_sessions: 0,
    reason_code,
  });

  it('lists each provider in the order its accounts enter, leftovers last', () => {
    const rows = buildAccountRows(accounts, undefined, now, [
      item('claude', 'b', 1),
      item('claude', 'a', 2),
      item('claude', 'c', 0, 'UNKNOWN_QUOTA'),
      item('codex', 'z', 1),
    ]);
    expect(rows.map((row) => row.account.profile)).toEqual(['b', 'a', 'c', 'z']);
    expect(rows.map((row) => row.position)).toEqual([1, 2, 0, 1]);
    expect(rows[2].outReason).toEqual({ code: 'UNKNOWN_QUOTA', text: '' });
    expect(rows[0].outReason).toBeUndefined();
  });

  it('keeps the previous order when the server sends none', () => {
    const plain = buildAccountRows(accounts, undefined, now, null);
    expect(plain.map((row) => row.account.profile)).toEqual(['a', 'b', 'c', 'z']);
    expect(plain.every((row) => row.position === 0 && !row.outReason)).toBe(true);
  });
});
