import type { AccountWindowInsight } from '../../typeDefs/usage';
import { asArray } from '../../lib/safeArray';
import type { ManagerAccountRow } from './managerAccountsModel';
import { windowDurationMinutes } from './usageModel';

/** Points of use above the elapsed time that mean "faster than sustainable". */
export const PACE_AHEAD = 10;
const LOW_REMAINING = 20;
const DAY = 24 * 3_600_000;

export type PaceStatus = 'ok' | 'attention' | 'unknown';
export type PaceReason = 'limited' | 'target' | 'fast' | 'low' | 'stale' | 'login';

export interface PaceWindow {
  group: string;
  kind: string;
  used: number;
  /** Share of the window already gone; null when the server did not prove it. */
  elapsed: number | null;
  /** used - elapsed. Positive means faster than sustainable. */
  pace: number | null;
  reset: number | null;
}

export interface PaceAccount {
  id: string;
  name: string;
  provider: string;
  row: ManagerAccountRow;
  windows: PaceWindow[];
  /** The longest measured window, usually the weekly one. */
  main: PaceWindow | null;
  status: PaceStatus;
  reason?: PaceReason;
}

const minutesOf = (kind: string): number => {
  const known = windowDurationMinutes(kind);
  if (known !== null) return known;
  if (/weekly$/i.test(kind)) return 7 * 24 * 60;
  return /5h$/i.test(kind) ? 300 : 0;
};

const clamp = (value: number) => Math.min(100, Math.max(0, value));

function insightWindows(windows: AccountWindowInsight[] | null | undefined, now: number) {
  return asArray<AccountWindowInsight>(windows).flatMap((window): PaceWindow[] => {
    if (window.state === 'expired' || window.remaining === undefined) return [];
    const reset = Date.parse(window.reset_at ?? '');
    const used = clamp(100 - window.remaining);
    const pace = window.pace ?? null;
    return [
      {
        group: window.group ?? '',
        kind: window.kind,
        used,
        elapsed: pace === null ? null : clamp(used - pace),
        pace,
        reset: Number.isFinite(reset) && reset > now ? reset : null,
      },
    ];
  });
}

function classify(
  row: ManagerAccountRow,
  windows: PaceWindow[],
  main: PaceWindow | null,
): { status: PaceStatus; reason?: PaceReason } {
  const { account, assignment } = row;
  const state = account.insight?.state;
  if (!account.authenticated || state === 'login_required') {
    return { status: 'unknown', reason: 'login' };
  }
  if (account.rate_limited || state === 'limited' || state === 'exhausted') {
    return { status: 'attention', reason: 'limited' };
  }
  if (!main || !state || state === 'stale' || state === 'no_data') {
    return { status: 'unknown', reason: 'stale' };
  }
  const target = assignment?.target_percent;
  if (target != null && windows.some((window) => window.used >= target)) {
    return { status: 'attention', reason: 'target' };
  }
  if (main.pace !== null && main.pace >= PACE_AHEAD) return { status: 'attention', reason: 'fast' };
  if (state !== 'attention') return { status: 'ok' };
  const low = windows.some((window) => 100 - window.used <= LOW_REMAINING);
  return { status: 'attention', reason: low ? 'low' : 'fast' };
}

/** One verdict per account; every number, list and chart reads it from here. */
export function paceAccounts(rows: ManagerAccountRow[], now: number): PaceAccount[] {
  return rows.map((row) => {
    const { account } = row;
    const windows = insightWindows(account.insight?.windows, now);
    const main =
      [...windows].sort(
        (a, b) => minutesOf(b.kind) - minutesOf(a.kind) || (b.pace ?? -101) - (a.pace ?? -101),
      )[0] ?? null;
    return {
      id: account.id,
      name: account.display_name || account.profile,
      provider: account.provider,
      row,
      windows,
      main,
      ...classify(row, windows, main),
    };
  });
}

type Measured = PaceAccount & { main: PaceWindow };

/** Accounts whose reading still describes now. */
export const measuredAccounts = (accounts: PaceAccount[]): Measured[] =>
  accounts.filter((item): item is Measured => item.status !== 'unknown' && item.main !== null);

/** Fastest first; accounts without a known pace go last. */
export const byPace = (accounts: PaceAccount[]): PaceAccount[] =>
  [...accounts].sort(
    (a, b) =>
      (b.main?.pace ?? -101) - (a.main?.pace ?? -101) ||
      (b.main?.used ?? 0) - (a.main?.used ?? 0) ||
      a.name.localeCompare(b.name),
  );

