import { beforeEach, describe, expect, it, vi } from 'vitest';
import { NexusAPIError, nexusApi, setNexusCSRF } from './api';

describe('nexus API request errors', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    vi.stubGlobal('fetch', vi.fn());
    setNexusCSRF('');
  });

  it('rejects retired auto_plan creates with a clear client error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 400,
        statusText: 'Bad Request',
        json: () =>
          Promise.resolve({
            error:
              'auto_plan is retired; create an empty draft or use Composer then Turn into Flow',
          }),
      }),
    );

    try {
      await nexusApi.createPlan('proj-1', {
        title: 'Build product',
        goal: 'Build product',
        auto_plan: true,
      });
      throw new Error('expected request to fail');
    } catch (error) {
      expect(error).toBeInstanceOf(NexusAPIError);
      const apiError = error as NexusAPIError;
      expect(apiError.status).toBe(400);
      expect(String(apiError.message)).toContain('auto_plan is retired');
    }
  });

  it('preserves status and structured clarification payload on 409', async () => {
    const payload = {
      error: 'clarification_required',
      code: 'CONFLICT',
      clarification: {
        id: 'clr-1',
        project_id: 'proj-1',
        goal: 'Build product',
        status: 'PENDING',
        intent: { intent: 'Build product', scope: 'product', risk_level: 'MEDIUM' },
        unknowns: [
          {
            key: 'target',
            question: 'Which target?',
            level: 'BLOCKING',
            options: ['web', 'mobile'],
          },
        ],
        facts: {},
      },
    };
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 409,
        statusText: 'Conflict',
        json: () => Promise.resolve(payload),
      }),
    );

    try {
      await nexusApi.resolveClarification('clr-1', { target: 'web' });
      throw new Error('expected request to fail');
    } catch (error) {
      expect(error).toBeInstanceOf(NexusAPIError);
      const apiError = error as NexusAPIError<typeof payload>;
      expect(apiError.status).toBe(409);
      expect(apiError.payload.clarification.id).toBe('clr-1');
      expect(apiError.message).toBe('clarification_required');
      expect(apiError.code).toBe('CONFLICT');
    }
  });

  it('uses the shared transport CSRF state', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ status: 'ok' }),
    });
    vi.stubGlobal('fetch', fetchMock);
    setNexusCSRF('nexus-shared-csrf');

    await nexusApi.prepareContext('project-1', true);

    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers.get('X-CSRF-Token')).toBe('nexus-shared-csrf');
  });

  it('scopes comparison listing to a project and sends run IDs for creation', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve([]),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.getComparisons('project / one');
    await nexusApi.createComparison('project-1', 'run-a', 'run-b');

    expect(fetchMock.mock.calls[0][0]).toContain('project_id=project%20%2F%20one');
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/comparisons');
    expect(JSON.parse(fetchMock.mock.calls[1][1].body)).toEqual({
      project_id: 'project-1',
      run_a_id: 'run-a',
      run_b_id: 'run-b',
    });
  });

  it('submits an explicit human comparison decision and rationale', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ decision: 'SELECT_A' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.decideComparison('comparison/1', 'SELECT_A', 'A passed all checks');

    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/comparisons/comparison%2F1/decision');
    expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({
      decision: 'SELECT_A',
      reason: 'A passed all checks',
    });
  });

  it('prepares and launches a paired Comparison Lab campaign with both approvals', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ campaign: { id: 'campaign/1' } }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.createComparisonCampaign({
      project_id: 'project-1',
      plan_id: 'plan-1',
      plan_revision: 3,
      variant_a: { name: 'A', instructions: 'Keep the change small' },
      variant_b: { name: 'B', instructions: 'Use explicit stages' },
    });
    await nexusApi.launchComparisonCampaign('campaign/1', {
      approval_token_a: 'approve-a',
      approval_token_b: 'approve-b',
      cost_confirmation_token_a: 'cost-a',
    });

    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/comparison-campaigns');
    expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({
      project_id: 'project-1',
      plan_id: 'plan-1',
      plan_revision: 3,
      variant_a: { name: 'A', instructions: 'Keep the change small' },
      variant_b: { name: 'B', instructions: 'Use explicit stages' },
    });
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/comparison-campaigns/campaign%2F1/launch');
    expect(JSON.parse(fetchMock.mock.calls[1][1].body)).toEqual({
      approval_token_a: 'approve-a',
      approval_token_b: 'approve-b',
      cost_confirmation_token_a: 'cost-a',
    });
  });

  it('forwards Composer AbortSignal to the active turn request', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ session: { id: 'session-1', revision: 2 } }),
    });
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await nexusApi.addComposerTurn('session-1', 'continue', 1, undefined, controller.signal);

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(init.signal).toBe(controller.signal);
  });

  it('forwards Composer AbortSignal to attachment uploads', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          id: 'att-1',
          name: 'shot.png',
          mime_type: 'image/png',
          size: 3,
        }),
    });
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();
    const file = new File(['png'], 'shot.png', { type: 'image/png' });

    await nexusApi.uploadComposerAttachment('session-1', file, controller.signal);

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(init.signal).toBe(controller.signal);
  });
  it('sends revision-checked DELETE requests for Composer and Flow without running anything', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: () => Promise.resolve({ deleted: true }),
    });
    vi.stubGlobal('fetch', fetchMock);

    expect((await nexusApi.deleteComposerSession('cmp-1', 3)).deleted).toBe(true);
    expect((await nexusApi.deletePlan('plan-1', 7)).deleted).toBe(true);
    expect(fetchMock).toHaveBeenCalledTimes(2);

    const [sessionURL, sessionInit] = fetchMock.mock.calls[0] as [string, RequestInit];
    const [planURL, planInit] = fetchMock.mock.calls[1] as [string, RequestInit];
    expect(sessionURL).toContain('/api/v1/composer-sessions/cmp-1?expected_revision=3');
    expect(planURL).toContain('/api/v1/plans/plan-1?expected_revision=7');
    expect(sessionInit.method).toBe('DELETE');
    expect(planInit.method).toBe('DELETE');
  });

  it('surfaces protected Flow deletion as HTTP 409, not success', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 409,
        statusText: 'Conflict',
        json: () => Promise.resolve({ error: 'Flow possui Missions e não pode ser excluído' }),
      }),
    );

    await expect(nexusApi.deletePlan('used-flow', 1)).rejects.toMatchObject({
      status: 409,
    });
  });
});

