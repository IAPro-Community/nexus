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

/** Any answer below a gateway error means the computer is reachable again. */
const computerAnswers = () =>
  fetch('/api/v1/health', { cache: 'no-store' }).then(
    (response) => response.status < 500,
    () => false,
  );

/**
 * Schedules the next attach of a terminal that is rebuilt on each attempt. It
 * waits for the computer to answer first, so the last screen stays while it is
 * away. Mutates the attempt counter; does nothing once the attempts run out.
 */
export function scheduleTerminalReattach(
  reattach: () => void,
  state: { attempt: number; wasLive: boolean },
): () => void {
  let cancelled = false;
  let cancel = () => {};
  const next = () => {
    const delay = terminalRetryDelay(state.attempt, state.wasLive);
    if (delay === null) return;
    state.attempt += 1;
    cancel = scheduleTerminalRetry(() => {
      void computerAnswers().then((up) => {
        if (cancelled) return;
        if (up) reattach();
        else next();
      });
    }, delay);
  };
  next();
  return () => {
    cancelled = true;
    cancel();
  };
}