/** Weekly capacity in whole accounts: three half-used accounts leave 1.5. */
export function freeCapacity(accounts: PaceAccount[]): { free: number; total: number } {
  const measured = measuredAccounts(accounts);
  const free = measured.reduce((sum, item) => sum + (100 - item.main.used) / 100, 0);
  return { free: Math.round(free * 10) / 10, total: measured.length };
}

/** When the quota ends if the mean pace of this cycle continues. */
export function paceExhaustsAt(window: PaceWindow, now: number): number | null {
  const { used, elapsed, reset } = window;
  if (reset === null || !elapsed || elapsed >= 100 || used <= 0 || used >= 100) return null;
  const spent = ((reset - now) / (100 - elapsed)) * elapsed;
  const at = now + (spent / used) * (100 - used);
  return at < reset ? at : null;
}

/** The provider with most accounts, so that one number never mixes quotas. */
export function mainProvider(accounts: PaceAccount[]): string {
  const counts = groupAccounts(accounts, (item) => item.provider);
  return [...counts].sort((a, b) => b.accounts - a.accounts)[0]?.key ?? '';
}

export interface UsageBand {
  from: number;
  to: number;
  count: number;
}

export function usageBands(accounts: PaceAccount[]): UsageBand[] {
  const measured = measuredAccounts(accounts);
  return [
    [0, 25],
    [25, 50],
    [50, 75],
    [75, 100],
  ].map(([from, to]) => ({
    from,
    to,
    count: measured.filter(
      ({ main }) => (from === 0 ? main.used >= 0 : main.used > from) && main.used <= to,
    ).length,
  }));
}

export interface UsageShare {
  id: string;
  name: string;
  share: number;
}

/** How the observed use is split. Quotas of different providers never mix. */
export function usageShare(accounts: PaceAccount[], provider: string): UsageShare[] {
  const measured = measuredAccounts(accounts).filter((item) => item.provider === provider);
  const total = measured.reduce((sum, item) => sum + item.main.used, 0);
  if (total === 0) return [];
  return measured
    .map((item) => ({ id: item.id, name: item.name, share: (item.main.used / total) * 100 }))
    .sort((a, b) => b.share - a.share || a.name.localeCompare(b.name));
}

export interface CalendarDay {
  start: number;
  resets: Array<{ id: string; name: string; at: number; free: number }>;
}

/** Quota returning on each of the next seven local days, today included. */
export function weekCalendar(accounts: PaceAccount[], now: number): CalendarDay[] {
  const today = new Date(now);
  const dayStart = (offset: number) =>
    new Date(today.getFullYear(), today.getMonth(), today.getDate() + offset).getTime();
  return Array.from({ length: 7 }, (_, index) => {
    const start = dayStart(index);
    const end = dayStart(index + 1);
    return {
      start,
      resets: measuredAccounts(accounts)
        .flatMap(({ id, name, main }) =>
          main.reset !== null && main.reset > now && main.reset >= start && main.reset < end
            ? [{ id, name, at: main.reset, free: 100 - main.used }]
            : [],
        )
        .sort((a, b) => a.at - b.at),
    };
  });
}

export const resetsWithin = (accounts: PaceAccount[], now: number, days: number): number =>
  measuredAccounts(accounts).filter(
    ({ main }) => main.reset !== null && main.reset > now && main.reset <= now + days * DAY,
  ).length;

export interface PaceGroup {
  key: string;
  accounts: number;
  attention: number;
  /** Mean use of the measured accounts; null when none was measured. */
  used: number | null;
}

export function groupAccounts(
  accounts: PaceAccount[],
  keyOf: (account: PaceAccount) => string,
): PaceGroup[] {
  const groups = new Map<string, PaceAccount[]>();
  for (const account of accounts) {
    const key = keyOf(account).trim();
    groups.set(key, [...(groups.get(key) ?? []), account]);
  }
  return [...groups.entries()]
    .map(([key, items]) => {
      const measured = measuredAccounts(items);
      return {
        key,
        accounts: items.length,
        attention: items.filter((item) => item.status === 'attention').length,
        used: measured.length
          ? measured.reduce((sum, item) => sum + item.main.used, 0) / measured.length
          : null,
      };
    })
    .sort((a, b) => Number(!a.key) - Number(!b.key) || a.key.localeCompare(b.key));
}
