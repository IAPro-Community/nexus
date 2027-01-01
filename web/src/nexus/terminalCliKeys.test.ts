import { describe, expect, it, vi } from 'vitest';
import { createTerminalKeyEventHandler } from '../components/terminalLinks';
import { shouldForwardTerminalInput, stripEmbeddedTerminalMetadata } from './terminalInput';
import { terminalZoomAction } from './terminalZoomKey';

const press = (changes: Partial<KeyboardEvent>) =>
  ({
    type: 'keydown',
    key: '',
    code: '',
    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    altKey: false,
    preventDefault: vi.fn(),
    ...changes,
  }) as unknown as KeyboardEvent;

const term = { hasSelection: () => false, getSelection: () => '' };

describe('keys that belong to the CLI', () => {
  it('leaves Ctrl+_ (shell undo) alone and keeps Ctrl+- as zoom', () => {
    const undo = press({ ctrlKey: true, shiftKey: true, key: '_', code: 'Minus' });
    expect(terminalZoomAction(undo)).toBeNull();
    expect(terminalZoomAction(press({ ctrlKey: true, key: '-', code: 'Minus' }))).toBe('out');
  });

  it('forwards F3 with a modifier, which looks like a cursor report', () => {
    for (const key of ['\x1b[1;2R', '\x1b[1;5R']) {
      expect(shouldForwardTerminalInput(key)).toBe(true);
      expect(stripEmbeddedTerminalMetadata(key)).toBe(key);
    }
    expect(shouldForwardTerminalInput('\x1b[24;80R')).toBe(false);
    expect(stripEmbeddedTerminalMetadata('a\x1b[24;80Rb')).toBe('ab');
  });

  it('turns Shift+Enter into a line feed and leaves Enter to xterm', () => {
    const newline = vi.fn();
    const handle = createTerminalKeyEventHandler(term, vi.fn(), undefined, undefined, newline);
    expect(handle(press({ key: 'Enter', shiftKey: true }))).toBe(false);
    expect(handle(press({ type: 'keypress', key: 'Enter', shiftKey: true }))).toBe(false);
    expect(newline).toHaveBeenCalledTimes(1);
    expect(handle(press({ key: 'Enter' }))).toBe(true);
    expect(newline).toHaveBeenCalledTimes(1);
  });
});
