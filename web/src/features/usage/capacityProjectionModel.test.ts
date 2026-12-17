import { describe, expect, it } from 'vitest';
import type { CapacityResourceStatus } from '../../types';
import { capacityProjection } from './capacityProjectionModel';

const now = Date.parse('2026-12-17T12:00:00Z');
const reset = '2026-12-17T13:00:00Z';
const resource: CapacityResourceStatus = {
  key: 'local',
  provider: 'codex',
  profile: 'test',
  quota_group: 'default',
  window_kind: '5h',
  state: 'WARNING',
  transitioned_at: '2026-12-17T11:55:00Z',
  last_observed_at: '2026-12-17T11:59:00Z',
  reset_at: reset,
  expires_at: '2026-12-17T12:05:00Z',
  acked: false,
  pace: {
    status: 'RISING',
    confidence: 'HIGH',
    samples: 6,
    used_per_hour: 50,
    projected_used_at_reset: 135,
    reset_at: reset,
    exhausts_at: '2026-12-17T12:30:00Z',
  },
};

describe('capacityProjection', () => {
  it('preserves projected overshoot and real reset timestamps', () => {
    expect(capacityProjection(resource, now)).toEqual({
      resetAt: Date.parse(reset),
      percent: 135,
      exhaustsAt: Date.parse('2026-12-17T12:30:00Z'),
    });
  });

  it('hides stale or unknown capacity', () => {
    expect(capacityProjection(resource, now + 5 * 60_000)).toBeUndefined();
    expect(capacityProjection({ ...resource, state: 'UNKNOWN' }, now)).toBeUndefined();
    expect(capacityProjection({ ...resource, reset_at: 'bad' }, now)).toBeUndefined();
  });

  it('does not borrow forecasts from other reset cycles', () => {
    expect(
      capacityProjection({ ...resource, reset_at: '2026-12-17T14:00:00Z' }, now),
    ).toEqual({ resetAt: Date.parse('2026-12-17T14:00:00Z') });
  });
});
