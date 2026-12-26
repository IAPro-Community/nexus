// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { nexus, type AgentSummary, type FinishedAgent } from '../../nexus/api';
import type { RuntimeSession } from '../../types';
import { AgentSummaryBand } from './AgentSummaryBand';
import { withWaitingAgents } from './agentSummaryModel';
import { useAgentSummary } from './useAgentSummary';

const ended = (id: string, failed = false): FinishedAgent => ({
  key: `k-${id}`,
  runtime_id: id,
  project_id: 'p',
  project_name: 'Loja',
  title: `Agente ${id}`,
  failed,
  finished_at: new Date(Date.now() - 3_600_000).toISOString(),
});
const summaryOf = (...finished: FinishedAgent[]): AgentSummary => ({
  waiting: [],
  missions: 0,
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
