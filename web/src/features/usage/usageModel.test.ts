import { describe, expect, it } from 'vitest';
import type { ProviderAccount, ProviderInfo } from '../../types';
import {
  accountQuotaState,
  capabilityLabelKey,
  displayLabelKey,
  filterAccounts,
  formatResetDescription,
  getQuotaProgressTone,
  groupAccountsByProvider,
  groupHasCapacity,
  installedProvidersWithoutAccounts,
  isAccountAuthRequired,
  isQuotaObservationCurrent,
  isQuotaProofPresent,
  parseResetDescription,
  projectUsageWindow,
  QUOTA_CLOCK_SKEW_MS,
  QUOTA_OBSERVATION_TTL_MS,
  relativeAge,
  summarizeAccounts,
  windowDurationMinutes,
  windowKindLabelKey,
  windowResetsSoon,
} from './usageModel';
import fixture from '../../../../testdata/usage-manager.json';

const base = (partial: Partial<ProviderAccount>): ProviderAccount => ({
  id: 'agy:test',
  provider: 'agy',
  profile: 'test',
  display_name: 'agy test',
  authenticated: true,
  is_default: false,
  available: true,
  quota_remaining: 0.5,
  quota_total: 1,
  rate_limited: false,
  health: 'healthy',
  last_checked: new Date().toISOString(),
  ...partial,
});

