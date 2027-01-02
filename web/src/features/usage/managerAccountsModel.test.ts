import { describe, expect, it } from 'vitest';
import type { ManagerAssignment, ManagerWindowMetric } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import {
  managerMetric,
  managerRows,
  managerSync,
  managerWindows,
  rebaseManagerDraft,
} from './managerAccountsModel';
import fixture from '../../../../testdata/usage-manager.json';

const now = Date.parse('2026-12-17T12:00:00Z');
const account: ManagerProviderResource = {
  id: 'codex:team',
  provider: 'codex',
  profile: 'team',
  display_name: 'Team',
  authenticated: true,
  rate_limited: false,
  identity_verified: true,
  account_scope: {
    provider_id: 'codex',
    profile_id: 'team',
    account_id: 'opaque',
    identity_version: '1',
  },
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
      managerRows([{ ...account, identity_verified: false }], [assignment])[0].assignment,
    ).toBeUndefined();
  });
  it('preserves zero capacity but hides stale and unknown measurements', () => {
    expect(managerWindows(account, now).map((w) => w.remaining)).toEqual([50, 0]);
    expect(managerWindows(account, now + 600_000)).toEqual([]);
    expect(
      managerWindows({ ...account, quota_view: { ...account.quota_view, status: 'UNKNOWN' } }, now),
    ).toEqual([]);
  });
  it('keeps measured rate limits and rejects invalid percentages', () => {
    const limited = { ...account, quota_view: { ...account.quota_view, status: 'RATE_LIMITED' } };
    expect(managerWindows(limited, now).map((w) => w.remaining)).toEqual([50, 0]);
    const invalid = {
      ...account,
      quota_view: {
        ...account.quota_view,
        model_groups: [{ windows: [{ kind: '5h', remaining: -1 }] }],
      },
    };
    expect(managerWindows(invalid, now)).toEqual([]);
  });
  it('counts aliases of a verified account once', () => {
    const alias = {
      ...account,
      id: 'alias',
      profile: 'alias',
      account_scope: { ...account.account_scope, profile_id: 'alias' },
    };
    expect(managerRows([account, alias], [assignment])).toHaveLength(1);
  });
  it('prefers an authenticated alias regardless of input order', () => {
    const disconnected = {
      ...account,
      profile: 'alias',
      authenticated: false,
      account_scope: { ...account.account_scope, profile_id: 'alias' },
    };
    expect(managerRows([disconnected, account], [assignment])[0].account.profile).toBe('team');
    expect(managerRows([account, disconnected], [assignment])[0].account.profile).toBe('team');
  });
  it('merges complementary alias windows by verified scope and reset, preferring newer samples', () => {
    const reset = new Date(now + 60 * 60_000).toISOString();
    const otherReset = new Date(now + 2 * 60 * 60_000).toISOString();
    const weeklyReset = new Date(now + 7 * 24 * 60 * 60_000).toISOString();
    const older: ManagerProviderResource = {
      ...account,
      profile: 'older-alias',
      account_scope: { ...account.account_scope, profile_id: 'older-alias' },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(now - 120_000).toISOString(),
        model_groups: [
          {
            key: 'primary',
            name: 'Primary',
            windows: [
              { kind: '5h', remaining: 25, reset_time: reset },
              { kind: '5h', remaining: 10, reset_time: otherReset },
              { kind: 'weekly', remaining: 75, reset_time: weeklyReset },
            ],
          },
        ],
      },
    };
    const newer: ManagerProviderResource = {
      ...account,
      profile: 'newer-alias',
      account_scope: { ...account.account_scope, profile_id: 'newer-alias' },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(now - 30_000).toISOString(),
        model_groups: [
          {
            key: 'primary',
            name: 'Primary',
            windows: [
              { kind: '5h', remaining: 80, reset_time: reset },
              {
                kind: 'daily',
                remaining: 65,
                reset_time: new Date(now + 24 * 60 * 60_000).toISOString(),
              },
            ],
          },
        ],
      },
    };
    const rows = managerRows([older, newer], [assignment], now);
    expect(rows).toHaveLength(1);
    expect(rows[0].account.profile).toBe('newer-alias');
    expect(rows[0].windows.map((window) => [window.kind, window.remaining])).toEqual([
      ['5h', 80],
      ['5h', 10],
      ['weekly', 75],
      ['daily', 65],
    ]);
    expect(rows[0].windows[0].reset).not.toBe(rows[0].windows[1].reset);
  });
  it('rebases a draft to a newer revision without replacing the edited person or team', () => {
    const draft = { ...assignment, assigned_to: 'Ana', team: 'New team', revision: 2 };
    const latest = { ...assignment, assigned_to: 'Bia', team: 'Platform', revision: 5 };
    expect(rebaseManagerDraft(draft, latest)).toMatchObject({
      assigned_to: 'Ana',
      team: 'New team',
      revision: 5,
    });
  });
  it('keeps two simultaneous drafts of one scope separate until each saves', () => {
    const base = { ...assignment, revision: 1 };
    const personDraft = { ...base, assigned_to: 'Ana' };
    const teamDraft = { ...base, team: 'Platform' };
    // Session A saves the person first. Session B's draft is untouched by the
    // synchronization and only learns about the newer revision.
    const serverAfterA = { ...personDraft, revision: 2 };
    const sync = managerSync([serverAfterA], teamDraft);
    expect(sync.assignments).toEqual([serverAfterA]);
    expect(sync.conflict).toEqual(serverAfterA);
    expect(teamDraft).toMatchObject({ assigned_to: 'Dev', team: 'Platform' });
    // Keeping the draft adopts the server revision and preserves B's team
    // edit; the notice exposed A's person so the user can load it instead.
    const rebased = rebaseManagerDraft(teamDraft, serverAfterA);
    expect(rebased).toMatchObject({ assigned_to: 'Dev', team: 'Platform', revision: 2 });
    expect(managerSync([serverAfterA], rebased).conflict).toBeUndefined();
  });
  it('reports a removed draft and ignores a synchronization without a draft', () => {
    expect(managerSync([], { ...assignment, revision: 3 }).removed).toBe(true);
    expect(managerSync([assignment], undefined)).toEqual({
      assignments: [assignment],
      conflict: undefined,
      removed: false,
    });
  });
  it('does not report a never-saved allocation as removed', () => {
    expect(managerSync([], { ...assignment, revision: 0 }).removed).toBe(false);
  });
  it('prefers the latest valid measurement over a newer limited marker of the same cycle', () => {
    const reset = new Date(now + 60 * 60_000).toISOString();
    const measured: ManagerProviderResource = {
      ...account,
      profile: 'measured',
      account_scope: { ...account.account_scope, profile_id: 'measured' },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(now - 120_000).toISOString(),
        model_groups: [
          {
            key: 'primary',
            name: 'Primary',
            windows: [{ kind: '5h', remaining: 40, reset_time: reset }],
          },
        ],
      },
    };
    const limited: ManagerProviderResource = {
      ...account,
      profile: 'limited',
      account_scope: { ...account.account_scope, profile_id: 'limited' },
      rate_limited: true,
      quota_view: {
        status: 'RATE_LIMITED',
        fetched_at: new Date(now - 30_000).toISOString(),
        model_groups: [
          { key: 'primary', name: 'Primary', windows: [{ kind: '5h', reset_time: reset }] },
        ],
      },
    };
    for (const pair of [
      [measured, limited],
      [limited, measured],
    ]) {
      const windows = managerRows(pair, [assignment], now)[0].windows;
      expect(windows).toHaveLength(1);
      expect(windows[0].remaining).toBe(40);
      expect(windows[0].limited).toBe(true);
    }
  });
  it('never collapses two resets of one dimension into a single window', () => {
    const first = new Date(now + 60 * 60_000).toISOString();
    const second = new Date(now + 2 * 60 * 60_000).toISOString();
    const windows = managerWindows(
      {
        ...account,
        quota_view: {
          status: 'LIVE',
          fetched_at: new Date(now).toISOString(),
          model_groups: [
            {
              key: 'primary',
              name: 'Primary',
              windows: [
                { kind: '5h', remaining: 80, reset_time: first },
                { kind: '5h', remaining: 10, reset_time: second },
              ],
            },
          ],
        },
      },
      now,
    );
    expect(windows.map((window) => window.reset)).toEqual([Date.parse(first), Date.parse(second)]);
    expect(new Set(windows.map((window) => window.key)).size).toBe(2);
  });
  it('does not merge unverified profiles that share an account email', () => {
    const withEmail = {
      ...account,
      quota_view: { ...account.quota_view, account: 'dev@example.test' },
    };
    const unverified: ManagerProviderResource = {
      ...withEmail,
      id: 'codex:unverified',
      profile: 'unverified',
      identity_verified: false,
      account_scope: undefined,
    };
    const rows = managerRows([withEmail, unverified], [assignment], now);
    expect(rows).toHaveLength(2);
    expect(rows[1].assignment).toBeUndefined();
    const partial: ManagerProviderResource = {
      ...withEmail,
      id: 'codex:partial',
      profile: 'partial',
      account_scope: { provider_id: 'codex', account_id: 'opaque' },
    };
    expect(managerRows([withEmail, partial], [assignment], now)).toHaveLength(2);
  });
  it('never lets an expired newer metric hide a valid older measurement', () => {
    const reset = new Date(now + 60 * 60_000).toISOString();
    const since = new Date(now - 86_400_000).toISOString();
    const valid: ManagerWindowMetric = {
      scope_key: 'codex/opaque/1',
      provider: 'codex',
      profile: 'older-alias',
      group: '',
      kind: '5h',
      expires_at: new Date(now + 60_000).toISOString(),
      reset_at: reset,
      mean_peak: 40,
      cycles: 2,
      assignment_since: since,
    };
    const expired: ManagerWindowMetric = {
      ...valid,
      expires_at: new Date(now - 1_000).toISOString(),
      mean_peak: 90,
      cycles: 9,
    };
    expect(
      managerMetric([valid, expired], account, '', '5h', Date.parse(reset), now, since)?.mean_peak,
    ).toBe(40);
    // A window without a provable cycle cannot borrow reset-bound evidence.
    expect(managerMetric([valid], account, '', '5h', undefined, now, since)).toBeUndefined();
  });

  it('projects shared diagnostic observations without inventing capacity', () => {
    const at = Date.parse(fixture.clock);
    const windowsFor = (id: string) => {
      const scenario = fixture.scenarios.find((entry) => entry.id === id);
      if (!scenario) throw new Error(`Missing scenario ${id}`);
      return managerWindows(
        {
          ...account,
          quota_view: {
            status: scenario.status,
            fetched_at: new Date(at - scenario.cache_age_seconds * 1000).toISOString(),
            model_groups: scenario.windows.map((window) => ({
              key: window.group,
              windows: [
                {
                  kind: window.kind,
                  remaining: window.remaining_percent ?? undefined,
                  reset_time: new Date(at + window.reset_offset_seconds * 1000).toISOString(),
                },
              ],
            })),
          },
        },
        at,
      );
    };
    expect(windowsFor('zero_and_weekly_80').map((window) => window.remaining)).toEqual([0, 80]);
    expect(windowsFor('independent_group_usable').map((window) => window.group)).toEqual([
      'primary_pool',
      'independent_pool',
    ]);
    for (const id of ['reset_in_past', 'cache_one_hour', 'negative_percent', 'null_percent']) {
      expect(windowsFor(id)).toEqual([]);
    }
    expect(windowsFor('rate_limited_with_percent').map((window) => window.remaining)).toEqual([0]);
    expect(windowsFor('rate_limited_without_percent')).toMatchObject([
      { remaining: null, limited: true },
    ]);
  });

  it('uses shared identities to deduplicate aliases without merging a replacement', () => {
    const [first, alias] = fixture.accounts;
    const replacement = fixture.scenarios.find((entry) => entry.id === 'identity_switch');
    if (!replacement?.account_id || !replacement.identity_version) {
      throw new Error('Missing replacement identity');
    }
    const fromFixture = (item: typeof first): ManagerProviderResource => ({
      ...account,
      id: `${item.provider}:${item.profile}`,
      provider: item.provider,
      profile: item.profile,
      account_scope: {
        provider_id: item.provider,
        profile_id: item.profile,
        account_id: item.account_id,
        identity_version: item.identity_version,
      },
    });
    const original = fromFixture(first);
    const changed = {
      ...original,
      account_scope: {
        provider_id: first.provider,
        profile_id: first.profile,
        account_id: replacement.account_id,
        identity_version: replacement.identity_version,
      },
    };
    expect(managerRows([original, fromFixture(alias)], [])).toHaveLength(1);
    expect(managerRows([original, changed], [])).toHaveLength(2);
  });

  it('does not attach historical metrics to a different allocation or account', () => {
    const reset = new Date(now + 3_600_000).toISOString();
    const since = new Date(now - 86_400_000).toISOString();
    const metrics: ManagerWindowMetric[] = [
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
    expect(
      managerMetric(metrics, account, '', '5h', Date.parse(reset), now, since)?.mean_peak,
    ).toBe(70);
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

  it('attaches a current metric from another alias of the same verified identity', () => {
    const reset = new Date(now + 3_600_000).toISOString();
    const alias = { ...account, profile: 'older-alias' };
    const metrics = [
      {
        scope_key: 'codex/opaque/1',
        provider: 'codex',
        profile: 'older-alias',
        group: '',
        kind: '5h',
        expires_at: new Date(now + 60_000).toISOString(),
        reset_at: reset,
        mean_peak: 70,
        cycles: 4,
        assignment_since: assignment.assigned_at ?? '',
        forecast: {
          status: 'RISING' as const,
          confidence: 'MEDIUM' as const,
          samples: 4,
          used_per_hour: 1,
          projected_used_at_reset: 80,
          reset_at: reset,
        },
      },
    ];
    expect(
      managerMetric(metrics, account, '', '5h', Date.parse(reset), now)?.forecast
        ?.projected_used_at_reset,
    ).toBe(80);
    expect(
      managerMetric(
        metrics,
        { ...alias, account_scope: { ...account.account_scope, identity_version: '2' } },
        '',
        '5h',
        Date.parse(reset),
        now,
      ),
    ).toBeUndefined();
  });

  // Reconciled with internal/core/quota DefaultTTL: the Manager must not present
  // 10-minute-old evidence as current capacity while the projection calls it stale.
  it('reconciles the manager cutoff with the backend routing TTL', () => {
    const fresh = {
      ...account,
      quota_view: { ...account.quota_view, fetched_at: new Date(now - 299_000).toISOString() },
    };
    expect(managerWindows(fresh, now)).toHaveLength(2);
    // The backend rejects only observations older than DefaultTTL (age > TTL),
    // so the exact boundary is still current evidence.
    const atTtl = {
      ...account,
      quota_view: { ...account.quota_view, fetched_at: new Date(now - 300_000).toISOString() },
    };
    expect(managerWindows(atTtl, now)).toHaveLength(2);
    const pastTtl = {
      ...account,
      quota_view: { ...account.quota_view, fetched_at: new Date(now - 300_001).toISOString() },
    };
    expect(managerWindows(pastTtl, now)).toEqual([]);
    const older = {
      ...account,
      quota_view: { ...account.quota_view, fetched_at: new Date(now - 600_000).toISOString() },
    };
    expect(managerWindows(older, now)).toEqual([]);
  });

  it('tolerates one minute of clock skew and rejects a newer observation beyond it', () => {
    const skewed = {
      ...account,
      quota_view: { ...account.quota_view, fetched_at: new Date(now + 60_000).toISOString() },
    };
    expect(managerWindows(skewed, now)).toHaveLength(2);
    const tooNew = {
      ...account,
      quota_view: { ...account.quota_view, fetched_at: new Date(now + 90_000).toISOString() },
    };
    expect(managerWindows(tooNew, now)).toEqual([]);
    expect(
      managerWindows({ ...account, quota_view: { ...account.quota_view, fetched_at: '' } }, now),
    ).toEqual([]);
  });

  it('never records an explicitly unlimited window as measured capacity', () => {
    const unlimited = {
      ...account,
      quota_view: {
        ...account.quota_view,
        model_groups: [{ windows: [{ kind: 'unlimited', remaining: 100 }] }],
      },
    };
    expect(managerWindows(unlimited, now)).toMatchObject([{ remaining: null }]);
    const markedByStatus = {
      ...account,
      quota_view: {
        ...account.quota_view,
        model_groups: [{ windows: [{ kind: '5h', remaining: 100, status: 'UNLIMITED' }] }],
      },
    };
    expect(managerWindows(markedByStatus, now)).toMatchObject([{ remaining: null }]);
  });
});
