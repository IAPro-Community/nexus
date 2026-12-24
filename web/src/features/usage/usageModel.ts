import type { ProviderAccount, ProviderInfo } from '../../types';
import {
  bestGroupRemainingFromQuotaView,
  quotaTruthState,
  type QuotaTruthState,
} from '../work/directSessionModel';
import { asArray } from '../../lib/safeArray';

// Usage surface areas ("Contas e limites | Consumo | Diagnósticos").
export const USAGE_AREAS = ['accounts', 'manager', 'resets', 'consumption', 'diagnostics'] as const;
export type UsageArea = (typeof USAGE_AREAS)[number];
export const USAGE_AREA_STORAGE_KEY = 'nexus.usage.area';

export function normalizeUsageArea(value: string | null | undefined): UsageArea {
  return (USAGE_AREAS as readonly string[]).includes(String(value))
    ? (value as UsageArea)
    : 'accounts';
}

/** Tolerant read: storage failures fall back to the default area. */
export function readStoredUsageArea(
  storage: Pick<Storage, 'getItem'> | null | undefined,
): UsageArea {
  try {
    return normalizeUsageArea(storage?.getItem(USAGE_AREA_STORAGE_KEY) ?? null);
  } catch {
    return 'accounts';
  }
}

export function writeStoredUsageArea(
  storage: Pick<Storage, 'setItem'> | null | undefined,
  area: UsageArea,
): void {
  try {
    storage?.setItem(USAGE_AREA_STORAGE_KEY, area);
  } catch {
    /* storage unavailable: the selection just is not restored next visit */
  }
}

export function installedProvidersWithoutAccounts(
  providers: ProviderInfo[],
  accounts: ProviderAccount[],
): ProviderInfo[] {
  const accountProviders = new Set(
    accounts
      .map((account) =>
        String(account.provider || '')
          .trim()
          .toLowerCase(),
      )
      .filter(Boolean),
  );
  return providers
    .filter((provider) => provider.installed)
    .filter(
      (provider) =>
        !accountProviders.has(
          String(provider.id || '')
            .trim()
            .toLowerCase(),
        ),
    )
    .sort((a, b) => a.id.localeCompare(b.id));
}

export type UsageSummary = {
  total: number;
  usable: number;
  exhausted: number;
  unknown: number;
  blocked: number;
  authRequired: number;
};

export function isAccountAuthRequired(account: ProviderAccount): boolean {
  if (account.provider?.toLowerCase() === 'opencode' && account.authenticated) {
    return false;
  }
  if (account.authenticated === false || account.eligibility?.reason === 'NOT_AUTHENTICATED') {
    return true;
  }
  const state = accountQuotaState(account);
  return state === 'unauthenticated';
}

export function getQuotaProgressTone(remaining: number): 'success' | 'info' | 'warning' | 'danger' {
  if (remaining >= 70) return 'success';
  if (remaining >= 25) return 'info';
  if (remaining >= 10) return 'warning';
  return 'danger';
}

/**
 * Mirrors internal/core/quota DefaultTTL (5 minutes): the routing layer already
 * treats an older observation as stale evidence, so presentation and Manager
 * metrics must not promote a pre-reset sample back to current capacity.
 */
export const QUOTA_OBSERVATION_TTL_MS = 5 * 60_000;
/** The backend tolerates up to one minute of clock skew on observation time. */
export const QUOTA_CLOCK_SKEW_MS = 60_000;

export function quotaObservationAgeMs(fetchedAt: string | undefined, now: number): number | null {
  if (!fetchedAt) return null;
  const observed = Date.parse(fetchedAt);
  if (!Number.isFinite(observed)) return null;
  return now - observed;
}

/** True while an observation may still describe current capacity. */
export function isQuotaObservationCurrent(fetchedAt: string | undefined, now: number): boolean {
  const age = quotaObservationAgeMs(fetchedAt, now);
  return age != null && age >= -QUOTA_CLOCK_SKEW_MS && age <= QUOTA_OBSERVATION_TTL_MS;
}

