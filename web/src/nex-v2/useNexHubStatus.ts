import { useEffect, useRef } from 'react';
import { isDesktopShell, reportNexHubStatus } from './nexPresenceClient';
import type { NexV2PresenceState } from './nexV2Types';

/** Tells the Core whether Nex can show warnings, so another surface can when it cannot. */
export function useNexHubStatus(presence: NexV2PresenceState, silent: boolean, offline: boolean) {
  const { paused, showAvatar, compactBar, notificationLevel, hudMemoryMode } = presence;
  const latest = useRef(presence);
  latest.current = presence;

  useEffect(() => {
    void reportNexHubStatus(
      { paused, showAvatar, compactBar, doNotDisturb: silent, notificationLevel, hudMemoryMode },
      offline,
    );
  }, [compactBar, hudMemoryMode, notificationLevel, offline, paused, showAvatar, silent]);

  useEffect(() => {
    const release = () => {
      // When Nex closes in on-demand mode, the Go watcher keeps the lease alive.
      if (isDesktopShell() && latest.current.hudMemoryMode === 'ondemand') return;
      void reportNexHubStatus({ ...latest.current, paused: true }, true, true);
    };
    window.addEventListener('pagehide', release);
    window.addEventListener('beforeunload', release);
    return () => {
      window.removeEventListener('pagehide', release);
      window.removeEventListener('beforeunload', release);
    };
  }, []);
}
