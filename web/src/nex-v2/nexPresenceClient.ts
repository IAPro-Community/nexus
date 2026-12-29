// The collapsed HUD must not import the chat transport or reply parser.
import { authedFetch } from './nexTransport';
export { ensureNexCoreConnection } from './nexTransport';
export { isDesktopApp as isDesktopShell } from '../platform/wailsHost';
export * from './nexPresenceState';
import type {
  NexV2EventsPage,
  NexV2HudProvider,
  NexV2HudSnapshotResult,
  NexV2HudState,
  NexV2ModelCatalogWatchSnapshot,
  NexV2PresenceState,
} from './nexV2Types';
export function asSafeArray<T>(value: T[] | null | undefined): T[] {
  return Array.isArray(value) ? value : [];
}

type NexV2HubPresenceInput = Pick<
  NexV2PresenceState,
  'paused' | 'showAvatar' | 'compactBar' | 'doNotDisturb'
> &
  Partial<Pick<NexV2PresenceState, 'notificationLevel' | 'hudMemoryMode'>>;

export function buildNexHubHeaders(presence?: NexV2HubPresenceInput): Record<string, string> {
  if (!presence) return {};
  // Keep NEX active across quiet/critical/important/on-demand modes so OS native popups stay suppressed.
  const hub = presence.paused ? 'paused' : 'active';
  const dnd = presence.doNotDisturb || presence.notificationLevel === 'quiet';
  return {
    'X-Nexus-Nex-Hub': hub,
    'X-Nexus-Nex-Dnd': dnd ? '1' : '0',
  };
}

export async function reportNexHubStatus(
  presence: NexV2HubPresenceInput,
  offline: boolean,
  keepalive = false,
): Promise<void> {
  const canNotify = !offline && !presence.paused;
  const effectiveDnd = presence.doNotDisturb || presence.notificationLevel === 'quiet';
  const reason = offline
    ? 'nex_offline'
    : presence.paused
      ? 'nex_paused'
      : effectiveDnd
        ? 'nex_dnd'
        : 'nex_active';
  try {
    await authedFetch('/api/v1/nex/hub-status', {
      method: 'POST',
      includeJson: true,
      keepalive,
      body: JSON.stringify({
        can_notify: canNotify,
        do_not_disturb: effectiveDnd,
        reason,
      }),
    });
  } catch {
    // Offline or closing windows rely on backend TTL lease expiration as fail-safe.
  }
}

function normalizeProvider(p: NexV2HudProvider): NexV2HudProvider {
  return {
    ...p,
    windows: asSafeArray(p.windows),
  };
}

export function normalizeHudState(
  raw: Partial<NexV2HudState> | null | undefined,
): NexV2HudState | null {
  if (!raw) return null;
  return {
    generated_at: raw.generated_at ?? '',
    project_id: raw.project_id,
    providers: asSafeArray(raw.providers).map(normalizeProvider),
    agents: asSafeArray(raw.agents),
    missions: asSafeArray(raw.missions),
    alerts: asSafeArray(raw.alerts),
    runtime_attention: asSafeArray(raw.runtime_attention),
    runtime_finished: asSafeArray(raw.runtime_finished),
    cost: raw.cost,
    primary: raw.primary ?? { kind: 'EMPTY' },
    system: {
      capacity: raw.system?.capacity || 'UNKNOWN',
      resources: raw.system?.resources || 'UNKNOWN',
      agents: raw.system?.agents || 'UNKNOWN',
      missions: raw.system?.missions || 'UNKNOWN',
      cost: raw.system?.cost || 'UNKNOWN',
      cache_ttl_millis: raw.system?.cache_ttl_millis || 15_000,
    },
  };
}

