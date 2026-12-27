import { describe, expect, it, vi } from 'vitest';
import type { AgentInboxSection } from '../../features/mobile/agentInboxModel';
import { filterCommands } from './registry';
import { searchEntries } from './searchEntries';

const t = ((key: string, values?: { agent?: string; project?: string }) =>
  [key, values?.agent ?? values?.project].filter(Boolean).join(' ')) as never;
const item = (id: string, kind: 'needs_user' | 'working', projectName: string) =>
  ({
    kind,
    title: `Agente ${id}`,
    projectName,
    projectId: `prj-${projectName}`,
    runtime: { runtime_id: `rt-${id}`, agent_id: id, provider_id: 'claude' },
  }) as never;

const handlers = () => ({
  onAgent: vi.fn(),
  onStopAgent: vi.fn(),
  onStoppedAgent: vi.fn(),
  onConversation: vi.fn(),
});
const build = (
  on: Partial<ReturnType<typeof handlers>> &
    Omit<ReturnType<typeof handlers>, 'onStopAgent'> = handlers(),
) => ({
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
    projects: [
      { id: 'a', name: 'Loja' },
      { id: 'b', name: 'API' },
    ] as never,
    ...on,
  }),
});

describe('global search', () => {
  it('lists each agent once, whoever waits first, with project and state', () => {
    const { entries } = build();
    expect(filterCommands(entries, '@').map(({ label }) => label)).toEqual([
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

  it('offers to stop an agent by name, after opening it, and only on request', async () => {
    const { entries, on } = build();
    expect(filterCommands(entries, '').some(({ stops }) => stops)).toBe(false);
    const found = filterCommands(entries, 'rota');
    // `nota` is one letter away: found as an agent, never offered to be stopped.
    expect(found.map(({ id }) => id)).toEqual([
      'agent-runtime-rt-rota',
      'agent-stop-rt-rota',
      'agent-runtime-rt-nota',
    ]);
    await found[1].run();
    expect(on.onStopAgent).toHaveBeenCalledWith(expect.objectContaining({ title: 'Agente rota' }));
    expect(on.onAgent).not.toHaveBeenCalled();
    // The name of a project finds its agents, not a way to stop each of them.
    expect(filterCommands(entries, 'entregas').some(({ stops }) => stops)).toBe(false);
  });

  it('needs a name, not only the verb that every entry shares', () => {
    const { entries } = build();
    for (const words of ['s', 'stop', 'mobile stop', 'commands', 'newconversation'])
      expect(filterCommands(entries, words).some(({ onlyWhenTyped }) => onlyWhenTyped)).toBe(false);
    expect(filterCommands(entries, 'stop rota')[0].id).toBe('agent-stop-rt-rota');
  });

  it('never offers to stop anything to a session that only watches', () => {
    const { entries } = build({ ...handlers(), onStopAgent: undefined });
    expect(filterCommands(entries, 'rota').some(({ stops }) => stops)).toBe(false);
  });

  it('starts a conversation in another project from its name', async () => {
    const { entries, on } = build();
    const start = filterCommands(entries, 'api').find(({ id }) => id === 'conversation-new-b');
    await start?.run();
    expect(on.onConversation).toHaveBeenCalledWith('b', 'new');
  });
});
