import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  loadNexV2Conversation,
  loadNexV2Memories,
  openWorkspaceChatFromNex,
  sendNexV2Chat,
} from './nexV2Client';

describe('NEX assistant client', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('sends the active interface language with an assistant question', async () => {
    const requests: RequestInit[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input) === '/api/v1/session') {
          return new Response(JSON.stringify({ authenticated: true }), {
            headers: { 'Content-Type': 'application/json' },
          });
        }
        requests.push(init ?? {});
        return new Response(JSON.stringify({ answer: 'Respuesta', source: 'nexus_snapshot' }), {
          headers: { 'Content-Type': 'application/json' },
        });
      }),
    );

    await sendNexV2Chat('resumen de agentes activos', [], 'project-1', { language: 'es-MX' });

    expect(requests).toHaveLength(1);
    expect(JSON.parse(String(requests[0].body))).toMatchObject({
      project_id: 'project-1',
      language: 'es-MX',
      time_zone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
    });
  });

  it('hands a draft to Workspace Chat without submitting it', async () => {
    const requests: RequestInit[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input) === '/api/v1/session') {
          return new Response(JSON.stringify({ authenticated: true }), {
            headers: { 'Content-Type': 'application/json' },
          });
        }
        requests.push(init ?? {});
        return new Response(JSON.stringify({ status: 'dispatched', action: 'open-chat' }), {
          headers: { 'Content-Type': 'application/json' },
        });
      }),
    );

    await expect(openWorkspaceChatFromNex('investigar falha do CI', 'project-1')).resolves.toBe(
      true,
    );

    expect(requests).toHaveLength(1);
    expect(JSON.parse(String(requests[0].body))).toEqual({
      action: 'open-chat',
      draft: 'investigar falha do CI',
      project_id: 'project-1',
    });
  });

  it('classifies rejected chat requests without exposing raw Core errors as assistant text', async () => {
    const failures = [
      { error: 'invalid Nex request', expected: 'invalid_request' },
      { error: 'Nex request limits exceeded', expected: 'request_limits' },
      { error: 'invalid Nex conversation history', expected: 'invalid_history' },
      { error: 'Nex project not found', expected: 'project_missing' },
      { error: 'Nex request id conflict', expected: 'request_conflict' },
    ] as const;
    let nextFailure: (typeof failures)[number] = failures[0];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        if (String(input) === '/api/v1/session') {
          return new Response(JSON.stringify({ authenticated: true }), {
            headers: { 'Content-Type': 'application/json' },
          });
        }
        return new Response(JSON.stringify({ error: nextFailure.error }), {
          status: 400,
          headers: { 'Content-Type': 'application/json' },
        });
      }),
    );

    for (const failure of failures) {
      nextFailure = failure;
      const reply = await sendNexV2Chat('status', [], 'project-1');
      expect(reply).toMatchObject({
        answer: '',
        source: 'unavailable',
        errorCode: failure.expected,
      });
    }
  });
  it('classifies spend rejections even when the Core supplies a detail', async () => {
    const errors = [
      'paid_fallback_denied',
      'spend_cap_exceeded',
      'spend_confirmation_required',
    ] as const;
    let error: string = errors[0];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        if (String(input) === '/api/v1/session') {
          return new Response(JSON.stringify({ authenticated: true }), {
            headers: { 'Content-Type': 'application/json' },
          });
        }
        return new Response(JSON.stringify({ error, detail: 'private server detail' }), {
          status: 402,
          headers: { 'Content-Type': 'application/json' },
        });
      }),
    );
    for (error of errors) {
      const reply = await sendNexV2Chat('question', [], 'project-1');
      expect(reply).toMatchObject({ answer: '', source: 'unavailable', errorCode: error });
    }
  });
});

