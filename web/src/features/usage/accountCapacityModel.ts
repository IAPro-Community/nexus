import { asArray } from '../../lib/safeArray';
import type { ProviderAccount } from '../../types';
import {
  accountQuotaState,
  projectUsageWindow,
  windowKindLabelKey,
  type UsageWindowState,
} from './usageModel';

export type AccountCapacity = {
  id: string;
  name: string;
  /** Percentage left in the tightest window, only when it was measured. */
  remaining: number | null;
  state: UsageWindowState | 'signIn';
  windowKey: string | null;
  resetTime?: string;
};

type Group = NonNullable<NonNullable<ProviderAccount['quota_view']>['model_groups']>[number];
type Window = NonNullable<Group['windows']>[number];

/** The account stops at its tightest window, so that is the one worth showing. */
function tightest(windows: Window[], view: ProviderAccount['quota_view'], now: number) {
  const read = windows.map((window) => ({
    window,
    ...projectUsageWindow(window, {
      now,
      status: view?.status,
      fetchedAt: view?.fetched_at ?? '',
    }),
  }));
  const measured = read.filter((item) => item.remaining !== null);
  if (measured.length === 0) return read[0];
  return measured.reduce((low, item) =>
    (item.remaining ?? 0) < (low.remaining ?? 0) ? item : low,
  );
}

export function accountCapacity(account: ProviderAccount, now = Date.now()): AccountCapacity {
  const base = {
    id: account.id,
    name: [account.provider, account.profile].filter(Boolean).join(', '),
    remaining: null,
    windowKey: null,
  };
  if (!account.authenticated || accountQuotaState(account, now) === 'unauthenticated') {
    return { ...base, state: 'signIn' };
  }
  const groups = asArray<Group>(account.quota_view?.model_groups);
  const primary = groups.filter((group) => group.tier !== 'auxiliary');
  // Independent pools: work can continue in the one with the most room.
  const [best] = (primary.length > 0 ? primary : groups)
    .map((group) => tightest(asArray<Window>(group.windows), account.quota_view, now))
    .filter((item) => item !== undefined)
    .sort((a, b) => (b.remaining ?? -1) - (a.remaining ?? -1));
  if (!best) return { ...base, state: account.rate_limited ? 'limited' : 'unmeasured' };
  return {
    ...base,
    remaining: best.remaining,
    state: best.state,
    windowKey: windowKindLabelKey(best.window.kind),
    resetTime: best.window.reset_time,
  };
}

/** Measured accounts first, the ones closest to running out on top. */
export function listAccountCapacity(
  accounts: ProviderAccount[],
  now = Date.now(),
): AccountCapacity[] {
  return asArray<ProviderAccount>(accounts)
    .map((account) => accountCapacity(account, now))
    .sort((a, b) => (a.remaining ?? 101) - (b.remaining ?? 101) || a.name.localeCompare(b.name));
}
