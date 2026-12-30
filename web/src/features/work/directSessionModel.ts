import type { EntryOrderItem } from '../../types';
import { asArray } from '../../lib/safeArray';
import { canManuallySelectResourceAccount } from '../../nexus/resourceSelectionModel';
import type { ManualResourceCandidate } from '../../nexus/resourceSelectionModel';

export interface DirectResourceLike extends ManualResourceCandidate {
  id: string;
}

export type QuotaTruthState =
  'confirmed' | 'exhausted' | 'stale' | 'unknown' | 'blocked' | 'unauthenticated';

export function isMeasuredQuotaStatus(status?: string): boolean {
  return ['LIVE', 'CACHED', 'ESTIMATED'].includes(String(status || '').toUpperCase());
}

export function quotaTruthState(resource: {
  available: boolean;
  authenticated?: boolean;
  rate_limited?: boolean;
  avail_reasons?: { unknown_quota?: boolean; exhausted_windows?: string[]; rate_limited?: boolean };
  quota_view?: { status?: string; model_groups?: QuotaGroupLike[] };
  quota_projection?: {
    truth_state?:
      | 'confirmed'
      | 'stale'
      | 'exhausted'
      | 'rate_limited'
      | 'unknown'
      | 'unauthenticated'
      | 'unsupported';
  };
}): QuotaTruthState {
  if (resource.quota_projection?.truth_state) {
    switch (resource.quota_projection.truth_state) {
      case 'rate_limited':
        return 'blocked';
      case 'unsupported':
        return 'unknown';
      default:
        return resource.quota_projection.truth_state;
    }
  }
  // Unauthenticated accounts (e.g. expired token) must never show confirmed quota.
  if (resource.authenticated === false) return 'unauthenticated';
  if (resource.rate_limited || resource.avail_reasons?.rate_limited) return 'blocked';
  if ((resource.avail_reasons?.exhausted_windows || []).length > 0) return 'exhausted';
  const status = String(resource.quota_view?.status || '').toUpperCase();
  const remaining = bestGroupRemainingFromQuotaView(resource.quota_view);
  if (remaining != null && remaining <= 0) return 'exhausted';
  if (status === 'LIVE' && remaining != null && resource.available) return 'confirmed';
  if (status === 'CACHED' || status === 'ESTIMATED') return 'stale';
  return 'unknown';
}

export interface QuotaWindowLike {
  kind?: string;
  remaining?: number;
}

export interface QuotaGroupLike {
  key?: string;
  name?: string;
  tier?: 'primary' | 'auxiliary';
  windows?: QuotaWindowLike[];
}

const providerLabel = (provider: string) =>
  provider.trim().replace(/(^|[-_\s])\w/g, (part) => part.toUpperCase());

export function buildDirectAgentName(
  prompt: string,
  provider: string,
  /** Localized word for a session opened without a request. */
  untitled: string,
): string {
  const label = providerLabel(provider || 'AI');
  const cleaned = (prompt || '').trim().replace(/\s+/g, ' ');
  if (!cleaned) return `${label} · ${untitled}`;
  const words = cleaned.split(' ');
  const short = words.slice(0, 3).join(' ');
  return `${label} · ${short}`;
}

export function directAccountTitle(resource: {
  display_name?: string;
  provider: string;
  profile: string;
}): string {
  const name = (resource.display_name || '').trim();
  if (name) return name;
  const profile = (resource.profile || '').trim();
  if (!profile || profile === 'default') return resource.provider;
  return `${resource.provider} (${profile})`;
}

function groupRemaining(group?: QuotaGroupLike): number | null {
  let min: number | null = null;
  for (const window of asArray<QuotaWindowLike>(group?.windows)) {
    if (!window || window.kind === 'unknown') continue;
    const remaining = Number(window.remaining);
    if (!Number.isFinite(remaining)) continue;
    min = min == null ? remaining : Math.min(min, remaining);
  }
  return min;
}

