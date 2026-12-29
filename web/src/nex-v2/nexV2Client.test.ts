import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  changeNexThread,
  clearNexV2Conversation,
  loadNexV2Conversation,
  loadNexV2Memories,
  nexThreads,
  openWorkspaceChatFromNex,
  fetchNexV2Events,
  fetchNexV2Hud,
  reportNexHubStatus,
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

describe('NEX presence transport', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('uses read-only GETs without hub headers and reports presence with POST', async () => {
    const requests: { path: string; init?: RequestInit }[] = [];
    vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      if (path === '/api/v1/session') return Response.json({ authenticated: true });
      requests.push({ path, init });
      if (path === '/api/v1/nex/events?since=4') {
        return Response.json({ revision: 4, replay_truncated: false, events: [] });
      }
      if (path === '/api/v1/nex/hub-status') {
        return Response.json({ active: true, reason: 'nex_dnd' });
      }
      return Response.json({ enabled: true, state: null });
    });

    const presence = {
      paused: false,
      showAvatar: true,
      compactBar: false,
      doNotDisturb: true,
      notificationLevel: 'quiet' as const,
      hudMemoryMode: 'ondemand' as const,
    };
    await fetchNexV2Hud(presence);
    await fetchNexV2Events(4, presence);
    await reportNexHubStatus(presence, false);

    expect(requests.map(({ path, init }) => [path, init?.method ?? 'GET'])).toEqual([
      ['/api/v1/hud', 'GET'],
      ['/api/v1/nex/events?since=4', 'GET'],
      ['/api/v1/nex/hub-status', 'POST'],
    ]);
    for (const request of requests.slice(0, 2)) {
      expect(request.init?.headers).not.toHaveProperty('X-Nexus-Nex-Hub');
      expect(request.init?.headers).not.toHaveProperty('X-Nexus-Nex-Dnd');
    }
    expect(JSON.parse(String(requests[2]?.init?.body))).toMatchObject({
      can_notify: true,
      do_not_disturb: true,
      reason: 'nex_dnd',
    });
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

  it.each([404, 405, 200])(
    'never falls back to default history on old Core HTTP %i',
    async (status) => {
      const defaults: string[] = [];
      const requests: string[] = [];
      vi.stubGlobal('fetch', async (path: string, init?: RequestInit) => {
        if (path === '/api/v1/session') return Response.json({ authenticated: true });
        const url = new URL(path, 'https://example.test');
        const request = init?.method + ' ' + url.pathname;
        if (url.pathname.startsWith('/api/v1/nex/threads/')) {
          requests.push(request);
          return new Response('<html>legacy shell</html>', { status });
        }
        defaults.push(request);
        // The original API ignores conversation_id, including on DELETE.
        if (init?.method === 'DELETE') return Response.json({ status: 'deleted' });
        if (init?.method === 'POST')
          return Response.json({ answer: 'wrong scope', source: 'nexus_snapshot' });
        return Response.json({ turns: [], persisted: true });
      });
      const id = options.conversationId;
      expect(await loadNexV2Conversation('p', id)).toBeNull();
      expect(await clearNexV2Conversation('p', id)).toBe(false);
      expect(await sendNexV2Chat('ask', [], 'p', options)).toMatchObject({ source: 'unavailable' });
      for (const operation of ['archive', 'delete', 'export'] as const)
        await expect(changeNexThread('p', id, operation, '')).rejects.toThrow();
      expect(defaults).toEqual([]);
      expect(requests.filter((request) => request.startsWith('DELETE'))).toEqual([
        'DELETE /api/v1/nex/threads/conversation',
      ]);
      expect(requests.filter((request) => request.endsWith('/assistant'))).toEqual([
        'POST /api/v1/nex/threads/assistant',
      ]);
      await expect(nexThreads('p', '')).rejects.toThrow();
      expect(await clearNexV2Conversation('p')).toBe(true);
      expect(defaults).toEqual(['GET /api/v1/nex/conversation', 'DELETE /api/v1/nex/conversation']);
    },
  );

  it('uses the named path for deletes and never retries without an acknowledgement', async () => {
    const replies = [
      Response.json({ status: 'deleted' }),
      Response.json({ status: 'exchange_removed' }),
      Response.json({ status: 'deleted' }, { status: 401 }),
    ];
    const calls = transport(
      () => Response.error(),
      () => replies.shift() ?? Response.error(),
    );
    for (const expected of [true, false, false])
      expect(await clearNexV2Conversation('p', options.conversationId)).toBe(expected);
    expect(calls).toHaveLength(3);
    for (const call of calls) {
      expect(call.method).toBe('DELETE');
      const url = new URL(call.path, 'https://example.test');
      expect(url.pathname).toBe('/api/v1/nex/threads/conversation');
      expect(url.searchParams.get('conversation_id')).toBe(options.conversationId);
    }
  });

  it('keeps temporary prompts on the original route without any saved thread identifier', async () => {
    const calls = transport(() => Response.json({ answer: 'welcome', source: 'nexus_snapshot' }));
    await sendNexV2Chat('ask', [], 'p', { ...options, persist: false });
    expect(calls).toHaveLength(1);
    expect(calls[0].path).toBe('/api/v1/nex/assistant');
    expect(JSON.parse(String(calls[0].body))).not.toHaveProperty('conversation_id');
  });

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
    expect(calls[0].path).toBe('/api/v1/nex/threads/assistant');
    expect(query.pathname).toBe('/api/v1/nex/threads/conversation');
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
