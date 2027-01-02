import { useState } from 'react';
import { nexus } from '../../nexus/api';
import { runtimeIdFromRecoverResult } from '../../nexus/agentTerminalModel';
import type { Agent, RuntimeSession } from '../../types';

type LaunchResult = { runtime?: RuntimeSession } | void;

const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));

/** Starts or recovers an agent, asking for an account when the server needs one. */
export function useAgentLaunch({
  onOpenAgent,
  refreshAgents,
  onStartAgent,
  onRecoverAgent,
}: {
  onOpenAgent: (agent: Agent, runtimeId?: string) => void;
  refreshAgents?: () => Promise<void>;
  onStartAgent?: (agent: Agent) => Promise<LaunchResult>;
  onRecoverAgent?: (agent: Agent) => Promise<LaunchResult>;
}) {
  const [busy, setBusy] = useState('');
  const [error, setError] = useState('');
  const [resourceAgent, setResourceAgent] = useState<Agent | null>(null);

  const launch = async (agent: Agent, run: () => Promise<string | undefined>) => {
    setBusy(agent.id);
    setError('');
    try {
      const runtimeId = await run();
      await refreshAgents?.();
      setResourceAgent(null);
      onOpenAgent(agent, runtimeId);
    } catch (err) {
      const message = messageOf(err);
      if (message.includes('REQUIRED_RESOURCE_SELECTION')) setResourceAgent(agent);
      else setError(message);
    } finally {
      setBusy('');
    }
  };

  return {
    busy,
    error,
    setError,
    resourceAgent,
    cancelResource: () => setResourceAgent(null),
    recover: (agent: Agent) =>
      launch(agent, async () =>
        runtimeIdFromRecoverResult(
          await (onRecoverAgent ? onRecoverAgent(agent) : nexus.recoverAgent(agent.id)),
        ),
      ),
    start: (agent: Agent) =>
      launch(agent, async () => {
        const result = await (onStartAgent ? onStartAgent(agent) : nexus.startAgent(agent.id));
        return result?.runtime?.runtime_id;
      }),
    startWithResource: async () => {
      if (!resourceAgent) return;
      await launch(
        resourceAgent,
        async () => (await nexus.startAgent(resourceAgent.id))?.runtime?.runtime_id,
      );
    },
  };
}
