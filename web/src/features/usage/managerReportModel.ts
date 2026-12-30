import type { ManagerSubscription } from '../../types';
import { asStringArray } from '../../lib/safeArray';

export interface ManagerReportWindow {
  provider?: string;
  group: string;
  kind: string;
  mean_peak: number | null;
  max_peak: number;
  cycles: number;
  exhausted: number;
  samples: number;
  first: string;
  last: string;
  coverage?: ManagerCycleCoverage;
}

export interface ManagerCycleHeatmap {
  reset_at: string;
  quarters: [number | null, number | null, number | null, number | null];
  peak?: number | null;
  covered: boolean;
}

export interface ManagerCycleCoverage {
  cycles: ManagerCycleHeatmap[];
  covered_cycles: number;
  mean_peak: number | null;
  idle_signal: boolean;
  idle_signal_cycles?: number;
  idle_signal_accounts?: number;
}

export interface ManagerTrendCycle {
  reset_at: string;
  peak: number | null;
  covered: boolean;
}

export interface ManagerTrendSeries {
  key: string;
  account: string;
  provider: string;
  group: string;
  kind: string;
  cycles: ManagerTrendCycle[];
}

export interface ManagerCostEvidence {
  currency: 'USD';
  observation_count: number;
  provider_reported_microusd: number;
  api_equivalent_microusd: number;
  inferred_microusd: number;
  unclassified_microusd: number;
  reported_observations: number;
  equivalent_observations: number;
  inferred_observations: number;
  unknown_observations: number;
  sources: string[];
}

export interface ManagerReportAccount {
  provider: string;
  name: string;
  connected?: boolean;
  observed_at?: string;
  person: string;
  team: string;
  plan: string;
  ownership: string;
  target_percent: number | null;
  assigned_at: string;
  subscription?: ManagerSubscription;
  windows: ManagerReportWindow[];
  cost_evidence?: ManagerCostEvidence;
  measured_cost_status?: 'reported' | 'not_reported' | 'partial';
}

export type ManagerReportDimension = 'person' | 'team' | 'provider';

export interface ManagerReportAggregate {
  dimension: ManagerReportDimension;
  value: string;
  accounts: number;
  windows: ManagerReportWindow[];
  monthly_costs: Array<{ currency: string; monthly_cost_minor: number }>;
  unknown_costs: number;
  measured_cost_status: 'reported' | 'not_reported' | 'partial';
  cost_evidence?: ManagerCostEvidence;
}

export interface ManagerReport {
  days: 7 | 30 | 90;
  generated_at: string;
  accounts: ManagerReportAccount[];
  manual_accounts?: ManagerReportAccount[];
  unattributed_cost?: ManagerCostEvidence;
  pre_attribution_cost?: ManagerCostEvidence;
}

export interface ManagerReportCsvMetadata {
  periodDays: number;
  generatedAt: string;
  searchFilter: string;
}

export const requiresCapacityReview = (w: ManagerReportWindow) =>
  w.cycles >= 5 && w.exhausted >= 2 && w.exhausted / w.cycles >= 0.2;

export function normalizeManagerSearch(value: string): string {
  return value.normalize('NFKC').trim().replace(/\s+/gu, ' ').toLocaleLowerCase();
}

