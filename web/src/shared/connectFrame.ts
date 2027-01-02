import { CONNECT_ORIGIN } from './nexusConnect';

// Nexus Connect can show this computer in a frame. The two pages only exchange
// these notes; none carries a token or anything from the workspace.
export type FrameMessage =
  | { type: 'remoteconnect:ready' }
  | { type: 'remoteconnect:blocked' }
  | { type: 'remoteconnect:reconnect' }
  | { type: 'remoteconnect:leave' }
  | { type: 'remoteconnect:notifications' }
  | { type: 'remoteconnect:route'; route: string };

const KEY = 'nexus.connect.frame';

/** Called with the pairing link's fragment, which is gone right after. */
export function rememberConnectFrame(params: URLSearchParams): void {
  if (params.get('embed') !== '1' || window.parent === window) return;
  try {
    window.sessionStorage.setItem(KEY, '1');
  } catch {
    // Storage blocked: the page behaves as a full one.
  }
}

export function inConnectFrame(): boolean {
  if (typeof window === 'undefined' || window.parent === window) return false;
  try {
    return window.sessionStorage.getItem(KEY) === '1';
  } catch {
    return false;
  }
}

/** The fixed target makes the browser drop the note if anyone else is outside. */
export function tellConnect(message: FrameMessage): void {
  if (inConnectFrame()) window.parent.postMessage(message, CONNECT_ORIGIN);
}
