const KEY = 'nexus.rail.more';

/** Whether the person left "More" open. Storage can be blocked, so it is guarded. */
export function readMoreOpen(): boolean {
  try {
    return window.localStorage.getItem(KEY) === '1';
  } catch {
    return false;
  }
}

export function writeMoreOpen(open: boolean): void {
  try {
    window.localStorage.setItem(KEY, open ? '1' : '0');
  } catch {
    // The choice still applies now; it is just not remembered.
  }
}
