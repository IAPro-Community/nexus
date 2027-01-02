// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { Agent } from '../../types';
import { DirectorAgentPanel } from './DirectorAgentPanel';

const nexus = vi.hoisted(() => ({
  getDirectorAgent: vi.fn((): Promise<unknown> => new Promise(() => undefined)),
  getAgentObservation: vi.fn((): Promise<unknown> => new Promise(() => undefined)),
  cancelDirectorAgent: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus }));

const agent = { id: 'a1', name: 'Backend', project_id: 'p1' } as Agent;

describe('DirectorAgentPanel window', () => {
  let root: Root;
  let host: HTMLDivElement;
  const button = (label: string) =>
    [...host.querySelectorAll('button')].find((item) => item.textContent?.trim() === label);

  beforeEach(async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    await i18n.changeLanguage('pt-BR');
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('can be kept open in a window beside the work', async () => {
    const onDetach = vi.fn();
    await act(async () => {
      root.render(<DirectorAgentPanel agent={agent} onTerminal={vi.fn()} onDetach={onDetach} />);
    });
    await act(async () => button('Manter em janela')!.click());
    expect(onDetach).toHaveBeenCalledTimes(1);
    // Without a place to write a task, the window does not offer to prepare one.
    expect(button('Preparar tarefa')).toBeUndefined();
  });

  it('shows what is not known in words, never as a missing value or a code', async () => {
    // An agent that never ran has no generation: the server omits provider and profile.
    nexus.getDirectorAgent.mockResolvedValueOnce({
      agent_status: 'STOPPED',
      process_state: 'UNKNOWN',
      process_evidence: 'NO_LIVE_RUNTIME_OBSERVED',
      quota: { status: 'UNKNOWN', source: 'UNKNOWN' },
      actions: [],
    });
    nexus.getAgentObservation.mockResolvedValueOnce(null);
    await act(async () => {
      root.render(<DirectorAgentPanel agent={agent} onTerminal={vi.fn()} />);
    });
    const values = [...host.querySelectorAll('dd')].map((item) => item.textContent);
    expect(values.join('|')).not.toMatch(/undefined|STOPPED|UNKNOWN/);
    expect(values).toContain('Parado');
  });
});
