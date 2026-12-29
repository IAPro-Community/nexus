import { useEffect, useRef, useState } from 'react';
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
const reviewLimit = 10;
export type RoutineReview = { at: number; steps: RoutineId[] };

// A missing key means no consent. An empty list opts in to future reviews.
// Reconstruct the whitelist before every write, even for previous records.
export function parseRoutineReviews(raw: string | null): RoutineReview[] | null {
  if (!raw) return null;
  try {
    const value: unknown = JSON.parse(raw);
    if (!Array.isArray(value)) return null;
    const reviews: RoutineReview[] = [];
    for (const entry of value.slice(0, reviewLimit) as unknown[]) {
      if (
        !entry ||
        typeof entry !== 'object' ||
        !('at' in entry) ||
        typeof entry.at !== 'number' ||
        !Number.isSafeInteger(entry.at) ||
        entry.at <= 0 ||
        entry.at > 8640000000000000 ||
        !('steps' in entry) ||
        !Array.isArray(entry.steps)
      )
        return null;
      const ids: unknown[] = entry.steps;
      const steps = routineIds.filter((id) => ids.includes(id));
      if (steps.length === 0 || steps.length !== ids.length) return null;
      reviews.push({ at: entry.at, steps });
    }
    return reviews;
  } catch {
    return null;
  }
}

export function saveRoutineReview(key: string, steps: RoutineId[]): RoutineReview[] | null {
  // A different HUD may have revoked consent since the review started.
  const current = parseRoutineReviews(localStorage.getItem(key));
  if (!current) return null;
  const selected = routineIds.filter((id) => steps.includes(id));
  if (!selected.length) return current;
  const next = [{ at: Date.now(), steps: selected }, ...current].slice(0, reviewLimit);
  localStorage.setItem(key, JSON.stringify(next));
  return next;
}

export function routineFresh(timestamp: number, now: number) {
  return Number.isFinite(timestamp) && Math.abs(now - timestamp) < 300000;
}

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
  const unavailable = (status?: string) =>
    status === 'UNAVAILABLE' || status === 'SNAPSHOT_UNAVAILABLE';
  const noMissions = unavailable(hud.system?.missions);
  const noCapacity = unavailable(hud.system?.capacity) || unavailable(hud.system?.resources);
  return {
    missions: noMissions ? null : missions.length,
    decisions: noMissions ? null : missions.filter((m) => m.needs_user).length,
    waiting: waiting.size,
    longWait: longWait.size,
    alerts: noCapacity
      ? null
      : (hud.alerts ?? []).filter(
          (a) => !a.acked && !(Date.parse(a.snoozed_until ?? '') > now.getTime()),
        ).length,
    finished: (hud.runtime_finished ?? []).filter(scoped).length,
    quota: noCapacity ? null : resolveLowestQuotaPercent(hud),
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

interface ManualReview {
  timestamp: number;
  steps: RoutineId[];
  index: number;
  data: ReturnType<typeof routineSnapshot>;
}

function read(key: string) {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

export function useDailyRoutines(hud: NexV2HudState, offline: boolean, privacy: boolean) {
  const key = 'nexus:nex:routines:v1:' + JSON.stringify(hud.project_id ?? '');
  const historyKey = key + ':reviews';
  const [schedule, setSchedule] = useState(() => parseSchedule(read(key)));
  const [history, setHistory] = useState(() => parseRoutineReviews(read(historyKey)));
  const [failed, setFailed] = useState(false);
  const [historyFailed, setHistoryFailed] = useState(false);
  const [revocationFailed, setRevocationFailed] = useState(false);
  const [run, setRun] = useState<ManualReview | null>(null);
  const [done, setDone] = useState(false);
  const startButton = useRef<HTMLButtonElement>(null);
  const heading = useRef<HTMLElement>(null);
  const timestamp = Date.parse(hud.generated_at);
  const now = new Date();
  const fresh = !offline && !privacy && routineFresh(timestamp, +now);
  const enabled = schedule.enabled;
  const due = routineDue(schedule, now);
  const active = run && fresh && !schedule.paused && routineFresh(run.timestamp, +now) ? run : null;
  const reviewing = active && active.index === active.steps.length;
  useEffect(() => {
    function sync(event: StorageEvent) {
      if (event.key === key || event.key === null) {
        setSchedule(parseSchedule(read(key)));
        setRun(null);
      }
      if (event.key === historyKey || event.key === null) {
        setHistory(parseRoutineReviews(read(historyKey)));
        setHistoryFailed(false);
        setRevocationFailed(false);
      }
    }
    window.addEventListener('storage', sync);
    return () => window.removeEventListener('storage', sync);
  }, [key, historyKey]);

  useEffect(() => {
    if (!active) {
      if (run) setRun(null);
      return;
    }
    heading.current?.focus();
    heading.current?.scrollIntoView?.({ block: 'start' });
    const expiry = window.setTimeout(() => setRun(null), active.timestamp + 300000 - Date.now());
    return () => window.clearTimeout(expiry);
  }, [active, run]);

  function save(next: Schedule) {
    try {
      if (next.enabled.length === 0) localStorage.removeItem(key);
      else localStorage.setItem(key, JSON.stringify(next));
      setFailed(false);
      setSchedule(next);
    } catch {
      setFailed(true);
      if (next.paused || !next.enabled.length) setSchedule(next);
    }
  }
  function consent(enabled: boolean) {
    try {
      if (!enabled) localStorage.removeItem(historyKey);
      else localStorage.setItem(historyKey, '[]');
      setHistory(enabled ? [] : null);
      setHistoryFailed(false);
      setRevocationFailed(false);
    } catch {
      setHistoryFailed(true);
      setRevocationFailed(!enabled);
    }
  }
  function revoke() {
    save(defaults);
    consent(false);
    setDone(false);
  }

  function start() {
    const current = new Date();
    if (offline || privacy || schedule.paused || !routineFresh(timestamp, +current)) return;
    setDone(false);
    setRun({
      timestamp,
      steps: routineIds.filter((id) => !enabled.length || enabled.includes(id)),
      index: 0,
      data: routineSnapshot(hud, current),
    });
  }

  function close(completed: boolean) {
    if (completed && (!active || !reviewing || !routineFresh(active.timestamp, Date.now()))) {
      setRun(null);
      return;
    }
    if (completed && active && history && !revocationFailed) {
      try {
        setHistory(saveRoutineReview(historyKey, active.steps));
        setHistoryFailed(false);
      } catch {
        setHistoryFailed(true);
        return;
      }
    }
    setDone(completed);
    setRun(null);
    window.requestAnimationFrame?.(() => startButton.current?.focus());
  }

  return {
    active,
    reviewing,
    due,
    fresh,
    timestamp,
    schedule,
    history,
    failed,
    historyFailed,
    heading,
    startButton,
    done,
    start,
    close,
    setRun,
    consent,
    save,
    revoke,
  };
}