export type FleetFilterStatus = 'all' | 'usable' | 'auth_required' | 'rate_limited' | 'exhausted';

export function filterAccounts(
  accounts: ProviderAccount[],
  options: {
    search?: string;
    provider?: string;
    status?: FleetFilterStatus;
  },
): ProviderAccount[] {
  const query = (options.search || '').trim().toLowerCase();
  const provider = (options.provider || '').trim().toLowerCase();
  const status = options.status || 'all';

  return accounts.filter((account) => {
    if (provider && provider !== 'all' && account.provider?.toLowerCase() !== provider) {
      return false;
    }

    if (query) {
      const matchProvider = account.provider?.toLowerCase().includes(query);
      const matchProfile = account.profile?.toLowerCase().includes(query);
      const matchDisplayName = account.display_name?.toLowerCase().includes(query);
      const matchAccount = account.quota_view?.account?.toLowerCase().includes(query);
      const matchPlan = account.quota_view?.plan?.toLowerCase().includes(query);
      if (!matchProvider && !matchProfile && !matchDisplayName && !matchAccount && !matchPlan) {
        return false;
      }
    }

    if (status === 'all') return true;
    const state = accountQuotaState(account);
    const authReq = isAccountAuthRequired(account);

    if (status === 'usable') {
      return account.available && !authReq && state !== 'exhausted' && state !== 'blocked';
    }
    if (status === 'auth_required') {
      return authReq;
    }
    if (status === 'rate_limited') {
      return state === 'blocked' || account.rate_limited;
    }
    if (status === 'exhausted') {
      return state === 'exhausted';
    }
    return true;
  });
}

/**
 * Mirrors the backend: a window whose reset already passed is not current
 * capacity anywhere, so the account summary must not count it either.
 */
export function dropExpiredQuotaWindows(
  view: ProviderAccount['quota_view'],
  nowMs = Date.now(),
): ProviderAccount['quota_view'] {
  if (!view?.model_groups) return view;
  let changed = false;
  const groups = asArray<NonNullable<typeof view.model_groups>[number]>(view.model_groups).map(
    (group) => {
      const windows = asArray<NonNullable<typeof group.windows>[number]>(group.windows);
      const kept = windows.filter((window) => !isWindowExpired(window, nowMs));
      if (kept.length === windows.length) return group;
      changed = true;
      return { ...group, windows: kept };
    },
  );
  return changed ? { ...view, model_groups: groups } : view;
}

/**
 * A stored projection is evidence, not a promise: it keeps its verdict only
 * while the sample behind it is current and no window has already rolled over.
 * Mirrors ProjectionAt, which recomputes availability and staleness at `now`.
 */
export function isQuotaProofPresent(account: ProviderAccount, nowMs = Date.now()): boolean {
  const qv = account.quota_view;
  const age = quotaObservationAgeMs(qv?.fetched_at, nowMs);
  if (age != null && age > QUOTA_OBSERVATION_TTL_MS) return false;
  if (account.quota_projection?.needs_reset_reprobe) return false;
  return dropExpiredQuotaWindows(qv, nowMs) === qv;
}