export async function fetchNexV2Hud(
  presence?: NexV2HubPresenceInput,
): Promise<NexV2HudSnapshotResult> {
  try {
    const res = await authedFetch('/api/v1/hud', {
      extraHeaders: buildNexHubHeaders(presence),
    });
    if (res.status >= 500) {
      return { offline: true, enabled: false, state: null, error: `HTTP ${res.status}` };
    }
    if (!res.ok) {
      return { offline: false, enabled: false, state: null, error: `HTTP ${res.status}` };
    }
    const payload = (await res.json()) as { enabled?: boolean; state?: Partial<NexV2HudState> };
    return {
      offline: false,
      enabled: Boolean(payload.enabled),
      state: normalizeHudState(payload.state),
    };
  } catch (err) {
    return {
      offline: true,
      enabled: false,
      state: null,
      error: err instanceof Error ? err.message : 'network error',
    };
  }
}

export function computeReconnectBackoffMs(consecutiveFailures: number): number {
  if (consecutiveFailures <= 0 || !Number.isFinite(consecutiveFailures)) {
    return 0;
  }
  const shift = Math.min(Math.floor(consecutiveFailures) - 1, 3);
  return Math.min(2000 * 2 ** shift, 15_000);
}

export async function fetchNexV2Events(
  since = 0,
  presence?: NexV2HubPresenceInput,
): Promise<NexV2EventsPage> {
  try {
    const query = since > 0 ? `?since=${encodeURIComponent(String(since))}` : '';
    const res = await authedFetch(`/api/v1/nex/events${query}`, {
      extraHeaders: buildNexHubHeaders(presence),
    });
    if (res.status >= 500 || !res.ok) {
      return {
        offline: res.status >= 500,
        revision: since,
        replay_truncated: false,
        events: [],
        model_watch_freshness: 'UNKNOWN',
      };
    }
    const payload = (await res.json()) as Partial<NexV2EventsPage>;
    return {
      offline: false,
      revision: typeof payload.revision === 'number' ? payload.revision : since,
      replay_truncated: Boolean(payload.replay_truncated),
      events: asSafeArray(payload.events),
      model_watch_freshness: payload.model_watch_freshness || 'UNKNOWN',
    };
  } catch {
    return {
      offline: true,
      revision: since,
      replay_truncated: false,
      events: [],
      model_watch_freshness: 'UNKNOWN',
    };
  }
}

export async function fetchNexV2ModelWatch(): Promise<NexV2ModelCatalogWatchSnapshot> {
  try {
    const res = await authedFetch('/api/v1/nex/models/watch');
    if (!res.ok) {
      return { freshness: 'UNKNOWN', entries: [], changes: [] };
    }
    const payload = (await res.json()) as Partial<NexV2ModelCatalogWatchSnapshot>;
    return {
      freshness: payload.freshness || 'UNKNOWN',
      observed_at: payload.observed_at,
      entries: asSafeArray(payload.entries),
      changes: asSafeArray(payload.changes),
    };
  } catch {
    return { freshness: 'UNKNOWN', entries: [], changes: [] };
  }
}

export async function ackCapacityAlert(fingerprint: string): Promise<boolean> {
  try {
    const res = await authedFetch('/api/v1/capacity/ack', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify({ fingerprint }),
    });
    return res.ok;
  } catch {
    return false;
  }
}

export async function snoozeCapacityAlert(fingerprint: string, minutes = 30): Promise<boolean> {
  try {
    const until = new Date(Date.now() + minutes * 60_000).toISOString();
    const res = await authedFetch('/api/v1/capacity/snooze', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify({ fingerprint, until }),
    });
    return res.ok;
  } catch {
    return false;
  }
}

// Asks the Core to open a new Workspace Chat draft in the Desktop window.
// The draft and target project are handed off but never submitted here.
export async function openWorkspaceChatFromNex(draft = '', projectId = ''): Promise<boolean> {
  try {
    const res = await authedFetch('/api/v1/desktop/commands', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify({ action: 'open-chat', draft, project_id: projectId }),
    });
    return res.ok;
  } catch {
    return false;
  }
}
