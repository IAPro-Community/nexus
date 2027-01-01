import { NexusRequestError } from '../api';
import i18n from '../i18n';
import { newRequestId } from '../lib/requestId';

const KEPT_MS = 10 * 60 * 1000;
const GATEWAY_GAVE_UP = new Set([502, 503, 504, 524]);
const unanswered = new Map<string, { id: string; since: number }>();

/**
 * Sends an action that must not happen twice. While no answer arrives, doing
 * the same thing again carries the same ID, and the computer acts only once.
 * With refuseReplay, an answer kept from an earlier attempt is reported: the
 * person may have meant to send the same words again.
 */
export async function repeatable<T>(
  what: string,
  send: (requestId: string) => Promise<T>,
  { refuseReplay = false }: { refuseReplay?: boolean } = {},
): Promise<T> {
  const kept = unanswered.get(what);
  const attempt =
    kept && Date.now() - kept.since < KEPT_MS ? kept : { id: newRequestId(), since: Date.now() };
  unanswered.set(what, attempt);
  try {
    const result = await send(attempt.id);
    unanswered.delete(what);
    if (refuseReplay && (result as { replayed?: boolean } | undefined)?.replayed) {
      throw explained(200, 'ALREADY_DELIVERED', 'delivery.alreadyDelivered');
    }
    return result;
  } catch (error) {
    if (!(error instanceof NexusRequestError)) throw error;
    // Still running: the same ID keeps it from being done twice.
    if (error.code === 'REQUEST_IN_PROGRESS') {
      throw explained(error.status, error.code, 'delivery.stillSending');
    }
    // The computer's own refusal closes the attempt; anything else may have
    // been done before the answer was lost.
    if (!GATEWAY_GAVE_UP.has(error.status)) unanswered.delete(what);
    if (error.code === 'DELIVERY_UNKNOWN') {
      throw explained(error.status, error.code, 'delivery.unknown');
    }
    throw error;
  }
}

function explained(status: number, code: string, key: string): NexusRequestError {
  const message = i18n.t(key);
  return new NexusRequestError(status, { error: message, code }, message);
}
