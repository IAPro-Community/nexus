import type { NexOperationalMood } from './motion/nexBehaviorState';
import type {
  NexV2HudAlert,
  NexV2HudState,
  NexV2NotificationLevel,
  NexV2TabId,
} from './nexV2Types';

const DISMISSED_ALERTS_STORAGE_KEY = 'iapro:nexus:nex-v2-dismissed-alerts:v1';
const MAX_DISMISSED_ALERTS = 500;

export function loadDismissedNexV2Alerts(): Record<string, boolean> {
  if (typeof window === 'undefined') return {};
  try {
    const raw = JSON.parse(
      window.localStorage.getItem(DISMISSED_ALERTS_STORAGE_KEY) || '[]',
    ) as unknown;
    if (!Array.isArray(raw)) return {};
    return Object.fromEntries(
      raw.filter((item): item is string => typeof item === 'string').map((item) => [item, true]),
    );
  } catch {
    return {};
  }
}

export function persistDismissedNexV2Alert(fingerprint: string): void {
  if (!fingerprint || typeof window === 'undefined') return;
  try {
    const dismissed = loadDismissedNexV2Alerts();
    const entries = Object.keys(dismissed).filter((item) => item !== fingerprint);
    window.localStorage.setItem(
      DISMISSED_ALERTS_STORAGE_KEY,
      JSON.stringify([...entries.slice(-(MAX_DISMISSED_ALERTS - 1)), fingerprint]),
    );
  } catch {
    // The notification bubble remains dismissible for this WebView session.
  }
}

export function persistDismissedNexV2Alerts(dismissed: Record<string, boolean>): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(
      DISMISSED_ALERTS_STORAGE_KEY,
      JSON.stringify(
        Object.keys(dismissed)
          .filter((key) => dismissed[key])
          .slice(-MAX_DISMISSED_ALERTS),
      ),
    );
  } catch {
    // The in-memory dismissal still applies for this WebView session.
  }
}

/** Dismissals belong to a currently visible alert episode, not its next reuse. */
export function pruneDismissedNexV2Alerts(
  dismissed: Record<string, boolean>,
  hudState: NexV2HudState,
): Record<string, boolean> {
  const current = new Set<string>();
  for (const alert of hudState.alerts ?? []) {
    if (!alert.acked) current.add(alert.fingerprint);
  }
  for (const runtime of hudState.runtime_attention ?? []) {
    current.add(`runtime:${runtime.runtime_id}:${runtime.fingerprint}`);
  }
  for (const mission of hudState.missions ?? []) {
    if (mission.needs_user) current.add(`mission:${mission.run_id}:${mission.current_stage}`);
  }
  for (const runtime of hudState.runtime_finished ?? []) {
    current.add(`finished:${runtime.fingerprint}`);
  }
  return Object.fromEntries(
    Object.keys(dismissed)
      .filter((fingerprint) => dismissed[fingerprint] && current.has(fingerprint))
      .map((fingerprint) => [fingerprint, true]),
  );
}

export function countAttentionItems(hudState: NexV2HudState | null): number {
  if (!hudState) return 0;
  const activeAlerts = (hudState.alerts ?? []).filter((a) => !a.acked).length;
  const runtimeAttention = (hudState.runtime_attention ?? []).length;
  const runtimeFinished = (hudState.runtime_finished ?? []).length;
  const blockedMissions = (hudState.missions ?? []).filter((m) => m.needs_user).length;
  return activeAlerts + runtimeAttention + runtimeFinished + blockedMissions;
}

export function hasCriticalAttention(hudState: NexV2HudState | null): boolean {
  if (!hudState) return false;
  return (
    (hudState.alerts ?? []).some(
      (a) => !a.acked && (a.severity || '').toUpperCase() === 'CRITICAL',
    ) ||
    (hudState.runtime_attention ?? []).some(
      (runtime) => runtime.reason.toUpperCase() === 'ERROR',
    ) ||
    (hudState.runtime_finished ?? []).some((runtime) => runtime.reason.toUpperCase() === 'ERROR')
  );
}

export function resolveLowestQuotaPercent(hudState: NexV2HudState | null): number | null {
  if (!hudState) return null;
  let minVal: number | null = null;
  for (const provider of hudState.providers ?? []) {
    if (
      provider.limiting_window &&
      typeof provider.limiting_window.remaining_percent === 'number'
    ) {
      const pct = Math.round(provider.limiting_window.remaining_percent);
      minVal = minVal === null ? pct : Math.min(minVal, pct);
    }
    for (const win of provider.windows ?? []) {
      if (typeof win.remaining_percent === 'number') {
        const pct = Math.round(win.remaining_percent);
        minVal = minVal === null ? pct : Math.min(minVal, pct);
      }
    }
  }
  return minVal;
}

export function resolveDefaultNexV2Tab(hudState: NexV2HudState | null): NexV2TabId {
  return countAttentionItems(hudState) > 0 ? 'attention' : 'resources';
}

