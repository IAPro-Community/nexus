// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { RuntimeSession } from '../../types';
import type { PhoneTerminalSession } from './PhoneTerminalSwitcher';
import type { PhoneTerminalFallback } from './phoneTerminalRoute';
import { PhoneTerminals } from './PhoneTerminals';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => 'controller' }));
const recover = vi.hoisted(() => vi.fn());
vi.mock('../../nexus/agentRecover', () => ({ recoverOrStartAgent: recover }));
vi.mock('./PhoneTerminalScreen', async () => {
  const ReactModule = await import('react');
  return {
    PhoneTerminalScreen: (props: {
      runtimeId: string;
      draftKey: string;
      provider?: string;
      projectId: string;
      sessions: PhoneTerminalSession[];
      onRestart?: () => void;
    }) =>
      ReactModule.createElement('output', {
        onClick: props.onRestart,
        'data-testid': 'screen',
        'data-runtime': props.runtimeId,
        'data-draft-key': props.draftKey,
        'data-provider': props.provider,
        'data-project': props.projectId,
        'data-sessions': JSON.stringify(props.sessions),
      }),
  };
});

const runtime = (runtimeId: string, agentId?: string): RuntimeSession =>
  ({
    runtime_id: runtimeId,
    agent_id: agentId,
    workspace: '/tmp/project',
    pid: 1,
    host_pid: 1,
    state: 'RUNNING',
    control_level: 'interactive',
    control_endpoint: '',
    started_at: new Date(0).toISOString(),
    project_id: 'project',
  }) as RuntimeSession;

describe('phone terminal draft ownership', () => {
  let host: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('keeps an agent key through runtime metadata loss and never carries it to another run', () => {
    const show = (current: RuntimeSession) =>
      act(() =>
        root.render(
          <PhoneTerminals
            target={{ kind: 'runtime', runtimeId: current.runtime_id }}
            projectId="project"
            sections={[]}
            runtimes={[current]}
            onBack={() => undefined}
            onOpen={() => undefined}
            onOpenAgent={() => undefined}
            onStopped={() => undefined}
          />,
        ),
      );
    const current = () => host.querySelector('[data-testid="screen"]');

    show(runtime('run-1', 'agent-1'));
    expect(current()?.getAttribute('data-draft-key')).toBe('agent-1');
    show(runtime('run-1'));
    expect(current()?.getAttribute('data-draft-key')).toBe('agent-1');
    show(runtime('run-2'));
    expect(current()?.getAttribute('data-draft-key')).toBe('run-2');
    show(runtime('run-2', 'agent-2'));
    expect(current()?.getAttribute('data-draft-key')).toBe('agent-2');
  });

  it('keeps finished runtime metadata when the active runtime list has dropped it', () => {
    const fallback: PhoneTerminalFallback = {
      runtimeId: 'terminal-typed',
      providerId: 'claude',
      projectId: 'project-original',
      projectName: 'Project Original',
      title: 'Agente digitado',
    };
    act(() =>
      root.render(
        <PhoneTerminals
          target={{ kind: 'runtime', runtimeId: fallback.runtimeId }}
          projectId="project-current"
          sections={[]}
          runtimes={[]}
          fallbackSession={fallback}
          onBack={() => undefined}
          onOpen={() => undefined}
          onOpenAgent={() => undefined}
          onStopped={() => undefined}
        />,
      ),
    );
    const screen = host.querySelector('[data-testid="screen"]');
    expect(screen?.getAttribute('data-provider')).toBe('claude');
    expect(screen?.getAttribute('data-project')).toBe('project-original');
    const sessions = JSON.parse(
      screen?.getAttribute('data-sessions') ?? '[]',
    ) as PhoneTerminalSession[];
    expect(sessions).toEqual([
      {
        runtimeId: 'terminal-typed',
        projectId: 'project-original',
        title: 'Agente digitado',
        projectName: 'Project Original',
        state: '',
        needsYou: false,
      },
    ]);
  });

  it('resumes the agent and opens its new terminal, or shows the agent when it cannot', async () => {
    const onOpen = vi.fn();
    const onOpenAgent = vi.fn();
    act(() =>
      root.render(
        <PhoneTerminals
          target={{ kind: 'runtime', runtimeId: 'run-1' }}
          projectId="project"
          sections={[]}
          runtimes={[runtime('run-1', 'agent-1')]}
          onBack={() => undefined}
          onOpen={onOpen}
          onOpenAgent={onOpenAgent}
          onStopped={() => undefined}
        />,
      ),
    );
    const resume = () =>
      act(async () => host.querySelector<HTMLOutputElement>('[data-testid="screen"]')?.click());

    recover.mockResolvedValueOnce({ runtime: { runtime_id: 'run-9' } });
    await resume();
    expect(recover).toHaveBeenCalledWith('agent-1');
    expect(onOpen).toHaveBeenCalledWith('run-9', 'project', true);
    expect(onOpenAgent).not.toHaveBeenCalled();

    recover.mockRejectedValueOnce(new Error('choose an account'));
    await resume();
    expect(onOpenAgent).toHaveBeenCalledWith('agent-1', 'project');
  });

  it('starts only one run when resume is tapped twice', async () => {
    recover.mockReset().mockImplementation(() => new Promise(() => undefined));
    act(() =>
      root.render(
        <PhoneTerminals
          target={{ kind: 'runtime', runtimeId: 'run-1' }}
          projectId="project"
          sections={[]}
          runtimes={[runtime('run-1', 'agent-1')]}
          onBack={() => undefined}
          onOpen={() => undefined}
          onOpenAgent={() => undefined}
          onStopped={() => undefined}
        />,
      ),
    );
    const screen = () => host.querySelector<HTMLOutputElement>('[data-testid="screen"]');
    await act(async () => screen()?.click());
    await act(async () => screen()?.click());
    expect(recover).toHaveBeenCalledTimes(1);
  });

  it('stays where the person went while the agent was resuming', async () => {
    let done!: (value: unknown) => void;
    recover.mockReset().mockImplementation(() => new Promise((resolve) => (done = resolve)));
    const onOpen = vi.fn();
    const onOpenAgent = vi.fn();
    const screenFor = (runtimeId: string) => (
      <PhoneTerminals
        target={runtimeId ? { kind: 'runtime', runtimeId } : { kind: 'empty' }}
        projectId="project"
        sections={[]}
        runtimes={[runtime('run-1', 'agent-1')]}
        onBack={() => undefined}
        onOpen={onOpen}
        onOpenAgent={onOpenAgent}
        onStopped={() => undefined}
      />
    );
    act(() => root.render(screenFor('run-1')));
    await act(async () => host.querySelector<HTMLOutputElement>('[data-testid="screen"]')?.click());
    // Back to the list before the computer answers.
    act(() => root.render(screenFor('')));
    await act(async () => done({ runtime: { runtime_id: 'run-9' } }));
    expect(onOpen).not.toHaveBeenCalled();
    expect(onOpenAgent).not.toHaveBeenCalled();
  });
});
