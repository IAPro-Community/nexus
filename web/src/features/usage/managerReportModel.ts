import type { ManagerSubscription } from '../../types';

export interface ManagerReportWindow {
  group: string;
  kind: string;
  mean_peak: number;
  max_peak: number;
  cycles: number;
  exhausted: number;
  samples: number;
  first: string;
  last: string;
}

export interface ManagerReportAccount {
  provider: string;
  name: string;
  person: string;
  team: string;
  plan: string;
  ownership: string;
  target_percent: number | null;
  assigned_at: string;
  subscription?: ManagerSubscription;
  windows: ManagerReportWindow[];
}

export interface ManagerReport {
  days: 7 | 30 | 90;
  generated_at: string;
  accounts: ManagerReportAccount[];
}

export const requiresCapacityReview = (w: ManagerReportWindow) =>
  w.cycles >= 5 && w.exhausted >= 2 && w.exhausted / w.cycles >= 0.2;

// Spreadsheet-safe encoding, including leading whitespace before formulas.
export function reportCSVCell(value: string | number | null | undefined): string {
  const raw = String(value ?? '');
  const safe = /^[\s\uFEFF]*[=+\-@]/.test(raw) || /^[\t\r\n]/.test(raw) ? "'" + raw : raw;
  return '"' + safe.replaceAll('"', '""') + '"';
}

export function managerReportCSV(rows: ManagerReportAccount[], headers: string[]): string {
  const output: (string | number | null)[][] = [headers];
  for (const a of rows) {
    const common = [a.person, a.team, a.provider, a.name, a.plan, a.ownership, a.target_percent];
    if (!a.windows.length) {
      output.push([...common, '', '', '', '', '', '', '', '', '']);
    }
    for (const w of a.windows) {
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
      ]);
    }
  }
  return '\uFEFF' + output.map((row) => row.map(reportCSVCell).join(',')).join('\r\n');
}

// Monetary input is represented as integer minor units. These four currencies
// use two decimal places. Blank is unknown, not zero.
export const subscriptionCurrencies = ['BRL', 'USD', 'EUR', 'GBP'] as const;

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