// The three evidence classes are summed separately on purpose. A provider
// amount is measured spend; an API-equivalent estimate is a price-book
// translation; an inferred amount is neither. Adding them into one number
// would create a bill nobody sent, so the caller decides what to display.
export function sumCostEvidence(rows: ManagerReportAccount[]): ManagerCostEvidence | undefined {
  const sum: ManagerCostEvidence = {
    currency: 'USD',
    observation_count: 0,
    provider_reported_microusd: 0,
    api_equivalent_microusd: 0,
    inferred_microusd: 0,
    unclassified_microusd: 0,
    reported_observations: 0,
    equivalent_observations: 0,
    inferred_observations: 0,
    unknown_observations: 0,
    sources: [],
  };
  const sources = new Set<string>();
  for (const row of rows) {
    const evidence = row.cost_evidence;
    if (!evidence || evidence.observation_count <= 0) continue;
    sum.observation_count += evidence.observation_count;
    sum.provider_reported_microusd += evidence.provider_reported_microusd;
    sum.api_equivalent_microusd += evidence.api_equivalent_microusd;
    sum.inferred_microusd += evidence.inferred_microusd;
    sum.unclassified_microusd += evidence.unclassified_microusd;
    sum.reported_observations += evidence.reported_observations;
    sum.equivalent_observations += evidence.equivalent_observations;
    sum.inferred_observations += evidence.inferred_observations;
    sum.unknown_observations += evidence.unknown_observations;
    for (const source of asStringArray(evidence.sources)) sources.add(source);
  }
  if (sum.observation_count === 0) return undefined;
  sum.sources = [...sources].sort();
  return sum;
}

// Spreadsheet-safe encoding, including leading whitespace before formulas.
export function reportCSVCell(value: string | number | null | undefined): string {
  const raw = String(value ?? '');
  const safe = /^[\s\uFEFF]*[=+\-@]/.test(raw) || /^[\t\r\n]/.test(raw) ? "'" + raw : raw;
  return '"' + safe.replaceAll('"', '""') + '"';
}

export function formatRenewalDate(value: string, locale: string): string {
  const source = /^\d{4}-\d{2}-\d{2}$/.test(value) ? `${value}T00:00:00` : value;
  const timestamp = Date.parse(source);
  return Number.isFinite(timestamp)
    ? new Intl.DateTimeFormat(locale, { dateStyle: 'short' }).format(timestamp)
    : '—';
}

/** Position of the six cost columns, from the cost status to its sources. */
const COST_COLUMNS = { first: 19, last: 24 };

export function managerReportCSV(
  rows: ManagerReportAccount[],
  headers: string[],
  metadata?: ManagerReportCsvMetadata,
  includeCosts = true,
): string {
  const output: (string | number | null)[][] = [headers];
  // Ledger amounts are microUSD. They are exported separately from the
  // declared subscription amount because they prove different things.
  const costCells = (a: ManagerReportAccount) => {
    const e = a.cost_evidence;
    return [
      e?.provider_reported_microusd ?? '',
      e?.api_equivalent_microusd ?? '',
      e?.inferred_microusd ?? '',
      e?.unclassified_microusd ?? '',
      (e?.sources ?? []).join(';'),
    ];
  };
  for (const a of rows) {
    const common = [a.person, a.team, a.provider, a.name, a.plan, a.ownership, a.target_percent];
    if (!a.windows.length) {
      output.push([
        ...common,
        '',
        '',
        '',
        '',
        '',
        '',
        '',
        '',
        '',
        0,
        '',
        'false',
        a.measured_cost_status ?? 'not_reported',
        ...costCells(a),
        ...(metadata ? [metadata.periodDays, metadata.generatedAt, metadata.searchFilter] : []),
      ]);
    }
    for (const [windowIndex, w] of a.windows.entries()) {
      const includeCostEvidence = windowIndex === 0;
      output.push([
        ...common,
        w.group,
        w.kind,
        w.mean_peak,
        w.max_peak,
        w.cycles,
        w.exhausted,
        w.samples,
        w.first,
        w.last,
        w.coverage?.covered_cycles ?? 0,
        w.coverage?.mean_peak ?? '',
        w.coverage?.idle_signal ? 'true' : 'false',
        includeCostEvidence ? (a.measured_cost_status ?? 'not_reported') : '',
        ...(includeCostEvidence ? costCells(a) : ['', '', '', '', '']),
        ...(metadata ? [metadata.periodDays, metadata.generatedAt, metadata.searchFilter] : []),
      ]);
    }
  }
  const visible = includeCosts
    ? output
    : output.map((row) =>
        row.filter((_, index) => index < COST_COLUMNS.first || index > COST_COLUMNS.last),
      );
  return '\uFEFF' + visible.map((row) => row.map(reportCSVCell).join(',')).join('\r\n');
}

