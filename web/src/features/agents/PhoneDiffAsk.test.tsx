// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { NexusRequestError } from '../../api';
import { nexus } from '../../nexus/api';
import type { Agent, GitDiffResult } from '../../types';
import {
  DRAFT_TTL_MS,
  clearDiffAskDraftIfMatches,
  diffAskDraftKey,
  loadDiffAskDrafts,
  sweepExpiredDiffAskDrafts,
} from './diffAskDrafts';
import { PhoneDiffAsk } from './PhoneDiffAsk';

vi.mock('../../nexus/api', () => ({ nexus: { askAgent: vi.fn() } }));
vi.mock('./diffCommentPrompt', () => ({ buildDiffCommentPrompt: () => 'prompt' }));

const agents = [
  { id: 'a1', name: 'One' },
  { id: 'a2', name: 'Two' },
] as Agent[];

describe('asking for a change from the phone', () => {
  let host: HTMLDivElement;
  let root: Root;
  const onSent = vi.fn();
  const stillCurrent = vi.fn(async () => true);

  const mount = (agentId = 'a1', file = 'tax.ts') => {
    root = createRoot(host);
    act(() =>
      root.render(
        <PhoneDiffAsk
          diff={{} as GitDiffResult}
          scope="p:"
          stillCurrent={stillCurrent}
          file={file}
          agents={agents}
          agentId={agentId}
          onSent={onSent}
        />,
      ),
    );
  };
  const remount = (agentId?: string, file?: string) => {
    act(() => root.unmount());
    mount(agentId, file);
  };
  const field = () => host.querySelector('textarea') as HTMLTextAreaElement;
  const type = (value: string) =>
    act(() => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
        field(),
        value,
      );
      field().dispatchEvent(new Event('input', { bubbles: true }));
    });
  const send = () =>
    act(async () => {
      host.querySelectorAll<HTMLButtonElement>('[data-tone="brand"]')[0].click();
    });
  const sentId = (call: number) => vi.mocked(nexus.askAgent).mock.calls[call][5];

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    vi.clearAllMocks();
    localStorage.clear();
    host = document.body.appendChild(document.createElement('div'));
    mount();
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('survives closing and never mixes agents or files', () => {
    type('read it from config');
    remount();
    expect(field().value).toBe('read it from config');
    remount('a2');
    expect(field().value).toBe('');
    remount('a1', 'other.ts');
    expect(field().value).toBe('');
  });

  it('repeats a lost request with the same ID and clears it once accepted', async () => {
    vi.mocked(nexus.askAgent)
      .mockRejectedValueOnce(new TypeError('Failed to fetch'))
      .mockResolvedValueOnce({} as never);
    type('change it');
    await send();
    expect(field().value).toBe('change it');
    expect(onSent).not.toHaveBeenCalled();
    remount();
    await send();
    expect(sentId(1)).toBe(sentId(0));
    expect(sentId(0)).toMatch(/^[0-9a-f]{32}$/);
    expect(onSent).toHaveBeenCalledOnce();
    expect(loadDiffAskDrafts()).toEqual({});
  });

  it('does not navigate or update component state after review closes during send', async () => {
    let resolveAsk!: (value: unknown) => void;
    const pending = new Promise((resolve) => {
      resolveAsk = resolve;
    });
    vi.mocked(nexus.askAgent).mockReturnValue(pending as never);
    type('please update this file');
    act(() => host.querySelectorAll<HTMLButtonElement>('[data-tone="brand"]')[0].click());
    await act(async () => Promise.resolve());
    expect(nexus.askAgent).toHaveBeenCalledOnce();

    act(() => root.unmount());
    await act(async () => {
      resolveAsk({});
      await pending;
    });

    expect(onSent).not.toHaveBeenCalled();
    expect(loadDiffAskDrafts()).toEqual({});
  });

  it('gives an edited text a new ID', async () => {
    vi.mocked(nexus.askAgent).mockRejectedValue(
      new NexusRequestError(409, { code: 'DELIVERY_UNKNOWN' }, 'unknown'),
    );
    type('first');
    await send();
    type('second');
    await send();
    expect(sentId(1)).not.toBe(sentId(0));
    expect(field().value).toBe('second');
  });

  it('keeps the draft and gives safe retry guidance for a temporary server failure', async () => {
    vi.mocked(nexus.askAgent).mockRejectedValue(
      new NexusRequestError(502, { error: 'Bad Gateway' }, 'Bad Gateway'),
    );
    type('fix the total');
    await send();
    expect(host.textContent).toContain('O computador não respondeu');
    expect(field().value).toBe('fix the total');
  });

  it('explains a definite request refusal instead of reporting a missing response', async () => {
    vi.mocked(nexus.askAgent).mockRejectedValue(
      new NexusRequestError(403, { error: 'role cannot ask' }, 'role cannot ask'),
    );
    type('please update this file');
    await send();
    expect(host.textContent).toContain('O pedido foi recusado');
    expect(host.textContent).not.toContain('O computador não respondeu');
    expect(field().value).toBe('please update this file');
  });

  it('warns before sending about a diff that changed', async () => {
    vi.mocked(nexus.askAgent).mockResolvedValue({} as never);
    stillCurrent.mockResolvedValueOnce(false);
    type('change it');
    await send();
    expect(nexus.askAgent).not.toHaveBeenCalled();
    expect(host.textContent).toContain('diff');
    expect(field().value).toBe('change it');
    await send();
    expect(nexus.askAgent).toHaveBeenCalledOnce();
  });

  it('erases only the visible draft and drops expired ones', () => {
    type('quoted code');
    const key = diffAskDraftKey('p:', 'a1', 'tax.ts');
    expect(loadDiffAskDrafts(Date.now() + DRAFT_TTL_MS)).toEqual({});
    expect(localStorage.getItem(key)).toBeNull();
    type('quoted code again');
    const otherKey = diffAskDraftKey('p:', 'a2', 'other.ts');
    localStorage.setItem(
      otherKey,
      JSON.stringify({ comment: 'keep me', requestId: 'b'.repeat(32), savedAt: Date.now() }),
    );
    act(() => [...host.querySelectorAll('button')].at(-1)?.click());
    expect(localStorage.getItem(key)).toBeNull();
    expect(localStorage.getItem(otherKey)).not.toBeNull();
    expect(field().value).toBe('');
  });

  it('removes malformed and future-dated drafts instead of loading them', () => {
    const key = diffAskDraftKey('p:', 'a1', 'tax.ts');
    localStorage.setItem(
      key,
      JSON.stringify({ comment: ['not text'], requestId: 'invalid', savedAt: Date.now() + 10_000 }),
    );
    expect(loadDiffAskDrafts()).toEqual({});
    expect(localStorage.getItem(key)).toBeNull();
  });

  it('sweeps expired drafts before a review screen is opened', () => {
    const key = diffAskDraftKey('p:', 'a1', 'tax.ts');
    localStorage.setItem(
      key,
      JSON.stringify({
        comment: 'quoted code',
        requestId: 'c'.repeat(32),
        savedAt: Date.now() - DRAFT_TTL_MS - 1,
      }),
    );
    sweepExpiredDiffAskDrafts();
    expect(localStorage.getItem(key)).toBeNull();
  });

  it('does not clear a newer edit when an older request finishes', () => {
    const key = diffAskDraftKey('p:', 'a1', 'tax.ts');
    const newer = { comment: 'new text', requestId: 'd'.repeat(32), savedAt: Date.now() };
    localStorage.setItem(key, JSON.stringify(newer));
    expect(clearDiffAskDraftIfMatches(key, 'e'.repeat(32))).toBe(false);
    expect(JSON.parse(localStorage.getItem(key) ?? '{}')).toEqual(newer);
    expect(clearDiffAskDraftIfMatches(key, newer.requestId)).toBe(true);
    expect(localStorage.getItem(key)).toBeNull();
  });
});
