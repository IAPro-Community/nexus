// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TerminalReadCopySheet } from './TerminalReadCopySheet';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, opts?: Record<string, unknown>) =>
      opts ? `${key}:${JSON.stringify(opts)}` : key,
  }),
}));

describe('TerminalReadCopySheet', () => {
  let host: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('filters lines and copies a multi-line tapped range while scrolling', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    });
    await act(async () => {
      root.render(
        <TerminalReadCopySheet
          open
          onClose={vi.fn()}
          getVisibleText={() => 'visible screen'}
          lines={['alpha', 'beta error', 'gamma', 'delta']}
        />,
      );
    });

    const lineButtons = Array.from(document.body.querySelectorAll<HTMLButtonElement>('ul button'));
    expect(lineButtons).toHaveLength(4);
    act(() => lineButtons[1].click());
    act(() => lineButtons[3].click());

    const copyRangeBtn = Array.from(document.body.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.reader.copyRange'),
    );
    expect(copyRangeBtn).toBeDefined();
    await act(async () => {
      copyRangeBtn?.click();
      await Promise.resolve();
    });
    expect(writeText).toHaveBeenCalledWith('beta error\ngamma\ndelta');

    const copyVisibleBtn = Array.from(document.body.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.reader.copyVisible'),
    );
    await act(async () => {
      copyVisibleBtn?.click();
      await Promise.resolve();
    });
    expect(writeText).toHaveBeenCalledWith('visible screen');
  });
});
