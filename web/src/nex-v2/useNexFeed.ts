import { useCallback, useEffect, useRef, useState } from 'react';
import {
  computeReconnectBackoffMs,
  fetchNexV2Events,
  fetchNexV2Hud,
  fetchNexV2ModelWatch,
} from './nexPresenceClient';
import type {
  NexV2EventEnvelope,
  NexV2HudState,
  NexV2ModelCatalogWatchSnapshot,
  NexV2PresenceState,
} from './nexV2Types';

const MAX_EVENTS = 64;

function mergeEvents(known: NexV2EventEnvelope[], incoming: NexV2EventEnvelope[]) {
  const seen = new Set(known.map((event) => event.fingerprint || event.event_id));
  const merged = [...known];
  for (const event of incoming) {
    const key = event.fingerprint || event.event_id;
    if (seen.has(key)) continue;
    seen.add(key);
    merged.push(event);
  }
  return merged.slice(-MAX_EVENTS);
}

/** Reads the Core: on demand, when the native shell reports news, and on a slow poll. */
export function useNexFeed(presence: NexV2PresenceState, refreshTheme: () => Promise<unknown>) {
  const [hudState, setHudState] = useState<NexV2HudState | null>(null);
  const [modelWatch, setModelWatch] = useState<NexV2ModelCatalogWatchSnapshot | null>(null);
  const [events, setEvents] = useState<NexV2EventEnvelope[]>([]);
  const [eventRevision, setEventRevision] = useState(0);
  const [backoffMs, setBackoffMs] = useState(0);
  const [offline, setOffline] = useState(false);
  const presenceRef = useRef(presence);
  presenceRef.current = presence;
  const inFlight = useRef(false);
  const cursor = useRef(0);
  const failures = useRef(0);

  const poll = useCallback(async () => {
    if (inFlight.current) return;
    inFlight.current = true;
    void refreshTheme();
    try {
      const [hud, page, watch] = await Promise.all([
        fetchNexV2Hud(presenceRef.current),
        fetchNexV2Events(cursor.current, presenceRef.current),
        fetchNexV2ModelWatch(),
      ]);
      const lost = hud.offline || page.offline;
      failures.current = lost ? failures.current + 1 : 0;
      setOffline(lost);
      setBackoffMs(lost ? computeReconnectBackoffMs(failures.current) : 0);
      setHudState(hud.state);
      setModelWatch(watch);
      if (page.offline) return;
      if (page.revision > cursor.current) {
        cursor.current = page.revision;
        setEventRevision(page.revision);
      }
      if (page.events.length > 0) setEvents((known) => mergeEvents(known, page.events));
    } finally {
      inFlight.current = false;
    }
  }, [refreshTheme]);

  useEffect(() => void poll(), [poll]);

  const cacheTtl = hudState?.system.cache_ttl_millis;
  useEffect(() => {
    if (presence.paused) return;
    const intervalMs = backoffMs > 0 ? Math.max(backoffMs, 2000) : Math.min(cacheTtl || 8000, 8000);
    let timer: number;
    function schedule(delay: number) {
      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        if (document.visibilityState === 'visible') void poll();
        schedule(intervalMs);
      }, delay);
    }
    // Network hints alone cannot tell us whether the local Core is reachable.
    // Coalesce wake-up signals and use only the existing read-only poll.
    const refresh = () => {
      if (document.visibilityState === 'visible') schedule(50);
    };
    schedule(intervalMs);
    window.addEventListener('online', refresh);
    window.addEventListener('offline', refresh);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('online', refresh);
      window.removeEventListener('offline', refresh);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [backoffMs, cacheTtl, poll, presence.paused]);

  return { hudState, modelWatch, events, eventRevision, backoffMs, offline, poll };
}
