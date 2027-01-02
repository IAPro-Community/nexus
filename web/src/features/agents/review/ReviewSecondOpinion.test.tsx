// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../../i18n';
import { nexus } from '../../../nexus/api';
import type { Agent } from '../../../types';
import { ReviewSecondOpinion } from './ReviewSecondOpinion';

vi.mock('../../../nexus/api', () => ({
  nexus: {
    consultAgent: vi.fn(),
    getWorkspaceChatRun: vi.fn(),
    listWorkspaceChatTurns: vi.fn(),
    cancelWorkspaceChatRun: vi.fn(),
  },
}));

const agents = [
  { id: 'a1', name: 'Autora' },
  { id: 'a2', name: 'Revisora' },
] as Agent[];
const run = { id: 'r1', session_id: 's1', status: 'RUNNING' } as Awaited<
  ReturnType<typeof nexus.consultAgent>
>;

describe('ReviewSecondOpinion', () => {
  let root: Root;
  let host: HTMLDivElement;
  const render = (list = agents) =>
    act(async () =>
      root.render(
        <ReviewSecondOpinion
          projectId="p"
          worktree=""
          authorId="a1"
          agents={list}
          question="ok?"
        />,
      ),
    );
  const button = (key: string) =>
    [...host.querySelectorAll('button')].find((item) => item.textContent?.includes(i18n.t(key)));

  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.useFakeTimers();
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.useRealTimers();
    vi.clearAllMocks();
  });

  it('asks an agent other than the author and shows its answer', async () => {
    vi.mocked(nexus.consultAgent).mockResolvedValue(run);
    vi.mocked(nexus.getWorkspaceChatRun).mockResolvedValue({ ...run, status: 'COMPLETED' });
    vi.mocked(nexus.listWorkspaceChatTurns).mockResolvedValue([
      { role: 'USER', content: 'pergunta' },
      { role: 'ASSISTANT', content: 'A soma ignora o zero.' },
    ] as Awaited<ReturnType<typeof nexus.listWorkspaceChatTurns>>);
    await render();
    expect([...host.querySelectorAll('option')].map((item) => item.value)).not.toContain('a1');
    await act(async () => button('review.secondOpinion.ask')!.click());
    expect(nexus.consultAgent).toHaveBeenCalledWith('p', {
      requester_agent_id: 'a1',
      target_agent_id: 'a2',
      question: 'ok?',
      worktree: '',
      title: i18n.t('review.secondOpinion.conversation', { name: 'Revisora' }),
    });
    await act(async () => vi.advanceTimersByTimeAsync(2000));
    expect(host.textContent).toContain('A soma ignora o zero.');
  });

  it('shows the answer of a consultation that had already finished', async () => {
    vi.mocked(nexus.consultAgent).mockResolvedValue({ ...run, status: 'COMPLETED' });
    vi.mocked(nexus.listWorkspaceChatTurns).mockResolvedValue([
      { role: 'ASSISTANT', content: 'Falta o zero.' },
    ] as Awaited<ReturnType<typeof nexus.listWorkspaceChatTurns>>);
    await render();
    await act(async () => button('review.secondOpinion.ask')!.click());
    expect(host.textContent).toContain('Falta o zero.');
  });

  it('does not suggest the agent the request is going to, when the author is unknown', async () => {
    await act(async () =>
      root.render(
        <ReviewSecondOpinion
          projectId="p"
          worktree=""
          receiverId="a1"
          agents={agents}
          question=""
        />,
      ),
    );
    expect(host.querySelector('select')?.value).toBe('a2');
  });

  it('says why there is no one to ask', async () => {
    await render(agents.slice(0, 1));
    expect(host.textContent).toContain(i18n.t('review.secondOpinion.noOther'));
    expect(button('review.secondOpinion.ask')).toBeUndefined();
  });
});