export type QuotaTone = 'ok' | 'warning' | 'critical' | 'unknown';

export function resolveQuotaTone(percent: number | undefined | null): QuotaTone {
  if (typeof percent !== 'number' || !Number.isFinite(percent)) return 'unknown';
  if (percent < 20) return 'critical';
  if (percent <= 50) return 'warning';
  return 'ok';
}

export function resolveMoodTranslationKey(mood: NexOperationalMood): string {
  switch (mood) {
    case 'working':
      return 'nexV2.moodWorking';
    case 'attention':
      return 'nexV2.moodAttention';
    case 'critical':
      return 'nexV2.moodCritical';
    case 'offline':
      return 'nexV2.moodOffline';
    default:
      return 'nexV2.moodIdle';
  }
}

export function alertQualifiesForNotificationLevel(
  alert: NexV2HudAlert,
  level: NexV2NotificationLevel = 'important',
): boolean {
  if (level === 'quiet') return false;
  const severity = (alert.severity || '').toUpperCase();
  if (severity === 'CRITICAL') return true;
  if (level === 'critical') return false;
  if (level === 'all') return true;
  // Balanced ("important") mode: work-blocking attention, blocked missions, or <15% remaining quota.
  if (
    alert.category === 'runtime_attention' ||
    alert.category === 'runtime_finished' ||
    alert.category === 'mission_attention'
  ) {
    return true;
  }
  return typeof alert.remaining_percent === 'number' && alert.remaining_percent < 15;
}

/** What happened, in words; the server sends a code. */
export function runtimeReasonKey(reason: string | undefined): string {
  switch ((reason || '').toUpperCase()) {
    case 'APPROVAL':
      return 'nexV2.runtimeApproval';
    case 'AUTH':
      return 'nexV2.runtimeAuth';
    case 'TASK_COMPLETED':
      return 'nexV2.runtimeFinished';
    case 'ERROR':
      return 'nexV2.runtimeFailed';
    default:
      return 'nexV2.runtimeQuestion';
  }
}

export function resolveTopNexBubbleAlert(
  hudState: NexV2HudState | null,
  dismissedAlerts: Record<string, boolean>,
  labels?: { missionNeedsUserFallback?: string },
  notificationLevel: NexV2NotificationLevel = 'important',
): { alert: NexV2HudAlert | null; totalPending: number } {
  if (!hudState) return { alert: null, totalPending: 0 };
  const alerts = (hudState.alerts ?? []).filter((a) => !a.acked && !dismissedAlerts[a.fingerprint]);
  const criticalAlerts = alerts.filter((a) => (a.severity || '').toUpperCase() === 'CRITICAL');
  const standardAlerts = alerts.filter((a) => (a.severity || '').toUpperCase() !== 'CRITICAL');

  const runtimeAlerts: NexV2HudAlert[] = (hudState.runtime_attention ?? [])
    .map((r) => ({
      fingerprint: `runtime:${r.runtime_id}:${r.fingerprint}`,
      category: 'runtime_attention',
      severity: (r.reason || '').toUpperCase() === 'ERROR' ? 'CRITICAL' : 'WARNING',
      provider: r.provider,
      profile: r.project_name || r.project_id,
      reason_key: runtimeReasonKey(r.reason),
      acked: false,
      last_observed_at: r.updated_at || hudState.generated_at,
    }))
    .filter((a) => !dismissedAlerts[a.fingerprint]);

  const missionAlerts: NexV2HudAlert[] = (hudState.missions ?? [])
    .filter((m) => m.needs_user)
    .map((m) => ({
      fingerprint: `mission:${m.run_id}:${m.current_stage}`,
      category: 'mission_attention',
      severity: 'WARNING',
      provider: m.provider || 'Mission',
      profile: m.current_task_title || m.run_id,
      reason: m.intervention_reason || labels?.missionNeedsUserFallback || 'Intervenção necessária',
      acked: false,
      last_observed_at: m.updated_at || hudState.generated_at,
    }))
    .filter((a) => !dismissedAlerts[a.fingerprint]);

  const finishedAlerts: NexV2HudAlert[] = (hudState.runtime_finished ?? [])
    .map((r) => ({
      fingerprint: `finished:${r.fingerprint}`,
      category: 'runtime_finished',
      severity: (r.reason || '').toUpperCase() === 'ERROR' ? 'CRITICAL' : 'INFO',
      provider: r.provider,
      profile: r.project_name || r.project_id,
      reason_key: runtimeReasonKey(r.reason),
      acked: false,
      last_observed_at: r.updated_at || hudState.generated_at,
    }))
    .filter((a) => !dismissedAlerts[a.fingerprint]);

  const queue = [
    ...criticalAlerts,
    ...runtimeAlerts,
    ...missionAlerts,
    ...finishedAlerts,
    ...standardAlerts,
  ];
  const visible = queue.filter((a) => alertQualifiesForNotificationLevel(a, notificationLevel));
  return { alert: visible[0] ?? null, totalPending: queue.length };
}
