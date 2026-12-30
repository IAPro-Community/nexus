import type { ManagerAssignment, ManagerWindowMetric } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import {
  isExplicitUnlimitedWindow,
  isQuotaObservationCurrent,
  isRateLimitedStatus,
} from './usageModel';

export interface ManagerObservedWindow {
  key: string;
  mergeKey: string;
  label: string;
  group: string;
  kind: string;
  remaining: number | null;
  unlimited: boolean;
  limited: boolean;
  reset?: number;
  /** When the latest observation was read. Defines the current state. */
  observedAt: number;
  /** When the retained percentage was measured; equals observedAt when the
   * newest observation carried the measurement. */
  measuredAt?: number;
}

export interface ManagerAccountRow {
  account: ManagerProviderResource;
  scope: string | undefined;
  assignment: ManagerAssignment | undefined;
  windows: ManagerObservedWindow[];
}

export interface ManagerSyncResult {
  /** Server rows; the table always follows the server. */
  assignments: ManagerAssignment[];
  /** Latest server row for the open draft when another session advanced it. */
  conflict: ManagerAssignment | undefined;
  /** The draft no longer exists on the server. */
  removed: boolean;
}

export function rebaseManagerDraft(
  draft: ManagerAssignment,
  latest: ManagerAssignment,
): ManagerAssignment {
  return { ...draft, revision: latest.revision };
}

// A periodic synchronization must never replace an open draft. The draft keeps
// the person and team being typed while the table adopts the server rows; a
// concurrent revision is reported as a conflict instead of being merged away.
export function managerSync(
  latest: ManagerAssignment[],
  draft: ManagerAssignment | undefined,
): ManagerSyncResult {
  const server = draft ? latest.find((item) => item.scope_key === draft.scope_key) : undefined;
  return {
    assignments: latest,
    conflict: draft && server && server.revision > draft.revision ? server : undefined,
    // Revision 0 is a draft that was never saved, so its absence is expected.
    removed: !!draft && draft.revision > 0 && !server,
  };
}

export function managerScope(account: ManagerProviderResource): string | undefined {
  const scope = account.account_scope;
  if (account.identity_verified !== true) return undefined;
  if (
    !scope?.provider_id ||
    !scope.profile_id ||
    !scope.account_id ||
    !scope.identity_version ||
    scope.provider_id !== account.provider
  )
    return undefined;
  return [scope.provider_id, scope.account_id, scope.identity_version].join('/');
}

export function managerRows(
  accounts: ManagerProviderResource[],
  assignments: ManagerAssignment[],
  now?: number,
): ManagerAccountRow[] {
  const byScope = new Map(assignments.map((item) => [item.scope_key, item]));
  const rows: ManagerAccountRow[] = [];
  const byAccountScope = new Map<string, number>();
  const windowsByScope = new Map<string, Map<string, ManagerObservedWindow>>();
  const rank = (account: ManagerProviderResource) => {
    const observed = Date.parse(account.quota_view?.fetched_at ?? '');
    return [Number(account.authenticated), Number.isFinite(observed) ? observed : 0] as const;
  };
  const clock = now ?? Date.now();
  for (const account of accounts) {
    const scope = managerScope(account);
    const observedWindows = managerWindows(account, clock);
    const index = scope ? byAccountScope.get(scope) : undefined;
    if (index !== undefined && scope) {
      const current = rows[index].account;
      const candidateRank = rank(account);
      const currentRank = rank(current);
      if (
        candidateRank[0] > currentRank[0] ||
        (candidateRank[0] === currentRank[0] &&
          (candidateRank[1] > currentRank[1] ||
            (candidateRank[1] === currentRank[1] && account.profile < current.profile)))
      ) {
        rows[index] = {
          account,
          scope,
          assignment: byScope.get(scope),
          windows: rows[index].windows,
        };
      }
      mergeAccountWindows(windowsByScope.get(scope)!, observedWindows);
      rows[index].windows = Array.from(windowsByScope.get(scope)!.values());
      continue;
    }
    if (scope) {
      byAccountScope.set(scope, rows.length);
      const merged = new Map<string, ManagerObservedWindow>();
      mergeAccountWindows(merged, observedWindows);
      windowsByScope.set(scope, merged);
      rows.push({
        account,
        scope,
        assignment: byScope.get(scope),
        windows: Array.from(merged.values()),
      });
    } else {
      rows.push({ account, scope, assignment: undefined, windows: observedWindows });
    }
  }
  return rows;
}

