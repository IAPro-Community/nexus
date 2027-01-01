// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { Agent, AgentGroup, Project, RuntimeSession } from '../../types';

const nexus = vi.hoisted(() => ({
  listAgentGroups: vi.fn(),
  getProjectChangeCollisions: vi.fn(),
  startAgent: vi.fn(),
  stopAgent: vi.fn(),
  recoverAgent: vi.fn(),
  updateAgentGroup: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus }));
vi.mock('../../workspace/WorkspaceProvider', () => ({
  useWorkspace: () => ({ model: { root: null }, close: vi.fn() }),
}));
vi.mock('../../workspace/model', () => ({ listSurfaces: () => [] }));
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));
vi.mock('../../components/TaskPreparationDialog', () => ({ TaskPreparationDialog: () => null }));
vi.mock('../../nexus/ResourcePicker', () => ({ ResourcePicker: () => <p>picker</p> }));
vi.mock('./DirectorAgentPanel', () => ({ DirectorAgentPanel: () => null }));
vi.mock('./DirectorFleetPanel', () => ({ DirectorFleetPanel: () => null }));
vi.mock('./ProjectDiffDialog', () => ({ ProjectDiffDialog: () => null }));

import { AgentsSurface } from './AgentsSurface';

const project = { id: 'p1', name: 'App', canonical_path: '/w/app' } as Project;
const agent = (id: string, name: string, status: string) =>
  ({ id, name, role: 'developer', status, project_id: 'p1' }) as Agent;
const agents = [
  agent('a1', 'Tradutor', 'STOPPED'),
  agent('a2', 'Backend', 'WORKING'),
  agent('a3', 'Revisor', 'WORKING'),
];
const session = (agentId: string, extra: Partial<RuntimeSession>) =>
  ({
    runtime_id: `rt-${agentId}`,
    agent_id: agentId,
    state: 'RUNNING',
    provider_id: 'codex',
    profile_id: 'trabalho',
    workspace: '/w/wt/login',
    started_at: '2026-01-01T00:00:00Z',
    ...extra,
  }) as RuntimeSession;
const runtimes = [
  session('a2', {
    attention_kind: 'working',
    attention_source: 'SIGNALLED',
    last_task_summary: 'Login com chave',
  }),
  session('a3', {
    attention_kind: 'needs_user',
    prompt_kind: 'yn',
    attention_context: 'Aplico a migração?',
    attention_source: 'AUTHORITATIVE',
  }),
];
const group = { id: 'g1', name: 'Entrega', agent_ids: ['a2', 'a1'], task: 'Login' } as AgentGroup;

describe('AgentsSurface', () => {
  let root: Root;
  let host: HTMLDivElement;
  const refresh = vi.fn(async () => undefined);
  const onTerminal = vi.fn();

  const render = async (list = agents) => {
    await act(async () => {
      root.render(
        <AgentsSurface
          project={project}
          agents={list}
          runtimes={runtimes}
          refresh={refresh}
          onTerminal={onTerminal}
          onConfigure={vi.fn()}
          onNewAgent={vi.fn()}
        />,
      );
    });
  };
  const ids = () =>
    [...host.querySelectorAll('[data-agent-id]')].map((row) => row.getAttribute('data-agent-id'));
  const button = (text: string | RegExp) =>
    [...host.querySelectorAll('button')].find((item) => {
      const label = item.getAttribute('aria-label') || item.textContent || '';
      return typeof text === 'string' ? label.trim() === text : text.test(label);
    })!;
  const click = (element: Element) =>
    act(async () => element.dispatchEvent(new MouseEvent('click', { bubbles: true })));

  beforeEach(async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.clearAllMocks();
    await i18n.changeLanguage('pt-BR');
    nexus.listAgentGroups.mockResolvedValue([group]);
    nexus.getProjectChangeCollisions.mockResolvedValue({ worktrees: null, collisions: null });
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('lists every agent, whoever waits for a person first, with the reported facts', async () => {
    await render();
    expect(ids()).toEqual(['a3', 'a2', 'a1']);
    const asking = host.querySelector('[data-agent-id="a3"]')!.textContent;
    expect(asking).toContain('Espera você');
    expect(asking).toContain('Aplico a migração?');
    const working = host.querySelector('[data-agent-id="a2"]')!.textContent;
    expect(working).toContain('Trabalhando');
    expect(working).toContain('codex, trabalho');
    expect(host.querySelector('[data-agent-id="a1"]')!.textContent).toContain('Sem conta ainda');
  });

  it('opens the terminal of the exact agent from its name', async () => {
    await render();
    await click(button('Backend'));
    expect(onTerminal).toHaveBeenCalledWith(agents[1]);
  });

  it('filters by status and offers a way back when nothing matches', async () => {
    await render();
    await click(button('Esperam você 1'));
    expect(ids()).toEqual(['a3']);
    // The question is answered elsewhere: the chosen filter is now empty.
    await render(agents.slice(0, 2));
    expect(ids()).toEqual([]);
    await click(button('Limpar filtros'));
    expect(ids()).toEqual(['a2', 'a1']);
  });

  it('shows no filters while there is no agent to filter', async () => {
    await render([]);
    expect(host.querySelector('input')).toBeNull();
    expect(host.querySelector('select')).toBeNull();
    expect(button(/^Todos/)).toBeUndefined();
    expect(button('Atualizar')).toBeDefined();
    await render();
    expect(host.querySelector('input')).not.toBeNull();
    expect(button(/^Todos/)).toBeDefined();
  });

  it('keeps the saved order inside a group', async () => {
    await render();
    const select = host.querySelector<HTMLSelectElement>('[data-tour="agent-groups"] select')!;
    await act(async () => {
      select.value = 'g1';
      select.dispatchEvent(new Event('change', { bubbles: true }));
    });
    expect(ids()).toEqual(['a2', 'a1']);
    expect(host.querySelector('section[aria-label="Entrega"]')?.textContent).toContain('Login');
  });

  it('starts a stopped agent and asks for an account when the server needs one', async () => {
    nexus.startAgent.mockRejectedValueOnce(new Error('REQUIRED_RESOURCE_SELECTION'));
    await render();
    await click(button('Iniciar Tradutor'));
    expect(nexus.startAgent).toHaveBeenCalledWith('a1');
    expect(document.body.textContent).toContain('Escolha a conta para Tradutor');
  });

  it('says what the server refused', async () => {
    nexus.startAgent.mockRejectedValueOnce(new Error('sem provedor'));
    await render();
    await click(button('Iniciar Tradutor'));
    expect(host.querySelector('[role="alert"]')?.textContent).toContain('sem provedor');
  });

  it('stays quiet without collisions, warns with them and never hides a failed scan', async () => {
    await render();
    const card = () => host.querySelector('[data-testid="change-collisions-card"]');
    expect(card()).toBeNull();
    nexus.getProjectChangeCollisions.mockResolvedValue({
      worktrees: [],
      collisions: [{ file: 'auth.go', worktrees: ['/w/a', '/w/b'], confidence: 'same-file' }],
    });
    await click(button('Atualizar'));
    expect(card()?.textContent).toContain('1 arquivo mudou em mais de um worktree');
    expect(card()?.textContent).toContain('Candidato incerto');
    nexus.getProjectChangeCollisions.mockRejectedValue(new Error('git ausente'));
    await click(button('Atualizar'));
    expect(card()?.textContent).toContain('git ausente');
    expect(refresh).toHaveBeenCalledTimes(2);
  });
});
