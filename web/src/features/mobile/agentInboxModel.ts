import { buildAttentionRadar, type RadarBadge } from '../../app/attentionRadarModel';
import { buildFocusQueue } from '../../app/focusQueueModel';
import type { Agent, RuntimeSession } from '../../types';

export type AgentInboxSectionKind = RadarBadge;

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
  'error',
  'working',
  'completed',
  'idle',
];

function isShell(runtime: RuntimeSession): boolean {
  return (runtime.provider_id || runtime.provider || '').toLowerCase() === 'shell';
}

function wasAnswered(runtime: RuntimeSession): boolean {
  const revision = runtime.attention_revision ?? 0;
  return revision > 0 && (runtime.attention_submitted_revision ?? 0) >= revision;
}

function changedAt(runtime: RuntimeSession): number {
  return Date.parse(runtime.updated_at || runtime.started_at || '') || 0;
}

export function agentTitle(runtime: RuntimeSession, agents: Agent[]): string {
  const agent = runtime.agent_id
    ? agents.find((entry) => entry.id === runtime.agent_id)
    : undefined;
  return agent?.name || runtime.title || runtime.dynamic_title || runtime.runtime_id;
}

/**
 * Every active agent of every project, grouped by what it needs from the
 * operator. The order inside "needs you" and "error" is the focus queue's, so
 * the phone and the desktop never disagree about who comes first.
 */
export function buildAgentInbox(
  runtimes: RuntimeSession[],
  agents: Agent[] = [],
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
      const answered = entry.badge === 'needs_user' && wasAnswered(runtime);
      items.push({
        runtime,
        kind: answered ? 'working' : entry.badge,
        title: agentTitle(runtime, agents),
        projectId: entry.projectId,
        projectName: entry.projectName,
        question: answered ? undefined : entry.context,
        answered,
      });
    }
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

/** How many agents wait for an answer: the number on the bottom bar. */
export function countNeedsYou(sections: AgentInboxSection[]): number {
  return sections.find((section) => section.kind === 'needs_user')?.items.length ?? 0;
}
