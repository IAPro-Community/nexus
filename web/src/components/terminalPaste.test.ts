// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import i18n from '../i18n';
import { createTerminalKeyEventHandler } from './terminalLinks';

const error = vi.hoisted(() => vi.fn());
vi.mock('sonner', () => ({ toast: { error } }));

const term = { hasSelection: () => false, getSelection: () => '', paste: vi.fn() };
const ctrlShiftV = () =>
  new KeyboardEvent('keydown', { key: 'v', ctrlKey: true, shiftKey: true, cancelable: true });
const clipboard = (value: unknown) =>
  Object.defineProperty(navigator, 'clipboard', { configurable: true, value });

afterEach(() => {
  clipboard(undefined);
  vi.clearAllMocks();
});

describe('paste in the terminal', () => {
  it('says so when the browser refuses the clipboard', async () => {
    clipboard({ readText: () => Promise.reject(new Error('denied')) });
    const event = ctrlShiftV();
    expect(createTerminalKeyEventHandler(term)(event)).toBe(false);
    await vi.waitFor(() => expect(error).toHaveBeenCalledWith(i18n.t('terminal.pasteFailed')));
    expect(term.paste).not.toHaveBeenCalled();
  });

  it('leaves the keys to the browser where the page may not read the clipboard', () => {
    clipboard(undefined);
    const event = ctrlShiftV();
    expect(createTerminalKeyEventHandler(term)(event)).toBe(false);
    expect(event.defaultPrevented).toBe(false);
  });
});
