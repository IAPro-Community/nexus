// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { RuntimeSession } from '../../types';
import { PhoneTerminals } from './PhoneTerminals';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => 'controller' }));
vi.mock('./PhoneTerminalScreen', async () => {
  const ReactModule = await import('react');
  return {
    PhoneTerminalScreen: (props: { runtimeId: string; draftKey: string }) =>
      ReactModule.createElement('output', {
        'data-testid': 'screen',
        'data-runtime': props.runtimeId,
        'data-draft-key': props.draftKey,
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
});
