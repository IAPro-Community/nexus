import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  confirmNexMaestroAction,
  listNexMaestroSubmissions,
  nexMaestroObservedStatus,
  proposeNexMaestroAction,
  reconcileNexMaestroAction,
} from './nexMaestroClient';

const project = { id: 'prj:one', name: 'Example', maestro_mode: 'ORCHESTRATE' };
const params = {
  project_id: project.id,
  submission_id: 'submission-1',
  status: 'DISPATCHED',
  revision: 'b'.repeat(64),
};
const proposal = {
  action_id: 'cancel_maestro_submission',
  receipt_id: 'rcpt-0123456789abcdef',
  owner: 'maestro',
  status: 'PROPOSED',
  risk: 'mutate',
  created_at: '2026-12-20T12:00:00Z',
  params,
};
const completed = { ...proposal, status: 'EXECUTED', completed_at: '2026-12-20T12:00:01Z' };
const actions = '/api/v1/nex/actions';
const requests: { url: string; method?: string; body?: unknown }[] = [];
const responses: (Response | Error)[] = [];

function reply(data: unknown, status = 200) {
  responses.push(new Response(JSON.stringify(data), { status }));
}

function page(total = 1, offset = 0) {
  return {
    schemaVersion: 1,
    owner: 'MAESTRO',
    authority: 'MAESTRO',
    projectId: 'maestro-project',
    delivery: 'SNAPSHOT_POLL',
    replayable: false,
    changed: true,
    cursor: 's1:' + 'a'.repeat(64),
    total,
    offset,
    limit: 100,
    nextOffset: offset + 100 < total ? offset + 100 : null,
    submissions: Array.from({ length: Math.min(100, total - offset) }, (_, i) => ({
      schemaVersion: 1,
      owner: 'MAESTRO',
      authority: 'MAESTRO',
      resultEvidence: 'RUN_STORE_OBSERVED',
      submissionId: 'submission-' + (offset + i + 1),
      status: 'DISPATCHED',
      taskCount: 1,
      providers: ['local'],
      runId: '',
      manifestId: '',
      createdAt: proposal.created_at,
      updatedAt: proposal.created_at,
    })),
  };
}

function propose() {
  reply({ receipt: proposal }, 201);
  return proposeNexMaestroAction(project.id, params.submission_id, 'cancel_maestro_submission');
}

beforeEach(() => {
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    if (url === '/api/v1/session')
      return new Response(JSON.stringify({ authenticated: true, csrf_token: 'test' }));
    requests.push({
      url,
      method: init?.method,
      body: init?.body ? JSON.parse(String(init.body)) : undefined,
    });
    const response = responses.shift();
    if (!response || response instanceof Error) throw response;
    return response;
  });
});

afterEach(() => {
  requests.length = 0;
  responses.length = 0;
  vi.unstubAllGlobals();
});

describe('NEX Maestro project snapshots', () => {
  it('limits the list to the same four pages as the review, preserving the total', async () => {
    reply([project]);
    for (let offset = 0; offset < 400; offset += 100) reply(page(451, offset));
    const result = await listNexMaestroSubmissions(project.id);
    expect(result).toMatchObject({ canCancel: true, total: 451, projectName: 'Example' });
    expect(result.submissions).toHaveLength(400);
    expect(result.submissions.at(-1)?.submissionId).toBe('submission-400');
    expect(requests.map(({ url }) => url)).toEqual([
      '/api/v1/projects',
      ...[0, 100, 200, 300].map(
        (offset) => '/api/v1/projects/prj%3Aone/maestro/submissions?limit=100&offset=' + offset,
      ),
    ]);
    expect(requests.every(({ method }) => method === 'GET')).toBe(true);
  });

  it('supports ASSIST, null Go slices, and keeps paths out of the name', async () => {
    reply([{ ...project, name: '/private/work', maestro_mode: 'ASSIST' }]);
    reply({ ...page(0), submissions: null });
    await expect(listNexMaestroSubmissions(project.id)).resolves.toEqual({
      submissions: [],
      total: 0,
      canCancel: false,
      projectName: undefined,
    });
  });

  it('does not poll an absent, ambiguous or disabled project', async () => {
    for (const projects of [null, [project, project], [{ ...project, maestro_mode: 'OFF' }]]) {
      reply(projects);
      await expect(listNexMaestroSubmissions(project.id)).rejects.toMatchObject({
        code: projects?.length === 1 ? 'forbidden' : 'changed',
      });
    }
    expect(requests.map((r) => r.url)).toEqual(Array(3).fill('/api/v1/projects'));
  });

  it('rejects scope drift, duplicate IDs and incomplete or non-authoritative pages', async () => {
    for (const bad of [
      { ...page(101, 100), projectId: 'maestro-other' },
      { ...page(101, 100), submissions: page().submissions },
      { ...page(101, 100), submissions: null },
      { ...page(101, 100), owner: 'NEXUS' },
      {
        ...page(101, 100),
        submissions: [{ ...page(101, 100).submissions[0], status: 'PREDICTED' }],
      },
    ]) {
      reply([project]);
      reply(page(101));
      reply(bad);
      await expect(listNexMaestroSubmissions(project.id)).rejects.toMatchObject({
        code: expect.stringMatching(/^(changed|invalid)$/),
      });
    }
  });

  it('rejects unsafe IDs and aborted requests without contacting Core', async () => {
    const controller = new AbortController();
    controller.abort();
    await expect(listNexMaestroSubmissions(project.id, controller.signal)).rejects.toMatchObject({
      name: 'AbortError',
    });
    await expect(listNexMaestroSubmissions('..')).rejects.toMatchObject({ code: 'invalid' });
    await expect(
      proposeNexMaestroAction(project.id, 'bad/path', 'read_maestro_submission'),
    ).rejects.toMatchObject({ code: 'invalid' });
    expect(requests).toHaveLength(0);
  });
});

