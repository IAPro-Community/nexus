// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TerminalKeyRow } from './TerminalKeyRow';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

describe('TerminalKeyRow', () => {
  let host: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('keeps Ctrl+C available with one tap while editing a draft', () => {
    const onKey = vi.fn();
    act(() =>
      root.render(
        <TerminalKeyRow editing ctrl={false} onCtrl={vi.fn()} onKey={onKey}>
          <span>slot</span>
        </TerminalKeyRow>,
      ),
    );
    const interrupt = host.querySelector<HTMLButtonElement>('button[aria-label="Ctrl + C"]');
    expect(interrupt).not.toBeNull();
    act(() => interrupt?.click());
    expect(onKey).toHaveBeenCalledWith('interrupt');
  });

  it('keeps direct-typing row compact with Tab, Ctrl, Esc and expandable keys', () => {
    act(() =>
      root.render(
        <TerminalKeyRow editing={false} ctrl={false} onCtrl={vi.fn()} onKey={vi.fn()}>
          <span>slot</span>
        </TerminalKeyRow>,
      ),
    );
    expect(host.querySelector('button[aria-label="Tab"]')).not.toBeNull();
    expect(host.querySelector('button[aria-label="Esc"]')).not.toBeNull();
    expect(host.querySelector('button[aria-label="mobile.keys.more"]')).not.toBeNull();
    expect(host.querySelector('button[aria-label="Enter"]')).not.toBeNull();
  });

  it('pins Enter prominently in both direct and editing modes and hides it when minimal', () => {
    const onKey = vi.fn();
    act(() =>
      root.render(
        <TerminalKeyRow editing={false} ctrl={false} onCtrl={vi.fn()} onKey={onKey}>
          <span>slot</span>
        </TerminalKeyRow>,
      ),
    );
    const directEnter = host.querySelector<HTMLButtonElement>('button[aria-label="Enter"]');
    expect(directEnter).not.toBeNull();
    act(() => directEnter?.click());
    expect(onKey).toHaveBeenCalledWith('enter');

    onKey.mockClear();
    act(() =>
      root.render(
        <TerminalKeyRow editing ctrl={false} onCtrl={vi.fn()} onKey={onKey}>
          <span>slot</span>
        </TerminalKeyRow>,
      ),
    );
    const editingEnter = host.querySelector<HTMLButtonElement>('button[aria-label="Enter"]');
    expect(editingEnter).not.toBeNull();
    act(() => editingEnter?.click());
    expect(onKey).toHaveBeenCalledWith('enter');

    act(() =>
      root.render(
        <TerminalKeyRow editing={false} minimal ctrl={false} onCtrl={vi.fn()} onKey={onKey}>
          <span>slot</span>
        </TerminalKeyRow>,
      ),
    );
    expect(host.querySelector('button[aria-label="Enter"]')).toBeNull();
  });

  it('switches extra drawer tabs to Symbols and active Harness shortcuts', () => {
    const onKey = vi.fn();
    const onText = vi.fn();
    const onShortcut = vi.fn();
    act(() =>
      root.render(
        <TerminalKeyRow
          editing={false}
          ctrl={false}
          provider="codex"
          onCtrl={vi.fn()}
          onKey={onKey}
          onText={onText}
          onShortcut={onShortcut}
        >
          <span>slot</span>
        </TerminalKeyRow>,
      ),
    );
    const more = host.querySelector<HTMLButtonElement>('button[aria-label="mobile.keys.more"]');
    act(() => more?.click());
    const shiftLeftBtn = host.querySelector<HTMLButtonElement>('button[aria-label="Shift + ←"]');
    expect(shiftLeftBtn).not.toBeNull();
    act(() => shiftLeftBtn?.click());
    expect(onKey).toHaveBeenCalledWith('shiftLeft');

    const tabs = Array.from(host.querySelectorAll<HTMLButtonElement>('button[role="tab"]'));
    expect(tabs.map((tab) => tab.textContent)).toEqual([
      'mobile.keys.tab.nav',
      'mobile.keys.tab.symbols',
      'Codex',
    ]);
    act(() => tabs[1].click());
    const ltBtn = host.querySelector<HTMLButtonElement>('button[aria-label="<"]');
    expect(ltBtn).not.toBeNull();
    act(() => ltBtn?.click());
    expect(onText).toHaveBeenCalledWith('<');

    act(() => tabs[2].click());
    const codexShiftLeftBtn = Array.from(host.querySelectorAll<HTMLButtonElement>('button')).find(
      (el) => el.textContent === '⇧ ←',
    );
    expect(codexShiftLeftBtn).not.toBeNull();
    act(() => codexShiftLeftBtn?.click());
    expect(onShortcut).toHaveBeenCalledWith(
      expect.objectContaining({ key: 'shiftLeft', label: '⇧ ←' }),
    );
    const altLtBtn = Array.from(host.querySelectorAll<HTMLButtonElement>('button')).find(
      (el) => el.textContent === 'Alt + <',
    );
    expect(altLtBtn).not.toBeNull();
    act(() => altLtBtn?.click());
    expect(onShortcut).toHaveBeenCalledWith(expect.objectContaining({ label: 'Alt + <' }));
  });

  it('shows the first keys again when the editor opens or closes', () => {
    const render = (editing: boolean) =>
      act(() =>
        root.render(
          <TerminalKeyRow editing={editing} ctrl={false} onCtrl={vi.fn()} onKey={vi.fn()}>
            <span>slot</span>
          </TerminalKeyRow>,
        ),
      );
    render(true);
    const row = host.querySelector('button[aria-label="Esc"]')?.parentElement as HTMLElement;
    row.scrollLeft = 40;
    render(true);
    expect(row.scrollLeft).toBe(40);
    render(false);
    expect(host.querySelector('button[aria-label="Tab"]')?.parentElement).toBe(row);
    expect(row.scrollLeft).toBe(0);
  });

  const directRow = () =>
    act(() =>
      root.render(
        <TerminalKeyRow editing={false} ctrl={false} onCtrl={vi.fn()} onKey={vi.fn()}>
          <span data-slot>slot</span>
        </TerminalKeyRow>,
      ),
    );
  // The keys after the fixed ones, in the order the phone shows them.
  const ownKeys = () => {
    const row = host.querySelector('[data-slot]')!.parentElement!;
    const after = Array.from(row.children);
    return after
      .slice(after.findIndex((child) => child.hasAttribute('data-slot')) + 1)
      .map((child) => child.getAttribute('aria-label') || child.textContent);
  };
  const click = (label: string) =>
    act(async () =>
      Array.from(document.querySelectorAll('button'))
        .find((item) => (item.getAttribute('aria-label') || item.textContent) === label)
        ?.click(),
    );

  it('lets the person reorder the keys, and keeps the order', async () => {
    localStorage.clear();
    directRow();
    expect(ownKeys().slice(0, 3)).toEqual(['mobile.keys.up', 'mobile.keys.down', 'Ctrl + C']);
    await click('mobile.keys.more');
    await click('mobile.keys.organize');
    await click('mobile.keys.moveEarlier: Ctrl + C');
    await click('mobile.keys.moveEarlier: Ctrl + C');
    expect(ownKeys().slice(0, 3)).toEqual(['Ctrl + C', 'mobile.keys.up', 'mobile.keys.down']);

    act(() => root.unmount());
    root = createRoot(host);
    directRow();
    expect(ownKeys()[0]).toBe('Ctrl + C');
  });

  it('ignores a stored order it does not understand', () => {
    localStorage.setItem('iapro:nexus:mobile-keys:v1', '["pageDown","gone",3]');
    directRow();
    expect(ownKeys().slice(0, 3)).toEqual(['Page Down', 'mobile.keys.up', 'mobile.keys.down']);
    localStorage.clear();
  });
});
