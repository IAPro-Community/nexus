import { TERMINAL_MAX_RECONNECT_ATTEMPTS, terminalReconnectDelay } from './agentTerminalModel';

export const TERMINAL_SLOW_RETRY_MS = 15000;

/**
 * Wait before the next attach, or null to give up. A terminal that was live is
 * never abandoned: a suspended computer or a dropped tunnel can take minutes.
 */
export function terminalRetryDelay(attempt: number, wasLive: boolean): number | null {
  if (attempt < TERMINAL_MAX_RECONNECT_ATTEMPTS) return terminalReconnectDelay(attempt);
  return wasLive ? TERMINAL_SLOW_RETRY_MS : null;
}

/** Runs once after the delay, or at once when the network or the page returns. */
export function scheduleTerminalRetry(retry: () => void, delay: number): () => void {
  const cancel = () => {
    window.clearTimeout(timer);
    window.removeEventListener('online', run);
    document.removeEventListener('visibilitychange', visible);
  };
  const run = () => {
    cancel();
    retry();
  };
  const visible = () => {
    if (!document.hidden) run();
  };
  const timer = window.setTimeout(run, delay);
  window.addEventListener('online', run);
  document.addEventListener('visibilitychange', visible);
  return cancel;
}
