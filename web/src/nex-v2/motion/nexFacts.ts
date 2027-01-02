import { NEAR_LIMIT_PERCENT } from '../../lib/nearLimit';
import type { NexV2HudRuntimeAttention, NexV2HudState } from '../nexV2Types';
import type { NexActId } from './nexActs';

export type NexFactKind =
  | 'agent_started'
  | 'turn_finished'
  | 'agent_failed'
  | 'needs_reply'
  | 'mission_waiting'
  | 'quota_low'
  | 'quota_renewed';

export interface NexFact {
  id: string;
  kind: NexFactKind;
  provider?: string;
  project?: string;
  projectId?: string;
  runtimeId?: string;
  agentId?: string;
  percent?: number;
}

/** How Nex reacts. A finished turn is noticed, never celebrated as a success. */
export const FACT_ACTS: Readonly<Record<NexFactKind, NexActId>> = {
  agent_started: 'start',
  turn_finished: 'finish',
  agent_failed: 'worry',
  needs_reply: 'call',
  mission_waiting: 'call',
  quota_low: 'worry',
  quota_renewed: 'celebrate',
};

const RENEWED_PERCENT = 60;
const RENEWED_JUMP = 30;
const MAX_SEEN = 256;
const isBusy = (status: string | undefined) =>
  ['WORKING', 'RUNNING'].includes((status || '').toUpperCase());

const fromRuntime = (id: string, kind: NexFactKind, item: NexV2HudRuntimeAttention): NexFact => ({
  id,
  kind,
  provider: item.provider,
  project: item.project_name,
  projectId: item.project_id,
  runtimeId: item.runtime_id,
  agentId: item.agent_id,
});

/** Turns two readings of the Core into what changed. The first one is only the reference. */
export class NexFactTracker {
  private readonly seen = new Set<string>();
  private readonly busy = new Map<string, boolean>();
  private readonly quota = new Map<string, number>();
  private primed = false;

  observe(state: NexV2HudState | null): NexFact[] {
    if (!state) return [];
    const facts = [...this.events(state), ...this.started(state), ...this.quotas(state)];
    const known = this.primed;
    this.primed = true;
    return known ? facts : [];
  }

  private once(id: string): boolean {
    if (this.seen.has(id)) return false;
    this.seen.add(id);
    if (this.seen.size > MAX_SEEN) {
      const oldest = this.seen.values().next().value;
      if (oldest !== undefined) this.seen.delete(oldest);
    }
    return true;
  }

  private events(state: NexV2HudState): NexFact[] {
    const facts: NexFact[] = [];
    for (const item of state.runtime_attention ?? []) {
      const id = `runtime:${item.runtime_id}:${item.fingerprint}`;
      const failed = (item.reason || '').toUpperCase() === 'ERROR';
      if (this.once(id)) facts.push(fromRuntime(id, failed ? 'agent_failed' : 'needs_reply', item));
    }
    for (const item of state.runtime_finished ?? []) {
      const id = `finished:${item.fingerprint}`;
      const failed = (item.reason || '').toUpperCase() === 'ERROR';
      if (this.once(id))
        facts.push(fromRuntime(id, failed ? 'agent_failed' : 'turn_finished', item));
    }
    for (const mission of state.missions ?? []) {
      if (!mission.needs_user) continue;
      const id = `mission:${mission.run_id}:${mission.current_stage}`;
      if (this.once(id))
        facts.push({
          id,
          kind: 'mission_waiting',
          provider: mission.provider,
          projectId: mission.project_id,
        });
    }
    return facts;
  }

  private started(state: NexV2HudState): NexFact[] {
    const facts: NexFact[] = [];
    const present = new Set<string>();
    for (const agent of state.agents ?? []) {
      present.add(agent.id);
      const busy = isBusy(agent.status);
      if (busy && !this.busy.get(agent.id))
        facts.push({
          id: `started:${agent.id}:${state.generated_at}`,
          kind: 'agent_started',
          provider: agent.provider,
          projectId: agent.project_id,
          agentId: agent.id,
        });
      this.busy.set(agent.id, busy);
    }
    for (const id of this.busy.keys()) if (!present.has(id)) this.busy.delete(id);
    return facts;
  }

  private quotas(state: NexV2HudState): NexFact[] {
    const facts: NexFact[] = [];
    for (const provider of state.providers ?? []) {
      const percent = provider.limiting_window?.remaining_percent;
      if (typeof percent !== 'number' || !Number.isFinite(percent)) continue;
      const key = `${provider.provider}:${provider.profile}`;
      const before = this.quota.get(key);
      this.quota.set(key, percent);
      if (before === undefined) continue;
      const fact = {
        id: `quota:${key}:${state.generated_at}`,
        provider: provider.display_name || provider.provider,
        percent: Math.round(percent),
      };
      if (before >= NEAR_LIMIT_PERCENT && percent < NEAR_LIMIT_PERCENT)
        facts.push({ ...fact, kind: 'quota_low' });
      else if (percent >= RENEWED_PERCENT && percent - before >= RENEWED_JUMP)
        facts.push({ ...fact, kind: 'quota_renewed' });
    }
    return facts;
  }
}