export function accountQuotaState(account: ProviderAccount, nowMs = Date.now()): QuotaTruthState {
  const projectionTruth = account.quota_projection?.truth_state;
  // Authentication and explicit limits survive the sample age in ProjectionAt,
  // so they are honored before any evidence-expiry check.
  if (projectionTruth === 'rate_limited') return 'blocked';
  if (projectionTruth === 'unsupported') return 'unknown';
  if (projectionTruth === 'unauthenticated') return 'unauthenticated';
  if (projectionTruth === 'unknown') return 'unknown';
  if (projectionTruth && isQuotaProofPresent(account, nowMs)) return projectionTruth;

  const currentView = dropExpiredQuotaWindows(account.quota_view, nowMs);
  const best = bestGroupRemainingFromQuotaView(currentView);
  if (
    projectionTruth === 'stale' &&
    account.quota_projection?.needs_reset_reprobe &&
    best != null &&
    best > 0
  ) {
    return 'stale';
  }
  const base = quotaTruthState({
    ...account,
    quota_projection: undefined,
    quota_view: currentView,
  });
  const status = String(account.quota_view?.status || '').toUpperCase();
  const age = quotaObservationAgeMs(account.quota_view?.fetched_at, nowMs);
  // ProjectionAt reports an older sample as stale, never as a fresh
  // confirmation; exhaustion and explicit gates do not depend on age.
  const aged = age != null && age > QUOTA_OBSERVATION_TTL_MS;
  // Independent pools: if any group still has capacity and account is available,
  // do not scream "exhausted" at account level.
  if (base === 'exhausted' && account.available && best != null && best > 0) {
    if (status === 'CACHED' || status === 'ESTIMATED') return 'stale';
    return aged ? 'stale' : 'confirmed';
  }
  return base === 'confirmed' && aged ? 'stale' : base;
}

/**
 * Presentation state of one observed window. The states stay distinct because
 * they drive different decisions: an absent percentage is not a measured zero,
 * and absence never proves an unlimited plan.
 */
export type UsageWindowState = 'measured' | 'unlimited' | 'limited' | 'unmeasured' | 'expired';

export interface UsageWindowLike {
  kind?: string;
  label?: string;
  remaining?: number;
  status?: string;
  reset_time?: string;
}

/** Measured windows carry the percentage; the other states never do. */
export type UsageWindowProjection =
  | { state: 'measured'; remaining: number; limited: boolean }
  | { state: Exclude<UsageWindowState, 'measured'>; remaining: null; limited: boolean };

export function isRateLimitedStatus(status?: string): boolean {
  return (
    String(status || '')
      .trim()
      .toUpperCase() === 'RATE_LIMITED'
  );
}

/**
 * Only an explicit provider marker makes a window unlimited. A missing
 * percentage, an UNKNOWN status or an unreadable duration never implies it.
 */
export function isExplicitUnlimitedWindow(window?: UsageWindowLike): boolean {
  if (!window) return false;
  return (
    String(window.kind || '')
      .trim()
      .toLowerCase() === 'unlimited' ||
    String(window.status || '')
      .trim()
      .toUpperCase() === 'UNLIMITED'
  );
}

/** Mirrors the shared projection: a passed reset is not current capacity. */
export function isWindowExpired(window: UsageWindowLike | undefined, nowMs: number): boolean {
  if (!window?.reset_time) return false;
  const reset = Date.parse(window.reset_time);
  return Number.isFinite(reset) && reset <= nowMs;
}

/** Minutes of a provider-reported `window_<n>m` or `minutes_<n>` duration. */
export function windowDurationMinutes(kind?: string): number | null {
  const match = /^(?:window|minutes)_(\d+)m?$/.exec(
    String(kind || '')
      .trim()
      .toLowerCase(),
  );
  if (!match) return null;
  const minutes = Number(match[1]);
  return Number.isFinite(minutes) && minutes > 0 ? minutes : null;
}

