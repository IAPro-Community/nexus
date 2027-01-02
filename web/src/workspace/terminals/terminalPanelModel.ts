import type { WorkspaceSurface } from '../model';
import type { DesktopWindowState } from '../presentation';
import { ptyWindowHeading, type PtyLiveChrome } from '../ptyLiveChrome';
import type { SurfaceAttentionKind } from '../surfaceAttention';

export interface TerminalPanelInfo {
  /** Stable name for controls: the agent or the name the person gave it. */
  identity: string;
  heading: string;
  /** Second, quieter text: the stable name or the account in use. */
  detail: string;
  /** Empty when nothing proves what the terminal is doing. */
  state: SurfaceAttentionKind;
  unread: boolean;
}

const STATES: readonly string[] = ['needs_user', 'working', 'completed', 'error', 'idle'];

export function surfaceIdentity(surface: WorkspaceSurface, customTitle?: string): string {
  return (
    customTitle || surface.data?.agentName || surface.title.replace(/\s·\s.*$/, '') || surface.title
  );
}

export function terminalPanelInfo(
  surface: WorkspaceSurface,
  win: DesktopWindowState | undefined,
  live: PtyLiveChrome,
): TerminalPanelInfo {
  const identity = surfaceIdentity(surface, win?.customTitle);
  const { heading, identityHint } = ptyWindowHeading({
    customTitle: win?.customTitle,
    identity,
    liveTitle: live.title || surface.data?.dynamicTitle,
    allowAiTitle: win?.allowAiTitle,
  });
  // Anything can be printed in a shell: only the agent typed into it has a state.
  const asks = live.questionnaire && surface.type !== 'project-shell';
  const kind = asks ? 'needs_user' : surface.data?.attentionKind || '';
  return {
    identity,
    heading,
    detail: identityHint || (surface.data?.providerLabel || '').replace(':', ', '),
    state: STATES.includes(kind) ? (kind as SurfaceAttentionKind) : '',
    unread: surface.data?.unreadAttention === 'true',
  };
}

/** Lets xterm measure itself again once React has committed the new layout. */
export function afterLayout(run: () => void): void {
  window.requestAnimationFrame(() => {
    window.requestAnimationFrame(() => {
      window.dispatchEvent(new Event('resize'));
      run();
    });
  });
}