describe('usageModel', () => {
  it('lists installed OpenCode even when lifecycle is pending auth and no resource profile exists', () => {
    const providers: ProviderInfo[] = [
      {
        id: 'opencode',
        installed: true,
        version: '1.18.30',
        registration_state: 'PENDING_AUTH',
        control_level: 'TERMINAL',
        capabilities: {} as ProviderInfo['capabilities'],
      },
      {
        id: 'codex',
        installed: true,
        version: '0.154.0',
        registration_state: 'REGISTERED_AUTHENTICATED',
        control_level: 'TERMINAL',
        capabilities: {} as ProviderInfo['capabilities'],
      },
    ];
    const accounts = [
      base({
        id: 'codex:default',
        provider: 'codex',
        profile: 'default',
      }),
    ];

    expect(
      installedProvidersWithoutAccounts(providers, accounts).map((provider) => provider.id),
    ).toEqual(['opencode']);
  });

  it('does not mark account exhausted when another group still has capacity', () => {
    const account = base({
      available: true,
      avail_reasons: { exhausted_windows: ['gemini:weekly'] },
      quota_view: {
        status: 'LIVE',
        model_groups: [
          {
            name: 'Gemini',
            windows: [{ kind: 'weekly', remaining: 0 }],
          },
          {
            name: 'Claude',
            windows: [{ kind: '5h', remaining: 100 }],
          },
        ],
      },
    });
    expect(accountQuotaState(account)).toBe('confirmed');
    expect(groupHasCapacity(account.quota_view?.model_groups?.[1])).toBe(true);
  });

  it('summarizes fleet counts', () => {
    const summary = summarizeAccounts([
      base({
        available: true,
        quota_view: {
          status: 'LIVE',
          model_groups: [{ windows: [{ kind: '5h', remaining: 40 }] }],
        },
      }),
      base({
        id: 'b',
        available: false,
        avail_reasons: { exhausted_windows: ['all'] },
        quota_view: { status: 'LIVE', model_groups: [{ windows: [{ kind: '5h', remaining: 0 }] }] },
      }),
      base({
        id: 'c',
        available: false,
        avail_reasons: { unknown_quota: true },
        quota_view: { status: 'UNKNOWN' },
      }),
    ]);
    expect(summary.usable).toBe(1);
    expect(summary.exhausted).toBe(1);
    expect(summary.unknown).toBe(1);
  });

  it('returns relative age without mixing language into the status code', () => {
    const now = Date.parse('2026-09-10T20:00:00Z');
    expect(relativeAge('2026-09-10T19:59:52Z', now)).toEqual({ unit: 'seconds', count: 8 });
  });

  it('maps known English API labels and window kinds to i18n keys', () => {
    expect(displayLabelKey('OpenCode Provider')).toBe('usage.plan.opencode');
    expect(displayLabelKey('Gemini Models', 'gemini')).toBe('usage.group.gemini');
    expect(displayLabelKey(undefined, 'claude_gpt')).toBe('usage.group.claudeGpt');
    expect(displayLabelKey('ChatGPT Plus')).toBeNull();
    expect(windowKindLabelKey('weekly')).toBe('usage.window.weekly');
    expect(windowKindLabelKey('5h')).toBe('usage.window.fiveHour');
    expect(windowKindLabelKey('daily')).toBe('usage.window.daily');
    expect(windowKindLabelKey('monthly')).toBe('usage.window.monthly');
    expect(windowKindLabelKey('unknown_primary')).toBe('usage.window.unknown');
    expect(windowKindLabelKey('unknown')).toBe('usage.window.unknown');
    expect(capabilityLabelKey('cancel_turn')).toBe('usage.capability.cancel_turn');
  });

  it('parses English Codex reset strings for localized formatting', () => {
    expect(parseResetDescription('resets 03:48')).toEqual({ kind: 'sameDay', time: '03:48' });
    expect(parseResetDescription('resets 05:35 on 15 Sep')).toEqual({
      kind: 'crossDay',
      time: '05:35',
      day: 15,
      monthIndex: 8,
    });
    expect(
      formatResetDescription('resets 05:35 on 15 Sep', 'pt-BR', (key, options) =>
        key === 'usage.resetOn' ? `renova às ${options?.time} em ${options?.date}` : key,
      ),
    ).toMatch(/^renova às 05:35 em /);
  });

  it('determines if an account requires authentication', () => {
    expect(isAccountAuthRequired(base({ authenticated: true, health: 'healthy' }))).toBe(false);
    expect(isAccountAuthRequired(base({ authenticated: false, health: 'AUTH_REQUIRED' }))).toBe(
      true,
    );
    expect(
      isAccountAuthRequired(
        base({
          authenticated: true,
          eligibility: { eligible: false, reason: 'NOT_AUTHENTICATED', confidence: 'ESTIMATED' },
        }),
      ),
    ).toBe(true);
  });

  it('returns appropriate progress bar tones', () => {
    expect(getQuotaProgressTone(95)).toBe('success');
    expect(getQuotaProgressTone(50)).toBe('info');
    expect(getQuotaProgressTone(15)).toBe('warning');
    expect(getQuotaProgressTone(5)).toBe('danger');
  });

  it('filters accounts by query, provider, and status', () => {
    const fleet = [
      base({
        id: 'agy:work',
        provider: 'agy',
        profile: 'work',
        display_name: 'Work Account',
        quota_view: { account: 'work@gmail.com' },
        available: true,
        authenticated: true,
      }),
      base({
        id: 'codex:stale',
        provider: 'codex',
        profile: 'stale',
        display_name: 'Codex Work',
        quota_view: { account: 'codex@omega.net' },
        available: false,
        authenticated: false,
      }),
      base({
        id: 'claude:personal',
        provider: 'claude',
        profile: 'personal',
        available: true,
        authenticated: true,
      }),
    ];

    expect(filterAccounts(fleet, { search: 'omega' })).toHaveLength(1);
    expect(filterAccounts(fleet, { provider: 'agy' })).toHaveLength(1);
    expect(filterAccounts(fleet, { status: 'auth_required' })).toHaveLength(1);
    expect(filterAccounts(fleet, { status: 'usable' })).toHaveLength(2);
  });

  it('orders accounts within a provider by quota_projection rank_score (primary beats auxiliary)', () => {
    const grouped = groupAccountsByProvider([
      base({
        id: 'agy:aux',
        profile: 'aux',
        quota_projection: {
          truth_state: 'confirmed',
          available: true,
          primary_available: false,
          auxiliary_only: true,
          active_tier: 'auxiliary',
          rank_score: 100,
        },
      }),
      base({
        id: 'agy:prim',
        profile: 'prim',
        quota_projection: {
          truth_state: 'confirmed',
          available: true,
          primary_available: true,
          auxiliary_only: false,
          active_tier: 'primary',
          rank_score: 1050,
        },
      }),
    ]);
    expect(grouped[0].accounts.map((a) => a.profile)).toEqual(['prim', 'aux']);
    expect(accountQuotaState(grouped[0].accounts[0])).toBe('confirmed');
  });
});

