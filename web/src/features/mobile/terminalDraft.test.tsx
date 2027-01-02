// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  TERMINAL_DRAFT_TTL_MS,
  clearTerminalMissionPending,
  hasHandledTerminalPromotion,
  isTerminalMissionPending,
  markHandledTerminalPromotion,
  markTerminalMissionPending,
  rekeyHandledTerminalPromotions,
  rekeyTerminalMissionPending,
  restoreBlockedPrompt,
  sweepExpiredTerminalDrafts,
  useTerminalDraft,
  withoutDelivered,
} from './terminalDraft';

const stored = (key: string) => {
  const raw = localStorage.getItem(`iapro:nexus:mobile-draft:v1:${key}`);
  if (!raw) return null;
  try {
    return (JSON.parse(raw) as { text?: string }).text ?? raw;
  } catch {
    return raw;
  }
};

describe('terminal draft', () => {
  let host: HTMLDivElement;
  let root: Root;
  let draft = '';
  let setDraft: ReturnType<typeof useTerminalDraft>[1];

  const Probe: React.FC<{ id: string; request?: string; onSaved?: () => void }> = ({
    id,
    request,
    onSaved,
  }) => {
    [draft, setDraft] = useTerminalDraft(id, request, onSaved);
    return null;
  };
  const show = (node: React.ReactElement) => act(() => root.render(node));

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    localStorage.clear();
    for (const key of ['agent', 'runtime', 'current-agent', 'another-agent', 'legacy-agent']) {
      clearTerminalMissionPending(key);
    }
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('stores the request of a new agent before reporting it saved', () => {
    const onSaved = vi.fn(() => expect(stored('agent')).toBe('fix the total'));
    show(<Probe id="agent" request="fix the total" onSaved={onSaved} />);
    expect(draft).toBe('fix the total');
    expect(onSaved).toHaveBeenCalledOnce();
    show(<Probe key="reopened" id="agent" />);
    expect(draft).toBe('fix the total');
  });

  it('keeps an older draft beside a new request', () => {
    localStorage.setItem('iapro:nexus:mobile-draft:v1:agent', 'older');
    show(<Probe id="agent" request="newer" />);
    expect(draft).toBe('older\nnewer');
    expect(stored('agent')).toBe('older\nnewer');
  });

  it('does not duplicate a restored prompt after terminal tabs become spaces', () => {
    expect(restoreBlockedPrompt('keep\t this request', 'keep  this request')).toBe(
      'keep\t this request',
    );
    expect(restoreBlockedPrompt('new draft', 'keep\t this request')).toBe(
      'new draft\nkeep\t this request',
    );
  });

  it('migrates legacy text and expires drafts after 24 hours', () => {
    localStorage.setItem('iapro:nexus:mobile-draft:v1:agent', 'legacy command');
    show(<Probe id="agent" />);
    expect(draft).toBe('legacy command');
    expect(stored('agent')).toBe('legacy command');

    localStorage.setItem(
      'iapro:nexus:mobile-draft:v1:stale',
      JSON.stringify({
        format: 'nexus-terminal-draft-v1',
        text: 'expired command',
        savedAt: Date.now() - TERMINAL_DRAFT_TTL_MS - 1,
      }),
    );
    show(<Probe key="stale" id="stale" />);
    expect(draft).toBe('');
    expect(stored('stale')).toBe(null);
  });

  it('drops malformed and future-dated envelopes', () => {
    localStorage.setItem(
      'iapro:nexus:mobile-draft:v1:agent',
      JSON.stringify({
        format: 'nexus-terminal-draft-v1',
        text: 'future command',
        savedAt: Date.now() + 10_000,
      }),
    );
    show(<Probe key="future" id="agent" />);
    expect(draft).toBe('');
    expect(stored('agent')).toBe(null);
  });

  it('sweeps expired drafts for agents that are not reopened', () => {
    const key = 'iapro:nexus:mobile-draft:v1:another-agent';
    localStorage.setItem(
      key,
      JSON.stringify({
        format: 'nexus-terminal-draft-v1',
        text: 'old private prompt',
        savedAt: Date.now() - TERMINAL_DRAFT_TTL_MS - 1,
      }),
    );

    show(<Probe id="current-agent" />);

    expect(localStorage.getItem(key)).toBeNull();
  });

  it('gives legacy drafts a bounded lifetime when the new release first sees them', () => {
    const key = 'iapro:nexus:mobile-draft:v1:legacy-agent';
    localStorage.setItem(key, 'legacy private prompt');
    show(<Probe id="current-agent" />);
    const saved = JSON.parse(localStorage.getItem(key) ?? '{}') as { savedAt?: number };
    expect(saved.savedAt).toEqual(expect.any(Number));

    sweepExpiredTerminalDrafts((saved.savedAt ?? Date.now()) + TERMINAL_DRAFT_TTL_MS + 1);

    expect(localStorage.getItem(key)).toBeNull();
  });

  it('keeps an ambiguous Mission locked across reloads until its state is checked', () => {
    markTerminalMissionPending('agent');
    expect(isTerminalMissionPending('agent')).toBe(true);
    show(<Probe key="pending" id="agent" />);
    sweepExpiredTerminalDrafts(Date.now() + TERMINAL_DRAFT_TTL_MS + 1);
    expect(isTerminalMissionPending('agent', Date.now() + TERMINAL_DRAFT_TTL_MS + 1)).toBe(false);
    markTerminalMissionPending('agent');
    clearTerminalMissionPending('agent');
    expect(isTerminalMissionPending('agent')).toBe(false);
  });

  it('moves an ambiguous Mission guard when a runtime receives its agent identity', () => {
    markTerminalMissionPending('runtime');

    expect(rekeyTerminalMissionPending('runtime', 'agent')).toBe(true);
    expect(isTerminalMissionPending('runtime')).toBe(false);
    expect(isTerminalMissionPending('agent')).toBe(true);

    clearTerminalMissionPending('agent');
    markTerminalMissionPending('agent');
    expect(rekeyTerminalMissionPending('runtime', 'agent')).toBe(true);
    expect(isTerminalMissionPending('agent')).toBe(true);
  });

  it('preserves an in-memory Mission guard across rekey and screen remount when storage is blocked', () => {
    const originalSetItem = Storage.prototype.setItem;
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(function (
      this: Storage,
      key: string,
      value: string,
    ) {
      if (key.includes('mission-pending:'))
        throw new DOMException('Storage disabled', 'SecurityError');
      return originalSetItem.call(this, key, value);
    });
    expect(markTerminalMissionPending('runtime')).toBe(false);
    expect(isTerminalMissionPending('runtime')).toBe(true);
    expect(rekeyTerminalMissionPending('runtime', 'agent')).toBe(true);
    expect(isTerminalMissionPending('agent')).toBe(true);
    setItem.mockRestore();

    show(<Probe id="agent" />);
    expect(isTerminalMissionPending('agent')).toBe(true);
  });

  it('migrates handled terminal promotion IDs when late agent identity arrives', () => {
    markHandledTerminalPromotion('runtime', 'mission-boot-1');
    expect(hasHandledTerminalPromotion('runtime', 'mission-boot-1')).toBe(true);
    expect(hasHandledTerminalPromotion('agent', 'mission-boot-1')).toBe(false);

    rekeyHandledTerminalPromotions('runtime', 'agent');
    expect(hasHandledTerminalPromotion('agent', 'mission-boot-1')).toBe(true);
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-handled:runtime')).toBeNull();
  });

  it('preserves handled terminal promotion IDs across draft sweep and reload', async () => {
    markHandledTerminalPromotion('agent-1', 'adm-1');
    sweepExpiredTerminalDrafts();

    const storageKey = 'iapro:nexus:mobile-draft:v1:mission-handled:agent-1';
    expect(localStorage.getItem(storageKey)).toBe(JSON.stringify(['adm-1']));

    vi.resetModules();
    const reloaded = await import('./terminalDraft');
    expect(reloaded.hasHandledTerminalPromotion('agent-1', 'adm-1')).toBe(true);
  });

  it('removes malformed non-array handled terminal promotion entries during sweep', () => {
    const storageKey = 'iapro:nexus:mobile-draft:v1:mission-handled:corrupt';
    localStorage.setItem(storageKey, '{"format":"unexpected"}');
    const emptyKey = 'iapro:nexus:mobile-draft:v1:mission-handled:empty';
    localStorage.setItem(emptyKey, '[]');

    sweepExpiredTerminalDrafts();

    expect(localStorage.getItem(storageKey)).toBeNull();
    expect(localStorage.getItem(emptyKey)).toBeNull();
  });

  it('keeps the old durable Mission guard if the new storage key cannot be written', () => {
    expect(markTerminalMissionPending('runtime')).toBe(true);
    const previousKey = 'iapro:nexus:mobile-draft:v1:mission-pending:runtime';
    const nextKey = 'iapro:nexus:mobile-draft:v1:mission-pending:agent';
    const previousValue = localStorage.getItem(previousKey);
    const originalSetItem = Storage.prototype.setItem;
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(function (
      this: Storage,
      key: string,
      value: string,
    ) {
      if (key === nextKey) throw new DOMException('Storage full', 'QuotaExceededError');
      return originalSetItem.call(this, key, value);
    });

    expect(rekeyTerminalMissionPending('runtime', 'agent')).toBe(true);
    expect(localStorage.getItem(previousKey)).toBe(previousValue);
    expect(localStorage.getItem(nextKey)).toBeNull();
    setItem.mockRestore();
  });

  it('restores a blocked direct terminal prompt without duplicating an editor draft', () => {
    expect(restoreBlockedPrompt('', 'fix the failing test')).toBe('fix the failing test');
    expect(restoreBlockedPrompt('other draft', 'fix the failing test')).toBe(
      'other draft\nfix the failing test',
    );
    expect(restoreBlockedPrompt('fix the failing test', 'fix the failing test')).toBe(
      'fix the failing test',
    );
  });

  it('removes delivered text after draft migration and terminal normalization', () => {
    expect(withoutDelivered('older saved text\nsent prompt', 'sent prompt')).toBe(
      'older saved text',
    );
    expect(withoutDelivered('older saved text\nsent prompt\nnew work', 'sent prompt')).toBe(
      'older saved text\nnew work',
    );
    expect(withoutDelivered('review\nfix the function', 'fix the\tfunction')).toBe('review');
  });

  it('finds the draft of the agent when its identity arrives after the screen', () => {
    localStorage.setItem('iapro:nexus:mobile-draft:v1:agent', 'saved before reloading');
    show(<Probe id="runtime" />);
    expect(draft).toBe('');
    show(<Probe id="agent" />);
    expect(draft).toBe('saved before reloading');
  });

  it('moves what was typed before the agent was known', () => {
    show(<Probe id="runtime" />);
    act(() => setDraft('typed early'));
    show(<Probe id="agent" />);
    expect(draft).toBe('typed early');
    expect(stored('agent')).toBe('typed early');
    expect(stored('runtime')).toBeNull();
  });

  it('writes an older async setter to the migrated Agent key', () => {
    show(<Probe id="runtime" />);
    act(() => setDraft('review the plan'));
    const setterBeforeIdentity = setDraft;

    show(<Probe id="agent" />);
    expect(stored('agent')).toBe('review the plan');
    expect(stored('runtime')).toBeNull();

    act(() => setterBeforeIdentity(''));
    expect(stored('agent')).toBeNull();
    expect(stored('runtime')).toBeNull();
  });

  it('preserves the old draft if rekey storage is full', () => {
    show(<Probe id="runtime" />);
    act(() => setDraft('unsent request'));
    const previousKey = 'iapro:nexus:mobile-draft:v1:runtime';
    const nextKey = 'iapro:nexus:mobile-draft:v1:agent';
    const previousValue = localStorage.getItem(previousKey);
    const originalSetItem = Storage.prototype.setItem;
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(function (
      this: Storage,
      key: string,
      value: string,
    ) {
      if (key === nextKey) throw new DOMException('Storage full', 'QuotaExceededError');
      return originalSetItem.call(this, key, value);
    });

    show(<Probe id="agent" />);

    expect(localStorage.getItem(previousKey)).toBe(previousValue);
    expect(localStorage.getItem(nextKey)).toBeNull();
    expect(draft).toBe('unsent request');
    setItem.mockRestore();
  });

  it('removes only what was delivered', () => {
    expect(withoutDelivered('run it', 'run it')).toBe('');
    expect(withoutDelivered('run it and test', 'run it')).toBe(' and test');
    expect(withoutDelivered('google it', 'go')).toBe('google it');
    expect(withoutDelivered('something else', 'run it')).toBe('something else');
    expect(withoutDelivered('look at tests', 'ok')).toBe('look at tests');
    expect(withoutDelivered('older\nok\nnew work', 'ok')).toBe('older\nnew work');
  });
});
