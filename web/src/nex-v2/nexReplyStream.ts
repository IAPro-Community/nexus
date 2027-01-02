import type { NexV2ChatResponse } from './nexV2Types';

// The Core limits model output by UTF-8 bytes. Local and stored answers may
// contain up to 8,000 bytes, including redactions applied before persistence.
const maxModelBytes = 6000;
const maxEventBytes = 65536;

export function isNexSequence(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value > 0;
}

export function isNexAnswer(value: unknown, limit = 8000): value is string {
  return (
    typeof value === 'string' &&
    value.length <= limit &&
    value.trim() !== '' &&
    new TextEncoder().encode(value).length <= limit
  );
}

export function isNexReplySource(value: unknown): value is string {
  return value === 'configured_model' || value === 'nexus_snapshot' || value === 'stored';
}

export async function readNexReplyStream(
  stream: ReadableStream<Uint8Array>,
  onProgress: (answer: string) => void,
  signal?: AbortSignal,
): Promise<NexV2ChatResponse> {
  const reader = stream.getReader();
  const decoder = new TextDecoder('utf-8', { fatal: true });
  const encoder = new TextEncoder();
  const line = new Uint8Array(maxEventBytes);
  let pending = 0;
  let answer = '';
  let answerBytes = 0;
  let started = false;
  const incomplete = (): NexV2ChatResponse => ({ answer, incomplete: true, source: 'unavailable' });
  const cancel = () => void reader.cancel().catch(() => undefined);
  signal?.addEventListener('abort', cancel, { once: true });
  try {
    while (!signal?.aborted) {
      const { value, done } = await reader.read();
      if (done) break;
      // A single network chunk may include several records or only part of a
      // UTF-8 character. Bound the record before decoding or parsing it.
      for (let offset = 0; offset < value.length;) {
        if (signal?.aborted) return incomplete();
        const newline = value.indexOf(10, offset);
        const end = newline === -1 ? value.length : newline;
        if (pending + end - offset > maxEventBytes) return incomplete();
        line.set(value.subarray(offset, end), pending);
        pending += end - offset;
        if (newline === -1) break;
        offset = end + 1;
        const text = decoder.decode(line.subarray(0, pending));
        pending = 0;
        if (!text.trim()) continue;
        const event = JSON.parse(text) as Record<string, unknown>;
        if (event.type === 'start' && !started && !answerBytes) {
          started = true;
        } else if (event.type === 'delta' && typeof event.text === 'string') {
          answerBytes += encoder.encode(event.text).length;
          if (answerBytes > maxModelBytes) return incomplete();
          answer += event.text;
          onProgress(answer);
        } else if (event.type === 'done') {
          const source = event.source === undefined ? 'configured_model' : event.source;
          if (
            !isNexReplySource(source) ||
            !isNexAnswer(event.answer, source === 'configured_model' ? maxModelBytes : 8000) ||
            (event.user_sequence !== undefined && !isNexSequence(event.user_sequence))
          )
            return incomplete();
          return {
            answer: event.answer,
            source,
            provider: typeof event.provider === 'string' ? event.provider : undefined,
            user_sequence: event.user_sequence,
          };
        } else if (event.type === 'error') {
          if (event.error === 'request_conflict')
            return { answer: '', errorCode: 'request_conflict' };
          if (!answer && isNexAnswer(event.detail)) answer = event.detail;
          return incomplete();
        } else {
          return incomplete();
        }
      }
    }
  } catch {
    // Keep received text after cancellation or disconnect. Never replay a paid request.
  } finally {
    signal?.removeEventListener('abort', cancel);
    cancel();
    reader.releaseLock();
  }
  return incomplete();
}
