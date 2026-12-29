import { asArray } from '../../lib/safeArray';
import type { EntryOrderItem, ProviderAccount } from '../../types';
import { accountCapacity } from './accountCapacityModel';
import {
  accountQuotaState,
  displayLabelKey,
  isAccountAuthRequired,
  isQuotaObservationCurrent,
  projectUsageWindow,
  windowDurationMinutes,
  windowKindLabelKey,
  windowResetsSoon,
  type UsageWindowProjection,
} from './usageModel';

/** Below this share of the tightest window the account is worth a warning. */
export const NEAR_LIMIT_PERCENT = 25;

/** Best first: also the order of the list. */
const STATUS_ORDER = [
  'available',
  'nearLimit',
  'degraded',
  'unavailable',
  'limited',
  'unknown',
  'reserved',
  'signIn',
] as const;
export type AccountRowStatus = (typeof STATUS_ORDER)[number];

export const ACCOUNT_FILTERS = ['all', 'usable', 'limited', 'unknown', 'signIn', 'other'] as const;
export type AccountFilter = (typeof ACCOUNT_FILTERS)[number];

const FILTER_OF: Record<AccountRowStatus, Exclude<AccountFilter, 'all'>> = {
  available: 'usable',
  nearLimit: 'usable',
  limited: 'limited',
  unknown: 'unknown',
  signIn: 'signIn',
  degraded: 'other',
  unavailable: 'other',
  reserved: 'other',
};

export type AccountMeter = {
  key: string;
  /** Independent quota pool, only when the account has more than one. */
  group: string;
  groupKey: string | null;
  windowKey: string | null;
  minutes: number | null;
  label: string;
  reading: UsageWindowProjection;
  resetTime?: string;
  resetDescription?: string;
  resetsSoon: boolean;
};

export type AccountRow = {
  account: ProviderAccount;
  name: string;
  status: AccountRowStatus;
  meters: AccountMeter[];
  recommended: boolean;
  /** Place in the launch order of its provider; 0 when out of it or unknown. */
  position: number;
  outReason?: { code: string; text: string };
};

type Group = NonNullable<NonNullable<ProviderAccount['quota_view']>['model_groups']>[number];
type Window = NonNullable<Group['windows']>[number];

export const accountLabel = (account: ProviderAccount) =>
  [account.provider, account.profile].filter(Boolean).join(', ');

function accountMeters(account: ProviderAccount, now: number): AccountMeter[] {
  const view = account.quota_view;
  const groups = asArray<Group>(view?.model_groups);
  return groups.flatMap((group, groupIndex) =>
    asArray<Window>(group.windows).map((window, index) => ({
      key: `${groupIndex}-${index}`,
      group: groups.length > 1 ? group.name || '' : '',
      groupKey: groups.length > 1 ? displayLabelKey(group.name, group.key) : null,
      windowKey: windowKindLabelKey(window.kind) || displayLabelKey(window.label),
      minutes: windowDurationMinutes(window.kind),
      label: window.label || (window.kind === 'unlimited' ? '' : window.kind) || '',
      reading: projectUsageWindow(window, {
        now,
        status: view?.status,
        fetchedAt: view?.fetched_at ?? '',
      }),
      resetTime: window.reset_time,
      resetDescription: window.reset_desc,
      resetsSoon: isQuotaObservationCurrent(view?.fetched_at, now) && windowResetsSoon(window, now),
    })),
  );
}

function rowStatus(
  account: ProviderAccount,
  meters: AccountMeter[],
  now: number,
): AccountRowStatus {
  if (isAccountAuthRequired(account)) return 'signIn';
  if (account.monitoring_only) return 'reserved';
  const quota = accountQuotaState(account, now);
  if (quota === 'blocked' || quota === 'exhausted' || account.rate_limited) return 'limited';
  if (account.health === 'unhealthy' || account.health === 'degraded') return 'degraded';
  // Without a number or an explicit "no limit", saying "available" is a guess.
  if (!meters.some(({ reading }) => ['measured', 'unlimited'].includes(reading.state))) {
    return 'unknown';
  }
  if (!account.available) return 'unavailable';
  const { remaining } = accountCapacity(account, now);
  return remaining !== null && remaining < NEAR_LIMIT_PERCENT ? 'nearLimit' : 'available';
}

export function buildAccountRows(
  accounts: ProviderAccount[],
  recommended: ProviderAccount | undefined,
  now: number,
  entryOrder?: EntryOrderItem[] | null,
): AccountRow[] {
  const order = new Map(
    asArray<EntryOrderItem>(entryOrder).map((item) => [`${item.provider}:${item.profile}`, item]),
  );
  const queueRank = (row: AccountRow) => row.position || Number.MAX_SAFE_INTEGER;
  return asArray<ProviderAccount>(accounts)
    .map((account) => {
      const meters = accountMeters(account, now);
      const entry = order.get(`${account.provider}:${account.profile}`);
      return {
        account,
        name: account.display_name || accountLabel(account),
        status: rowStatus(account, meters, now),
        meters,
        recommended:
          recommended?.provider === account.provider && recommended.profile === account.profile,
        position: entry?.position ?? 0,
        outReason:
          entry && entry.position === 0
            ? { code: entry.reason_code ?? '', text: entry.reason ?? '' }
            : undefined,
      };
    })
    .sort(
      (a, b) =>
        (order.size
          ? (a.account.provider ?? '').localeCompare(b.account.provider ?? '') ||
            queueRank(a) - queueRank(b)
          : 0) ||
        Number(b.recommended) - Number(a.recommended) ||
        STATUS_ORDER.indexOf(a.status) - STATUS_ORDER.indexOf(b.status) ||
        accountLabel(a.account).localeCompare(accountLabel(b.account)),
    );
}

export function countAccountRows(rows: AccountRow[]): Record<AccountFilter, number> {
  const counts = { all: rows.length, usable: 0, limited: 0, unknown: 0, signIn: 0, other: 0 };
  for (const row of rows) counts[FILTER_OF[row.status]] += 1;
  return counts;
}

export function filterAccountRows(
  rows: AccountRow[],
  filter: AccountFilter,
  query: string,
): AccountRow[] {
  const wanted = query.trim().toLowerCase();
  return rows.filter(
    ({ account, name, status }) =>
      (filter === 'all' || FILTER_OF[status] === filter) &&
      [
        name,
        account.provider,
        account.profile,
        account.quota_view?.account,
        account.quota_view?.plan,
      ]
        .filter(Boolean)
        .some((text) => String(text).toLowerCase().includes(wanted)),
  );
}
