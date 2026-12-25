import { describe, expect, it } from 'vitest';
import type { ProviderAccount } from '../../types';
import { accountCapacity, listAccountCapacity } from './accountCapacityModel';

const NOW = Date.parse('2026-12-25T12:00:00Z');

type Windows = Array<{ kind: string; remaining?: number; reset_time?: string }>;
const account = (id: string, groups: Windows[], extra: Partial<ProviderAccount> = {}) =>
  ({
    id,
    provider: 'codex',
    profile: id,
    authenticated: true,
    available: true,
    quota_view: {
      status: 'LIVE',
      fetched_at: new Date(NOW - 60_000).toISOString(),
      model_groups: groups.map((windows) => ({ windows })),
    },
    ...extra,
  }) as unknown as ProviderAccount;

describe('account capacity', () => {
  it('shows the tightest window of the pool with the most room', () => {
    const result = accountCapacity(
      account('a', [
        [{ kind: '5h', remaining: 5 }],
        [
          { kind: '5h', remaining: 80 },
          { kind: 'weekly', remaining: 30 },
        ],
      ]),
      NOW,
    );
    expect(result).toMatchObject({
      remaining: 30,
      state: 'measured',
      windowKey: 'usage.window.weekly',
    });
  });

  it('keeps a measured zero apart from a missing reading', () => {
    expect(accountCapacity(account('zero', [[{ kind: '5h', remaining: 0 }]]), NOW).remaining).toBe(
      0,
    );
    for (const item of [
      account('missing', [[{ kind: '5h' }]]),
      account('empty', []),
      account('none', [], { quota_view: undefined }),
    ]) {
      expect(accountCapacity(item, NOW)).toMatchObject({ remaining: null, state: 'unmeasured' });
    }
  });

  it('never presents an old reading as the current capacity', () => {
    const old = account('old', [[{ kind: '5h', remaining: 70 }]]);
    expect(accountCapacity(old, NOW + 60 * 60_000)).toMatchObject({
      remaining: null,
      state: 'expired',
    });
  });

  it('asks for a sign-in instead of showing quota', () => {
    const signedOut = account('out', [[{ kind: '5h', remaining: 70 }]], { authenticated: false });
    expect(accountCapacity(signedOut, NOW)).toMatchObject({ remaining: null, state: 'signIn' });
  });

  it('puts the account closest to running out first and unknown ones last', () => {
    const list = listAccountCapacity(
      [
        account('unknown', []),
        account('roomy', [[{ kind: '5h', remaining: 90 }]]),
        account('tight', [[{ kind: '5h', remaining: 10 }]]),
      ],
      NOW,
    );
    expect(list.map((item) => item.id)).toEqual(['tight', 'roomy', 'unknown']);
  });
});
