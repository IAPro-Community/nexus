import { useCallback, useEffect, useRef, useState } from 'react';
import { nexus } from '../../../nexus/api';
import type { TunnelStatus } from '../../../types';
import type { RemotePreference } from '../RemotePreferenceSwitch';

const PENDING_POLL_MS = 5000;
const IDLE_POLL_MS = 15000;

export type ConnectionFailure = { kind: 'status' | 'start' | 'stop'; detail: string } | null;

const detailOf = (error: unknown) => (error instanceof Error ? error.message : '');

/** Owns the connection lifecycle: read, start, stop and quiet follow-up. */
export function useTunnelConnection() {
  const [status, setStatus] = useState<TunnelStatus | null>(null);
  const [requesting, setRequesting] = useState(false);
  const [stopping, setStopping] = useState(false);
  const [failure, setFailure] = useState<ConnectionFailure>(null);
  // Start and stop bump the generation, so an older answer never wins.
  const generation = useRef(0);

  const refresh = useCallback(async () => {
    const mine = generation.current;
    try {
      const next = await nexus.getTunnelStatus();
      if (generation.current !== mine) return;
      setStatus(next);
      setFailure(next.error ? { kind: 'start', detail: next.error } : null);
    } catch (error) {
      if (generation.current === mine) setFailure({ kind: 'status', detail: detailOf(error) });
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  // The address can take minutes to publish and the tunnel can drop later;
  // follow both without a manual refresh.
  const waiting = !status || status.starting === true || (status.auto_connect && !status.active);
  const paused = requesting || stopping;
  useEffect(() => {
    if (paused) return undefined;
    const timer = window.setInterval(
      () => void refresh(),
      waiting ? PENDING_POLL_MS : IDLE_POLL_MS,
    );
    return () => window.clearInterval(timer);
  }, [paused, refresh, waiting]);

  const start = useCallback(async () => {
    const mine = ++generation.current;
    setRequesting(true);
    setFailure(null);
    try {
      const next = await nexus.startTunnel();
      if (generation.current !== mine) return;
      setStatus(next);
      if (next.error) setFailure({ kind: 'start', detail: next.error });
    } catch (error) {
      if (generation.current === mine) setFailure({ kind: 'start', detail: detailOf(error) });
    } finally {
      if (generation.current === mine) setRequesting(false);
    }
  }, []);

  const stop = useCallback(async () => {
    const mine = ++generation.current;
    setRequesting(false);
    setStopping(true);
    setFailure(null);
    try {
      await nexus.stopTunnel();
      if (generation.current !== mine) return;
      setStatus((prev) =>
        prev ? { ...prev, active: false, starting: false, url: undefined, error: undefined } : prev,
      );
    } catch (error) {
      if (generation.current === mine) setFailure({ kind: 'stop', detail: detailOf(error) });
    } finally {
      setStopping(false);
    }
  }, []);

  const setPreference = useCallback((preference: RemotePreference, enabled: boolean) => {
    setStatus((prev) => (prev ? { ...prev, [preference]: enabled } : prev));
  }, []);

  return {
    status,
    active: status?.active === true,
    starting: requesting || status?.starting === true,
    stopping,
    failure,
    refresh,
    start,
    stop,
    setPreference,
  };
}

export type TunnelConnection = ReturnType<typeof useTunnelConnection>;