describe('system metadata API', () => {
  it('loads version and capability metadata through the Nexus client boundary', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          apiVersion: 'v1',
          serverVersion: 'dev',
          build: {},
          providers: ['codex'],
          capabilities: { codex: { terminal: true } },
        }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(nexusApi.getSystemInfo()).resolves.toMatchObject({
      apiVersion: 'v1',
      providers: ['codex'],
    });
    expect(String(fetchMock.mock.calls[0][0])).toBe('/api/v1/system/info');
  });
});

describe('WorkPlan response normalization', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it('normalizes nullable phases and packages at the API boundary', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          plan: { id: 'plan-1', phases: [{ id: 'phase-1', packages: null }] },
          revisions: [],
        }),
    });
    vi.stubGlobal('fetch', fetchMock);

    const detail = await nexusApi.getPlan('plan-1');

    expect(detail.plan.phases).toEqual([{ id: 'phase-1', packages: [] }]);
  });

  it('turns a malformed plan list into an empty list instead of crashing', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve(null) }),
    );

    await expect(nexusApi.getPlans('project-1')).resolves.toEqual([]);
  });
});

describe('mission manual-control API routes', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it('uses dedicated take-control endpoint instead of generic pause', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ id: 'run-1', state: 'PAUSED' }),
    });
    vi.stubGlobal('fetch', fetchMock);
    await nexusApi.takeControlRun('run-1', 'manual');
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/runs/run-1/take-control');
  });

  it('uses dedicated return-to-mission endpoint instead of generic resume', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ id: 'run-1', state: 'EXECUTING' }),
    });
    vi.stubGlobal('fetch', fetchMock);
    await nexusApi.returnToMission('run-1');
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/runs/run-1/return-to-mission');
  });
});

