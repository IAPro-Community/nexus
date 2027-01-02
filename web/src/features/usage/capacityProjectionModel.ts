import type { CapacityResourceStatus } from '../../types';

interface CapacityProjection {
  resetAt: number;
  percent?: number;
  exhaustsAt?: number;
}

const timestamp = (value?: string | null): number | undefined => {
  const ms = value ? Date.parse(value) : NaN;
  return Number.isFinite(ms) ? ms : undefined;
};

// This presentation-only projection cannot grant execution eligibility.
export const capacityProjection = (
  resource: CapacityResourceStatus | null | undefined,
  now: number,
): CapacityProjection | undefined => {
  if (!resource || resource.state === 'UNKNOWN' || !Number.isFinite(now)) return undefined;
  const expiry = timestamp(resource.expires_at);
  const observed = timestamp(resource.last_observed_at);
  if (expiry === undefined || expiry <= now || observed === undefined || observed > now) {
    return undefined;
  }
  const resetAt = timestamp(resource.reset_at);
  if (resetAt === undefined || resetAt <= now) return undefined;

  const result: CapacityProjection = { resetAt };
  const pace = resource.pace;
  if (!pace || timestamp(pace.reset_at) !== resetAt) return result;
  const percent = pace.projected_used_at_reset;
  if (typeof percent === 'number' && Number.isFinite(percent) && percent >= 0) {
    result.percent = percent;
  }
  const exhaustsAt = timestamp(pace.exhausts_at);
  if (
    pace.status === 'RISING' &&
    exhaustsAt !== undefined &&
    exhaustsAt > now &&
    exhaustsAt <= resetAt
  ) {
    result.exhaustsAt = exhaustsAt;
  }
  return result;
};
