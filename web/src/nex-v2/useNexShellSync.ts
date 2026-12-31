import { useEffect, useRef } from 'react';
import { isDesktopApp } from '../platform/wailsHost';
import { callController } from './nexTransport';
import type { NexV2PresenceState } from './nexV2Types';

// Keep in step with desktop.NexV2ShellChangedEvent.
export const NEX_SHELL_CHANGED_EVENT = 'nexus:nex-shell-changed';

export interface NexShellSnapshot {
  state: NexV2PresenceState;
  panelOpen: boolean;
  settingsOpen: boolean;
}

/**
 * The tray menu changes the presence mode in Go and resizes the native window
 * without the page taking part. Read the shell again on mount (the tray may have
 * created this window) and every time it says something changed.
 */
export function useNexShellSync(apply: (shell: NexShellSnapshot) => void): void {
  const applyRef = useRef(apply);
  applyRef.current = apply;

  useEffect(() => {
    if (!isDesktopApp()) return undefined;
    let active = true;
    let unsubscribe: (() => void) | undefined;

    const sync = async () => {
      try {
        const [state, panelOpen, settingsOpen] = await Promise.all([
          callController<NexV2PresenceState>('GetPresenceState'),
          callController<boolean>('GetPanelOpen'),
          callController<boolean>('GetSettingsOpen'),
        ]);
        if (active && state) {
          applyRef.current({
            state,
            panelOpen: Boolean(panelOpen),
            settingsOpen: Boolean(settingsOpen),
          });
        }
      } catch {
        // Binding unavailable: the page keeps what it already shows.
      }
    };

    void import('@wailsio/runtime')
      .then(({ Events }) => {
        if (!active) return undefined;
        unsubscribe = Events.On(NEX_SHELL_CHANGED_EVENT, () => void sync());
        return sync();
      })
      .catch(() => undefined);

    return () => {
      active = false;
      unsubscribe?.();
    };
  }, []);
}
