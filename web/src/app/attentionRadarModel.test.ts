import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../types';
import { buildAttentionRadar, planFocusAttention } from './attentionRadarModel';
import { buildDocumentTitle } from './documentTitle';

function rt(partial: Partial<RuntimeSession>): RuntimeSession {
  return {
    runtime_id: 'rt-1',
    workspace: '/tmp',
    pid: 1,
    host_pid: 1,
    state: 'RUNNING',
    control_level: 'TERMINAL',
    control_endpoint: '',
    started_at: '',
    ...partial,
  };
}

describe('buildAttentionRadar', () => {
  it('groups runtimes by project and marks honest needs_user', () => {
    const groups = buildAttentionRadar([
      rt({
        runtime_id: 'a',
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_context: 'Continue?',
        attention_fingerprint: 'fp1',
        attention_reason: 'QUESTION',
      }),
      rt({
        runtime_id: 'b',
        project_id: 'p2',
        project_name: 'Beta',
        state: 'RUNNING',
        attention_kind: 'working',
        attention_reason: 'WORKING',
        attention_source: 'SIGNALLED',
      }),
    ]);
    expect(groups[0].projectName).toBe('Alpha');
    expect(groups[0].needsUserCount).toBe(1);
    expect(groups[1].items[0].badge).toBe('working');
  });

  it('shows no badge for a state only read on the screen', () => {
    const groups = buildAttentionRadar(
      (['completed', 'error', 'working'] as const).map((attention_kind) =>
        rt({ runtime_id: attention_kind, project_id: 'p', state: 'RUNNING', attention_kind }),
      ),
    );
    expect(groups[0].items.map((item) => item.badge)).toEqual(['active', 'active', 'active']);
  });

  it('does not promote chrome-only waits without context', () => {
    const groups = buildAttentionRadar([
      rt({
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_reason: 'QUESTION',
        attention_kind: 'needs_user',
        prompt_kind: 'none',
        attention_context: '',
      }),
    ]);
    expect(groups[0].needsUserCount).toBe(0);
    expect(groups[0].items[0].badge).toBe('idle');
  });

  it('shows identical questions from independent runtimes as separate actionable rows', () => {
    const groups = buildAttentionRadar([
      rt({
        runtime_id: 'a',
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_context: 'Continue?',
        attention_reason: 'QUESTION',
      }),
      rt({
        runtime_id: 'b',
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_context: 'Continue?',
        attention_reason: 'QUESTION',
      }),
      rt({
        runtime_id: 'c',
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_context: 'Continue?',
        attention_reason: 'QUESTION',
      }),
    ]);
    expect(groups).toHaveLength(1);
    expect(groups[0].needsUserCount).toBe(3);
    expect(groups[0].items).toHaveLength(3);
  });

  it('links pending rows to the provider session and the exact answerable episode', () => {
    const groups = buildAttentionRadar([
      rt({
        runtime_id: 'mobile-1',
        agent_id: 'agent-1',
        provider_session_id: 'provider-session-1',
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_kind: 'needs_user',
        attention_source: 'INFERRED',
        prompt_kind: 'yn',
        attention_context: 'Continue?',
        attention_fingerprint: 'fp-mobile',
        attention_revision: 7,
        attention_generation: '9007199254740993:42',
        attention_reason: 'QUESTION',
      }),
    ]);
    const item = groups[0].items[0];
    expect(item.providerSessionId).toBe('provider-session-1');
    expect(item.responseGuard).toEqual({
      attention_fingerprint: 'fp-mobile',
      attention_revision: 7,
      attention_generation: '9007199254740993:42',
      interaction_id: '',
    });
  });

  it('does not expose an answer guard for an episode already submitted', () => {
    const groups = buildAttentionRadar([
      rt({
        runtime_id: 'mobile-2',
        provider_session_id: 'provider-session-2',
        project_id: 'p1',
        state: 'WAITING',
        attention_kind: 'needs_user',
        attention_source: 'INFERRED',
        prompt_kind: 'yn',
        attention_context: 'Continue?',
        attention_fingerprint: 'fp-submitted',
        attention_revision: 8,
        attention_submitted_revision: 8,
        attention_generation: '9007199254740994:42',
        attention_reason: 'QUESTION',
      }),
    ]);
    expect(groups[0].items[0].responseGuard).toBeUndefined();
  });

  it('ignores stopped questions and no longer reports stale approval reasons', () => {
    const groups = buildAttentionRadar([
      rt({
        runtime_id: 'closed',
        project_id: 'p1',
        state: 'STOPPED',
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_reason: 'QUESTION',
        attention_context: 'Old question?',
      }),
      rt({
        runtime_id: 'idle',
        project_id: 'p1',
        state: 'RUNNING',
        attention_kind: 'idle',
        prompt_kind: 'yn',
        attention_reason: 'APPROVAL',
        attention_context: 'Stale approval?',
      }),
      rt({
        runtime_id: 'active',
        project_id: 'p1',
        state: 'WAITING',
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_reason: 'QUESTION',
        attention_context: 'Live question?',
      }),
    ]);
    expect(groups).toHaveLength(1);
    expect(groups[0].needsUserCount).toBe(1);
    expect(groups[0].items.map((item) => [item.runtimeId, item.badge])).toEqual([
      ['idle', 'active'],
      ['active', 'needs_user'],
    ]);
  });

  it('rejects replacement-character-only context as dishonest', () => {
    const groups = buildAttentionRadar([
      rt({
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'WAITING',
        attention_kind: 'needs_user',
        prompt_kind: 'free_text',
        attention_context: '\uFFFD\uFFFD\uFFFD\uFFFD',
        attention_reason: 'QUESTION',
      }),
    ]);
    expect(groups[0].needsUserCount).toBe(0);
    expect(groups[0].items[0].badge).toBe('idle');
  });

  it('does not mark bare RUNNING as working on the radar', () => {
    const groups = buildAttentionRadar([
      rt({
        runtime_id: 'idle-run',
        project_id: 'p1',
        project_name: 'Alpha',
        state: 'RUNNING',
        attention_kind: 'idle',
      }),
    ]);
    expect(groups[0].items[0].badge).toBe('active');
  });
});

