export interface SharedAgent {
  id: string;
  name: string;
  role: string;
  state: string;
  observed_at?: string;
}

export interface SharedCost {
  id: string;
  agent_id?: string;
  cost_kind: string;
  cost_microusd?: number;
  duration_ms: number;
}

export interface SharedView {
  project_id: string;
  project_name: string;
  role: string;
  agents: SharedAgent[] | null;
  observations: SharedCost[] | null;
  truncated?: boolean;
}

export const SHARED_STATES = [
  'working',
  'blocked',
  'idle',
  'done',
  'error',
  'stopped',
  'unknown',
] as const;

/** A state this page does not know is shown as unknown, never guessed. */
export const sharedState = (state: string): (typeof SHARED_STATES)[number] =>
  SHARED_STATES.find((known) => known === state) ?? 'unknown';

/** The link carries its credential after `#`, which browsers never send to a server. */
export function sharedLink(origin: string, grantId: string, agentId?: string): string {
  const query = new URLSearchParams({ grant: grantId });
  if (agentId) query.set('agent', agentId);
  return `${origin}/shared#${query.toString()}`;
}

export function sharedRequest(hash: string): string | null {
  const query = new URLSearchParams(hash.replace(/^#/, ''));
  const grant = query.get('grant');
  if (!grant) return null;
  const request = new URLSearchParams({ grant });
  const agent = query.get('agent');
  if (agent) request.set('agent_id', agent);
  return `/api/v1/shared/observations?${request.toString()}`;
}

/** Sum of what has a price, and how many records have none. */
export function sharedSpend(costs: SharedCost[]) {
  const priced = costs.filter((cost) => typeof cost.cost_microusd === 'number');
  return {
    known: priced.length,
    usd: priced.reduce((sum, cost) => sum + (cost.cost_microusd ?? 0), 0) / 1_000_000,
    unpriced: costs.length - priced.length,
  };
}
