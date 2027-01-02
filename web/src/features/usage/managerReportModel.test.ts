import { describe, expect, it } from 'vitest';
import {
  aggregateManagerReportAccounts,
  formatRenewalDate,
  managerReportCSV,
  managerTrendSeries,
  reportCSVCell,
  requiresCapacityReview,
  parseMonthlyCost,
  monthlyCostTotals,
  monthlyCostTotalsByOwnership,
  managerSubscriptionCSV,
  normalizeManagerSearch,
  renewalState,
  sumCostEvidence,
  type ManagerReportAccount,
} from './managerReportModel';

it('classifies renewal dates without implying payment', () => {
  const now = new Date(2026, 11, 18, 12);
  expect(renewalState('2026-12-17', now)).toBe('past');
  expect(renewalState('2027-01-17', now)).toBe('upcoming');
  expect(renewalState('2027-01-18', now)).toBe('scheduled');
  expect(renewalState('2026-02-30', now)).toBe('unknown');
});

describe('manager reports', () => {
  it('normalizes search and sort text while keeping distinct team labels separate', () => {
    expect(normalizeManagerSearch('  Platform\t   Ops  ')).toBe('platform ops');
    const groups = aggregateManagerReportAccounts(
      [
        {
          provider: 'codex',
          name: 'Account A',
          person: '',
          team: 'Platform Ops',
          plan: '',
          ownership: 'company',
          assigned_at: '',
          target_percent: null,
          windows: [],
        },
        {
          provider: 'codex',
          name: 'Account B',
          person: '',
          team: 'platform   ops',
          plan: '',
          ownership: 'company',
          assigned_at: '',
          target_percent: null,
          windows: [],
        },
      ],
      'team',
    );
    expect(groups).toHaveLength(2);
  });

  it('neutralizes spreadsheet formulas and escapes quotes', () => {
    expect(reportCSVCell(' =HYPERLINK("x")')).toBe('"\' =HYPERLINK(""x"")"');
    expect(reportCSVCell('a,b')).toBe('"a,b"');
    expect(reportCSVCell(null)).toBe('""');
  });
  it('retains no-history accounts without inventing zero usage', () => {
    const csv = managerReportCSV(
      [
        {
          provider: 'codex',
          name: 'A',
          person: 'Dev',
          team: '',
          plan: 'Pro',
          ownership: 'company',
          assigned_at: '',
          target_percent: null,
          windows: [],
        },
      ],
      ['person', 'period', 'generated', 'filter'],
      { periodDays: 90, generatedAt: '22/12/2026, 12:00', searchFilter: 'Dev' },
    );
    const line = csv.split('\r\n')[1];
    expect(line).toContain('"Dev","","codex","A","Pro","company"');
    expect(line).toContain('"90","22/12/2026, 12:00","Dev"');
    // No observations: no window row is invented (0 cycles), status stays
    // not_reported, and the cost evidence cells stay empty, never zeroed.
    expect(line).toContain('"0","","false","not_reported"');
    expect(line).not.toMatch(/,0,0,0,0,""$/);
  });
  it('requires multiple observed exhausted cycles and sample history', () => {
    const w = {
      group: '',
      kind: '5h',
      mean_peak: 90,
      max_peak: 100,
      cycles: 5,
      exhausted: 2,
      samples: 10,
      first: '',
      last: '',
    };
    expect(requiresCapacityReview(w)).toBe(true);
    expect(requiresCapacityReview({ ...w, cycles: 2 })).toBe(false);
  });
  it('keeps providers separate by team without combining currencies or inventing idle signals', () => {
    const coverage = (cycles: number, peak: number) => ({
      cycles: Array.from({ length: cycles }, (_, index) => ({
        reset_at: new Date(Date.UTC(2026, 11, 1 + index)).toISOString(),
        quarters: [peak, peak, peak, peak] as [number, number, number, number],
        peak,
        covered: true,
      })),
      covered_cycles: cycles,
      mean_peak: peak,
      idle_signal: false,
    });
    const base = {
      team: 'Platform',
      plan: 'Pro',
      ownership: 'company',
      assigned_at: '',
      target_percent: null,
      measured_cost_status: 'not_reported' as const,
    };
    const rows = [
      {
        ...base,
        provider: 'codex',
        name: 'A',
        person: 'Ana',
        subscription: { monthly_cost_minor: 1200, currency: 'USD', renewal_date: '' },
        windows: [
          {
            group: 'primary',
            kind: '5h',
            mean_peak: 20,
            max_peak: 25,
            cycles: 2,
            exhausted: 0,
            samples: 8,
            first: '',
            last: '',
            coverage: coverage(2, 29),
          },
        ],
      },
      {
        ...base,
        provider: 'claude',
        name: 'B',
        person: 'Bia',
        subscription: { monthly_cost_minor: 5000, currency: 'BRL', renewal_date: '' },
        windows: [
          {
            group: 'primary',
            kind: '5h',
            mean_peak: 40,
            max_peak: 50,
            cycles: 3,
            exhausted: 1,
            samples: 12,
            first: '',
            last: '',
            coverage: coverage(3, 29),
          },
        ],
      },
    ];
    const groups = aggregateManagerReportAccounts(rows, 'team');
    expect(groups).toHaveLength(1);
    expect(groups[0]).toMatchObject({
      dimension: 'team',
      value: 'Platform',
      accounts: 2,
      monthly_costs: [
        { currency: 'BRL', monthly_cost_minor: 5000 },
        { currency: 'USD', monthly_cost_minor: 1200 },
      ],
      unknown_costs: 0,
      measured_cost_status: 'not_reported',
      windows: [
        { provider: 'claude', cycles: 3, mean_peak: 29 },
        { provider: 'codex', cycles: 2, mean_peak: 29 },
      ],
    });
    expect(groups[0].windows.map((window) => window.coverage?.idle_signal)).toEqual([false, false]);
    expect(aggregateManagerReportAccounts(rows, 'person')).toHaveLength(2);
    expect(aggregateManagerReportAccounts(rows, 'provider').map((group) => group.value)).toEqual([
      'claude',
      'codex',
    ]);
  });

  it('does not infer a group idle signal by adding one covered cycle from each account', () => {
    const rows: ManagerReportAccount[] = Array.from({ length: 5 }, (_, index) => ({
      provider: 'codex',
      name: `Account ${index}`,
      person: `Person ${index}`,
      team: 'Platform',
      plan: 'Pro',
      ownership: 'company',
      assigned_at: '',
      target_percent: null,
      windows: [
        {
          group: 'primary',
          kind: '5h',
          mean_peak: 10,
          max_peak: 10,
          cycles: 1,
          exhausted: 0,
          samples: 4,
          first: '',
          last: '',
          coverage: { cycles: [], covered_cycles: 1, mean_peak: 10, idle_signal: false },
        },
      ],
    }));

    const [group] = aggregateManagerReportAccounts(rows, 'team');
    expect(group.windows[0].coverage).toMatchObject({ covered_cycles: 5, idle_signal: false });
  });

  it('exports cost evidence once when an account has multiple quota windows', () => {
    const row: ManagerReportAccount = {
      provider: 'codex',
      name: 'A',
      person: 'Dev',
      team: 'Platform',
      plan: 'Pro',
      ownership: 'company',
      target_percent: null,
      assigned_at: '',
      measured_cost_status: 'reported',
      cost_evidence: {
        currency: 'USD',
        observation_count: 1,
        provider_reported_microusd: 1_250_000,
        api_equivalent_microusd: 0,
        inferred_microusd: 0,
        unclassified_microusd: 0,
        reported_observations: 1,
        equivalent_observations: 0,
        inferred_observations: 0,
        unknown_observations: 0,
        sources: ['provider'],
      },
      windows: [
        {
          group: 'primary',
          kind: '5h',
          mean_peak: 40,
          max_peak: 50,
          cycles: 2,
          exhausted: 0,
          samples: 4,
          first: '',
          last: '',
        },
        {
          group: 'weekly',
          kind: '7d',
          mean_peak: 50,
          max_peak: 60,
          cycles: 1,
          exhausted: 0,
          samples: 2,
          first: '',
          last: '',
        },
      ],
    };
    const csv = managerReportCSV([row], ['header']);
    expect(csv.match(/1250000/g)).toHaveLength(1);
    expect(csv.match(/reported/g)).toHaveLength(1);
  });

  it('aggregates measured cost once per account in a team report', () => {
    const evidence = {
      currency: 'USD' as const,
      observation_count: 2,
      provider_reported_microusd: 0,
      api_equivalent_microusd: 0,
      inferred_microusd: 0,
      unclassified_microusd: 0,
      reported_observations: 1,
      equivalent_observations: 0,
      inferred_observations: 0,
      unknown_observations: 1,
      sources: ['provider'],
    };
    const row: ManagerReportAccount = {
      provider: 'codex',
      name: 'A',
      person: 'Dev',
      team: 'Platform',
      plan: 'Pro',
      ownership: 'company',
      target_percent: null,
      assigned_at: '',
      measured_cost_status: 'reported',
      cost_evidence: evidence,
      windows: [
        {
          group: 'primary',
          kind: '5h',
          mean_peak: 20,
          max_peak: 20,
          cycles: 1,
          exhausted: 0,
          samples: 4,
          first: '',
          last: '',
        },
        {
          group: 'weekly',
          kind: '7d',
          mean_peak: 30,
          max_peak: 30,
          cycles: 1,
          exhausted: 0,
          samples: 4,
          first: '',
          last: '',
        },
      ],
    };
    const [group] = aggregateManagerReportAccounts([row], 'team');
    expect(group.cost_evidence).toMatchObject({
      observation_count: 2,
      provider_reported_microusd: 0,
      reported_observations: 1,
      unknown_observations: 1,
    });
  });

  it('keeps declared monthly amounts separate by ownership and currency', () => {
    const base: Omit<ManagerReportAccount, 'ownership' | 'subscription' | 'name'> = {
      provider: 'codex',
      person: '',
      team: '',
      plan: '',
      target_percent: null,
      assigned_at: '',
      windows: [],
    };
    const totals = monthlyCostTotalsByOwnership([
      {
        ...base,
        name: 'Company BRL',
        ownership: 'company',
        subscription: { monthly_cost_minor: 1200, currency: 'BRL', renewal_date: '' },
      },
      {
        ...base,
        name: 'Personal USD',
        ownership: 'personal',
        subscription: { monthly_cost_minor: 2500, currency: 'USD', renewal_date: '' },
      },
      {
        ...base,
        name: 'Unknown EUR',
        ownership: 'unknown',
        subscription: { monthly_cost_minor: 3300, currency: 'EUR', renewal_date: '' },
      },
    ]);

    expect(totals.map(({ ownership, totals: amounts }) => [ownership, amounts])).toEqual([
      ['company', [['BRL', 1200]]],
      ['personal', [['USD', 2500]]],
      ['unknown', [['EUR', 3300]]],
    ]);
  });

  it('omits report means when no complete cycle is covered', () => {
    const row = {
      provider: 'codex',
      name: 'A',
      person: 'Dev',
      team: 'Platform',
      plan: 'Pro',
      ownership: 'company',
      assigned_at: '',
      target_percent: null,
      windows: [
        {
          group: 'primary',
          kind: '5h',
          mean_peak: null,
          max_peak: 100,
          cycles: 1,
          exhausted: 1,
          samples: 2,
          first: '',
          last: '',
          coverage: { cycles: [], covered_cycles: 0, mean_peak: null, idle_signal: false },
        },
      ],
    };
    expect(aggregateManagerReportAccounts([row], 'team')[0].windows[0].mean_peak).toBeNull();
    expect(managerReportCSV([row], ['person'])).toContain('"primary","5h","","100"');
  });

  it('drops exactly the six cost columns when the amounts are hidden', () => {
    const headers = Array.from({ length: 28 }, (_, index) => `h${index}`);
    const row = {
      person: 'Ana',
      windows: [],
      measured_cost_status: 'reported',
      cost_evidence: { provider_reported_microusd: 987654, sources: ['ledger'] },
    } as unknown as Parameters<typeof managerReportCSV>[0][number];
    const metadata = { periodDays: 30, generatedAt: 'agora', searchFilter: 'todas' };
    const lines = managerReportCSV([row], headers, metadata, false).split('\r\n');
    expect(lines[0]).not.toMatch(/"h(19|2[0-4])"/);
    expect(lines[0]).toMatch(/"h18","h25","h26","h27"$/);
    expect(lines[1].split(',')).toHaveLength(22);
    expect(lines[1]).not.toMatch(/987654|ledger|reported/);
    expect(lines[1]).toMatch(/"30","agora","todas"$/);
  });
});

