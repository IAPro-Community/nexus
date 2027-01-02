// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import * as apiModule from '../../api';
import { TooltipProvider } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { Agent, MissionRun, Project, RuntimeSession } from '../../types';
import { ProjectOverviewSurface } from './ProjectOverviewSurface';

vi.mock('../agents/ProjectDiffDialog', () => ({ ProjectDiffDialog: () => null }));
vi.mock('../../nexus/ResourcePicker', () => ({
  ResourcePicker: ({ agentId }: { agentId?: string }) => <p>picker:{agentId}</p>,
}));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => 'controller' }));

const project = { id: 'p', name: 'Portal', canonical_path: '/w/p' } as Project;
const agent = (id: string, status: string) =>
  ({ id, name: `Agente ${id}`, project_id: 'p', role: 'Dev', status }) as Agent;
const runtime = (id: string, extra: Partial<RuntimeSession> = {}) =>
  ({
    runtime_id: id,
    project_id: 'p',
    title: `Sessão ${id}`,
    workspace: `/w/${id}`,
    provider_id: 'codex',
    state: 'RUNNING',
    started_at: '2026-12-25T10:00:00Z',
    ...extra,
  }) as RuntimeSession;
const question = (id: string, extra: Partial<RuntimeSession> = {}) =>
  runtime(id, {
    attention_kind: 'needs_user',
    attention_reason: 'QUESTION',
    attention_source: 'INFERRED',
    attention_context: 'Posso aplicar a migração?',
    attention_fingerprint: `f-${id}`,
    attention_revision: 2,
    attention_generation: '7',
    prompt_kind: 'yn',
    ...extra,
  });

let root: Root;
const onOpenAgent = vi.fn();
const onAttachRuntime = vi.fn();
const refreshAgents = vi.fn(async () => undefined);

const render = async (props: Partial<React.ComponentProps<typeof ProjectOverviewSurface>> = {}) => {
  const host = document.createElement('div');
  document.body.append(host);
  root = createRoot(host);
  await act(async () => {
    root.render(
      <TooltipProvider>
        <ProjectOverviewSurface
          project={project}
          agents={[]}
          onOpenAgent={onOpenAgent}
          onAttachRuntime={onAttachRuntime}
          onNewAISession={vi.fn()}
          onProjectShell={vi.fn()}
          refreshAgents={refreshAgents}
          {...props}
        />
      </TooltipProvider>,
    );
  });
};
const card = (id: string) => document.querySelector(`section[aria-labelledby="${id}"]`);
const press = (scope: Element | null, name: string) =>
  act(async () => {
    const found = [...(scope?.querySelectorAll('button') ?? [])].find((item) =>
      (item.getAttribute('aria-label') || item.textContent || '').trim().startsWith(name),
    );
    expect(found, name).toBeDefined();
    found!.click();
  });

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.spyOn(nexus, 'getProjectGitDiff').mockResolvedValue({
    files: [{ path: 'a.ts', status: 'modified', additions: 12, deletions: 3 }],
  } as never);
});
afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.restoreAllMocks();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});

