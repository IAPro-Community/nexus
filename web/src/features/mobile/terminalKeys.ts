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

/**
 * Text as a paste. Several lines always travel delimited, otherwise each line
 * break would submit on its own. Escape bytes are removed: they could close
 * the paste early and run the rest.
 */
export function pasteSequence(text: string, modes: TerminalModes): string {
  // eslint-disable-next-line no-control-regex -- strips terminal control bytes
  const clean = text.replace(/[\x00-\x08\x0b-\x0c\x0e-\x1f\x7f]/g, '').replace(/\r?\n/g, '\r');
  if (!clean) return '';
  return modes.bracketedPasteMode || clean.includes('\r') ? `\x1b[200~${clean}\x1b[201~` : clean;
}
