import { isDesktopApp } from './index';

/**
 * Desktop command bridge.
 *
 * The HUD runs in its own window (and may even run as a separate process), so
 * it cannot open a Desktop dialog directly. It asks the Core, which delivers
 * the command in-process to the Desktop window; the Desktop emits a Wails
 * event and the web app reacts here.
 */
export const DESKTOP_COMMAND_EVENT = 'nexus:desktop-command';

export type DesktopCommandAction =
  'new-agent' | 'open-chat' | 'agents' | 'overview' | 'open-runtime';
export interface DesktopCommandPayload {
  draft?: string;
  projectId?: string;
  runtimeId?: string;
}

interface WailsEventLike {
  data?: { action?: unknown; draft?: unknown; project_id?: unknown; runtime_id?: unknown } | null;
}

/**
 * Subscribes to desktop commands emitted by the native shell. Returns a no-op
 * unsubscribe outside the desktop runtime, and never throws when the Wails
 * runtime is unavailable (for example in a plain browser build).
 */
export function subscribeDesktopCommand(
  handler: (action: DesktopCommandAction, payload?: DesktopCommandPayload) => void,
): () => void {
  if (!isDesktopApp()) return () => undefined;
  let disposed = false;
  let unsubscribe: (() => void) | undefined;

  void import('@wailsio/runtime')
    .then(({ Events }) => {
      if (disposed) return;
      unsubscribe = Events.On(DESKTOP_COMMAND_EVENT, (event: WailsEventLike) => {
        const action = event?.data?.action;
        if (action === 'new-agent' || action === 'agents' || action === 'overview') handler(action);
        else if (action === 'open-runtime') {
          const runtimeId = event?.data?.runtime_id;
          if (typeof runtimeId === 'string' && runtimeId) handler('open-runtime', { runtimeId });
        } else if (action === 'open-chat') {
          const draft = event?.data?.draft;
          const projectId = event?.data?.project_id;
          handler('open-chat', {
            draft: typeof draft === 'string' ? draft : undefined,
            projectId: typeof projectId === 'string' ? projectId : undefined,
          });
        }
      });
    })
    .catch(() => undefined);

  return () => {
    disposed = true;
    unsubscribe?.();
  };
}