it('formats renewal dates for the selected locale and keeps invalid data absent', () => {
  expect(formatRenewalDate('2027-01-17', 'pt-BR')).toBe('17/01/2027');
  expect(formatRenewalDate('2027-01-17', 'en-US')).toBe('1/17/27');
  expect(formatRenewalDate('not-a-date', 'es')).toBe('—');
});

it('keeps declared subscription amounts separate by currency and unknown distinct from zero', () => {
  expect(parseMonthlyCost('110,25')).toBe(11025);
  expect(parseMonthlyCost('0')).toBe(0);
  expect(parseMonthlyCost('')).toBeNull();
  expect(parseMonthlyCost('12.345')).toBeUndefined();
  const base = {
    provider: 'codex',
    name: 'A',
    person: 'Dev',
    team: '',
    plan: 'Pro',
    ownership: 'company',
    assigned_at: '',
    target_percent: null,
    windows: [],
  };
  const rows = [
    { ...base, subscription: { monthly_cost_minor: 1000, currency: 'USD', renewal_date: '' } },
    {
      ...base,
      subscription: { monthly_cost_minor: 5000, currency: 'BRL', renewal_date: '2027-01-17' },
    },
    { ...base, subscription: { monthly_cost_minor: 0, currency: 'BRL', renewal_date: '' } },
    { ...base },
  ];
  expect(monthlyCostTotals(rows)).toEqual({
    totals: [
      ['BRL', 5000],
      ['USD', 1000],
    ],
    unknown: 1,
  });
  const csv = managerSubscriptionCSV(rows, ['person']);
  expect(csv.split('\r\n')).toHaveLength(5);
  expect(csv).toContain('"50.00","BRL","2027-01-17"');
});