export function aggregateManagerReportAccounts(
  rows: ManagerReportAccount[],
  dimension: ManagerReportDimension,
): ManagerReportAggregate[] {
  interface WindowAccumulator {
    window: ManagerReportWindow;
    coveredWeightedPeak: number;
    idleSignalCycles: number;
    idleSignalAccounts: number;
  }
  interface GroupAccumulator {
    value: string;
    accounts: number;
    monthlyCosts: Map<string, number>;
    unknownCosts: number;
    measuredStatuses: Set<'reported' | 'not_reported' | 'partial'>;
    costEvidenceRows: ManagerReportAccount[];
    windows: Map<string, WindowAccumulator>;
  }
  const groups = new Map<string, GroupAccumulator>();
  for (const row of rows) {
    const value = row[dimension] || '';
    const key = `${dimension}\u0000${value}`;
    let group = groups.get(key);
    if (!group) {
      group = {
        value,
        accounts: 0,
        monthlyCosts: new Map(),
        unknownCosts: 0,
        measuredStatuses: new Set(),
        costEvidenceRows: [],
        windows: new Map(),
      };
      groups.set(key, group);
    }
    group.accounts++;
    group.measuredStatuses.add(row.measured_cost_status ?? 'not_reported');
    group.costEvidenceRows.push(row);
    const subscription = row.subscription;
    if (
      subscription?.monthly_cost_minor == null ||
      !subscriptionCurrencies.some((currency) => currency === subscription.currency)
    ) {
      group.unknownCosts++;
    } else {
      group.monthlyCosts.set(
        subscription.currency,
        (group.monthlyCosts.get(subscription.currency) ?? 0) + subscription.monthly_cost_minor,
      );
    }
    for (const window of row.windows) {
      const key = `${row.provider}\u0000${window.group}\u0000${window.kind}`;
      let accumulator = group.windows.get(key);
      if (!accumulator) {
        const coverage = window.coverage;
        accumulator = {
          window: {
            ...window,
            provider: row.provider,
            mean_peak: (coverage?.covered_cycles ?? 0) > 0 ? (coverage?.mean_peak ?? null) : null,
            coverage: coverage
              ? {
                  ...coverage,
                  cycles: [...coverage.cycles],
                  idle_signal_cycles: coverage.idle_signal
                    ? (coverage.idle_signal_cycles ?? coverage.covered_cycles)
                    : 0,
                  idle_signal_accounts: coverage.idle_signal
                    ? (coverage.idle_signal_accounts ?? 1)
                    : 0,
                }
              : undefined,
          },
          coveredWeightedPeak: (coverage?.mean_peak ?? 0) * (coverage?.covered_cycles ?? 0),
          idleSignalCycles: coverage?.idle_signal
            ? (coverage.idle_signal_cycles ?? coverage.covered_cycles)
            : 0,
          idleSignalAccounts: coverage?.idle_signal ? (coverage.idle_signal_accounts ?? 1) : 0,
        };
        group.windows.set(key, accumulator);
        continue;
      }
      const current = accumulator.window;
      const cycles = current.cycles + window.cycles;
      const coverageCycles = current.coverage?.covered_cycles ?? 0;
      const nextCoverageCycles = window.coverage?.covered_cycles ?? 0;
      accumulator.coveredWeightedPeak += (window.coverage?.mean_peak ?? 0) * nextCoverageCycles;
      const totalCovered = coverageCycles + nextCoverageCycles;
      const coverageMean = totalCovered ? accumulator.coveredWeightedPeak / totalCovered : null;
      if (window.coverage?.idle_signal) {
        accumulator.idleSignalAccounts += window.coverage.idle_signal_accounts ?? 1;
        accumulator.idleSignalCycles = Math.max(
          accumulator.idleSignalCycles,
          window.coverage.idle_signal_cycles ?? window.coverage.covered_cycles,
        );
      }
      current.mean_peak = totalCovered ? coverageMean : null;
      current.max_peak = Math.max(current.max_peak, window.max_peak);
      current.cycles = cycles;
      current.exhausted += window.exhausted;
      current.samples += window.samples;
      current.first = earlierDate(current.first, window.first);
      current.last = laterDate(current.last, window.last);
      current.coverage = {
        cycles: [...(current.coverage?.cycles ?? []), ...(window.coverage?.cycles ?? [])],
        covered_cycles: totalCovered,
        mean_peak: coverageMean,
        idle_signal: accumulator.idleSignalAccounts > 0,
        idle_signal_cycles: accumulator.idleSignalCycles,
        idle_signal_accounts: accumulator.idleSignalAccounts,
      };
    }
  }
  return [...groups.values()]
    .map((group) => {
      const statuses = group.measuredStatuses;
      const measuredCostStatus: ManagerReportAggregate['measured_cost_status'] =
        statuses.has('partial') || (statuses.has('reported') && statuses.size > 1)
          ? 'partial'
          : statuses.has('reported')
            ? 'reported'
            : 'not_reported';
      return {
        dimension,
        value: group.value,
        accounts: group.accounts,
        windows: [...group.windows.values()]
          .map((accumulator) => accumulator.window)
          .sort((a, b) =>
            `${a.provider ?? ''}\u0000${a.group}\u0000${a.kind}`.localeCompare(
              `${b.provider ?? ''}\u0000${b.group}\u0000${b.kind}`,
            ),
          ),
        monthly_costs: [...group.monthlyCosts]
          .map(([currency, monthly_cost_minor]) => ({ currency, monthly_cost_minor }))
          .sort((a, b) => a.currency.localeCompare(b.currency)),
        unknown_costs: group.unknownCosts,
        measured_cost_status: measuredCostStatus,
        cost_evidence: sumCostEvidence(group.costEvidenceRows),
      };
    })
    .sort((a, b) => {
      const normalized = normalizeManagerSearch(a.value).localeCompare(
        normalizeManagerSearch(b.value),
      );
      return normalized || a.value.localeCompare(b.value);
    });
}

