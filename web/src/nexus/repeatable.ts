import { NexusRequestError } from '../api';
import { newRequestId } from '../lib/requestId';

const KEPT_MS = 10 * 60 * 1000;
const GATEWAY_GAVE_UP = new Set([502, 503, 504, 524]);
const unanswered = new Map<string, { id: string; since: number }>();

/**
 * Sends an action that must not happen twice. While no answer arrives, doing
 * the same thing again carries the same ID, and the computer acts only once.
 */
export async function repeatable<T>(
  what: string,
  send: (requestId: string) => Promise<T>,
): Promise<T> {
  const kept = unanswered.get(what);
  const attempt =
    kept && Date.now() - kept.since < KEPT_MS ? kept : { id: newRequestId(), since: Date.now() };
  unanswered.set(what, attempt);
  try {
    const result = await send(attempt.id);
    unanswered.delete(what);
    return result;
  } catch (error) {
    // The computer's own refusal closes the attempt; anything else may have
    // been done before the answer was lost.
    if (error instanceof NexusRequestError && !GATEWAY_GAVE_UP.has(error.status)) {
      unanswered.delete(what);
    }
    throw error;
  }
}
