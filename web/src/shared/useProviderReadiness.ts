import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import { asArray } from '../lib/safeArray';
import { nexus } from '../nexus/api';
import type { ProviderInfo } from '../types';
import { deriveFirstRunReadiness, type FirstRunDetectionState } from './firstRunReadiness';

function useDetection(enabled: boolean) {
  const active = useRef<symbol | null>(null);
  const [providers, setProviders] = useState<ProviderInfo[]>([]);
  const [state, setState] = useState<FirstRunDetectionState>('checking');
  const refresh = useCallback(async () => {
    const request = Symbol();
    active.current = request;
    setProviders([]);
    setState('checking');
    try {
      const detected = await nexus.listProviderInstallations();
      if (request !== active.current) return;
      setProviders(asArray<ProviderInfo>(detected));
      setState('loaded');
    } catch {
      if (request === active.current) setState('unavailable');
    }
  }, []);

  useEffect(() => {
    if (!enabled) return;
    void refresh();
    return () => {
      active.current = null;
    };
  }, [enabled, refresh]);

  return { providers, readiness: deriveFirstRunReadiness(providers, state), refresh };
}

// The guide can open both inside the Hub and independently in a workspace.
// Only the mounted Hub shares its detection. Nothing survives across sessions.
export const HubReadiness = createContext<ReturnType<typeof useDetection> | null>(null);

export function useProviderReadiness(enabled = true) {
  const hub = useContext(HubReadiness);
  const local = useDetection(enabled && !hub);
  return hub ?? local;
}
