import { describe, expect, it, vi } from 'vitest';
import { FreeKeyboard, isTypingKey } from './freeKeyboard';

const setup = () => {
  const ask = vi.fn();
  return { ask, keyboard: new FreeKeyboard(ask) };
};

describe('FreeKeyboard', () => {
  it('asks for nothing while the person only watches', () => {
    const { ask, keyboard } = setup();
    keyboard.free();
    // A reply of the terminal itself is data without anybody typing.
    expect(keyboard.hold('\x1b[?1;2c')).toBe(false);
    expect(ask).not.toHaveBeenCalled();
  });

  it('asks once when the person types and keeps the keys until it is granted', () => {
    const { ask, keyboard } = setup();
    keyboard.free();
    keyboard.intend();
    expect(keyboard.hold('g')).toBe(true);
    keyboard.intend();
    expect(keyboard.hold('it')).toBe(true);
    expect(ask).toHaveBeenCalledTimes(1);
    expect(keyboard.granted()).toBe('git');
    expect(keyboard.granted()).toBe('');
  });

  it('forgets what was typed when somebody else has the keyboard', () => {
    const { keyboard } = setup();
    keyboard.free();
    keyboard.intend();
    keyboard.hold('rm');
    keyboard.taken();
    expect(keyboard.isFree).toBe(false);
    expect(keyboard.granted()).toBe('');
  });

  it('asks again by itself for a person who already had it here', () => {
    const { ask, keyboard } = setup();
    keyboard.free();
    keyboard.intend();
    keyboard.granted();
    // A reconnection: the terminal is free again and nobody has to type first.
    keyboard.free();
    expect(ask).toHaveBeenCalledTimes(2);
  });

  it('keeps the wish to type across a dropped connection, not the keys', () => {
    const { ask, keyboard } = setup();
    keyboard.free();
    keyboard.intend();
    keyboard.hold('half');
    keyboard.disconnected();
    keyboard.free();
    expect(ask).toHaveBeenCalledTimes(2);
    expect(keyboard.granted()).toBe('');
  });

  it('does not ask again when the server repeats that it is free', () => {
    const { ask, keyboard } = setup();
    keyboard.free();
    keyboard.intend();
    keyboard.free();
    expect(ask).toHaveBeenCalledTimes(1);
  });

  it('does not take later a keyboard that was in use when a key was pressed', () => {
    const { ask, keyboard } = setup();
    keyboard.taken();
    keyboard.intend();
    keyboard.free();
    expect(ask).not.toHaveBeenCalled();
  });

  it('counts keys that write and not the ones that only modify', () => {
    expect(isTypingKey({ key: 'a' })).toBe(true);
    expect(isTypingKey({ key: 'Enter' })).toBe(true);
    expect(isTypingKey({ key: 'Backspace' })).toBe(true);
    expect(isTypingKey({ key: 'ArrowUp' })).toBe(true);
    expect(isTypingKey({ key: 'c', ctrlKey: true })).toBe(true);
    // AltGr arrives as Ctrl+Alt and writes a character.
    expect(isTypingKey({ key: '@', ctrlKey: true, altKey: true })).toBe(true);
    expect(isTypingKey({ key: 'Shift' })).toBe(false);
    expect(isTypingKey({ key: 'Control' })).toBe(false);
  });

  it('leaves the keyboard alone for moving around, copying and zooming', () => {
    for (const key of ['Tab', 'PageUp', 'PageDown', 'Insert', 'F5', 'F11', 'ContextMenu']) {
      expect(isTypingKey({ key })).toBe(false);
    }
    expect(isTypingKey({ key: 'C', ctrlKey: true, shiftKey: true })).toBe(false);
    expect(isTypingKey({ key: 'c', metaKey: true })).toBe(false);
    expect(isTypingKey({ key: '+', ctrlKey: true })).toBe(false);
    expect(isTypingKey({ key: '-', ctrlKey: true })).toBe(false);
  });
});