/** Min across all windows — warning bottleneck, not account score. */
export function bottleneckRemainingFromQuotaView(view?: {
  model_groups?: QuotaGroupLike[];
}): number | null {
  let min: number | null = null;
  for (const group of asArray<QuotaGroupLike>(view?.model_groups)) {
    const rem = groupRemaining(group);
    if (rem == null) continue;
    min = min == null ? rem : Math.min(min, rem);
  }
  return min == null ? null : Math.round(min);
}

/** Tier-first group remaining: primary pools always take precedence over auxiliary pools. */
export function bestGroupRemainingFromQuotaView(view?: {
  model_groups?: QuotaGroupLike[];
}): number | null {
  const groups = asArray<QuotaGroupLike>(view?.model_groups);
  let bestPrimary: number | null = null;
  let bestAux: number | null = null;
  for (const group of groups) {
    const rem = groupRemaining(group);
    if (rem == null) continue;
    if (group.tier === 'auxiliary') {
      bestAux = bestAux == null ? rem : Math.max(bestAux, rem);
    } else {
      bestPrimary = bestPrimary == null ? rem : Math.max(bestPrimary, rem);
    }
  }
  if (bestPrimary != null && bestPrimary > 0) {
    return Math.round(bestPrimary);
  }
  if (bestAux != null && bestAux > 0) {
    return Math.round(bestAux);
  }
  if (bestPrimary != null) return Math.round(bestPrimary);
  return bestAux == null ? null : Math.round(bestAux);
}

function shortGroupLabel(group: QuotaGroupLike): string {
  const key = String(group.key || group.name || '').toLowerCase();
  if (key.includes('gemini')) return 'Gemini';
  if (key.includes('claude') || key.includes('gpt')) return 'Claude';
  const name = String(group.name || '').trim();
  return name || 'Quota';
}

function shortWindowLabel(kind?: string): string {
  switch (kind) {
    case '5h':
    case 'daily':
    case 'claude_5h':
    case 'claude_five_hour':
      return '5h';
    case 'weekly':
    case 'claude_weekly':
      return 'weekly';
    default:
      return kind || 'quota';
  }
}

/** Compact label: "Gemini 0% · Claude 100%" or "5h 70% · weekly 95%". */
export function compactQuotaLabel(view?: { model_groups?: QuotaGroupLike[] }): string | null {
  const groups = asArray<QuotaGroupLike>(view?.model_groups).filter(
    (group) => groupRemaining(group) != null,
  );
  if (groups.length === 0) return null;
  if (groups.length > 1) {
    return groups
      .map((group) => `${shortGroupLabel(group)} ${Math.round(groupRemaining(group) as number)}%`)
      .join(' · ');
  }
  const windows = asArray<QuotaWindowLike>(groups[0].windows).filter(
    (w) => w && w.kind !== 'unknown' && Number.isFinite(Number(w.remaining)),
  );
  if (windows.length === 0) return null;
  return windows
    .map((w) => `${shortWindowLabel(w.kind)} ${Math.round(Number(w.remaining))}%`)
    .join(' · ');
}

export function directQuotaPercent(resource: {
  quota_remaining?: number;
  avail_reasons?: { unknown_quota?: boolean };
  quota_view?: { status?: string; model_groups?: QuotaGroupLike[] };
}): number | null {
  const status = String(resource.quota_view?.status || '').toUpperCase();
  const known =
    ['LIVE', 'CACHED', 'ESTIMATED'].includes(status) && !resource.avail_reasons?.unknown_quota;
  if (!known) return null;
  const fromWindows = bestGroupRemainingFromQuotaView(resource.quota_view);
  if (fromWindows != null) return fromWindows;
  if (!Number.isFinite(resource.quota_remaining)) return null;
  const raw = resource.quota_remaining ?? 0;
  return Math.round(raw * (raw <= 1 ? 100 : 1));
}

