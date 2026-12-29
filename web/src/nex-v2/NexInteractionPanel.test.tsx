// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import './i18n';
import { NexInteractionPanel } from './NexInteractionPanel';
import type { NexV2TabId } from './nexV2Types';

vi.mock('./NexChatTab', () => ({ NexChatTab: () => <textarea data-nex-chat-input /> }));

let root: Root;
let host: HTMLDivElement;
const onClose = vi.fn();
const onSelect = vi.fn();
const noop = () => {};
const render = (tab: NexV2TabId, hidden = false) =>
  act(async () => {
    root.render(
      <NexInteractionPanel
        activeTab={tab}
        hidden={hidden}
        hudState={null}
        offline={false}
        onSelectTab={onSelect}
        onClose={onClose}
        onOpenSettings={noop}
        onAckAlert={noop}
        onSnoozeAlert={noop}
      />,
    );
  });
const active = () => host.querySelector('[role="tab"][aria-selected="true"]');

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.restoreAllMocks();
  vi.clearAllMocks();
});

it('focuses the selected tab on entry and keeps every control linked to its own panel', async () => {
  await render('resources');
  for (const tab of ['resources', 'attention', 'chat'] as const) {
    await render(tab);
    expect(document.activeElement).toBe(active());
    const tabs = host.querySelectorAll('[role="tab"]');
    expect(tabs).toHaveLength(3);
    expect(host.querySelectorAll('[role="tabpanel"]:not([hidden])')).toHaveLength(1);
    for (const control of tabs) {
      const panel = document.getElementById(control.getAttribute('aria-controls')!);
      expect(panel?.getAttribute('aria-labelledby')).toBe(control.id);
      expect(panel?.hidden).toBe(control !== active());
    }
    active()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }));
  }
  expect(onSelect.mock.calls).toEqual([['attention'], ['chat'], ['resources']]);
});

it('never steals focus during polls or settings restoration', async () => {
  await render('chat');
  const input = host.querySelector('textarea')!;
  input.focus();
  await render('chat');
  expect(document.activeElement).toBe(input);
  await render('chat', true);
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
  expect(onClose).not.toHaveBeenCalled();
  await render('chat');
  expect(document.activeElement).not.toBe(active());
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
  expect(onClose).toHaveBeenCalledTimes(1);
});

it('only scrolls the focused control when a resize clips it', async () => {
  await render('chat');
  const input = host.querySelector('textarea')!;
  const body = input.closest('[role="tabpanel"]')!;
  input.focus();
  input.scrollIntoView = vi.fn();
  vi.spyOn(input, 'matches').mockReturnValue(true);
  vi.spyOn(input, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 80, 100, 50));
  const bounds = vi
    .spyOn(body, 'getBoundingClientRect')
    .mockReturnValue(new DOMRect(0, 0, 200, 200));
  window.dispatchEvent(new Event('resize'));
  expect(input.scrollIntoView).not.toHaveBeenCalled();
  bounds.mockReturnValue(new DOMRect(0, 0, 200, 100));
  window.dispatchEvent(new Event('resize'));
  expect(input.scrollIntoView).toHaveBeenCalledWith({ block: 'nearest' });
});
