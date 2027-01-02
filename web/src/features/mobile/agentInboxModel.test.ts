import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../../types';
import {
  NO_FILTER,
  buildAgentInbox,
  countNeedsYou,
  filterAgentInbox,
  inboxFacets,
} from './agentInboxModel';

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

const reported = (attention_kind: RuntimeSession['attention_kind']) => ({
  attention_kind,
  attention_source: 'SIGNALLED' as const,
});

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
        runtime('idle', reported('idle')),
        runtime('busy', reported('working')),
        asks('recent', { updated_at: '2026-12-24T11:59:00Z' }),
        runtime('broken', { ...reported('error'), attention_reason: 'ERROR' }),
        asks('old', { updated_at: '2026-12-24T09:00:00Z', project_id: 'p2', project_name: 'API' }),
        runtime('done', reported('completed')),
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

  it('calls a running session active when its CLI said nothing', () => {
    const sections = buildAgentInbox(
      [runtime('quiet'), runtime('screen', { attention_kind: 'working' })],
      [],
      NOW,
    );
    expect(sections.map((section) => section.kind)).toEqual(['active']);
  });

  it('stops asking once the answer was sent', () => {
    const sections = buildAgentInbox([asks('a', { attention_submitted_revision: 1 })], [], NOW);
    expect(sections).toHaveLength(1);
    expect(sections[0].kind).toBe('answered');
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

  it('keeps the answered agent right after those still waiting, until it reacts', () => {
    const sections = buildAgentInbox(
      [
        runtime('busy', reported('working')),
        asks('sent', { attention_submitted_revision: 1 }),
        asks('open'),
      ],
      [],
      NOW,
    );
    expect(sections.map(({ kind }) => kind)).toEqual(['needs_user', 'answered', 'working']);
  });

  it('narrows by state, project and program, and says who waits in each project', () => {
    const sections = buildAgentInbox(
      [
        asks('a'),
        runtime('b', { ...reported('working'), provider_id: 'codex' }),
        runtime('c', { ...reported('working'), project_id: 'p2', project_name: 'API' }),
      ],
      [],
      NOW,
    );
    const ids = (filter: Partial<typeof NO_FILTER>) =>
      filterAgentInbox(sections, { ...NO_FILTER, ...filter }).flatMap(({ items }) =>
        items.map((item) => item.runtime.runtime_id),
      );
    expect(ids({ kind: 'working' })).toEqual(['b', 'c']);
    expect(ids({ projectId: 'p2' })).toEqual(['c']);
    expect(ids({ provider: 'codex', projectId: 'p2' })).toEqual([]);
    expect(inboxFacets(sections)).toEqual({
      projects: [
        { id: 'p1', name: 'Loja', waiting: 1 },
        { id: 'p2', name: 'API', waiting: 0 },
      ],
      providers: ['claude', 'codex'],
    });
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

describe('an agent that lost its process', () => {
  const agents = [
    { id: 'a1', name: 'Loja' },
    { id: 'a2', name: 'API' },
    { id: 'a3', name: 'Docs' },
    { id: 'a4', name: 'Antigo' },
  ];
  const lost = (id: string, agent: string, patch: Partial<RuntimeSession> = {}) =>
    runtime(id, { agent_id: agent, state: 'STALE', ...patch });
  const disconnected = (runtimes: RuntimeSession[]) =>
    buildAgentInbox(runtimes, agents, NOW)
      .find((section) => section.kind === 'disconnected')
      ?.items.map((item) => item.runtime.runtime_id) ?? [];

  it('stays on the list until it runs again or a day has passed', () => {
    expect(
      disconnected([
        lost('gone', 'a1'),
        // Resumed since: only the live one counts.
        lost('old', 'a2', { started_at: '2026-12-24T07:00:00Z' }),
        runtime('new', { agent_id: 'a2' }),
        // Stopped on purpose after an earlier loss.
        lost('before', 'a3', { started_at: '2026-12-24T07:00:00Z' }),
        runtime('stopped', { agent_id: 'a3', state: 'STOPPED' }),
        lost('last-week', 'a4', { updated_at: '2026-12-17T11:00:00Z' }),
        lost('unknown', 'deleted-agent'),
        runtime('plain', { state: 'STALE' }),
      ]),
    ).toEqual(['gone']);
  });
});