describe('resource allocation API contracts', () => {
  it('preserves the scheduler decision and persistence result', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          decision: { policy: 'MANUAL', score: 1, explain_path: [] },
          persisted: true,
        }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(nexusApi.selectResource('agent-1', 'codex', 'work')).resolves.toMatchObject({
      decision: { policy: 'MANUAL', score: 1 },
      persisted: true,
    });
  });
});

describe('direct Agent and Project Shell API routes', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it('submits Ask to the existing Agent endpoint with explicit start policy', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          agent_id: 'agt-1',
          runtime_id: 'rt-1',
          started: false,
          accepted: true,
        }),
    });
    vi.stubGlobal('fetch', fetchMock);
    await nexusApi.askAgent('agt-1', 'fix the tests', false);
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/agents/agt-1/ask');
    const init = fetchMock.mock.calls[0][1] as RequestInit;
    expect(JSON.parse(String(init.body))).toEqual({
      prompt: 'fix the tests',
      start_if_needed: false,
      request_id: expect.stringMatching(/^[0-9a-f]{32}$/),
    });

    // With skills
    await nexusApi.askAgent('agt-1', 'fix the tests', true, ['skill-sec']);
    const init2 = fetchMock.mock.calls[1][1] as RequestInit;
    expect(JSON.parse(String(init2.body))).toEqual({
      prompt: 'fix the tests',
      start_if_needed: true,
      skill_ids: ['skill-sec'],
      scope: 'NEXT_PROMPT',
      request_id: expect.stringMatching(/^[0-9a-f]{32}$/),
    });
  });

  it('starts an independent Project Shell through the project endpoint', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ runtime: { runtime_id: 'rt-shell' } }),
    });
    vi.stubGlobal('fetch', fetchMock);
    await nexusApi.startProjectShell('prj-1');
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/projects/prj-1/shell');
  });
});

describe('Flow Run evidence API', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it('loads typed evidence from the run-scoped endpoint without a mutation request', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ run_id: 'run-1', capsules: [], receipts: [] }),
    });
    vi.stubGlobal('fetch', fetchMock);
    await nexusApi.getRunEvidence('run-1');
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/runs/run-1/evidence');
    const init = (fetchMock.mock.calls[0][1] || {}) as RequestInit;
    expect(init.method).toBeUndefined();
  });

  it('loads the canonical evidence bundle as a read-only projection', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          version: '1',
          run_id: 'run-1',
          state: 'COMPLETED_VERIFIED',
          generated_at: new Date().toISOString(),
          completed_verified: true,
          evidence_complete: true,
          capsules: [],
          receipts: [],
          routing: { run_id: 'run-1', decisions: [] },
          validation: { run_id: 'run-1', entries: [], chain_verified: true },
        }),
    });
    vi.stubGlobal('fetch', fetchMock);
    await nexusApi.getRunEvidenceBundle('run-1');
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/runs/run-1/evidence-bundle');
    const init = (fetchMock.mock.calls[0][1] || {}) as RequestInit;
    expect(init.method).toBeUndefined();
  });
});

