import type { MaestroSubmissionStatus } from '../../types';
import { isMissionActive } from '../../shared/useMaestroMissions';

type Tone = 'default' | 'brand' | 'success' | 'warning' | 'danger';

export const missionTone: Record<MaestroSubmissionStatus, Tone> = {
  PENDING_WORKER: 'default',
  CLAIMED: 'brand',
  DISPATCHED: 'brand',
  CANCEL_REQUESTED: 'warning',
  RECONCILIATION_REQUIRED: 'warning',
  BLOCKED: 'warning',
  COMPLETED: 'success',
  FAILED: 'danger',
  TIMED_OUT: 'danger',
  CANCELLED: 'default',
};

export const MISSION_GROUPS = ['stuck', 'active', 'past'] as const;
export type MissionGroup = (typeof MISSION_GROUPS)[number];

/** Stuck missions come first: they do not move without a person. */
export const missionGroup = (status: MaestroSubmissionStatus): MissionGroup =>
  status === 'BLOCKED' || status === 'RECONCILIATION_REQUIRED'
    ? 'stuck'
    : isMissionActive(status)
      ? 'active'
      : 'past';

const PROVIDERS: Record<string, string> = {
  agy: 'Antigravity',
  claude: 'Claude',
  codex: 'Codex',
  opencode: 'OpenCode',
};

/** The server sends one provider per task; the reader wants each name once. */
export const providerNames = (providers: string[]) =>
  [...new Set(providers)].map((id) => PROVIDERS[id] ?? id).join(', ');
