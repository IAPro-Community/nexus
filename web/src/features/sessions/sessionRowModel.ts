import { asArray } from '../../lib/safeArray';
import { isLiveRuntimeState } from '../../nexus/agentTerminalModel';
import { waitsForAnswer } from '../../shared/runtimeStatus';
import type {
  Agent,
  AgentConfig,
  AgentDetail,
  AgentRevision,
  RuntimeGeneration,
  RuntimeSession,
} from '../../types';
import { sanitizeAttentionText } from '../../components/attentionText';

export const SESSION_FILTERS = ['all', 'live', 'ended'] as const;
export type SessionFilter = (typeof SESSION_FILTERS)[number];

/** `continue` reopens the conversation; `new` can only start another one. */
export type SessionAction = 'open' | 'continue' | 'new' | null;

export interface SessionRow {
  id: string;
  agent: Agent;
  generation: RuntimeGeneration;
  /** Registry record, when the computer still has one. */
  runtime?: RuntimeSession;
  live: boolean;
  action: SessionAction;
}

const time = (value?: string) => Date.parse(value || '') || 0;

function currentConfig({ agent, revisions }: AgentDetail): Partial<AgentConfig> {
  const list = asArray<AgentRevision>(revisions);
  const revision = list.find((item) => item.id === agent.current_revision_id) ?? list[0];
  try {
    return (JSON.parse(revision?.config || '{}') as Partial<AgentConfig> | null) ?? {};
  } catch {
    return {};
  }
}

/** The same conditions the server checks before it tries a native resume. */
function canContinue(detail: AgentDetail, generation: RuntimeGeneration): boolean {
  const config = currentConfig(detail);
  return (
    Boolean(generation.provider_session?.trim()) &&
    config.continuity_policy?.toLowerCase() !== 'new_session' &&
    config.provider === generation.provider &&
    (config.profile || 'default') === (generation.profile || 'default')
  );
}

function agentSessions(detail: AgentDetail, runtimes: RuntimeSession[]): SessionRow[] {
  const generations = [...asArray<RuntimeGeneration>(detail.generations)].sort(
    (left, right) => time(right.started_at) - time(left.started_at),
  );
  const seen = new Set<string>();
  const rows = generations.map((generation): SessionRow => {
    const runtime = runtimes.find((item) => item.runtime_id === generation.runtime_id);
    // The stored state stays RUNNING after a crash: only the registry proves life.
    const live =
      !seen.has(generation.runtime_id) &&
      Boolean(runtime && (isLiveRuntimeState(runtime.state) || runtime.state === 'DETACHED'));
    seen.add(generation.runtime_id);
    return {
      id: generation.id,
      agent: detail.agent,
      generation,
      runtime,
      live,
      action: live ? 'open' : null,
    };
  });
  // The server only reopens the latest session, and only when none is running.
  if (rows.length > 0 && !rows.some((row) => row.live)) {
    rows[0].action = canContinue(detail, rows[0].generation) ? 'continue' : 'new';
  }
  return rows;
}

const lastMoment = ({ generation }: SessionRow) =>
  time(generation.stopped_at) || time(generation.started_at);

const rank = (row: SessionRow) => {
  if (!row.live) return 2;
  return row.runtime && waitsForAnswer(row.runtime) ? 0 : 1;
};

/** Whoever waits for an answer first, then what is running, then the newest. */
export function sessionRows(details: AgentDetail[], runtimes: RuntimeSession[]): SessionRow[] {
  return details
    .flatMap((detail) => agentSessions(detail, asArray(runtimes)))
    .sort((left, right) => rank(left) - rank(right) || lastMoment(right) - lastMoment(left));
}

export function sessionTask({ live, runtime }: SessionRow): string {
  if (!live || !runtime) return '';
  const text = waitsForAnswer(runtime)
    ? runtime.attention_context
    : runtime.last_task_summary || runtime.dynamic_title;
  return sanitizeAttentionText(text, '');
}

export const sessionAccount = ({ generation }: SessionRow) =>
  [generation.provider, generation.profile].filter(Boolean).join(', ');

export function filterSessions(rows: SessionRow[], filter: SessionFilter, query: string) {
  const needle = query.trim().toLowerCase();
  return rows.filter(
    (row) =>
      (filter === 'all' || row.live === (filter === 'live')) &&
      (!needle ||
        [
          row.agent.name,
          row.agent.id,
          sessionTask(row),
          sessionAccount(row),
          row.generation.provider_session,
          row.generation.runtime_id,
        ].some((value) => (value || '').toLowerCase().includes(needle))),
  );
}

/** A process stopped on purpose also dies by signal; the recorded end tells them apart. */
export const sessionFailed = ({ live, runtime, generation }: SessionRow) =>
  !live && runtime?.state === 'FAILED' && !generation.stopped_at;

/** How long the session lasted, or null when nobody recorded its end. */
export function sessionDuration({ generation }: SessionRow): number | null {
  const start = time(generation.started_at);
  const end = time(generation.stopped_at);
  return start && end >= start ? end - start : null;
}

export function formatDuration(ms: number, locale: string): string {
  const minutes = Math.round(ms / 60_000);
  const [value, unit] =
    ms < 60_000
      ? [Math.round(ms / 1000), 'second']
      : minutes < 60
        ? [minutes, 'minute']
        : minutes < 48 * 60
          ? [Math.round(minutes / 6) / 10, 'hour']
          : [Math.round(minutes / 144) / 10, 'day'];
  return new Intl.NumberFormat(locale, { style: 'unit', unit, unitDisplay: 'short' }).format(value);
}

/** Translation key for how the session began; ordinary new sessions say nothing. */
export function sessionOriginKey({ generation }: SessionRow): string | null {
  switch (generation.continuity) {
    case 'NATIVE_RESUME_VERIFIED':
      return 'sessions.origin.resumed';
    case 'NATIVE_RESUME_UNVERIFIED':
      return 'sessions.origin.resumedUnverified';
    case 'CONTEXT_RECOVERED_NEW_SESSION':
      return 'sessions.origin.context';
    case 'CONTINUITY_FAILED':
      return 'sessions.origin.failed';
    default:
      return null;
  }
}