function preferWindow(
  current: ManagerObservedWindow,
  candidate: ManagerObservedWindow,
): ManagerObservedWindow {
  if (candidate.observedAt === current.observedAt) {
    // Same instant: a measurement outranks an unmeasured marker of the same
    // dimension and cycle, and equal evidence keeps the first sample stable.
    const measuredCandidate = candidate.remaining !== null;
    const measuredCurrent = current.remaining !== null;
    if (measuredCandidate === measuredCurrent) return current;
    return measuredCandidate
      ? candidate
      : {
          ...current,
          limited: current.limited || candidate.limited,
          unlimited: current.unlimited || candidate.unlimited,
        };
  }
  const newer = candidate.observedAt > current.observedAt ? candidate : current;
  const older = newer === candidate ? current : candidate;
  // The newest observation defines the state of this dimension and cycle, but
  // only a real measurement may carry a percentage: neither an explicit
  // unlimited marker nor a missing percentage may erase the latest valid
  // measurement read from another alias of the same verified account.
  if (newer.remaining !== null || newer.unlimited || older.remaining === null) return newer;
  return {
    ...newer,
    remaining: older.remaining,
    measuredAt: older.measuredAt ?? older.observedAt,
  };
}

function mergeAccountWindows(
  merged: Map<string, ManagerObservedWindow>,
  candidates: ManagerObservedWindow[],
) {
  for (const candidate of candidates) {
    const current = merged.get(candidate.mergeKey);
    merged.set(candidate.mergeKey, current ? preferWindow(current, candidate) : candidate);
  }
}

export function managerWindows(
  account: ManagerProviderResource,
  now: number,
): ManagerObservedWindow[] {
  const qv = account.quota_view;
  // Reconciled with the backend: internal/core/quota rejects an observation as
  // stale past DefaultTTL (5 minutes) and tolerates one minute of clock skew.
  // The previous fixed 600000 ms cut kept 10-minute-old evidence as current
  // capacity, which the projection no longer trusts.
  if (
    !account.authenticated ||
    !isQuotaObservationCurrent(qv?.fetched_at, now) ||
    !['LIVE', 'CACHED', 'OK', 'RATE_LIMITED'].includes(qv?.status?.toUpperCase() ?? '')
  ) {
    return [];
  }
  const observedAt = Date.parse(qv?.fetched_at ?? '');
  return (qv?.model_groups ?? []).flatMap((group) =>
    (group.windows ?? []).flatMap((window) => {
      const reset = window.reset_time ? Date.parse(window.reset_time) : undefined;
      const unlimited = isExplicitUnlimitedWindow(window);
      const limited =
        account.rate_limited ||
        isRateLimitedStatus(qv?.status) ||
        isRateLimitedStatus(window.status);
      const remaining = window.remaining;
      const measured =
        !!window.kind &&
        window.kind !== 'unknown' &&
        typeof remaining === 'number' &&
        Number.isFinite(remaining) &&
        remaining >= 0 &&
        remaining <= 100;
      if (
        (!unlimited && !limited && !measured) ||
        (reset !== undefined && (!Number.isFinite(reset) || reset <= now))
      ) {
        return [];
      }
      return [
        {
          key: [group.key, group.name, window.kind, window.label, reset ?? ''].join('/'),
          mergeKey: [
            group.key || '',
            group.key ? '' : group.name || '',
            window.kind || (unlimited ? 'unlimited' : 'unknown'),
            reset ?? '',
          ].join('/'),
          label: [group.name, window.label || window.kind].filter(Boolean).join(' · '),
          group: group.key || '',
          kind: window.kind || (unlimited ? 'unlimited' : 'unknown'),
          remaining: unlimited || !measured ? null : (remaining ?? null),
          unlimited,
          limited,
          reset,
          observedAt,
          measuredAt: measured && !unlimited ? observedAt : undefined,
        },
      ];
    }),
  );
}

// Only attach metrics to the same account identity and quota dimension.
export function managerMetric(
  metrics: ManagerWindowMetric[],
  account: ManagerProviderResource,
  group: string,
  kind: string,
  reset: number | undefined,
  now: number,
  assignmentSince?: string,
) {
  const scope = managerScope(account);
  if (!scope || !account.authenticated) return undefined;
  const candidates = metrics.filter((m) => {
    const expires = Date.parse(m.expires_at);
    if (!Number.isFinite(expires) || expires <= now) return false;
    if (m.scope_key !== scope || m.provider !== account.provider) return false;
    if (m.group !== group || m.kind !== kind) return false;
    // A window without a provable reset cannot borrow evidence from a concrete
    // cycle; equal resets are required to avoid mixing periods.
    if (reset === undefined) return !m.reset_at;
    return Date.parse(m.reset_at ?? '') === reset;
  });
  // The most recent valid measurement wins; an expired newer row never hides
  // an older one that is still usable.
  const value = candidates.sort((a, b) => Date.parse(b.expires_at) - Date.parse(a.expires_at))[0];
  if (!value) return undefined;
  const sameReset =
    reset !== undefined &&
    Date.parse(value.reset_at || '') === reset &&
    Date.parse(value.forecast?.reset_at || '') === reset;
  const sameAssignment = !!assignmentSince && assignmentSince === value.assignment_since;
  return {
    ...value,
    forecast: sameReset ? value.forecast : undefined,
    mean_peak: sameAssignment ? value.mean_peak : undefined,
    cycles: sameAssignment ? value.cycles : 0,
  };
}
