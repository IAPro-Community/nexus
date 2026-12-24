export interface TerminalModes {
  applicationCursorKeysMode: boolean;
  bracketedPasteMode: boolean;
}

export type TerminalKey =
  'esc' | 'tab' | 'shiftTab' | 'up' | 'down' | 'left' | 'right' | 'enter' | 'interrupt';

const ARROWS: Partial<Record<TerminalKey, string>> = { up: 'A', down: 'B', right: 'C', left: 'D' };
const FIXED: Partial<Record<TerminalKey, string>> = {
  esc: '\x1b',
  tab: '\t',
  shiftTab: '\x1b[Z',
  enter: '\r',
  interrupt: '\x03',
};

export function keySequence(key: TerminalKey, modes: TerminalModes): string {
  const arrow = ARROWS[key];
  if (arrow) return `\x1b${modes.applicationCursorKeysMode ? 'O' : '['}${arrow}`;
  return FIXED[key] ?? '';
}

/** Ctrl plus a letter, as a terminal receives it. Empty when it has no code. */
export function controlSequence(character: string): string {
  const code = character.toUpperCase().charCodeAt(0);
  return code >= 0x40 && code <= 0x5f ? String.fromCharCode(code & 0x1f) : '';
}

/** Keep printable text and line breaks for review, never raw terminal commands. */
export function reviewText(text: string): string {
  return Array.from(text.replace(/\r\n?/g, '\n').replace(/\t/g, ' '))
    .filter((char) => {
      const code = char.charCodeAt(0);
      return char === '\n' || (code >= 32 && (code < 127 || code > 159));
    })
    .join('');
}

export function appendReview(current: string, text: string): string {
  const clean = reviewText(text);
  if (!clean) return current;
  const separator = current && !/\s$/.test(current) && !/^\s/.test(clean) ? ' ' : '';
  return current + separator + clean;
}

/** Never put newlines on a PTY unless the running program requested bracketed paste. */
export function pasteSequence(text: string, modes: TerminalModes): string {
  const clean = reviewText(text).replace(/\n/g, '\r');
  if (!clean || (!modes.bracketedPasteMode && clean.includes('\r'))) return '';
  return modes.bracketedPasteMode ? `\x1b[200~${clean}\x1b[201~` : clean;
}