describe('windowResetsSoon', () => {
  const now = Date.parse('2026-12-02T12:00:00Z');
  const at = (minutes: number) => new Date(now + minutes * 60_000).toISOString();

  it('flags quota that still has capacity and resets within the hour', () => {
    expect(windowResetsSoon({ remaining: 40, reset_time: at(20) }, now)).toBe(true);
    expect(windowResetsSoon({ remaining: 40, reset_time: at(60) }, now)).toBe(true);
  });

  it('stays quiet when the reset is far, past, unknown or there is nothing left to spend', () => {
    expect(windowResetsSoon({ remaining: 40, reset_time: at(61) }, now)).toBe(false);
    expect(windowResetsSoon({ remaining: 40, reset_time: at(-5) }, now)).toBe(false);
    expect(windowResetsSoon({ remaining: 40 }, now)).toBe(false);
    expect(windowResetsSoon({ remaining: 0, reset_time: at(10) }, now)).toBe(false);
    expect(windowResetsSoon({ remaining: 40, reset_time: 'not-a-date' }, now)).toBe(false);
  });
});

// The shared fixture keeps the Web projection comparable with the TUI, CLI
// JSON and Manager projections exercised by task 03/05 in the same instant.
const fixtureAt = Date.parse(fixture.clock);

const scenarioWindow = (id: string, index = 0) => {
  const scenario = fixture.scenarios.find((entry) => entry.id === id);
  if (!scenario) throw new Error(`Missing scenario ${id}`);
  const window = scenario.windows[index];
  return {
    kind: window.kind,
    remaining: window.remaining_percent ?? undefined,
    reset_time: new Date(fixtureAt + window.reset_offset_seconds * 1000).toISOString(),
    status: scenario.status,
  };
};

