// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { nexus, type AgentSummary, type FinishedAgent, type MissionTarget } from '../../nexus/api';
import type { RuntimeSession } from '../../types';
import { AgentSummaryBand } from './AgentSummaryBand';
import { withWaitingAgents } from './agentSummaryModel';
import { useAgentSummary } from './useAgentSummary';

const ended = (id: string, failed = false): FinishedAgent => ({
  key: `k-${id}`,
  runtime_id: id,
  project_id: 'p',
  project_name: 'Loja',
  provider_id: 'codex',
  title: `Agente ${id}`,
  failed,
  runtime_open: true,
  finished_at: new Date(Date.now() - 3_600_000).toISOString(),
});
const summaryOf = (...finished: FinishedAgent[]): AgentSummary => ({
  waiting: [],
  missions: 0,
  mission_targets: [],
  finished,
});

let host: HTMLDivElement;
let root: Root;
const render = (node: React.ReactNode) => act(async () => root.render(node));

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  localStorage.clear();
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.restoreAllMocks();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('summary band', () => {
  const props = { missions: 0, finished: [], onOpen: vi.fn(), onDismiss: vi.fn() };

  it('takes no room when there is nothing to tell', async () => {
    await render(<AgentSummaryBand {...props} />);
    expect(host.innerHTML).toBe('');
  });

  it('shows three ends, says how many more, opens and dismisses', async () => {
    const onOpen = vi.fn();
    const onDismiss = vi.fn();
    const finished = [ended('1', true), ended('2'), ended('3'), ended('4'), ended('5')];
    await render(<AgentSummaryBand {...props} {...{ finished, onOpen, onDismiss }} />);
    expect(host.querySelectorAll('li')).toHaveLength(3);
    expect(host.querySelector('li')?.textContent).toContain('Parou com erro');
    expect(host.textContent).toContain('E mais 2');
    host.querySelector<HTMLButtonElement>('li button')?.click();
    expect(onOpen).toHaveBeenCalledWith(finished[0]);
    host.querySelector<HTMLButtonElement>('[aria-label="Dispensar"]')?.click();
    expect(onDismiss).toHaveBeenCalledTimes(1);
    expect(onDismiss).toHaveBeenCalledWith(finished.slice(0, 3));
  });

  it('opens the project that owns the mission', async () => {
    const onOpenMissions = vi.fn();
    const target: MissionTarget = { mission_id: 'mission-b', project_id: 'project-b' };
    await render(
      <AgentSummaryBand
        {...props}
        missions={2}
        missionTargets={[target]}
        onOpenMissions={onOpenMissions}
      />,
    );
    host.querySelector<HTMLButtonElement>('[data-kind="waiting"]')?.click();
    expect(onOpenMissions).toHaveBeenCalledWith(target);
  });

  it('says how much of the account is left, and when it is out', async () => {
    const account = { provider: 'claude', profile: 'ia7' };
    await render(<AgentSummaryBand {...props} account={{ ...account, remaining_percent: 12.4 }} />);
    expect(host.textContent).toMatch(/ia7.*Resta 12\s?% do limite\./);
    await render(<AgentSummaryBand {...props} account={account} />);
    expect(host.textContent).toContain('Chegou ao limite.');
  });
});

