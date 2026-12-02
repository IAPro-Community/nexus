import type { RuntimeSession } from '../../types';
import { asArray } from '../../lib/safeArray';

// Terminal launches (`nexus <provider>`) register provider-scoped runtimes: they
// exist so account balancing can see which account is busy, not as project work.
const ACTIVE_STATES = new Set<RuntimeSession['state']>([
  'STARTING',
  'RUNNING',
  'WAITING',
  'APPROVAL',
  'DETACHED',
  'HANDOFF',
]);
const NEEDS_USER_STATES = new Set<RuntimeSession['state']>(['WAITING', 'APPROVAL']);

export type AccountInUse = {
  key: string;
  provider: string;
  profile: string;
  sessions: number;
  needsUser: number;
};

export const isProviderScopedRuntime = (runtime: RuntimeSession): boolean =>
  runtime.labels?.['nexus.scope'] === 'provider' && !runtime.project_id && !runtime.agent_id;

/** Groups active provider-scoped runtimes by the account they are using. */
export function groupAccountsInUse(
  runtimes: readonly RuntimeSession[] | null | undefined,
): AccountInUse[] {
  const accounts = new Map<string, AccountInUse>();
  for (const runtime of asArray<RuntimeSession>(runtimes)) {
    if (!isProviderScopedRuntime(runtime) || !ACTIVE_STATES.has(runtime.state)) continue;
    const provider = runtime.provider_id || runtime.provider || '';
    const profile = runtime.profile_id || runtime.profile || '';
    if (!provider || !profile) continue;
    const key = `${provider}/${profile}`;
    const entry = accounts.get(key) ?? { key, provider, profile, sessions: 0, needsUser: 0 };
    entry.sessions += 1;
    if (NEEDS_USER_STATES.has(runtime.state)) entry.needsUser += 1;
    accounts.set(key, entry);
  }
  return [...accounts.values()].sort(
    (a, b) => b.sessions - a.sessions || a.key.localeCompare(b.key),
  );
}