describe('home page', () => {
  it('puts the question first and sends the answer guarded by its revision', async () => {
    const respond = vi.spyOn(apiModule.api, 'respondAttention').mockResolvedValue({} as never);
    await render({ runtimes: [question('q'), runtime('busy')] });
    const decisions = card('overview-resume-title');
    expect(decisions?.querySelector('h1')?.textContent).toBe('1 decisão espera por você');
    expect(decisions?.textContent).toContain('Posso aplicar a migração?');
    expect(card('overview-runtimes-title')?.textContent).toContain('Sessão busy');
    expect(card('overview-runtimes-title')?.textContent).not.toContain('Sessão q');
    await press(decisions, 'Sim');
    expect(respond).toHaveBeenCalledWith(
      'q',
      { input: 'y' },
      expect.objectContaining({ attention_revision: 2, attention_fingerprint: 'f-q' }),
    );
  });

  it('keeps a main heading on desktop even with no pending decision', async () => {
    await render();
    expect(card('overview-resume-title')?.querySelector('h1')?.textContent).toBe(
      'Nenhuma decisão pendente',
    );
  });

  it('moves an answered question to the work in progress', async () => {
    await render({ runtimes: [question('q', { attention_submitted_revision: 2 })] });
    expect(card('overview-resume-title')?.textContent).toContain('Nenhuma decisão pendente');
    expect(card('overview-runtimes-title')?.textContent).toContain('Resposta enviada');
  });

  it('lists a Flow run that needs a person and opens that run', async () => {
    const onOpenRun = vi.fn();
    const run = {
      id: 'run-1',
      project_id: 'p',
      needs_human: { summary: 'Plano de login', question: 'Aprovar?', resolved: false },
    } as MissionRun;
    await render({ flowRuns: [run], onOpenRun });
    expect(card('overview-resume-title')?.textContent).toContain('Plano de login');
    await press(card('overview-resume-title'), 'Abrir no Flow');
    expect(onOpenRun).toHaveBeenCalledWith(run);
  });

  it('explains in the language of the interface why a Flow run stopped', async () => {
    const run = {
      id: 'run-1',
      project_id: 'p',
      needs_human: {
        reason_code: 'PAUSED_DURING_STEP',
        summary: 'The run was paused while this step was working.',
        question: 'Redo the interrupted step?',
        resolved: false,
      },
    } as MissionRun;
    await render({ flowRuns: [run], onOpenRun: vi.fn() });
    const text = card('overview-resume-title')?.textContent ?? '';
    expect(text).toContain('Você pausou enquanto o agente trabalhava');
    expect(text).not.toMatch(/paused|Redo/);
  });

  it('does not claim that a running process is working', async () => {
    await render({ runtimes: [runtime('r')] });
    expect(card('overview-runtimes-title')?.textContent).toContain('Ativo');
    expect(card('overview-runtimes-title')?.textContent).not.toContain('Trabalhando');
  });

  it('recovers a stopped agent and opens the new runtime', async () => {
    const recover = vi
      .spyOn(nexus, 'recoverAgent')
      .mockResolvedValue({ runtime: runtime('new') } as never);
    const target = agent('x', 'RECOVERABLE');
    await render({ agents: [target] });
    await press(card('overview-idle-title'), 'Recuperar');
    expect(recover).toHaveBeenCalledWith('x');
    expect(refreshAgents).toHaveBeenCalled();
    expect(onOpenAgent).toHaveBeenCalledWith(target, 'new');
  });

  it('asks for an account when the server requires one, without showing an error', async () => {
    vi.spyOn(nexus, 'startAgent').mockRejectedValue(new Error('REQUIRED_RESOURCE_SELECTION'));
    await render({ agents: [agent('x', 'STOPPED')] });
    await press(card('overview-idle-title'), 'Iniciar');
    expect(document.body.textContent).toContain('Escolha a conta para Agente x');
    expect(document.body.textContent).toContain('picker:x');
    expect(onOpenAgent).not.toHaveBeenCalled();
  });

  it('shows why a session could not be stopped', async () => {
    vi.spyOn(apiModule.api, 'stopRuntime').mockRejectedValue(new Error('host fora do ar'));
    await render({ runtimes: [runtime('r')] });
    await press(card('overview-runtimes-title'), 'Parar');
    expect(document.body.textContent).toContain('host fora do ar');
  });

  it('sums the changes to review and never calls a failed reading clean', async () => {
    await render();
    expect(card('overview-review-title')?.textContent).toContain('+12');
    expect(card('overview-review-title')?.textContent).toContain('−3');
    await act(async () => root.unmount());
    document.body.replaceChildren();
    vi.spyOn(nexus, 'getProjectGitDiff').mockRejectedValue(new Error('x'));
    await render();
    expect(card('overview-review-title')?.textContent).toContain('Não foi possível ler');
    expect(card('overview-review-title')?.textContent).not.toContain('Nenhuma mudança');
  });
});
