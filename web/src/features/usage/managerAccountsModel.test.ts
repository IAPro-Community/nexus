import { describe, expect, it } from 'vitest';
import type { ManagerAssignment, ProviderAccount } from '../../types';
import { managerMetric, managerRows, managerWindows } from './managerAccountsModel';

const now = Date.parse('2026-12-17T12:00:00Z');
const account: ProviderAccount = {
  id: 'codex:team',
  provider: 'codex',
  profile: 'team',
  display_name: 'Team',
  authenticated: true,
  is_default: false,
  available: true,
  quota_remaining: 0.5,
  quota_total: 1,
  rate_limited: false,
  health: 'healthy',
  last_checked: new Date(now).toISOString(),
  account_scope: { provider_id: 'codex', account_id: 'opaque', identity_version: '1' },
  quota_view: {
    status: 'LIVE',
    fetched_at: new Date(now).toISOString(),
    model_groups: [
      {
        windows: [
          { kind: '5h', remaining: 50 },
          { kind: 'weekly', remaining: 0 },
        ],
      },
    ],
  },
};
const assignment: ManagerAssignment = {
  scope_key: 'codex/opaque/1',
  ownership: 'company',
  assigned_to: 'Dev',
  team: 'Team',
  plan_label: 'Pro',
  revision: 1,
  updated_at: new Date(now).toISOString(),
};

describe('managerAccountsModel', () => {
  it('never inherits the allocation across account identities', () => {
    expect(managerRows([account], [assignment])[0].assignment).toEqual(assignment);
    expect(
      managerRows(
        [{ ...account, account_scope: { ...account.account_scope, identity_version: '2' } }],
        [assignment],
      )[0].assignment,
    ).toBeUndefined();
    expect(
      managerRows([{ ...account, account_warning: 'host_account_changed' }], [assignment])[0]
        .assignment,
    ).toBeUndefined();
  });
  it('preserves zero capacity but hides stale and unknown measurements', () => {
    expect(managerWindows(account, now).map((w) => w.remaining)).toEqual([50, 0]);
    expect(managerWindows(account, now + 600_000)).toEqual([]);
    expect(
      managerWindows({ ...account, quota_view: { ...account.quota_view, status: 'UNKNOWN' } }, now),
    ).toEqual([]);
  });
});

it('does not attach historical metrics to a different allocation or account', () => {
  const reset = new Date(now + 3_600_000).toISOString();
  const since = new Date(now - 86_400_000).toISOString();
  const metrics = [
    {
      scope_key: 'codex/opaque/1',
      provider: 'codex',
      profile: 'team',
      group: '',
      kind: '5h',
      expires_at: new Date(now + 60_000).toISOString(),
      reset_at: reset,
      mean_peak: 70,
      cycles: 4,
      assignment_since: since,
    },
  ];
  expect(managerMetric(metrics, account, '', '5h', Date.parse(reset), now, since)?.mean_peak).toBe(
    70,
  );
  expect(
    managerMetric(metrics, account, '', '5h', Date.parse(reset), now, reset)?.mean_peak,
  ).toBeUndefined();
  expect(
    managerMetric(metrics, account, '', 'weekly', Date.parse(reset), now, since),
  ).toBeUndefined();
  expect(
    managerMetric(metrics, account, '', '5h', Date.parse(reset), now + 60_000, since),
  ).toBeUndefined();
});