export function projectUsageWindow(
  window: UsageWindowLike | undefined,
  options: { now?: number; status?: string; fetchedAt?: string } = {},
): UsageWindowProjection {
  const limited = isRateLimitedStatus(window?.status) || isRateLimitedStatus(options.status);
  if (!window) return { state: limited ? 'limited' : 'unmeasured', remaining: null, limited };
  const status = String(options.status || '')
    .trim()
    .toUpperCase();
  const observationMissing = options.fetchedAt !== undefined && !options.fetchedAt;
  const observationExpired =
    status === 'ESTIMATED' ||
    (options.fetchedAt !== undefined &&
      !isQuotaObservationCurrent(options.fetchedAt, options.now ?? Date.now()));
  if (observationMissing || observationExpired) {
    return {
      state: limited ? 'limited' : observationMissing ? 'unmeasured' : 'expired',
      remaining: null,
      limited,
    };
  }
  if (status === 'UNKNOWN' || status === 'ERROR' || status === 'UNSUPPORTED') {
    return { state: limited ? 'limited' : 'unmeasured', remaining: null, limited };
  }
  if (isWindowExpired(window, options.now ?? Date.now())) {
    return { state: 'expired', remaining: null, limited };
  }
  if (isExplicitUnlimitedWindow(window)) {
    return { state: 'unlimited', remaining: null, limited };
  }
  const kind = String(window.kind || '')
    .trim()
    .toLowerCase();
  const remaining = window.remaining;
  if (
    kind !== 'unknown' &&
    typeof remaining === 'number' &&
    Number.isFinite(remaining) &&
    remaining >= 0 &&
    remaining <= 100
  ) {
    return { state: 'measured', remaining, limited };
  }
  return { state: limited ? 'limited' : 'unmeasured', remaining: null, limited };
}

export function groupHasCapacity(
  group?: { windows?: UsageWindowLike[] },
  nowMs = Date.now(),
  status?: string,
  fetchedAt?: string,
): boolean {
  const windows = asArray<UsageWindowLike>(group?.windows);
  if (windows.length === 0) return false;
  return windows.every((window) => {
    const projection = projectUsageWindow(window, { now: nowMs, status, fetchedAt });
    if (projection.limited) return false;
    if (projection.state === 'unlimited') return true;
    return projection.state === 'measured' && projection.remaining > 0;
  });
}

export function summarizeAccounts(accounts: ProviderAccount[]): UsageSummary {
  const summary: UsageSummary = {
    total: accounts.length,
    usable: 0,
    exhausted: 0,
    unknown: 0,
    blocked: 0,
    authRequired: 0,
  };
  for (const account of accounts) {
    if (isAccountAuthRequired(account)) {
      summary.authRequired += 1;
    }
    const state = accountQuotaState(account);
    if (state === 'blocked' || state === 'unauthenticated') summary.blocked += 1;
    else if (state === 'exhausted') summary.exhausted += 1;
    else if (state === 'unknown') summary.unknown += 1;
    else if (account.available) summary.usable += 1;
    else summary.unknown += 1;
  }
  return summary;
}

export type RelativeAge = {
  unit: 'seconds' | 'minutes' | 'hours';
  count: number;
};

export function relativeAge(fetchedAt: string | undefined, now = Date.now()): RelativeAge | null {
  if (!fetchedAt) return null;
  const ts = Date.parse(fetchedAt);
  if (!Number.isFinite(ts)) return null;
  const seconds = Math.max(0, Math.round((now - ts) / 1000));
  if (seconds < 60) return { unit: 'seconds', count: seconds };
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return { unit: 'minutes', count: minutes };
  return { unit: 'hours', count: Math.round(minutes / 60) };
}

const KNOWN_DISPLAY_LABELS: Record<string, string> = {
  'OpenCode Provider': 'usage.plan.opencode',
  'Gemini Models': 'usage.group.gemini',
  'Claude & GPT Models': 'usage.group.claudeGpt',
  Quota: 'usage.window.unknown',
  'Quota available': 'usage.resetAvailable',
};

export function knownDisplayLabelKey(raw?: string): string | null {
  const value = String(raw || '').trim();
  if (!value) return null;
  return KNOWN_DISPLAY_LABELS[value] || null;
}

export function displayLabelKey(raw?: string, groupKey?: string): string | null {
  const fromRaw = knownDisplayLabelKey(raw);
  if (fromRaw) return fromRaw;
  switch (
    String(groupKey || '')
      .trim()
      .toLowerCase()
  ) {
    case 'gemini':
      return 'usage.group.gemini';
    case 'claude_gpt':
      return 'usage.group.claudeGpt';
    default:
      return null;
  }
}