function earlierDate(a: string, b: string): string {
  if (!a) return b;
  if (!b) return a;
  return Date.parse(a) <= Date.parse(b) ? a : b;
}

function laterDate(a: string, b: string): string {
  if (!a) return b;
  if (!b) return a;
  return Date.parse(a) >= Date.parse(b) ? a : b;
}

// Monetary input is represented as integer minor units. These four currencies
// use two decimal places. Blank is unknown, not zero.
export const subscriptionCurrencies = ['BRL', 'USD', 'EUR', 'GBP'] as const;

export function renewalState(
  value: string,
  now: Date,
): 'unknown' | 'past' | 'upcoming' | 'scheduled' {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return 'unknown';
  const parsed = new Date(value + 'T00:00:00Z');
  if (!Number.isFinite(parsed.getTime()) || parsed.toISOString().slice(0, 10) !== value)
    return 'unknown';
  const today = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate());
  const days = (parsed.getTime() - today) / 86_400_000;
  if (days < 0) return 'past';
  return days <= 30 ? 'upcoming' : 'scheduled';
}

export function parseMonthlyCost(value: string): number | null | undefined {
  const raw = value.trim();
  if (!raw) return null;
  if (!/^\d{1,8}(?:[.,]\d{1,2})?$/.test(raw)) return undefined;
  const [whole, fraction = ''] = raw.replace(',', '.').split('.');
  const minor = Number(whole) * 100 + Number(fraction.padEnd(2, '0'));
  return minor <= 1_000_000_000 ? minor : undefined;
}

export function formatMonthlyCost(
  s: ManagerSubscription | undefined,
  language: string,
): string | undefined {
  if (s?.monthly_cost_minor == null || !subscriptionCurrencies.some((c) => c === s.currency))
    return undefined;
  return new Intl.NumberFormat(language, { style: 'currency', currency: s.currency }).format(
    s.monthly_cost_minor / 100,
  );
}

