// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { Agent, PromptArtifact } from '../../types';
import { ComposerDestinations } from './ComposerDestinations';

vi.mock('../../components/TaskPreparationDialog', () => ({
  TaskPreparationDialog: ({ open, startIfNeeded }: { open: boolean; startIfNeeded: boolean }) =>
    open ? <output data-testid="start-if-needed">{String(startIfNeeded)}</output> : null,
}));

const artifact = { content: 'Implement the reviewed plan' } as PromptArtifact;
const agent = (status: string) => ({ id: 'agent-1', name: 'Agent one', status }) as Agent;

let root: Root;
let host: HTMLDivElement;

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});

afterEach(() => {
  act(() => root.unmount());
  host.remove();
});

async function openPreparation(status: string): Promise<string | null> {
  await act(async () => {
    root.render(
      <ComposerDestinations
        artifact={artifact}
        agents={[agent(status)]}
        selectedAgentId="agent-1"
        onSelectAgent={() => undefined}
        busy={false}
        projectId="project-1"
        contextRefreshing={false}
        onCopy={() => undefined}
        onTransformFlow={() => undefined}
        onSendToAgent={async () => undefined}
      />,
    );
  });
  const sendButton = [...host.querySelectorAll('button')].find((button) =>
    /Enviar ao agente|Send to agent|Enviar al agente/i.test(button.textContent || ''),
  );
  if (!sendButton) throw new Error('send-to-agent action was not rendered');
  await act(async () => sendButton.click());
  return host.querySelector('[data-testid="start-if-needed"]')?.textContent || null;
}

describe('Composer agent destination', () => {
  it('starts a stopped agent when sending the reviewed prompt', async () => {
    expect(await openPreparation('STOPPED')).toBe('true');
  });

  it('reuses an active agent without starting another runtime', async () => {
    expect(await openPreparation('WORKING')).toBe('false');
  });
});
