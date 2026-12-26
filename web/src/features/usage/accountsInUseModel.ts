import type { RuntimeSession } from '../../types';
import { asArray } from '../../lib/safeArray';

const ACTIVE_STATES = new Set<RuntimeSession['state']>([
  'STARTING',
  'RUNNING',
  'WAITING',
  'APPROVAL',
  'DETACHED',
  'HANDOFF',
]);
const NEEDS_USER_STATES = new Set<RuntimeSession['state']>(['WAITING', 'APPROVAL']);

export type AccountInUse = { sessions: number; needsUser: number };

export const accountKey = (provider: string, profile: string) => `${provider}/${profile}`;

/** Active sessions per account, whether a project or a plain terminal opened them. */
export function groupAccountsInUse(
  runtimes: readonly RuntimeSession[] | null | undefined,
): Record<string, AccountInUse> {
  const accounts: Record<string, AccountInUse> = {};
  for (const runtime of asArray<RuntimeSession>(runtimes)) {
    if (!ACTIVE_STATES.has(runtime.state)) continue;
    const provider = runtime.provider_id || runtime.provider || '';
    const profile = runtime.profile_id || runtime.profile || '';
    if (!provider || !profile) continue;
    const entry = (accounts[accountKey(provider, profile)] ??= { sessions: 0, needsUser: 0 });
    entry.sessions += 1;
    if (NEEDS_USER_STATES.has(runtime.state)) entry.needsUser += 1;
  }
  return accounts;
}