describe('cost evidence aggregation', () => {
  const account = (overrides: Partial<ManagerReportAccount>): ManagerReportAccount => ({
    provider: 'codex',
    name: 'A',
    person: 'Dev',
    team: '',
    plan: 'Pro',
    ownership: 'company',
    target_percent: null,
    assigned_at: '',
    windows: [],
    ...overrides,
  });

  const evidence = (
    overrides: Partial<NonNullable<ManagerReportAccount['cost_evidence']>>,
  ): NonNullable<ManagerReportAccount['cost_evidence']> => ({
    currency: 'USD',
    observation_count: 1,
    provider_reported_microusd: 0,
    api_equivalent_microusd: 0,
    inferred_microusd: 0,
    unclassified_microusd: 0,
    reported_observations: 0,
    equivalent_observations: 0,
    inferred_observations: 0,
    unknown_observations: 0,
    sources: [],
    ...overrides,
  });

  it('keeps the three classes separate and merges sources once', () => {
    const total = sumCostEvidence([
      account({
        cost_evidence: evidence({
          provider_reported_microusd: 1_250_000,
          reported_observations: 1,
          sources: ['price_book'],
        }),
      }),
      account({
        name: 'B',
        cost_evidence: evidence({
          api_equivalent_microusd: 500_000,
          equivalent_observations: 1,
          sources: ['provider_usage_api', 'price_book'],
        }),
      }),
      account({ name: 'C' }),
    ]);
    expect(total?.provider_reported_microusd).toBe(1_250_000);
    expect(total?.api_equivalent_microusd).toBe(500_000);
    expect(total?.inferred_microusd).toBe(0);
    expect(total?.observation_count).toBe(2);
    expect(total?.sources).toEqual(['price_book', 'provider_usage_api']);
  });

  it('returns nothing when no account carries observations', () => {
    expect(sumCostEvidence([account({}), account({ name: 'B' })])).toBeUndefined();
  });

  it('tolerates a null source list from the API', () => {
    // A nil Go slice marshals as null; aggregating it must not throw.
    const total = sumCostEvidence([
      account({
        cost_evidence: evidence({
          provider_reported_microusd: 10,
          sources: null as unknown as string[],
        }),
      }),
    ]);
    expect(total?.provider_reported_microusd).toBe(10);
    expect(total?.sources).toEqual([]);
  });
});

describe('completed-cycle trend series', () => {
  const account = (name: string, peak: number) => ({
    provider: 'codex',
    name,
    person: '',
    team: '',
    plan: '',
    ownership: 'unknown',
    target_percent: null,
    assigned_at: '',
    windows: [
      {
        group: 'primary',
        kind: '5h',
        coverage: {
          cycles: [1, 2, 3].map((day) => ({
            reset_at: `2026-12-0${day}T0${peak > 50 ? 1 : 3}:00:00Z`,
            peak,
            covered: true,
          })),
        },
      },
    ],
  });

  it('keeps each account on its own line, even with equal display names', () => {
    const rows = [account('A', 95), account('B', 5), account('B', 40)] as never;
    const series = managerTrendSeries(rows);
    expect(series.map((item) => item.account)).toEqual(['A', 'B', 'B']);
    expect(series.map((item) => item.cycles.map((cycle) => cycle.peak))).toEqual([
      [95, 95, 95],
      [5, 5, 5],
      [40, 40, 40],
    ]);
    expect(new Set(series.map((item) => item.key)).size).toBe(3);
  });
});