describe('NEX Maestro consent and reconciliation', () => {
  it('only approves the immutable proposal once and distinguishes requested from cancelled', async () => {
    const receipt = await propose();
    expect(requests).toEqual([
      {
        url: actions + '/propose',
        method: 'POST',
        body: {
          action_id: proposal.action_id,
          params: { project_id: project.id, submission_id: params.submission_id },
        },
      },
    ]);
    expect(Object.isFrozen(receipt.params)).toBe(true);
    await expect(confirmNexMaestroAction({ ...receipt }, true)).rejects.toMatchObject({
      code: 'invalid',
    });
    reply({ receipt: { ...completed, status: 'APPROVED' } });
    const result = await confirmNexMaestroAction(receipt, true);
    expect(nexMaestroObservedStatus(result)).toBe('CANCEL_REQUESTED');
    expect(nexMaestroObservedStatus(completed)).toBe('CANCELLED');
    await expect(confirmNexMaestroAction(receipt, true)).rejects.toMatchObject({ code: 'invalid' });
    expect(requests.slice(1)).toEqual([
      {
        url: actions + '/confirm',
        method: 'POST',
        body: {
          receipt_id: receipt.receipt_id,
          approved: true,
          confirm_submission_id: params.submission_id,
        },
      },
    ]);
  });

  it('sends no cancellation authorization on denial or read and uses the newly observed read status', async () => {
    const receipt = await propose();
    reply({ receipt: { ...completed, status: 'DENIED' } });
    await expect(confirmNexMaestroAction(receipt, false)).resolves.toMatchObject({
      status: 'DENIED',
    });
    expect(requests[1].body).toEqual({ receipt_id: receipt.receipt_id, approved: false });
    const read = {
      ...proposal,
      action_id: 'read_maestro_submission',
      risk: 'read',
      receipt_id: 'rcpt-aaaaaaaaaaaaaaaa',
    };
    reply({ receipt: read }, 201);
    const preview = await proposeNexMaestroAction(
      project.id,
      params.submission_id,
      'read_maestro_submission',
    );
    reply({
      receipt: {
        ...read,
        status: 'EXECUTED',
        summary: 'Maestro submission: COMPLETED',
        completed_at: completed.completed_at,
      },
    });
    const result = await confirmNexMaestroAction(preview, true);
    expect(requests[3].body).toEqual({ receipt_id: read.receipt_id, approved: true });
    expect(nexMaestroObservedStatus(result)).toBe('COMPLETED');
  });

  it('rejects proposals without a trusted review of the requested target', async () => {
    for (const bad of [
      { ...proposal, owner: 'other' },
      { ...proposal, risk: 'read' },
      completed,
      ...[
        { status: 'CANCELLED' },
        { revision: '' },
        { project_id: 'elsewhere' },
        { submission_id: 'submission-2' },
      ].map((change) => ({ ...proposal, params: { ...params, ...change } })),
    ]) {
      reply({ receipt: bad }, 201);
      await expect(
        proposeNexMaestroAction(project.id, params.submission_id, 'cancel_maestro_submission'),
      ).rejects.toMatchObject({ code: 'invalid' });
    }
    expect(requests.every((r) => r.url === actions + '/propose')).toBe(true);
  });

  it.each([
    [401, 'forbidden'],
    [403, 'forbidden'],
    [404, 'changed'],
    [409, 'changed'],
    [400, 'invalid'],
  ] as const)('does not refresh or resubmit on HTTP %i', async (status, code) => {
    const receipt = await propose();
    reply({ error: 'private diagnostic' }, status);
    await expect(confirmNexMaestroAction(receipt, true)).rejects.toMatchObject({
      code,
      message: code,
    });
    expect(requests).toHaveLength(2);
  });

  it('reads the session receipt after a lost response instead of sending a second decision', async () => {
    const receipt = await propose();
    responses.push(new Error('lost ACK'));
    reply({ receipts: [{ ...completed, receipt_id: 'rcpt-bbbbbbbbbbbbbbbb' }, completed] });
    await expect(confirmNexMaestroAction(receipt, true)).resolves.toEqual(completed);
    expect(requests.slice(1).map((r) => [r.method, r.url])).toEqual([
      ['POST', actions + '/confirm'],
      ['GET', actions],
    ]);
  });

  it('never accepts a changed review, duplicated, missing or undecided receipt as success', async () => {
    const stale = { ...completed, params: { ...params, revision: 'c'.repeat(64) } };
    const receipt = await propose();
    reply({ receipt: stale });
    reply({ receipts: [stale] });
    await expect(confirmNexMaestroAction(receipt, true)).rejects.toMatchObject({ code: 'unknown' });
    for (const receipts of [null, [proposal], [completed, completed], []]) {
      reply({ receipts });
      await expect(reconcileNexMaestroAction(receipt)).rejects.toMatchObject({ code: 'unknown' });
    }
    expect(requests.slice(2).every((r) => r.method === 'GET')).toBe(true);
  });

  it('preserves a terminal unavailable receipt and never infers a cancellation', async () => {
    const receipt = await propose();
    reply({}, 500);
    reply({
      receipts: [
        { ...completed, status: 'UNAVAILABLE', summary: 'Maestro cancellation outcome unknown' },
      ],
    });
    const result = await confirmNexMaestroAction(receipt, true);
    expect(result.status).toBe('UNAVAILABLE');
    expect(nexMaestroObservedStatus(result)).toBeUndefined();
  });
});