describe('projectUsageWindow', () => {
  it('keeps a measured zero distinct from an absent percentage', () => {
    // The fixture carries its own clock; pass it explicitly so the projection
    // never depends on the wall clock of the machine running the tests.
    expect(projectUsageWindow(scenarioWindow('zero_and_weekly_80'), { now: fixtureAt })).toEqual({
      state: 'measured',
      remaining: 0,
      limited: false,
    });
    expect(projectUsageWindow(scenarioWindow('zero_and_weekly_80', 1), { now: fixtureAt })).toEqual(
      {
        state: 'measured',
        remaining: 80,
        limited: false,
      },
    );
    expect(projectUsageWindow(scenarioWindow('null_percent'), { now: fixtureAt })).toEqual({
      state: 'unmeasured',
      remaining: null,
      limited: false,
    });
    expect(projectUsageWindow(scenarioWindow('negative_percent'), { now: fixtureAt })).toEqual({
      state: 'unmeasured',
      remaining: null,
      limited: false,
    });
  });

  it('reports a passed reset as expired evidence, never as capacity', () => {
    expect(projectUsageWindow(scenarioWindow('reset_in_past'), { now: fixtureAt })).toEqual({
      state: 'expired',
      remaining: null,
      limited: false,
    });
  });

  it('does not present an expired observation as a current percentage', () => {
    const window = scenarioWindow('zero_and_weekly_80', 1);
    const old = new Date(fixtureAt - 3_600_000).toISOString();
    expect(
      projectUsageWindow(window, { now: fixtureAt, status: 'CACHED', fetchedAt: old }),
    ).toEqual({
      state: 'expired',
      remaining: null,
      limited: false,
    });
    expect(groupHasCapacity({ windows: [window] }, fixtureAt, 'CACHED', old)).toBe(false);
    expect(
      projectUsageWindow(window, { now: fixtureAt, status: 'ESTIMATED', fetchedAt: old }).state,
    ).toBe('expired');
    expect(
      projectUsageWindow(window, { now: fixtureAt, status: 'LIVE', fetchedAt: '' }).state,
    ).toBe('unmeasured');
    expect(
      projectUsageWindow(window, { now: fixtureAt, status: 'RATE_LIMITED', fetchedAt: old }),
    ).toEqual({
      state: 'limited',
      remaining: null,
      limited: true,
    });
  });

  it('keeps the explicit limitation and never invents the percentage', () => {
    expect(
      projectUsageWindow(scenarioWindow('rate_limited_with_percent'), { now: fixtureAt }),
    ).toEqual({
      state: 'measured',
      remaining: 0,
      limited: true,
    });
    expect(
      projectUsageWindow(scenarioWindow('rate_limited_without_percent'), { now: fixtureAt }),
    ).toEqual({
      state: 'limited',
      remaining: null,
      limited: true,
    });
  });

  it('treats unlimited as explicit evidence only', () => {
    expect(projectUsageWindow({ kind: '5h', status: 'UNLIMITED' }, { now: fixtureAt })).toEqual({
      state: 'unlimited',
      remaining: null,
      limited: false,
    });
    expect(projectUsageWindow({ kind: 'unlimited' }, { now: fixtureAt })).toMatchObject({
      state: 'unlimited',
    });
    // A passed reset retires the claim, including an explicit unlimited marker.
    expect(
      projectUsageWindow(
        { kind: 'unlimited', reset_time: new Date(fixtureAt - 1_000).toISOString() },
        { now: fixtureAt },
      ),
    ).toEqual({ state: 'expired', remaining: null, limited: false });
    // UNKNOWN is opaque evidence, never an inferred unlimited plan.
    expect(
      projectUsageWindow({ kind: 'unknown', remaining: 0, status: 'UNKNOWN' }, { now: fixtureAt }),
    ).toEqual({ state: 'unmeasured', remaining: null, limited: false });
  });

  it('parses custom minute durations reported by the provider', () => {
    expect(windowDurationMinutes('window_90m')).toBe(90);
    expect(windowDurationMinutes('minutes_1440')).toBe(1440);
    expect(windowDurationMinutes('WINDOW_30M')).toBe(30);
    expect(windowDurationMinutes('5h')).toBeNull();
    expect(windowDurationMinutes('weekly')).toBeNull();
    expect(windowDurationMinutes('unknown')).toBeNull();
  });

  it('counts group capacity only from measured, unexpired windows', () => {
    expect(groupHasCapacity({ windows: [scenarioWindow('reset_in_past')] }, fixtureAt)).toBe(false);
    expect(groupHasCapacity({ windows: [scenarioWindow('null_percent')] }, fixtureAt)).toBe(false);
    expect(
      groupHasCapacity(
        {
          windows: [scenarioWindow('zero_and_weekly_80'), scenarioWindow('zero_and_weekly_80', 1)],
        },
        fixtureAt,
      ),
    ).toBe(false);
    expect(
      groupHasCapacity({ windows: [{ kind: 'unlimited', status: 'UNLIMITED' }] }, fixtureAt),
    ).toBe(true);
    expect(
      groupHasCapacity(
        { windows: [scenarioWindow('null_percent'), scenarioWindow('zero_and_weekly_80', 1)] },
        fixtureAt,
      ),
    ).toBe(false);
    expect(
      groupHasCapacity(
        { windows: [scenarioWindow('zero_and_weekly_80', 1)] },
        fixtureAt,
        'RATE_LIMITED',
      ),
    ).toBe(false);
  });

  it('keeps the account summary aligned with window validity', () => {
    const expiredOnly = base({
      available: true,
      quota_view: {
        status: 'LIVE',
        model_groups: [{ windows: [scenarioWindow('reset_in_past')] }],
      },
    });
    expect(accountQuotaState(expiredOnly, fixtureAt)).toBe('unknown');
  });
});

describe('quota observation validity', () => {
  it('mirrors the backend routing TTL of five minutes', () => {
    expect(QUOTA_OBSERVATION_TTL_MS).toBe(300_000);
    const fetched = new Date(fixtureAt - 299_000).toISOString();
    expect(isQuotaObservationCurrent(fetched, fixtureAt)).toBe(true);
    const stale = new Date(fixtureAt - QUOTA_OBSERVATION_TTL_MS - 1_000).toISOString();
    // Backend parity: DefaultTTL is inclusive (invalid only when age > TTL).
    const atTtl = new Date(fixtureAt - QUOTA_OBSERVATION_TTL_MS).toISOString();
    expect(isQuotaObservationCurrent(atTtl, fixtureAt)).toBe(true);
    const pastTtl = new Date(fixtureAt - QUOTA_OBSERVATION_TTL_MS - 1).toISOString();
    expect(isQuotaObservationCurrent(pastTtl, fixtureAt)).toBe(false);
    expect(isQuotaObservationCurrent(stale, fixtureAt)).toBe(false);
  });

  it('tolerates one minute of clock skew like the backend', () => {
    expect(QUOTA_CLOCK_SKEW_MS).toBe(60_000);
    const skewed = new Date(fixtureAt + QUOTA_CLOCK_SKEW_MS).toISOString();
    expect(isQuotaObservationCurrent(skewed, fixtureAt)).toBe(true);
    const tooNew = new Date(fixtureAt + QUOTA_CLOCK_SKEW_MS + 1_000).toISOString();
    expect(isQuotaObservationCurrent(tooNew, fixtureAt)).toBe(false);
    expect(isQuotaObservationCurrent(undefined, fixtureAt)).toBe(false);
    expect(isQuotaObservationCurrent('not-a-date', fixtureAt)).toBe(false);
  });
});

