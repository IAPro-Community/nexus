import { describe, expect, it } from 'vitest';
import type { ProviderAccount } from '../../types';
import { accountGlances, accountsGlance } from './accountGlance';

const NOW = Date.parse('2026-12-24T12:00:00Z');
const account = (profile: string, windows: object[] | null): ProviderAccount =>
  ({
    id: profile,
    provider: 'codex',
    profile,
    display_name: profile,
    authenticated: true,
    available: true,
    health: 'healthy',
    quota_remaining: 0,
    quota_total: 0,
    rate_limited: false,
    last_checked: '2026-12-24T11:59:00Z',
    quota_view: windows
      ? {
          status: 'OK',
          fetched_at: '2026-12-24T11:59:00Z',
          model_groups: [{ name: 'g', windows }],
        }
      : undefined,
  }) as never;
const window = (percent: number) => ({
  kind: '5h',
  label: '5h',
  remaining: percent,
  status: 'OK',
  reset_time: '2026-12-24T14:00:00Z',
});

describe('account glance', () => {
  it('shows the tightest window with its reset and when it was read', () => {
    const glances = accountGlances([account('a', [window(80), window(30)])], NOW);
    expect(glances[0]).toMatchObject({
      remaining: 30,
      resetTime: '2026-12-24T14:00:00Z',
      readAt: '2026-12-24T11:59:00Z',
    });
  });
  it('never turns an unmeasured account into zero or unlimited', () => {
    const glances = accountGlances([account('a', null)], NOW);
    expect(glances[0]).toMatchObject({ remaining: null, unlimited: false, status: 'unknown' });
    expect(accountsGlance(glances)).toEqual({ total: 1, unknown: 1, tightest: null });
  });
  it('points at the account closest to its limit', () => {
    const glances = accountGlances([account('a', [window(80)]), account('b', [window(10)])], NOW);
    expect(accountsGlance(glances).tightest?.profile).toBe('b');
  });
});
