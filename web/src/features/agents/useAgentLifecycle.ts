import { useState } from 'react';
import { nexus } from '../../nexus/api';
import type { Agent } from '../../types';
import type { RosterAction } from './agentRosterModel';

const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));

/** Starts, stops, recovers and removes agents, asking for an account when needed. */
export function useAgentLifecycle(
  refresh: () => Promise<void>,
  setError: (message: string) => void,
  onRemoved?: (agentId: string) => void,
) {
  const [busy, setBusy] = useState('');
  const [resourceAgent, setResourceAgent] = useState<Agent | null>(null);

  const run = async (agent: Agent, work: () => Promise<unknown>) => {
    setBusy(agent.id);
    setError('');
    try {
      await work();
      await refresh();
    } catch (error) {
      const message = messageOf(error);
      if (message.includes('REQUIRED_RESOURCE_SELECTION')) setResourceAgent(agent);
      else setError(message);
    } finally {
      setBusy('');
    }
  };

  return {
    busy,
    resourceAgent,
    cancelResource: () => setResourceAgent(null),
    act: (agent: Agent, action: RosterAction) =>
      run(agent, () => {
        if (action === 'start') return nexus.startAgent(agent.id);
        return action === 'stop' ? nexus.stopAgent(agent.id) : nexus.recoverAgent(agent.id);
      }),
    startWithResource: async () => {
      if (!resourceAgent) return;
      const agent = resourceAgent;
      setResourceAgent(null);
      await run(agent, () => nexus.startAgent(agent.id));
    },
    remove: (agent: Agent) =>
      run(agent, async () => {
        try {
          await nexus.stopAgent(agent.id);
        } catch {
          /* may already be dead */
        }
        await nexus.deleteAgent(agent.id);
        onRemoved?.(agent.id);
      }),
  };
}
