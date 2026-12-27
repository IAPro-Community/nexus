import { useCallback, useEffect, useRef, useState } from 'react';
import { api } from '../../api';
import { nexus } from '../../nexus/api';

export type AgentStopState = 'idle' | 'asking' | 'stopping' | 'unconfirmed';

/**
 * Stops one agent. Both routes answer only after its process ended, so
 * anything but a success means that it may still be working. `onLost` hears of
 * it when the screen that asked is gone and can no longer say so.
 */
export function useAgentStop(
  target: { runtimeId: string; agentId?: string },
  onStopped: () => void,
  initial: AgentStopState = 'idle',
  onLost?: () => void,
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
      else onLost?.();
    } finally {
      busy.current = false;
    }
  }, [onLost, onStopped, target.agentId, target.runtimeId]);

  return { state, stop, ask: () => setState('asking'), dismiss: () => setState('idle') };
}
