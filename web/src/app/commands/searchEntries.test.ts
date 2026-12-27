import { describe, expect, it, vi } from 'vitest';
import type { AgentInboxSection } from '../../features/mobile/agentInboxModel';
import { filterCommands } from './registry';
import { searchEntries } from './searchEntries';

const t = ((key: string) => key) as never;
const item = (id: string, kind: 'needs_user' | 'working', projectName: string) =>
  ({
    kind,
    title: `Agente ${id}`,
    projectName,
    projectId: `prj-${projectName}`,
    runtime: { runtime_id: `rt-${id}`, agent_id: id, provider_id: 'claude' },
  }) as never;

const handlers = () => ({ onAgent: vi.fn(), onStoppedAgent: vi.fn(), onConversation: vi.fn() });
const build = (on = handlers()) => ({
  on,
  entries: searchEntries({
    t,
    locale: 'pt-BR',
    sections: [
      { kind: 'needs_user', items: [item('nota', 'needs_user', 'Loja')] },
      { kind: 'working', items: [item('rota', 'working', 'Entregas')] },
    ] as AgentInboxSection[],
    directory: {
      agents: [
        {
          id: 'nota',
          name: 'Agente nota',
          status: 'RUNNING',
          project_id: 'a',
          project_name: 'Loja',
        },
        { id: 'velho', name: 'Migração', status: 'STOPPED', project_id: 'b', project_name: 'API' },
      ],
      conversations: [
        {
          id: 'wcs1',
          title: 'Erro 502 no gateway',
          project_id: 'b',
          project_name: 'API',
          updated_at: '2026-12-24T12:00:00Z',
        },
      ],
    },
    ...on,
  }),
});

describe('global search', () => {
  it('lists each agent once, whoever waits first, with project and state', () => {
    const { entries } = build();
    expect(entries.filter(({ kind }) => kind === 'agent').map(({ label }) => label)).toEqual([
      'Agente nota',
      'Agente rota',
      'Migração',
    ]);
    const shuffled = [...entries].reverse();
    expect(filterCommands(shuffled, '')[0]).toMatchObject({ label: 'Agente nota', urgent: true });
    expect(entries[0].description).toBe('Loja · mobile.section.needs_user');
  });

  it('finds an agent, a stopped agent and a conversation of another project', async () => {
    const { entries, on } = build();
    await filterCommands(entries, 'rota')[0].run();
    expect(on.onAgent).toHaveBeenCalledOnce();
    await filterCommands(entries, 'migração')[0].run();
    expect(on.onStoppedAgent).toHaveBeenCalledWith('velho', 'b');
    await filterCommands(entries, '% 502')[0].run();
    expect(on.onConversation).toHaveBeenCalledWith('b', 'wcs1');
  });
});