export function monthlyCostTotals(accounts: ManagerReportAccount[]) {
  const totals = new Map<string, number>();
  let unknown = 0;
  for (const a of accounts) {
    const s = a.subscription;
    if (s?.monthly_cost_minor == null || !subscriptionCurrencies.some((c) => c === s.currency)) {
      unknown++;
      continue;
    }
    totals.set(s.currency, (totals.get(s.currency) ?? 0) + s.monthly_cost_minor);
  }
  return { totals: Array.from(totals.entries()).sort(([a], [b]) => a.localeCompare(b)), unknown };
}

export function monthlyCostTotalsByOwnership(accounts: ManagerReportAccount[]) {
  const ownerships = ['company', 'personal', 'unknown'] as const;
  return ownerships.map((ownership) => {
    const owned = accounts.filter((account) =>
      ownership === 'unknown'
        ? account.ownership !== 'company' && account.ownership !== 'personal'
        : account.ownership === ownership,
    );
    const monthly = monthlyCostTotals(owned);
    return {
      ownership,
      totals: monthly.totals,
      unknown: monthly.unknown,
      costEvidence: sumCostEvidence(owned),
    };
  });
}

// Separate financial export: exactly one row per verified account, never one
// per quota window. No summation across currencies.
export function managerSubscriptionCSV(rows: ManagerReportAccount[], headers: string[]): string {
  return (
    '\uFEFF' +
    [
      headers,
      ...rows.map((a) => [
        a.person,
        a.team,
        a.provider,
        a.name,
        a.plan,
        a.ownership,
        a.subscription?.monthly_cost_minor == null
          ? ''
          : (a.subscription.monthly_cost_minor / 100).toFixed(2),
        a.subscription?.currency ?? '',
        a.subscription?.renewal_date ?? '',
      ]),
    ]
      .map((row) => row.map(reportCSVCell).join(','))
      .join('\r\n')
  );
}

/**
 * Retained complete-cycle trend per account/group/kind. A cycle that exists
 * without full quarter coverage is kept as an explicit gap instead of being
 * interpolated or dropped; different accounts never share one line.
 */
export function managerTrendSeries(
  rows: ManagerReportAccount[],
  { limit = 10, maxSeries = 4 }: { limit?: number; maxSeries?: number } = {},
): ManagerTrendSeries[] {
  const series = new Map<
    string,
    {
      account: string;
      provider: string;
      group: string;
      kind: string;
      cycles: Map<string, ManagerTrendCycle>;
    }
  >();
  // Report rows are one per account; the index separates equal display names.
  for (const [rowIndex, row] of rows.entries()) {
    for (const window of row.windows) {
      const cycles = window.coverage?.cycles ?? [];
      if (!cycles.length) continue;
      const key = [row.provider, row.name, rowIndex, window.group, window.kind].join('\u0000');
      let entry = series.get(key);
      if (!entry) {
        entry = {
          account: row.name,
          provider: row.provider,
          group: window.group,
          kind: window.kind,
          cycles: new Map(),
        };
        series.set(key, entry);
      }
      for (const cycle of cycles) {
        const previous = entry.cycles.get(cycle.reset_at);
        const peak = cycle.covered && cycle.peak != null ? cycle.peak : null;
        if (!previous) {
          entry.cycles.set(cycle.reset_at, {
            reset_at: cycle.reset_at,
            peak,
            covered: peak !== null,
          });
        } else if (peak !== null) {
          entry.cycles.set(cycle.reset_at, {
            reset_at: cycle.reset_at,
            peak: previous.peak === null ? peak : Math.max(previous.peak, peak),
            covered: true,
          });
        }
      }
    }
  }
  return [...series.entries()]
    .map(([key, entry]) => ({
      key,
      account: entry.account,
      provider: entry.provider,
      group: entry.group,
      kind: entry.kind,
      cycles: [...entry.cycles.values()]
        .sort((a, b) => Date.parse(a.reset_at) - Date.parse(b.reset_at))
        .slice(-limit),
    }))
    .sort((a, b) => b.cycles.length - a.cycles.length)
    .slice(0, maxSeries);
}
