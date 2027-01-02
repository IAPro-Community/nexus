// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { nexus } from '../../nexus/api';
import { TaskPreparationDialog } from '../../components/TaskPreparationDialog';
import { PhoneDiffAsk } from '../agents/PhoneDiffAsk';
import { ReviewAsk } from '../agents/review/ReviewAsk';
import { ClarificationPrompt } from '../work/ClarificationPrompt';
import { ChatDictation } from '../chat/ChatDictation';
import { appendDictation } from './appendDictation';

// The button itself is covered by its own tests: here only where the text goes.
vi.mock('./VoiceCaptureButton', () => ({
  VoiceCaptureButton: ({ onTranscript }: { onTranscript: (text: string) => void }) => (
    <button type="button" data-dictate onClick={() => onTranscript('falado')} />
  ),
}));
vi.mock('react-i18next', () => {
  const t = (key: string) => key;
  return { useTranslation: () => ({ t }) };
});
vi.mock('../agents/review/useLastAgentInFolder', () => ({ useLastAgentInFolder: () => '' }));

const agents = [{ id: 'a', name: 'A' }] as never;
const diff = { diff: '', files: [] } as never;

describe('dictation into text fields', () => {
  let host: HTMLDivElement;
  let root: Root;
  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    window.localStorage.clear();
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    document.body.innerHTML = '';
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });
  const dictate = async () => {
    const button = document.querySelector<HTMLButtonElement>('[data-dictate]');
    expect(button).not.toBeNull();
    await act(async () => button?.click());
  };
  const field = (selector: string) =>
    document.querySelector<HTMLInputElement | HTMLTextAreaElement>(selector)?.value;

  it('adds to what was typed', () => {
    expect(appendDictation('', 'falado')).toBe('falado');
    expect(appendDictation('escrito ', 'falado')).toBe('escrito falado');
    expect(appendDictation('linha\n', 'falado')).toBe('linha\nfalado');
  });

  it('fills the chat message after what was typed, without sending it', async () => {
    const setText = vi.fn();
    const send = vi.fn();
    const composer = { getState: () => ({ text: 'escrito' }), setText, send };
    await act(async () =>
      root.render(<ChatDictation runtime={{ thread: { composer } } as never} disabled={false} />),
    );
    await dictate();
    expect(setText).toHaveBeenCalledWith('escrito falado');
    expect(send).not.toHaveBeenCalled();
  });

  it('fills a clarification without answering it', async () => {
    const answer = vi.fn();
    await act(async () =>
      root.render(<ClarificationPrompt item={{ id: '1', question: 'q' }} onAnswer={answer} />),
    );
    await dictate();
    await dictate();
    expect(field('input')).toBe('falado falado');
    expect(answer).not.toHaveBeenCalled();
  });

  it('fills the request about a change without sending it', async () => {
    const ask = vi.spyOn(nexus, 'askAgent').mockResolvedValue(null as never);
    await act(async () =>
      root.render(
        <ReviewAsk
          diff={diff}
          agents={agents}
          selectedFile=""
          folder="/p"
          notes={[]}
          onNotes={vi.fn()}
          onSent={vi.fn()}
        />,
      ),
    );
    await dictate();
    expect(field('textarea')).toBe('falado');
    expect(ask).not.toHaveBeenCalled();
  });

  it('keeps the dictated request as a draft on the phone', async () => {
    const ask = vi.spyOn(nexus, 'askAgent').mockResolvedValue(null as never);
    await act(async () =>
      root.render(
        <PhoneDiffAsk
          diff={diff}
          scope="s"
          stillCurrent={async () => true}
          agents={agents}
          onSent={vi.fn()}
        />,
      ),
    );
    await dictate();
    expect(field('textarea')).toBe('falado');
    expect(host.textContent).toContain('mobile.review.draftNote');
    expect(ask).not.toHaveBeenCalled();
  });

  it('fills the objective of a task being prepared', async () => {
    vi.spyOn(nexus, 'getMaestroCatalog').mockResolvedValue({ library: [] } as never);
    await act(async () =>
      root.render(
        <TaskPreparationDialog
          open
          agentId="a"
          initialPrompt="escrito"
          startIfNeeded
          onClose={vi.fn()}
          onSubmit={vi.fn()}
        />,
      ),
    );
    await dictate();
    expect(field('textarea')).toBe('escrito falado');
  });
});
