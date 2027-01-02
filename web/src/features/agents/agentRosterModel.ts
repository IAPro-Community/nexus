import { currentRuntimeForAgent } from '../../app/runtimeAgentMapping';
import { wasAttentionAnswered } from '../../shared/attentionAnswered';
import {
  asksSomething,
  isReported,
  runtimeStatus,
  waitsForAnswer,
} from '../../shared/runtimeStatus';
import type { Agent, RuntimeSession } from '../../types';
import { sanitizeAttentionText } from '../../components/attentionText';

export const ROSTER_BUCKETS = ['needsYou', 'working', 'active', 'problem', 'stopped'] as const;
export type RosterBucket = (typeof ROSTER_BUCKETS)[number];
export type RosterFilter = 'all' | RosterBucket;
export type RosterAction = 'start' | 'stop' | 'recover';

export interface RosterRow {
  agent: Agent;
  bucket: RosterBucket;
  /** Key of `status.*`; the needs-you rows have their own label. */
  status: string;
  /** What the agent reported or asked; empty when it said nothing. */
  task: string;
  answered: boolean;
  /** The question was read on the screen: the agent only seems to wait. */
  guessed: boolean;
  /** Latest known session, live or not: where the account and folder come from. */
  runtime?: RuntimeSession;
  action: RosterAction;
}

const problemStates = new Set(['FAILED', 'STALE', 'RECOVERABLE', 'RATE_LIMITED', 'DEGRADED']);

const startedAt = (runtime: RuntimeSession) => Date.parse(runtime.started_at || '') || 0;

function latestRuntime(runtimes: RuntimeSession[], agentId: string): RuntimeSession | undefined {
  return runtimes
    .filter((runtime) => runtime.agent_id === agentId)
    .sort((left, right) => startedAt(right) - startedAt(left))[0];
}

function bucketFor(status: string): RosterBucket {
  if (status === 'WORKING') return 'working';
  if (status === 'STOPPED') return 'stopped';
  return problemStates.has(status) ? 'problem' : 'active';
}

export function rosterRow(agent: Agent, runtimes: RuntimeSession[]): RosterRow {
  const latest = latestRuntime(runtimes, agent.id);
  const live =
    currentRuntimeForAgent(runtimes, agent.id) ??
    (latest?.state === 'DETACHED' ? latest : undefined);

  if (!live) {
    // The server stores WORKING as soon as the process starts. Without a
    // session to confirm it, the row can only say that the agent is active.
    const started = agent.status === 'WORKING';
    const status = started ? 'ACTIVE' : agent.status || 'UNKNOWN';
    return {
      agent,
      bucket: bucketFor(status),
      status,
      task: '',
      answered: false,
      guessed: false,
      runtime: latest,
      action: started ? 'stop' : status === 'RECOVERABLE' ? 'recover' : 'start',
    };
  }

  const waiting = waitsForAnswer(live);
  const answered = asksSomething(live) && wasAttentionAnswered(live);
  const status = !waiting && agent.status === 'RATE_LIMITED' ? 'RATE_LIMITED' : runtimeStatus(live);
  return {
    agent,
    bucket: waiting ? 'needsYou' : bucketFor(status),
    status,
    task: sanitizeAttentionText(
      waiting ? live.attention_context : live.last_task_summary || live.dynamic_title,
      '',
    ),
    answered,
    guessed: waiting && !isReported(live),
    runtime: live,
    action: 'stop',
  };
}

export function countRoster(rows: RosterRow[]): Record<RosterFilter, number> {
  const counts = { all: rows.length, needsYou: 0, working: 0, active: 0, problem: 0, stopped: 0 };
  for (const row of rows) counts[row.bucket] += 1;
  return counts;
}

/** Whoever waits for a person comes first; the server order holds within each state. */
export function byUrgency(rows: RosterRow[]): RosterRow[] {
  return [...rows].sort(
    (left, right) => ROSTER_BUCKETS.indexOf(left.bucket) - ROSTER_BUCKETS.indexOf(right.bucket),
  );
}

export function searchRoster(rows: RosterRow[], query: string): RosterRow[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return rows;
  return rows.filter(({ agent, task }) =>
    [agent.name, agent.role, agent.id, task].some((value) =>
      (value || '').toLowerCase().includes(needle),
    ),
  );
}
