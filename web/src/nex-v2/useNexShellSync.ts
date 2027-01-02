import { useEffect, useRef } from 'react';
import { isDesktopApp } from '../platform/wailsHost';
import { callController } from './nexTransport';
import type { NexSurfaceLayout, NexV2PresenceState } from './nexV2Types';

// Keep in step with desktop.NexV2ShellChangedEvent.
export const NEX_SHELL_CHANGED_EVENT = 'nexus:nex-shell-changed';

/** Keep in step with desktop.NexFactsChangedEvent. */
export const NEX_FACTS_CHANGED_EVENT = 'nexus:nex-facts-changed';

/** Keep in step with desktop.NexStrollEvent. */
export const NEX_STROLL_EVENT = 'nexus:nex-stroll';

export interface NexShellSnapshot {
  state: NexV2PresenceState;
  panelOpen: boolean;
  settingsOpen: boolean;
  layout: NexSurfaceLayout;
}

/**
 * The tray menu changes the presence mode in Go and resizes the native window
 * without the page taking part. Read the shell again on mount (the tray may have
 * created this window) and every time it says something changed.
 */
export function useNexShellSync(
  apply: (shell: NexShellSnapshot) => void,
  onFacts?: () => void,
  onStroll?: (direction: -1 | 0 | 1) => void,
): void {
  const strollRef = useRef(onStroll);
  strollRef.current = onStroll;
  const factsRef = useRef(onFacts);
  factsRef.current = onFacts;
  const applyRef = useRef(apply);
  applyRef.current = apply;

  useEffect(() => {
    if (!isDesktopApp()) return undefined;
    let active = true;
    let unsubscribe: (() => void)[] = [];

    const sync = async () => {
      try {
        const [state, panelOpen, settingsOpen, layout] = await Promise.all([
          callController<NexV2PresenceState>('GetPresenceState'),
          callController<boolean>('GetPanelOpen'),
          callController<boolean>('GetSettingsOpen'),
          callController<NexSurfaceLayout>('GetSurfaceLayout'),
        ]);
        if (active && state) {
          applyRef.current({
            state,
            panelOpen: Boolean(panelOpen),
            settingsOpen: Boolean(settingsOpen),
            layout: layout ?? { growsLeft: true, growsUp: true },
          });
        }
      } catch {
        // Binding unavailable: the page keeps what it already shows.
      }
    };

    // The window keeps its last picture until the page has drawn the new size.
    let painted = 0;
    const onResize = () => {
      cancelAnimationFrame(painted);
      painted = requestAnimationFrame(() => {
        painted = requestAnimationFrame(() => {
          void callController('SurfacePainted').catch(() => undefined);
        });
      });
    };
    window.addEventListener('resize', onResize);

    void import('@wailsio/runtime')
      .then(({ Events }) => {
        if (!active) return undefined;
        unsubscribe = [
          Events.On(NEX_SHELL_CHANGED_EVENT, () => void sync()),
          Events.On(NEX_FACTS_CHANGED_EVENT, () => factsRef.current?.()),
          Events.On(NEX_STROLL_EVENT, (event: { data?: unknown }) => {
            const raw: unknown = Array.isArray(event?.data) ? event.data[0] : event?.data;
            const direction = Math.sign(Number(raw) || 0);
            strollRef.current?.(direction < 0 ? -1 : direction > 0 ? 1 : 0);
          }),
        ];
        return sync();
      })
      .catch(() => undefined);

    return () => {
      active = false;
      window.removeEventListener('resize', onResize);
      cancelAnimationFrame(painted);
      for (const stop of unsubscribe) stop();
    };
  }, []);
}
