// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import '../i18n';
import { TerminalSearchBar } from './TerminalSearchBar';

describe('TerminalSearchBar', () => {
  it('finds forwards and backwards, and Escape clears the marks', async () => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const addon = { findNext: vi.fn(), findPrevious: vi.fn(), clearDecorations: vi.fn() };
    const close = vi.fn();
    const host = document.body.appendChild(document.createElement('div'));
    const root = createRoot(host);
    await act(async () =>
      root.render(<TerminalSearchBar addon={{ current: addon as never }} onClose={close} />),
    );
    const field = host.querySelector('input')!;
    const key = (name: string, shiftKey = false) =>
      act(async () => {
        field.dispatchEvent(new KeyboardEvent('keydown', { key: name, shiftKey, bubbles: true }));
      });
    const setValue = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!;
    await act(async () => {
      setValue.call(field, 'erro');
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
    expect(addon.findNext).toHaveBeenLastCalledWith('erro', expect.anything());
    await key('Enter', true);
    expect(addon.findPrevious).toHaveBeenCalledWith('erro', expect.anything());
    await key('Escape');
    expect(addon.clearDecorations).toHaveBeenCalled();
    expect(close).toHaveBeenCalled();
    act(() => root.unmount());
    host.remove();
  });
});
