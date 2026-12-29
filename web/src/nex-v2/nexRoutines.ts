import type { NexV2HudState } from './nexV2Types';
import { resolveLowestQuotaPercent } from './nexV2HudHelpers';

export const routineIds = ['morning', 'pending', 'agents', 'savings', 'resume'] as const;
export type RoutineId = (typeof routineIds)[number];
export interface Schedule {
  time: string;
  paused: boolean;
  enabled: RoutineId[];
}
export const defaults: Schedule = { time: '08:00', paused: false, enabled: [] };
export function parseSchedule(raw: string | null): Schedule {
  if (!raw) return defaults;
  try {
    const value: unknown = JSON.parse(raw);
    if (
      !value ||
      typeof value !== 'object' ||
      !('time' in value) ||
      typeof value.time !== 'string' ||
      !/^([01]\d|2[0-3]):[0-5]\d$/.test(value.time) ||
      !('paused' in value) ||
      typeof value.paused !== 'boolean' ||
      !('enabled' in value) ||
      !Array.isArray(value.enabled)
    )
      return defaults;
    const ids: unknown[] = value.enabled;
    return {
      time: value.time,
      paused: value.paused,
      enabled: routineIds.filter((id) => ids.includes(id)),
    };
  } catch {
    return defaults;
  }
}
export function routineSnapshot(hud: NexV2HudState, now: Date) {
  const scoped = (item: { project_id?: string }) =>
    !hud.project_id || item.project_id === hud.project_id;
  const sessions = (hud.runtime_attention ?? []).filter(scoped);
  const waiting = new Set(sessions.map((s) => s.runtime_id));
  const longWait = new Set(
    sessions
      .filter((s) => now.getTime() - Date.parse(s.updated_at) >= 15 * 60000)
      .map((s) => s.runtime_id),
  );
  const missions = (hud.missions ?? []).filter(scoped);
  return {
    missions: missions.length,
    decisions: missions.filter((m) => m.needs_user).length,
    waiting: waiting.size,
    longWait: longWait.size,
    alerts: (hud.alerts ?? []).filter(
      (a) => !a.acked && !(Date.parse(a.snoozed_until ?? '') > now.getTime()),
    ).length,
    finished: (hud.runtime_finished ?? []).filter(scoped).length,
    quota: resolveLowestQuotaPercent(hud),
  };
}
export function routineDue(schedule: Schedule, now: Date) {
  const [hours, minutes] = schedule.time.split(':').map(Number);
  return (
    !schedule.paused &&
    schedule.enabled.length > 0 &&
    now.getHours() * 60 + now.getMinutes() >= hours * 60 + minutes
  );
}