describe('Mission coordination API', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it('submits typed coordination through the run-scoped endpoint', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          request: {
            id: 'coord-1',
            run_id: 'run-1',
            source_package_id: 'pkg-1',
            operation: 'DELEGATE',
            subject: 'review auth',
            status: 'PENDING',
            created_at: new Date().toISOString(),
          },
        }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.submitRunCoordination('run-1', {
      request_id: 'coord-1',
      source_package_id: 'pkg-1',
      operation: 'DELEGATE',
      subject: 'review auth',
      objective: 'review authentication independently',
      materialize: true,
    });

    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/v1/runs/run-1/coordination');
    const init = fetchMock.mock.calls[0][1] as RequestInit;
    expect(init.method).toBe('POST');
    expect(JSON.parse(String(init.body))).toMatchObject({
      request_id: 'coord-1',
      source_package_id: 'pkg-1',
      operation: 'DELEGATE',
      materialize: true,
    });
  });

  it('uses explicit materialize and resolve actions without overloading Mission step', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ request: { id: 'coord-1' } }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.materializeRunCoordination('run-1', 'coord-1');
    await nexusApi.resolveRunCoordination('run-1', 'coord-1', 'REJECTED', {
      resolutionSummary: 'not required',
    });

    expect(String(fetchMock.mock.calls[0][0])).toContain(
      '/api/v1/runs/run-1/coordination-materialize',
    );
    expect(String(fetchMock.mock.calls[1][0])).toContain('/api/v1/runs/run-1/coordination-resolve');
    expect((fetchMock.mock.calls[0][1] as RequestInit).method).toBe('POST');
    expect((fetchMock.mock.calls[1][1] as RequestInit).method).toBe('POST');
  });

  it('sends the requested remote role when minting an invitation', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ role: 'viewer' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.createTunnelInvite('viewer');
    await nexusApi.createTunnelInvite();

    expect(String(fetchMock.mock.calls[0][0])).toBe('/api/v1/tunnel/invite');
    expect(JSON.parse(String((fetchMock.mock.calls[0][1] as RequestInit).body))).toEqual({
      role: 'viewer',
    });
    expect(JSON.parse(String((fetchMock.mock.calls[1][1] as RequestInit).body))).toEqual({
      role: 'controller',
    });
  });

  it('lists and revokes paired remote devices', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ devices: [] }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.listRemoteDevices();
    await nexusApi.revokeRemoteDevice('device 1/2');

    expect(String(fetchMock.mock.calls[0][0])).toBe('/api/v1/remote/devices');
    expect(String(fetchMock.mock.calls[1][0])).toBe(
      '/api/v1/remote/devices?device_id=device%201%2F2',
    );
    expect((fetchMock.mock.calls[1][1] as RequestInit).method).toBe('DELETE');
  });

  it('registers, removes and tests a Web Push subscription', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ subscribed: true, subscriptions: 1 }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await nexusApi.pushState();
    await nexusApi.subscribePush({
      endpoint: 'https://push.example.test/sub/1',
      keys: { p256dh: 'p256dh-key', auth: 'auth-secret' },
    });
    await nexusApi.unsubscribePush('https://push.example.test/sub/1');
    await nexusApi.sendPushTest();

    expect(String(fetchMock.mock.calls[0][0])).toBe('/api/v1/push/state');
    expect(String(fetchMock.mock.calls[1][0])).toBe('/api/v1/push/subscribe');
    expect(JSON.parse(String((fetchMock.mock.calls[1][1] as RequestInit).body))).toEqual({
      endpoint: 'https://push.example.test/sub/1',
      keys: { p256dh: 'p256dh-key', auth: 'auth-secret' },
    });
    expect(String(fetchMock.mock.calls[2][0])).toBe('/api/v1/push/unsubscribe');
    expect((fetchMock.mock.calls[3][1] as RequestInit).method).toBe('POST');
    expect(String(fetchMock.mock.calls[3][0])).toBe('/api/v1/push/test');
  });
});

import submitContract from './testdata/maestro-submit.json';

it('keeps preview assignments camelCase and serializes a zero-budget approval for the Go endpoint', async () => {
  const post = vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({}) });
  vi.stubGlobal('fetch', post);
  try {
    const assignments = [
      {
        taskId: 'task-1',
        providerId: 'codex' as const,
        model: 'chosen',
        sandbox: 'read-only' as const,
        worktreePath: 'fixture',
      },
    ];
    const review = { plan_id: 'plan-test', revision: 1, max_cost_usd: 0 };
    await nexusApi.previewMaestroRouting(
      'project',
      'artifact-test',
      { tasks: [] },
      assignments,
      review,
    );
    expect(JSON.parse(post.mock.calls[0][1].body)).toMatchObject({ ...review, assignments });
    await nexusApi.submitMaestroRun('project', {
      ...review,
      artifact_id: 'artifact-test',
      confirmation_token: 'preview-test',
      approved_model_use: true,
      assignments,
    });
    expect(JSON.parse(post.mock.calls[1][1].body)).toEqual(submitContract);
  } finally {
    vi.unstubAllGlobals();
  }
});