describe('planFocusAttention', () => {
  it('switches project then opens agent terminal by agent_id', () => {
    const actions = planFocusAttention(
      { projectId: 'p2', agentId: 'ag-9', runtimeId: 'rt-9' },
      { currentProjectId: 'p1', agentName: 'Backend' },
    );
    expect(actions).toEqual([
      { type: 'switch-project', projectId: 'p2' },
      { type: 'open-agent-terminal', agentId: 'ag-9', title: 'Backend', runtimeId: 'rt-9' },
      { type: 'refresh-agents', projectId: 'p2' },
    ]);
  });

  it('opens project shell when agent_id is empty', () => {
    const actions = planFocusAttention(
      { projectId: 'p1', runtimeId: 'rt-shell' },
      {
        currentProjectId: 'p1',
        runtime: rt({ runtime_id: 'rt-shell', project_id: 'p1', title: 'Project Shell' }),
      },
    );
    expect(actions).toEqual([
      {
        type: 'open-project-shell',
        projectId: 'p1',
        runtimeId: 'rt-shell',
        title: 'Project Shell',
      },
      { type: 'refresh-agents', projectId: 'p1' },
    ]);
  });
});

describe('a question already answered', () => {
  it('is not counted as waiting, in the radar or in the window title', () => {
    const answered = rt({
      runtime_id: 'a',
      project_id: 'p1',
      state: 'WAITING',
      attention_kind: 'needs_user',
      prompt_kind: 'yn',
      attention_context: 'Continue?',
      attention_revision: 2,
      attention_submitted_revision: 2,
    });
    expect(buildAttentionRadar([answered])[0]?.needsUserCount).toBe(0);
    expect(buildDocumentTitle('Alpha', [answered])).toBe('Nexus · Alpha');
  });
});