describe('accountQuotaState over time', () => {
  const resetAt = fixtureAt + 30 * 60_000;
  const liveWithProjection = (resetTime: string, fetchedAt: string) =>
    base({
      available: true,
      quota_projection: {
        truth_state: 'confirmed',
        available: true,
        primary_available: true,
        auxiliary_only: false,
        rank_score: 100,
      },
      quota_view: {
        status: 'LIVE',
        fetched_at: fetchedAt,
        model_groups: [{ windows: [{ kind: 'weekly', remaining: 85, reset_time: resetTime }] }],
      },
    });

  it('keeps a stored confirmation while its proof is still present', () => {
    const accountState = liveWithProjection(
      new Date(resetAt).toISOString(),
      new Date(fixtureAt).toISOString(),
    );
    expect(isQuotaProofPresent(accountState, fixtureAt)).toBe(true);
    expect(accountQuotaState(accountState, fixtureAt)).toBe('confirmed');
  });

  it('stops confirming once the observed window resets', () => {
    const afterReset = liveWithProjection(
      new Date(resetAt).toISOString(),
      new Date(fixtureAt).toISOString(),
    );
    expect(isQuotaProofPresent(afterReset, resetAt)).toBe(false);
    // The stored projection said "confirmed" before the rollover; the passed
    // reset retires that evidence instead of keeping a fresh badge.
    expect(accountQuotaState(afterReset, resetAt)).toBe('unknown');
  });

  it('keeps reset reprobe stale even when another window remains usable', () => {
    const sample = base({
      available: true,
      quota_projection: {
        truth_state: 'stale',
        available: true,
        primary_available: true,
        auxiliary_only: false,
        rank_score: 100,
        needs_reset_reprobe: true,
      },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(fixtureAt).toISOString(),
        model_groups: [
          {
            windows: [
              { kind: '5h', remaining: 85, reset_time: new Date(fixtureAt - 1).toISOString() },
            ],
          },
          {
            windows: [
              {
                kind: 'weekly',
                remaining: 80,
                reset_time: new Date(fixtureAt + 3000).toISOString(),
              },
            ],
          },
        ],
      },
    });
    expect(accountQuotaState(sample, fixtureAt)).toBe('stale');
    expect(accountQuotaState(sample, fixtureAt + 3000)).toBe('unknown');
  });

  it('downgrades a stored confirmation once the sample passes the TTL', () => {
    const accountState = liveWithProjection(
      new Date(resetAt).toISOString(),
      new Date(fixtureAt).toISOString(),
    );
    expect(accountQuotaState(accountState, fixtureAt + QUOTA_OBSERVATION_TTL_MS)).toBe('confirmed');
    expect(accountQuotaState(accountState, fixtureAt + QUOTA_OBSERVATION_TTL_MS + 1)).toBe('stale');
  });

  it('keeps explicit limits and exhaustion independent of the sample age', () => {
    const blocked = base({
      available: false,
      rate_limited: true,
      quota_view: {
        status: 'RATE_LIMITED',
        fetched_at: new Date(fixtureAt - 3_600_000).toISOString(),
        model_groups: [{ windows: [{ kind: '5h', remaining: 0 }] }],
      },
    });
    expect(accountQuotaState(blocked, fixtureAt)).toBe('blocked');
    const exhausted = base({
      available: false,
      avail_reasons: { exhausted_windows: ['weekly'] },
      quota_view: {
        status: 'CACHED',
        fetched_at: new Date(fixtureAt - 3_600_000).toISOString(),
        model_groups: [{ windows: [{ kind: 'weekly', remaining: 0 }] }],
      },
    });
    expect(accountQuotaState(exhausted, fixtureAt)).toBe('exhausted');
  });
});
