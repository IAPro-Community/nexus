// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { Agent, RuntimeSession } from '../../types';

const api = vi.hoisted(() => ({
  getAgent: vi.fn(),
  startAgent: vi.fn(),
  getTelemetryStats: vi.fn(),
  getTelemetryHistory: vi.fn(),
}));
const toast = vi.hoisted(() => ({ info: vi.fn(), success: vi.fn(), error: vi.fn() }));
vi.mock('../../nexus/api', () => ({ nexus: api }));
vi.mock('sonner', () => ({ toast }));
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));

import { SessionsSurface } from './SessionsSurface';

const agent = { id: 'a1', name: 'Backend', current_revision_id: 'r1' } as Agent;
const detail = {
  agent,
  generations: [
    {
      id: 'g1',
      runtime_id: 'rt1',
      provider: 'codex',
      profile: 'work',
      provider_session: 'conv-1',
      started_at: '2026-01-01T10:00:00Z',
      stopped_at: '2026-01-01T10:30:00Z',
    },
  ],
  revisions: [{ id: 'r1', config: '{"provider":"codex","profile":"work"}' }],
};
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const onTerminal = vi.fn();
const refresh = vi.fn(() => Promise.resolve());
const mount = (runtimes: RuntimeSession[] = [], agents = [agent], runtimesLoaded = true) =>
  act(async () =>
    root.render(
      <SessionsSurface
        projectId="p1"
        agents={agents}
        runtimes={runtimes}
        runtimesLoaded={runtimesLoaded}
        providers={[]}
        profiles={[]}
        refresh={refresh}
        onTerminal={onTerminal}
        onRuntimeTerminal={vi.fn()}
      />,
    ),
  );
const button = (name: string) =>
  [...container.querySelectorAll('button')].find(
    (item) => item.getAttribute('aria-label') === name || item.textContent?.trim() === name,
  )!;
const click = (name: string) => act(async () => button(name).click());

beforeEach(() => {
  vi.clearAllMocks();
  api.getAgent.mockResolvedValue(detail);
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

describe('SessionsSurface', () => {
  it('resumes the last conversation and opens its terminal', async () => {
    api.startAgent.mockResolvedValue({ runtime: { provider_session_id: 'conv-1' } });
    await mount();
    expect(container.textContent).toContain('durou 30 min');
    await click('Retomar a última conversa de Backend');
    expect(api.startAgent).toHaveBeenCalledWith('a1');
    expect(onTerminal).toHaveBeenCalledWith(agent);
    expect(toast.info).not.toHaveBeenCalled();
  });

  it('says so when the provider opened another conversation', async () => {
    api.startAgent.mockResolvedValue({ runtime: { provider_session_id: '' } });
    await mount();
    await click('Retomar a última conversa de Backend');
    expect(toast.info).toHaveBeenCalledWith(expect.stringContaining('não pôde ser retomada'));
  });

  it('keeps the person on the list when the start fails', async () => {
    api.startAgent.mockRejectedValue(new Error('sem espaço'));
    await mount();
    await click('Retomar a última conversa de Backend');
    expect(container.textContent).toContain('sem espaço');
    expect(onTerminal).not.toHaveBeenCalled();
  });

  it('opens a running session without starting anything', async () => {
    await mount([{ runtime_id: 'rt1', agent_id: 'a1', state: 'RUNNING' } as RuntimeSession]);
    await click('Abrir o terminal de Backend');
    expect(onTerminal).toHaveBeenCalledWith(agent);
    expect(api.startAgent).not.toHaveBeenCalled();
  });

  it('does not read again on every poll, only when a session changes', async () => {
    await mount();
    await mount([], [{ ...agent }]);
    expect(api.getAgent).toHaveBeenCalledTimes(1);
    await mount([{ runtime_id: 'rt2', agent_id: 'a1', state: 'RUNNING' } as RuntimeSession]);
    expect(api.getAgent).toHaveBeenCalledTimes(2);
    // The end is written after the process dies: the new status brings it.
    await mount(
      [{ runtime_id: 'rt2', agent_id: 'a1', state: 'RUNNING' } as RuntimeSession],
      [{ ...agent, status: 'STOPPED' }],
    );
    expect(api.getAgent).toHaveBeenCalledTimes(3);
  });

  it('reads once more after a change, when the server has written the end', async () => {
    vi.useFakeTimers();
    try {
      await mount([{ runtime_id: 'rt1', agent_id: 'a1', state: 'RUNNING' } as RuntimeSession]);
      await mount([{ runtime_id: 'rt1', agent_id: 'a1', state: 'STOPPED' } as RuntimeSession]);
      expect(api.getAgent).toHaveBeenCalledTimes(2);
      await act(async () => vi.advanceTimersByTime(10_000));
      expect(api.getAgent).toHaveBeenCalledTimes(3);
    } finally {
      vi.useRealTimers();
    }
  });

  it('does not call an unread project empty', async () => {
    api.getAgent.mockRejectedValue(new Error('offline'));
    await mount();
    expect(container.textContent).toContain('As sessões de 1 agente não foram lidas');
    expect(container.textContent).not.toContain('Nenhuma sessão neste projeto');
  });

  it('reads the log on demand and admits a failed read', async () => {
    api.getTelemetryStats.mockResolvedValue(null);
    api.getTelemetryHistory.mockRejectedValue(new Error('offline'));
    await mount();
    expect(api.getTelemetryHistory).not.toHaveBeenCalled();
    await click('Mostrar registro');
    expect(container.textContent).toContain('Parte do registro não pôde ser lida');
    expect(container.textContent).not.toContain('Nada registrado');
  });

  it('does not call a session ended before the running ones are known', async () => {
    await mount([], [agent], false);
    expect(container.querySelector('[data-tour="sessions-list"]')).toBeNull();
    expect(container.textContent).toContain('Lendo as sessões');
    expect(button('Retomar a última conversa de Backend')).toBeUndefined();
  });
});
