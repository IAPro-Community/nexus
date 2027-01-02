import type { ProviderAccount } from '../../types';
import { buildAccountRows, type AccountMeter, type AccountRow } from './accountRowModel';

/** One account in one line: what is left, until when and when it was read. */
export interface AccountGlance {
  provider: string;
  profile: string;
  status: AccountRow['status'];
  /** Percent left in the tightest window; null when nobody measured it. */
  remaining: number | null;
  unlimited: boolean;
  meter: AccountMeter | null;
  resetTime?: string;
  /** Last successful observation, never the last attempt. */
  readAt?: string;
}

export function glanceOf(row: AccountRow): AccountGlance {
  const measured = row.meters
    .filter(({ reading }) => reading.state === 'measured')
    .sort((a, b) => (a.reading.remaining ?? 0) - (b.reading.remaining ?? 0));
  const tightest = measured[0] ?? null;
  return {
    provider: row.account.provider,
    profile: row.account.profile,
    status: row.status,
    remaining: tightest?.reading.remaining ?? null,
    unlimited: !tightest && row.meters.some(({ reading }) => reading.state === 'unlimited'),
    meter: tightest,
    resetTime: tightest?.resetTime,
    readAt: row.meters.length > 0 ? row.account.quota_view?.fetched_at : undefined,
  };
}

export function accountGlances(accounts: ProviderAccount[], now: number): AccountGlance[] {
  return buildAccountRows(accounts, undefined, now).map(glanceOf);
}

export function accountsGlance(glances: AccountGlance[]) {
  const measured = glances
    .filter(({ remaining, status }) => remaining !== null && status !== 'reserved')
    .sort((a, b) => (a.remaining ?? 0) - (b.remaining ?? 0));
  return {
    total: glances.length,
    unknown: glances.filter(({ status }) => status === 'unknown').length,
    tightest: measured[0] ?? null,
  };
}
