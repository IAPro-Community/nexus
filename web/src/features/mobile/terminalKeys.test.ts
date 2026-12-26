import { describe, expect, it } from 'vitest';
import {
  DEV_SYMBOLS,
  altSequence,
  appendReview,
  reviewText,
  controlSequence,
  isMissionNavigationOrInterrupt,
  keySequence,
  pasteSequence,
} from './terminalKeys';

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
  it('keeps navigation and interrupt keys available during a pending Mission check', () => {
    for (const input of ['\x03', '\x15', '\x1b', '\t', '\x1b[Z', '\x1b[A', '\x1bOD'])
      expect(isMissionNavigationOrInterrupt(input)).toBe(true);
    for (const input of ['\r', 'y', 'rm -rf', '\x1b[200~text\x1b[201~'])
      expect(isMissionNavigationOrInterrupt(input)).toBe(false);
  });
  it('never lets a line break submit half a message', () => {
    expect(pasteSequence('1', plain)).toBe('1');
    expect(pasteSequence('a\nb', plain)).toBe('');
    expect(pasteSequence('a\nb', { ...plain, bracketedPasteMode: true })).toBe(
      '\x1b[200~a\rb\x1b[201~',
    );
  });
  it('preserves draft spacing and strips clipboard controls', () => {
    expect(appendReview('texto  \n', 'ação')).toBe('texto  \nação');
    expect(appendReview('  ', 'more')).toBe('  more');
    expect(appendReview('one', 'two')).toBe('one two');
    expect(reviewText('echo\t🚀\r\n\x03\x1b\u009b')).toBe('echo 🚀\n');
    expect(pasteSequence('a\rb', plain)).toBe('');
  });
  it('cannot be escaped from inside the text', () => {
    expect(pasteSequence('a\x1b[201~\rrm', { ...plain, bracketedPasteMode: true })).toBe(
      '\x1b[200~a[201~\rrm\x1b[201~',
    );
  });
  it('encodes Alt, navigation, readline, and portable newline keys', () => {
    expect(altSequence('<')).toBe('\x1b<');
    expect(altSequence('')).toBe('');
    expect(keySequence('shiftEnter', plain)).toBe('\x1b\r');
    expect(keySequence('shiftUp', plain)).toBe('\x1b[1;2A');
    expect(keySequence('shiftDown', plain)).toBe('\x1b[1;2B');
    expect(keySequence('shiftRight', plain)).toBe('\x1b[1;2C');
    expect(keySequence('shiftLeft', plain)).toBe('\x1b[1;2D');
    expect(keySequence('shiftUp', { ...plain, applicationCursorKeysMode: true })).toBe('\x1b[1;2A');
    expect(keySequence('shiftDown', { ...plain, applicationCursorKeysMode: true })).toBe(
      '\x1b[1;2B',
    );
    expect(keySequence('shiftRight', { ...plain, applicationCursorKeysMode: true })).toBe(
      '\x1b[1;2C',
    );
    expect(keySequence('shiftLeft', { ...plain, applicationCursorKeysMode: true })).toBe(
      '\x1b[1;2D',
    );
    expect(isMissionNavigationOrInterrupt('\x1b[1;2D')).toBe(true);
    expect(keySequence('altLt', plain)).toBe('\x1b<');
    expect(keySequence('altGt', plain)).toBe('\x1b>');
    expect(keySequence('home', plain)).toBe('\x1b[H');
    expect(keySequence('home', { ...plain, applicationCursorKeysMode: true })).toBe('\x1bOH');
    expect(keySequence('end', plain)).toBe('\x1b[F');
    expect(keySequence('end', { ...plain, applicationCursorKeysMode: true })).toBe('\x1bOF');
    expect(keySequence('pageUp', plain)).toBe('\x1b[5~');
    expect(keySequence('pageDown', plain)).toBe('\x1b[6~');
    expect(keySequence('eof', plain)).toBe('\x04');
    expect(keySequence('clearScreen', plain)).toBe('\x0c');
    expect(keySequence('reverseSearch', plain)).toBe('\x12');
    expect(keySequence('killLine', plain)).toBe('\x15');
    expect(keySequence('killWord', plain)).toBe('\x17');
    expect(DEV_SYMBOLS).toContain('<');
    expect(DEV_SYMBOLS).toContain('@');
    expect(isMissionNavigationOrInterrupt('\x1b[5~')).toBe(true);
    expect(isMissionNavigationOrInterrupt('\x1b<')).toBe(true);
    expect(isMissionNavigationOrInterrupt('\x1b\r')).toBe(false);
  });
});
