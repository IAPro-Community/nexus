import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { nexus } from '../../../nexus/api';
import { createRemoteOwnerClient } from '../../../../vendor/sdk-react/remote-owner-client.mjs';
import type {
  OwnerOffer,
  OwnerState,
  PendingOwnerApproval,
} from '../../../../vendor/sdk-react/remote-owner-client.mjs';
import { requestStatus } from './requestStatus';

const POLL_MS = 1500;
/** A single lost poll is not an outage worth interrupting a pairing for. */
const FAILURES_BEFORE_NOTICE = 3;

export const nowSeconds = () => Math.floor(Date.now() / 1000);

/**
 * Local owner view of the SDK pairing API. One mutation at a time, never
 * retried. The invitation stays in memory only and is dropped as soon as it is
 * used, canceled, expired or the connection goes away.
 */
export function useRemoteOwner(origin: string) {
  const client = useMemo(
    () => createRemoteOwnerClient((path, init) => nexus.remoteOwnerRequest(path, init), origin),
    [origin],
  );
  const [state, setState] = useState<OwnerState | null>(null);
  const [offer, setOffer] = useState<OwnerOffer | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [forbidden, setForbidden] = useState(false);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const failures = useRef(0);
  const mutating = useRef(false);

  const read = useCallback(
    async (signal?: AbortSignal) => {
      try {
        const next = await client.read(signal);
        if (signal?.aborted) return;
        failures.current = 0;
        setUnavailable(false);
        setForbidden(false);
        setState(next);
        setOffer((current) =>
          current &&
          next.pairable &&
          current.expires_at > nowSeconds() &&
          !next.pending.some((item) => item.id === current.id)
            ? current
            : null,
        );
      } catch (error) {
        if (signal?.aborted) return;
        if (requestStatus(error) === 403) {
          setForbidden(true);
          setOffer(null);
          return;
        }
        failures.current += 1;
        if (failures.current >= FAILURES_BEFORE_NOTICE) {
          setUnavailable(true);
          setOffer(null);
        }
      }
    },
    [client],
  );

  useEffect(() => {
    if (forbidden) return undefined;
    const life = new AbortController();
    let timer = 0;
    const loop = async () => {
      if (!mutating.current) await read(life.signal);
      if (!life.signal.aborted) timer = window.setTimeout(() => void loop(), POLL_MS);
    };
    void loop();
    return () => {
      life.abort();
      window.clearTimeout(timer);
    };
  }, [forbidden, read]);

  const mutate = useCallback(
    async (work: () => Promise<void>): Promise<boolean> => {
      if (mutating.current) return false;
      mutating.current = true;
      setBusy(true);
      setFailed(false);
      try {
        await work();
        await read();
        return true;
      } catch {
        setFailed(true);
        return false;
      } finally {
        mutating.current = false;
        setBusy(false);
      }
    },
    [read],
  );

  const invite = useCallback(
    (scope: string) => mutate(async () => setOffer(await client.offer(scope))),
    [client, mutate],
  );
  const cancel = useCallback(
    (id: string) =>
      mutate(async () => {
        setOffer(null);
        await client.cancel(id);
      }),
    [client, mutate],
  );
  const approve = useCallback(
    (item: PendingOwnerApproval, code: string, label: string) =>
      mutate(() => client.decide(item, code, label, true)),
    [client, mutate],
  );
  const reject = useCallback(
    (item: PendingOwnerApproval) => mutate(() => client.decide(item, '', '', false)),
    [client, mutate],
  );
  const revoke = useCallback((id: string) => mutate(() => client.revoke(id)), [client, mutate]);
  const clearFailure = useCallback(() => setFailed(false), []);

  return {
    state,
    offer,
    unavailable,
    forbidden,
    busy,
    failed,
    clearFailure,
    invite,
    cancel,
    approve,
    reject,
    revoke,
  };
}

export type RemoteOwner = ReturnType<typeof useRemoteOwner>;
