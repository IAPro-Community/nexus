import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../../types';
import { buildAgentInbox, countNeedsYou } from './agentInboxModel';

const NOW = Date.parse('2026-12-24T12:00:00Z');

function runtime(id: string, patch: Partial<RuntimeSession> = {}): RuntimeSession {
  return {
    runtime_id: id,
    workspace: '/tmp/x',
    pid: 1,
    host_pid: 1,
    state: 'RUNNING',
    control_level: 'MANAGED',
    control_endpoint: '',
    started_at: '2026-12-24T08:00:00Z',
    updated_at: '2026-12-24T11:00:00Z',
    provider_id: 'claude',
    title: id,
    project_id: 'p1',
    project_name: 'Loja',
    ...patch,
  };
}

const asks = (id: string, patch: Partial<RuntimeSession> = {}) =>
  runtime(id, {
    attention_kind: 'needs_user',
    attention_reason: 'QUESTION',
    prompt_kind: 'yn',
    attention_context: `Continuar ${id}? [y/N]`,
    attention_fingerprint: `fp-${id}`,
    attention_revision: 1,
    ...patch,
  });

describe('agent inbox', () => {
  it('puts who needs you first, longest wait on top, across projects', () => {
    const sections = buildAgentInbox(
      [
        runtime('idle'),
        runtime('busy', { attention_kind: 'working' }),
        asks('recent', { updated_at: '2026-12-24T11:59:00Z' }),
        runtime('broken', { attention_kind: 'error', attention_reason: 'ERROR' }),
        asks('old', { updated_at: '2026-12-24T09:00:00Z', project_id: 'p2', project_name: 'API' }),
        runtime('done', { attention_kind: 'completed' }),
      ],
      [],
      NOW,
    );
    expect(sections.map((section) => section.kind)).toEqual([
      'needs_user',
      'error',
      'working',
      'completed',
      'idle',
    ]);
    expect(sections[0].items.map((item) => item.runtime.runtime_id)).toEqual(['old', 'recent']);
    expect(sections[0].items[0].projectName).toBe('API');
    expect(countNeedsYou(sections)).toBe(2);
  });

  it('stops asking once the answer was sent', () => {
    const sections = buildAgentInbox([asks('a', { attention_submitted_revision: 1 })], [], NOW);
    expect(sections).toHaveLength(1);
    expect(sections[0].kind).toBe('working');
    expect(sections[0].items[0]).toMatchObject({ answered: true, question: undefined });
    expect(countNeedsYou(sections)).toBe(0);
  });

  it('keeps one row per agent when two ask the same thing', () => {
    const same = { attention_fingerprint: 'fp-same' };
    const sections = buildAgentInbox([asks('a', same), asks('b', same)], [], NOW);
    expect(countNeedsYou(sections)).toBe(2);
  });

  it('leaves out plain shells and stopped sessions', () => {
    expect(
      buildAgentInbox(
        [runtime('sh', { provider_id: 'shell' }), runtime('off', { state: 'STOPPED' })],
        [],
        NOW,
      ),
    ).toEqual([]);
  });

  it('names the agent when it is known', () => {
    const sections = buildAgentInbox(
      [runtime('r1', { agent_id: 'a1' })],
      [{ id: 'a1', name: 'Revisor' } as never],
      NOW,
    );
    expect(sections[0].items[0].title).toBe('Revisor');
  });
});
