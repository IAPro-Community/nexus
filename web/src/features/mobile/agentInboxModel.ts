import { buildAttentionRadar, type RadarBadge } from '../../app/attentionRadarModel';
import { isActiveAttentionRuntime } from '../../app/documentTitle';
import { buildFocusQueue } from '../../app/focusQueueModel';
import { wasAttentionAnswered } from '../../shared/attentionAnswered';
import type { RuntimeSession } from '../../types';

/** `answered`: the reply left this screen and the agent has not reacted yet. */
export type AgentInboxSectionKind = RadarBadge | 'answered' | 'disconnected';

export type NamedAgent = { id: string; name: string };

export interface AgentInboxItem {
  runtime: RuntimeSession;
  kind: AgentInboxSectionKind;
  title: string;
  projectId: string;
  projectName: string;
  /** What the agent asks; only present while it waits for an answer. */
  question?: string;
  /** The answer was sent and the agent has not reacted to it yet. */
  answered: boolean;
}

export interface AgentInboxSection {
  kind: AgentInboxSectionKind;
  items: AgentInboxItem[];
}

const SECTION_ORDER: readonly AgentInboxSectionKind[] = [
  'needs_user',
  'answered',
  'error',
  'disconnected',
  'working',
  'active',
  'completed',
  'idle',
];

function isShell(runtime: RuntimeSession): boolean {
  return (runtime.provider_id || runtime.provider || '').toLowerCase() === 'shell';
}

function changedAt(runtime: RuntimeSession): number {
  return Date.parse(runtime.updated_at || runtime.started_at || '') || 0;
}

export function agentTitle(runtime: RuntimeSession, agents: NamedAgent[]): string {
  const agent = runtime.agent_id
    ? agents.find((entry) => entry.id === runtime.agent_id)
    : undefined;
  return agent?.name || runtime.title || runtime.dynamic_title || runtime.runtime_id;
}

/** A lost session stays on the home screen this long; later, on the agent's. */
const LOST_KEPT_MS = 24 * 60 * 60 * 1000;

/** Agents whose latest session lost its process: still there, and resumable. */
function lostSessions(
  runtimes: RuntimeSession[],
  agents: NamedAgent[],
  now: number,
): RuntimeSession[] {
  const startedAt = (runtime: RuntimeSession) => Date.parse(runtime.started_at || '') || 0;
  const latest = new Map<string, RuntimeSession>();
  for (const runtime of runtimes) {
    if (!runtime.agent_id) continue;
    const kept = latest.get(runtime.agent_id);
    if (!kept || startedAt(runtime) > startedAt(kept)) latest.set(runtime.agent_id, runtime);
  }
  const known = new Set(agents.map(({ id }) => id));
  const running = new Set(
    runtimes.filter(isActiveAttentionRuntime).map(({ agent_id }) => agent_id),
  );
  return [...latest.values()].filter(
    (runtime) =>
      runtime.state === 'STALE' &&
      known.has(runtime.agent_id as string) &&
      !running.has(runtime.agent_id) &&
      now - changedAt(runtime) < LOST_KEPT_MS,
  );
}

/**
 * Every active agent of every project, grouped by what it needs from the
 * operator. The order inside "needs you" and "error" is the focus queue's, so
 * the phone and the desktop never disagree about who comes first.
 */
export function buildAgentInbox(
  runtimes: RuntimeSession[],
  agents: NamedAgent[] = [],
  now: number = Date.now(),
): AgentInboxSection[] {
  const active = (Array.isArray(runtimes) ? runtimes : []).filter((runtime) => !isShell(runtime));
  const byId = new Map(active.map((runtime) => [runtime.runtime_id, runtime]));
  const rank = new Map(buildFocusQueue(active, now).map((item, index) => [item.runtimeId, index]));
  const items: AgentInboxItem[] = [];

  for (const group of buildAttentionRadar(active)) {
    for (const entry of group.items) {
      const runtime = byId.get(entry.runtimeId);
      if (!runtime) continue;
      const answered = entry.badge === 'needs_user' && wasAttentionAnswered(runtime);
      items.push({
        runtime,
        kind: answered ? 'answered' : entry.badge,
        title: agentTitle(runtime, agents),
        projectId: entry.projectId,
        projectName: entry.projectName,
        question: answered ? undefined : entry.context,
        answered,
      });
    }
  }

  for (const runtime of lostSessions(active, agents, now)) {
    const projectId = runtime.project_id || runtime.workspace;
    items.push({
      runtime,
      kind: 'disconnected',
      title: agentTitle(runtime, agents),
      projectId,
      projectName: runtime.project_name || projectId,
      answered: false,
    });
  }

  return SECTION_ORDER.map((kind) => ({
    kind,
    items: items
      .filter((item) => item.kind === kind)
      .sort((a, b) => {
        const left = rank.get(a.runtime.runtime_id);
        const right = rank.get(b.runtime.runtime_id);
        // The queue collapses two agents asking the very same thing into one
        // row; here each one keeps its own row, after the ranked ones.
        if (left !== undefined || right !== undefined) {
          return (left ?? Number.MAX_SAFE_INTEGER) - (right ?? Number.MAX_SAFE_INTEGER);
        }
        const byChange = changedAt(b.runtime) - changedAt(a.runtime);
        return byChange || a.runtime.runtime_id.localeCompare(b.runtime.runtime_id);
      }),
  })).filter((section) => section.items.length > 0);
}

export interface AgentInboxFilter {
  kind: AgentInboxSectionKind | '';
  projectId: string;
  provider: string;
}

export const NO_FILTER: AgentInboxFilter = { kind: '', projectId: '', provider: '' };

const providerOf = (item: AgentInboxItem) =>
  (item.runtime.provider_id || item.runtime.provider || '').toLowerCase();

export function filterAgentInbox(
  sections: AgentInboxSection[],
  filter: AgentInboxFilter,
): AgentInboxSection[] {
  return sections
    .filter((section) => !filter.kind || section.kind === filter.kind)
    .map((section) => ({
      ...section,
      items: section.items.filter(
        (item) =>
          (!filter.projectId || item.projectId === filter.projectId) &&
          (!filter.provider || providerOf(item) === filter.provider),
      ),
    }))
    .filter((section) => section.items.length > 0);
}

/** Projects and providers present in the list, with who waits in each project. */
export function inboxFacets(sections: AgentInboxSection[]) {
  const projects = new Map<string, { id: string; name: string; waiting: number }>();
  const providers = new Set<string>();
  for (const item of sections.flatMap((section) => section.items)) {
    const project = projects.get(item.projectId) ?? {
      id: item.projectId,
      name: item.projectName,
      waiting: 0,
    };
    if (item.kind === 'needs_user') project.waiting += 1;
    projects.set(item.projectId, project);
    if (providerOf(item)) providers.add(providerOf(item));
  }
  return {
    projects: [...projects.values()].sort(
      (a, b) => b.waiting - a.waiting || a.name.localeCompare(b.name),
    ),
    providers: [...providers].sort(),
  };
}

/** How many agents wait for an answer: the number on the bottom bar. */
export function countNeedsYou(sections: AgentInboxSection[]): number {
  return sections.find((section) => section.kind === 'needs_user')?.items.length ?? 0;
}