export function directQuotaDisplay(resource: {
  quota_remaining?: number;
  avail_reasons?: { unknown_quota?: boolean };
  quota_view?: { status?: string; model_groups?: QuotaGroupLike[]; fetched_at?: string };
}): string | null {
  const known =
    !resource.avail_reasons?.unknown_quota && isMeasuredQuotaStatus(resource.quota_view?.status);
  if (!known) return null;
  const label = compactQuotaLabel(resource.quota_view);
  if (label) return label;
  const pct = directQuotaPercent(resource);
  return pct == null ? null : `${pct}%`;
}

export function eligibleDirectResources<T extends DirectResourceLike>(
  accounts: T[],
  preferProvider = '',
): T[] {
  const preferred = preferProvider.trim().toLowerCase();
  return accounts
    .filter((account) => canManuallySelectResourceAccount(account))
    .sort((a, b) => {
      const ap = a.provider.toLowerCase() === preferred ? 1 : 0;
      const bp = b.provider.toLowerCase() === preferred ? 1 : 0;
      if (ap !== bp) return bp - ap;
      return `${a.provider}:${a.profile}`.localeCompare(`${b.provider}:${b.profile}`);
    });
}

/** The backend is the sole ranking authority. No silent fallback to an
 * arbitrary account when a recommendation is unavailable or ineligible. */
export function recommendedDirectAccountId<T extends DirectResourceLike>(
  resources: T[],
  recommendation: { recommended?: { account?: { id?: string } } } | null,
): string {
  const id = recommendation?.recommended?.account?.id || '';
  return resources.some((resource) => resource.id === id) ? id : '';
}

const knownResourcePolicies = new Set(['BALANCED', 'PRESERVE_QUOTA', 'PREFER_PROVIDER']);

/** Project.resource_policy is historically a JSON object, not always a string enum.
 * Unsupported values must not become implicit scheduler policies. */
export function directResourcePolicy(value: string | undefined): string {
  const raw = (value || '').trim();
  if (!raw) return 'BALANCED';
  let policy = raw;
  if (raw.startsWith('{')) {
    try {
      const parsed: unknown = JSON.parse(raw);
      if (!parsed || typeof parsed !== 'object') return 'BALANCED';
      const data = parsed as Record<string, unknown>;
      policy =
        typeof data.policy === 'string'
          ? data.policy
          : typeof data.scheduler_policy === 'string'
            ? data.scheduler_policy
            : 'BALANCED';
    } catch {
      return 'BALANCED';
    }
  }
  const normalized = policy.trim().toUpperCase();
  return knownResourcePolicies.has(normalized) ? normalized : 'BALANCED';
}

export interface DirectSchedulerContext {
  policy: string;
  preferProvider: string;
}

/**
 * Project.resource_policy is an untrusted, historical JSON string. A
 * PREFER_PROVIDER request without an explicit provider is not a preference.
 */
export function directSchedulerContext(
  value: string | undefined,
  selectedProvider = '',
): DirectSchedulerContext {
  let preferred = '';
  try {
    const parsed: unknown = JSON.parse(value || '{}');
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      const config = parsed as Record<string, unknown>;
      const raw = config.prefer_provider ?? config.preferred_provider ?? config.provider;
      if (typeof raw === 'string') preferred = raw.trim().toLowerCase();
    }
  } catch {
    // Legacy enum values are handled by directResourcePolicy below.
  }
  const override = selectedProvider.trim().toLowerCase();
  const preferProvider = /^[a-z0-9][a-z0-9_-]{0,63}$/.test(override || preferred)
    ? override || preferred
    : '';
  const configured = directResourcePolicy(value);
  // The user's explicit preferred provider wins over passive balancing.
  // Without a provider there is nothing for PREFER_PROVIDER to promote.
  const policy = preferProvider
    ? 'PREFER_PROVIDER'
    : configured === 'PREFER_PROVIDER'
      ? 'BALANCED'
      : configured;
  return { policy, preferProvider };
}

/** Place of an account in the order the terminal launches them; 0 when out. */
export function entryPosition(
  order: EntryOrderItem[] | null | undefined,
  provider: string,
  profile: string,
): number {
  const item = asArray<EntryOrderItem>(order).find(
    (entry) => entry.provider === provider && entry.profile === profile,
  );
  return item?.position ?? 0;
}