export function windowKindLabelKey(kind?: string): string | null {
  switch (String(kind || '').trim()) {
    case '5h':
    case 'claude_5h':
    case 'claude_five_hour':
      return 'usage.window.fiveHour';
    case 'daily':
      return 'usage.window.daily';
    case 'monthly':
      return 'usage.window.monthly';
    case 'weekly':
    case 'claude_weekly':
      return 'usage.window.weekly';
    case 'unknown':
    case 'unknown_primary':
    case 'unknown_secondary':
      return 'usage.window.unknown';
    default:
      return null;
  }
}

export function capabilityLabelKey(key: string): string {
  return `usage.capability.${key}`;
}

export type ParsedReset =
  | { kind: 'available' }
  | { kind: 'sameDay'; time: string }
  | { kind: 'crossDay'; time: string; day: number; monthIndex: number };

const MONTH_INDEX: Record<string, number> = {
  jan: 0,
  feb: 1,
  mar: 2,
  apr: 3,
  may: 4,
  jun: 5,
  jul: 6,
  aug: 7,
  sep: 8,
  oct: 9,
  nov: 10,
  dec: 11,
};

export function parseResetDescription(raw?: string): ParsedReset | null {
  const value = String(raw || '').trim();
  if (!value) return null;
  if (/^quota available$/i.test(value)) return { kind: 'available' };
  const sameDay = /^resets (\d{1,2}:\d{2})$/i.exec(value);
  if (sameDay) return { kind: 'sameDay', time: sameDay[1] };
  const crossDay = /^resets (\d{1,2}:\d{2}) on (\d{1,2}) ([A-Za-z]{3})$/i.exec(value);
  if (!crossDay) return null;
  const monthIndex = MONTH_INDEX[crossDay[3].toLowerCase()];
  if (monthIndex == null) return null;
  return {
    kind: 'crossDay',
    time: crossDay[1],
    day: Number(crossDay[2]),
    monthIndex,
  };
}

export function formatResetDescription(
  raw: string | undefined,
  locale: string,
  translate: (key: string, options?: Record<string, string>) => string,
): string | null {
  const parsed = parseResetDescription(raw);
  if (!parsed) return null;
  if (parsed.kind === 'available') return translate('usage.resetAvailable');
  if (parsed.kind === 'sameDay') return translate('usage.resetToday', { time: parsed.time });
  const date = new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short' }).format(
    new Date(2000, parsed.monthIndex, parsed.day),
  );
  return translate('usage.resetOn', { time: parsed.time, date });
}

export function groupAccountsByProvider(
  accounts: ProviderAccount[],
): Array<{ provider: string; accounts: ProviderAccount[] }> {
  const map = new Map<string, ProviderAccount[]>();
  for (const account of accounts) {
    const key = account.provider || 'unknown';
    const list = map.get(key) || [];
    list.push(account);
    map.set(key, list);
  }
  return [...map.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([provider, items]) => ({
      provider,
      accounts: [...items].sort((left, right) => {
        const leftScore = left.quota_projection?.rank_score ?? (left.quota_remaining || 0) * 100;
        const rightScore = right.quota_projection?.rank_score ?? (right.quota_remaining || 0) * 100;
        if (leftScore !== rightScore) return rightScore - leftScore;
        return (left.profile || '').localeCompare(right.profile || '');
      }),
    }));
}

// A window whose quota resets within this time is worth spending before the
// reset, and the account card says so. The scheduler weighs reset time too;
// this is only the plain-language cue, not the ranking rule.
export const RESETS_SOON_MS = 60 * 60 * 1000;

export function windowResetsSoon(window: UsageWindowLike, nowMs: number): boolean {
  const projection = projectUsageWindow(window, { now: nowMs });
  if (projection.state !== 'measured' || !(projection.remaining ?? 0)) return false;
  if (!window.reset_time) return false;
  const until = Date.parse(window.reset_time) - nowMs;
  return Number.isFinite(until) && until > 0 && until <= RESETS_SOON_MS;
}