describe('what this phone already saw', () => {
  let current: ReturnType<typeof useAgentSummary>;
  const Probe = ({ open = '' }: { open?: string }) => {
    current = useAgentSummary(true, open);
    return null;
  };
  const left = () => current.finished.map((item) => item.runtime_id);

  it('forgets an end once its terminal is opened, and remembers that later', async () => {
    vi.spyOn(nexus, 'agentSummary').mockResolvedValue(summaryOf(ended('1'), ended('2')));
    await render(<Probe />);
    expect(left()).toEqual(['1', '2']);
    await render(<Probe open="1" />);
    expect(left()).toEqual(['2']);
    await act(async () => current.markSeen(current.finished));
    expect(left()).toEqual([]);
    await act(async () => root.unmount());
    root = createRoot(host);
    await render(<Probe />);
    expect(left()).toEqual([]);
  });

  it('keeps what it knew when the computer does not answer', async () => {
    const load = vi.spyOn(nexus, 'agentSummary').mockResolvedValue(summaryOf(ended('1')));
    await render(<Probe />);
    load.mockRejectedValue(new Error('offline'));
    await act(async () => void document.dispatchEvent(new Event('visibilitychange')));
    expect(load).toHaveBeenCalledTimes(2);
    expect(left()).toEqual(['1']);
  });

  it('does not let an older summary request overwrite a newer response', async () => {
    const pending: Array<(summary: AgentSummary) => void> = [];
    vi.spyOn(nexus, 'agentSummary').mockImplementation(
      () => new Promise((resolve) => pending.push(resolve)),
    );
    await render(<Probe />);
    expect(pending).toHaveLength(1);
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });
    expect(pending).toHaveLength(2);
    await act(async () => {
      pending[1](summaryOf(ended('newer')));
    });
    await act(async () => {
      pending[0](summaryOf(ended('older')));
    });
    expect(left()).toEqual(['newer']);
  });

  it('uses a delayed response while the newest request is still pending', async () => {
    const pending: Array<(summary: AgentSummary) => void> = [];
    vi.spyOn(nexus, 'agentSummary').mockImplementation(
      () => new Promise((resolve) => pending.push(resolve)),
    );
    await render(<Probe />);
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });
    expect(pending).toHaveLength(2);
    await act(async () => pending[0](summaryOf(ended('available'))));
    expect(left()).toEqual(['available']);
    await act(async () => pending[1](summaryOf(ended('newest'))));
    expect(left()).toEqual(['newest']);
  });

  it('marks a failed latest refresh unavailable while keeping known data', async () => {
    const load = vi.spyOn(nexus, 'agentSummary').mockResolvedValue(summaryOf());
    await render(<Probe />);
    expect(current.summaryStatus).toBe('ready');
    load.mockRejectedValue(new Error('offline'));
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });
    expect(current.summaryStatus).toBe('unavailable');
    expect(current.summary).not.toBeNull();
  });

  it('reports an unavailable summary instead of saying nobody waits', async () => {
    vi.spyOn(nexus, 'agentSummary').mockRejectedValue(new Error('offline'));
    await render(<Probe />);
    expect(current.summaryStatus).toBe('unavailable');
    expect(current.summary).toBeNull();
  });

  it('keeps the unavailable state while a retry is pending', async () => {
    const load = vi
      .spyOn(nexus, 'agentSummary')
      .mockRejectedValueOnce(new Error('offline'))
      .mockImplementation(() => new Promise(() => undefined));
    await render(<Probe />);
    expect(current.summaryStatus).toBe('unavailable');

    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });
    expect(load).toHaveBeenCalledTimes(2);
    expect(current.summaryStatus).toBe('unavailable');
  });

  it('marks a request unavailable when its network promise never settles', async () => {
    vi.useFakeTimers();
    let requestSignal: AbortSignal | undefined;
    const load = vi.spyOn(nexus, 'agentSummary').mockImplementation((signal) => {
      requestSignal = signal;
      // Simulate an intermediary that ignores AbortSignal and never settles.
      return new Promise(() => undefined);
    });
    await render(<Probe />);
    expect(current.summaryStatus).toBe('loading');
    Object.defineProperty(document, 'hidden', { configurable: true, value: true });
    try {
      await act(async () => {
        await vi.advanceTimersByTimeAsync(15_000);
      });
      expect(load).toHaveBeenCalledTimes(1);
      expect(requestSignal?.aborted).toBe(true);
      expect(current.summaryStatus).toBe('unavailable');
    } finally {
      delete (document as unknown as { hidden?: boolean }).hidden;
    }
  });

  it('does not let an older failed request overwrite a newer success', async () => {
    const pending: Array<{
      resolve: (summary: AgentSummary) => void;
      reject: (error: Error) => void;
    }> = [];
    vi.spyOn(nexus, 'agentSummary').mockImplementation(
      () => new Promise((resolve, reject) => pending.push({ resolve, reject })),
    );
    await render(<Probe />);
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });
    expect(pending).toHaveLength(2);

    await act(async () => pending[1].resolve(summaryOf(ended('newest-success'))));
    expect(current.summaryStatus).toBe('ready');
    await act(async () => pending[0].reject(new Error('older request failed')));
    expect(current.summaryStatus).toBe('ready');
    expect(left()).toEqual(['newest-success']);
  });

  it('marks a completion seen when it arrives after leaving its terminal', async () => {
    let resolve: ((summary: AgentSummary) => void) | undefined;
    vi.spyOn(nexus, 'agentSummary').mockImplementation(
      () => new Promise((done) => (resolve = done)),
    );
    await render(<Probe open="terminal-left" />);
    expect(current.finished).toEqual([]);
    await render(<Probe />);
    await act(async () => {
      resolve?.(summaryOf(ended('terminal-left')));
    });
    expect(left()).toEqual([]);
  });
});

describe('agents the list does not know', () => {
  it('adds one that waits, once', () => {
    const listed = { runtime_id: 'a' } as RuntimeSession;
    const typed = { runtime_id: 'b' } as RuntimeSession;
    const summary = { ...summaryOf(), waiting: [listed, typed] };
    expect(withWaitingAgents([listed], summary)).toEqual([listed, typed]);
    const same = [listed];
    expect(withWaitingAgents(same, null)).toBe(same);
  });
});