describe('NEX transport recovery', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const options = {
    persist: true,
    requestId: 'request+id&one',
    conversationId: 'thread / 1',
    onProgress: () => undefined,
  };
  const completed = { status: 'completed', answer: 'confirmed', user_sequence: 9 };
  const partial = () =>
    new Response('{"type":"delta","text":"partial"}\n', {
      headers: { 'Content-Type': 'application/x-ndjson' },
    });

  function transport(post: () => Response, lookup = () => Response.json(completed)) {
    const calls: { method?: string; path: string; body?: BodyInit | null }[] = [];
    vi.stubGlobal('fetch', async (path: string, init?: RequestInit) => {
      if (path === '/api/v1/session') return Response.json({ authenticated: true });
      calls.push({ method: init?.method, path, body: init?.body });
      return init?.method === 'POST' ? post() : lookup();
    });
    return calls;
  }

  it.each([
    ['missing done', partial],
    ['corrupt JSON', () => new Response('{')],
    ['missing sequence', () => Response.json({ answer: 'result', source: 'nexus_snapshot' })],
    [
      'invalid payload',
      () => Response.json({ answer: {}, source: 'configured_model', user_sequence: 9 }),
    ],
    ['unexpected success', () => new Response(null, { status: 204 })],
    [
      'partial HTTP stream',
      () =>
        new Response('{"type":"done","answer":"wrong","user_sequence":5}\n', {
          status: 206,
          headers: { 'Content-Type': 'application/x-ndjson' },
        }),
    ],
    [
      'lost response',
      () => {
        throw new TypeError('network down');
      },
    ],
  ] as const)('uses one scoped read after %s with no second prompt', async (_, post) => {
    const calls = transport(post);
    const reply = await sendNexV2Chat('ask', [], 'project #1', options);
    expect(reply).toEqual({ answer: 'confirmed', source: 'stored', user_sequence: 9 });
    expect(calls.map((call) => call.method)).toEqual(['POST', 'GET']);
    const query = new URL(calls[1].path, 'https://example.test');
    expect(query.pathname).toBe('/api/v1/nex/conversation');
    expect(Object.fromEntries(query.searchParams)).toEqual({
      project_id: 'project #1',
      request_id: options.requestId,
      conversation_id: options.conversationId,
    });
  });

  it.each([
    () => Response.json({ status: 'pending' }, { status: 202 }),
    () => Response.json({ status: 'unknown' }),
    () => Response.json({ ...completed, user_sequence: 1.5 }),
    () => Response.json({ ...completed, answer: ' ' }),
    () => Response.json(completed, { status: 403 }),
    () => {
      throw new TypeError('unreachable');
    },
  ])('preserves progress if storage cannot confirm a completed request', async (lookup) => {
    const calls = transport(partial, lookup);
    const reply = await sendNexV2Chat('ask', [], 'p', options);
    expect(reply).toMatchObject({ answer: 'partial', incomplete: true, source: 'unavailable' });
    expect(calls.map((call) => call.method)).toEqual(['POST', 'GET']);
  });

  it.each([401, 403])('does not replay a POST after HTTP %d', async (status) => {
    const calls = transport(() => Response.json({ error: 'auth' }, { status }));
    expect(await sendNexV2Chat('ask', [], 'p', options)).toMatchObject({
      recovery: { kind: 'auth_required' },
    });
    expect(calls.map((call) => call.method)).toEqual(['POST']);
  });

  it('continues to refresh and retry ordinary reads after authentication expires', async () => {
    let reads = 0;
    vi.stubGlobal('fetch', async (path: string) => {
      if (path === '/api/v1/session') return Response.json({ authenticated: true });
      reads++;
      if (reads === 1) return Response.json({}, { status: 401 });
      return Response.json({ entries: [{ id: 'recovered' }] });
    });
    expect(await loadNexV2Memories()).toEqual([{ id: 'recovered' }]);
    expect(reads).toBe(2);
  });

  it('uses the same 128-bit random identifier for writes and lookups without randomUUID', async () => {
    const getRandomValues = vi.fn((bytes: Uint8Array) => bytes.fill(8));
    vi.stubGlobal('crypto', { getRandomValues });
    const calls = transport(partial);
    await sendNexV2Chat('ask', [], 'p', { ...options, requestId: undefined });
    const id = JSON.parse(String(calls[0].body)).request_id;
    expect(id).toBe('08'.repeat(16));
    expect(getRandomValues).toHaveBeenCalledTimes(1);
    expect(new URL(calls[1].path, 'https://example.test').searchParams.get('request_id')).toBe(id);
  });

  it.each(['short', '  request-1', 'é'.repeat(65), 'request\nline'])(
    'rejects invalid request identifiers before sending',
    async (requestId) => {
      const calls = transport(partial);
      expect(await sendNexV2Chat('ask', [], 'p', { ...options, requestId })).toMatchObject({
        errorCode: 'invalid_request',
      });
      expect(calls).toHaveLength(0);
    },
  );

  it('ignores a late lookup after cancellation without resubmitting', async () => {
    const controller = new AbortController();
    const calls = transport(partial, () => {
      controller.abort();
      return Response.json(completed);
    });
    expect(
      await sendNexV2Chat('ask', [], 'p', { ...options, signal: controller.signal }),
    ).toMatchObject({
      answer: 'partial',
      incomplete: true,
    });
    expect(calls.map((call) => call.method)).toEqual(['POST', 'GET']);
  });

  it('never reconciles a temporary interruption', async () => {
    const calls = transport(partial);
    expect(await sendNexV2Chat('ask', [], 'p', { ...options, persist: false })).toMatchObject({
      answer: 'partial',
      incomplete: true,
    });
    expect(calls.map((call) => call.method)).toEqual(['POST']);
    expect(JSON.parse(String(calls[0].body))).not.toHaveProperty('request_id');
  });

  it('never reconciles an intentionally cancelled stream or accepts later deltas', async () => {
    const controller = new AbortController();
    const calls = transport(
      () =>
        new Response('{"type":"delta","text":"first"}\n{"type":"delta","text":"after abort"}\n', {
          headers: { 'Content-Type': 'application/x-ndjson' },
        }),
    );
    expect(
      await sendNexV2Chat('ask', [], 'p', {
        ...options,
        signal: controller.signal,
        onProgress: () => controller.abort(),
      }),
    ).toMatchObject({ answer: 'first', incomplete: true });
    expect(calls.map((call) => call.method)).toEqual(['POST']);
  });

  it.each(['configured_model', 'nexus_snapshot'])(
    'limits navigation metadata to local results from %s',
    async (source) => {
      const proposal = {
        title: 'title',
        description: 'review',
        requires_confirmation: true,
        target: 'agents',
      };
      transport(() => Response.json({ answer: 'response', source, proposal, evidence_ids: ['a'] }));
      const reply = await sendNexV2Chat('ask', [], 'p');
      expect(reply.proposal).toEqual(source === 'nexus_snapshot' ? proposal : undefined);
      expect(reply.evidence_ids).toEqual(source === 'nexus_snapshot' ? ['a'] : undefined);
    },
  );

  it.each([1, 80])(
    'accepts retention of %i exchanges on saved JSON, NDJSON and recovery',
    async (limit) => {
      const headers = { 'X-Nex-History-Exchanges': String(limit) };
      const answer = { answer: 'ok', source: 'configured_model', user_sequence: 3 };
      transport(() => Response.json(answer, { headers }));
      expect((await sendNexV2Chat('ask', [], 'p', options)).historyExchanges).toBe(limit);
      transport(
        () =>
          new Response(JSON.stringify({ ...answer, type: 'done' }) + '\n', {
            headers: { ...headers, 'Content-Type': 'application/x-ndjson' },
          }),
      );
      expect((await sendNexV2Chat('ask', [], 'p', options)).historyExchanges).toBe(limit);
      transport(partial, () => Response.json(completed, { headers }));
      expect((await sendNexV2Chat('ask', [], 'p', options)).historyExchanges).toBe(limit);
    },
  );

  it.each(['', '0', '-2', '81', '1e1', '1.5', '1, 2'])(
    'ignores invalid retention %s',
    async (value) => {
      transport(() =>
        Response.json(
          { answer: 'ok', source: 'nexus_snapshot', user_sequence: 1 },
          {
            headers: { 'X-Nex-History-Exchanges': value },
          },
        ),
      );
      expect(await sendNexV2Chat('ask', [], 'p', options)).not.toHaveProperty('historyExchanges');
    },
  );

  it('does not apply saved retention to a temporary conversation', async () => {
    transport(() =>
      Response.json(
        { answer: 'ok', source: 'nexus_snapshot' },
        {
          headers: { 'X-Nex-History-Exchanges': '1' },
        },
      ),
    );
    expect(await sendNexV2Chat('ask', [], 'p')).not.toHaveProperty('historyExchanges');
  });

  it('passes through normal JSON responses with no extra read', async () => {
    const body = {
      answer: 'result',
      user_sequence: 3,
      source: 'configured_model',
      provider: 'fixture',
    };
    const calls = transport(() => Response.json(body));
    expect(await sendNexV2Chat('ask', [], 'p', options)).toMatchObject(body);
    expect(calls.map((call) => call.method)).toEqual(['POST']);
  });

  it('includes only complete adjacent temporary pairs, preserving source-free legacy turns', async () => {
    const calls = transport(partial);
    await sendNexV2Chat(
      'ask',
      [
        { role: 'user', content: 'saved', sequence: 1 },
        { role: 'assistant', content: 'saved', source: 'nexus_snapshot' },
        { role: 'user', content: 'legacy' },
        { role: 'assistant', content: 'ok' },
        { role: 'user', content: 'orphan' },
        { role: 'user', content: 'dropped' },
        { role: 'assistant', content: 'half', incomplete: true },
        { role: 'user', content: 'cancelled' },
        { role: 'assistant', content: 'cancelled', source: 'unavailable' },
        { role: 'user', content: 'failed' },
        { role: 'assistant', content: 'rejected', errorCode: 'request_rejected' },
        { role: 'user', content: 'local' },
        { role: 'assistant', content: 'final', source: 'nexus_snapshot', evidence_ids: ['a'] },
      ],
      'p',
    );
    expect(JSON.parse(String(calls[0].body)).history).toEqual([
      { role: 'user', content: 'legacy' },
      { role: 'assistant', content: 'ok' },
      { role: 'user', content: 'local' },
      { role: 'assistant', content: 'final', evidence_ids: ['a'] },
    ]);
  });
});

