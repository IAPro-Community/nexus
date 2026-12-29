import { expect, it } from 'vitest';
import { readNexReplyStream } from './nexReplyStream';

function stream(text: string) {
  return new ReadableStream<Uint8Array>({
    start(controller) {
      for (const byte of new TextEncoder().encode(text)) controller.enqueue(Uint8Array.of(byte));
      controller.close();
    },
  });
}

it('handles split UTF-8 and keeps the committed answer authoritative', async () => {
  const progress: string[] = [];
  const reply = await readNexReplyStream(
    stream(
      '{"type":"start"}\n{"type":"delta","text":"olá"}\n{"type":"done","answer":"saved","user_sequence":3}\n',
    ),
    (text) => progress.push(text),
  );
  expect(progress).toEqual(['olá']);
  expect(reply).toMatchObject({ answer: 'saved', user_sequence: 3 });
});

it('marks an unterminated reply incomplete without replay', async () => {
  const reply = await readNexReplyStream(
    stream('{"type":"delta","text":"first"}\n'),
    () => undefined,
  );
  expect(reply).toMatchObject({ answer: 'first', incomplete: true });
});

function records(...events: unknown[]) {
  return new Response(events.map((event) => JSON.stringify(event) + '\n').join('')).body!;
}

it('limits delta and final data in UTF-8 bytes, keeping only validated progress', async () => {
  const progress: string[] = [];
  const text = 'é'.repeat(3000);
  const reply = await readNexReplyStream(
    records(
      { type: 'delta', text },
      { type: 'delta', text: '!' },
      { type: 'done', answer: 'unexpected' },
    ),
    (part) => progress.push(part),
  );
  expect(progress).toEqual([text]);
  expect(reply).toMatchObject({ answer: text, incomplete: true });
  expect(
    await readNexReplyStream(records({ type: 'done', answer: text + '!' }), () => undefined),
  ).toMatchObject({ answer: '', incomplete: true });
});

it.each([
  { type: 'start' },
  { type: 'delta', text: 17 },
  { type: 'done', answer: '  ' },
  { type: 'done', answer: 'invalid', user_sequence: -1 },
  { type: 'done', answer: 'invalid', source: 'unknown' },
  { type: 'delta', text: 'x'.repeat(65536) },
])('stops at invalid $type records without accepting a trailing success', async (badEvent) => {
  const reply = await readNexReplyStream(
    records({ type: 'start' }, { type: 'delta', text: 'first' }, badEvent, {
      type: 'done',
      answer: 'not committed',
    }),
    () => undefined,
  );
  expect(reply).toMatchObject({ answer: 'first', source: 'unavailable', incomplete: true });
});

it('does not discard a valid record when the same network chunk ends in invalid UTF-8', async () => {
  const valid = new TextEncoder().encode('{"type":"delta","text":"first"}\n');
  const bytes = new Uint8Array([...valid, 0xff, 10]);
  const reply = await readNexReplyStream(new Response(bytes).body!, () => undefined);
  expect(reply).toMatchObject({ answer: 'first', incomplete: true });
});

it('keeps provider and explicit source on a completed stream', async () => {
  const reply = await readNexReplyStream(
    records({
      type: 'done',
      answer: 'result',
      source: 'configured_model',
      provider: 'fixture',
      user_sequence: 9,
    }),
    () => undefined,
  );
  expect(reply).toEqual({
    answer: 'result',
    source: 'configured_model',
    provider: 'fixture',
    user_sequence: 9,
  });
});

it('releases a blocked reader when cancelled with no further data arriving', async () => {
  const controller = new AbortController();
  let wasCancelled = false;
  const blocked = new ReadableStream<Uint8Array>({
    cancel() {
      wasCancelled = true;
    },
  });
  const reading = readNexReplyStream(blocked, () => undefined, controller.signal);
  controller.abort();
  expect(await reading).toMatchObject({ answer: '', incomplete: true });
  expect(wasCancelled).toBe(true);
  expect(blocked.locked).toBe(false);
});
