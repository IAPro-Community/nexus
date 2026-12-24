import { describe, expect, it } from 'vitest';
import { controlSequence, keySequence, pasteSequence } from './terminalKeys';

const plain = { applicationCursorKeysMode: false, bracketedPasteMode: false };

describe('terminal keys on the phone', () => {
  it('follows the cursor mode the program asked for', () => {
    expect(keySequence('up', plain)).toBe('\x1b[A');
    expect(keySequence('up', { ...plain, applicationCursorKeysMode: true })).toBe('\x1bOA');
    expect(keySequence('shiftTab', plain)).toBe('\x1b[Z');
  });
  it('turns letters into control codes and ignores the rest', () => {
    expect(controlSequence('c')).toBe('\x03');
    expect(controlSequence('R')).toBe('\x12');
    expect(controlSequence('1')).toBe('');
  });
  it('never lets a line break submit half a message', () => {
    expect(pasteSequence('1', plain)).toBe('1');
    expect(pasteSequence('a\nb', plain)).toBe('\x1b[200~a\rb\x1b[201~');
  });
  it('cannot be escaped from inside the text', () => {
    expect(pasteSequence('a\x1b[201~\rrm', { ...plain, bracketedPasteMode: true })).toBe(
      '\x1b[200~a[201~\rrm\x1b[201~',
    );
  });
});