describe('saved NEX history', () => {
  const user = { role: 'user', sequence: 1, content: 'question' };
  const assistant = {
    role: 'assistant',
    sequence: 2,
    content: 'answer',
    source: 'nexus_snapshot',
    evidence_ids: ['a'],
  };

  afterEach(() => vi.unstubAllGlobals());

  function historyResponse(read: () => Response) {
    vi.stubGlobal('fetch', async (path: string) =>
      path === '/api/v1/session' ? Response.json({ authenticated: true }) : read(),
    );
  }

  it.each([
    () => new Response('unavailable', { status: 503 }),
    () => new Response('{'),
    () => Response.json(null),
    () => Response.json({ status: 'pending' }),
    () => Response.json({ turns: {}, persisted: true }),
    () => Response.json({ turns: [user] }),
    () => Response.json({ turns: [user, null] }),
    () => Response.json({ turns: [user, { ...assistant, sequence: 1 }] }),
    () => Response.json({ turns: [user, { ...assistant, content: {} }] }),
    () => Response.json({ turns: [user, { ...assistant, role: 'system' }] }),
    () => {
      throw new TypeError('offline');
    },
  ])('distinguishes failures and incomplete records from an empty thread', async (read) => {
    historyResponse(read);
    expect(await loadNexV2Conversation('p', 'thread')).toBeNull();
  });

  it.each([null, []])(
    'normalizes an empty Go transcript without treating it as a failure',
    async (turns) => {
      historyResponse(() => Response.json({ persisted: true, turns }));
      expect(await loadNexV2Conversation()).toEqual([]);
    },
  );

  it('restores saved text and references without replaying transient controls', async () => {
    historyResponse(() =>
      Response.json({
        persisted: true,
        turns: [user, { ...assistant, proposal: { target: 'agents' } }],
      }),
    );
    const history = await loadNexV2Conversation('p', 'thread');
    expect(history).toEqual([user, assistant]);
    expect(history?.[1]).not.toHaveProperty('proposal');
  });
});
