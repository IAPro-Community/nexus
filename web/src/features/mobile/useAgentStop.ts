import { useCallback, useEffect, useRef, useState } from 'react';
import { api } from '../../api';
import { nexus } from '../../nexus/api';

export type AgentStopState = 'idle' | 'asking' | 'stopping' | 'unconfirmed';

/**
 * Stops one agent. Both routes answer only after its process ended, so
 * anything but a success means that it may still be working.
 */
export function useAgentStop(
  target: { runtimeId: string; agentId?: string },
  onStopped: () => void,
  initial: AgentStopState = 'idle',
) {
  const [state, setState] = useState<AgentStopState>(initial);
  const busy = useRef(false);
  const alive = useRef(true);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  const stop = useCallback(async () => {
    if (busy.current) return;
    busy.current = true;
    setState('stopping');
    try {
      if (target.agentId) await nexus.stopAgent(target.agentId);
      else await api.stopRuntime(target.runtimeId);
      onStopped();
      if (alive.current) setState('idle');
    } catch {
      if (alive.current) setState('unconfirmed');
    } finally {
      busy.current = false;
    }
  }, [onStopped, target.agentId, target.runtimeId]);

  return { state, stop, ask: () => setState('asking'), dismiss: () => setState('idle') };
}
