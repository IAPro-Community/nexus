export interface TerminalModes {
  applicationCursorKeysMode: boolean;
  bracketedPasteMode: boolean;
}

export type TerminalKey =
  | 'esc'
  | 'doubleEsc'
  | 'tab'
  | 'shiftTab'
  | 'up'
  | 'down'
  | 'left'
  | 'right'
  | 'shiftUp'
  | 'shiftDown'
  | 'shiftLeft'
  | 'shiftRight'
  | 'home'
  | 'end'
  | 'pageUp'
  | 'pageDown'
  | 'enter'
  | 'shiftEnter'
  | 'altLt'
  | 'altGt'
  | 'interrupt'
  | 'eof'
  | 'clearScreen'
  | 'reverseSearch'
  | 'killLine'
  | 'killWord';

/** Single-tap developer symbols that normally require multiple phone keyboard pages. */
export const DEV_SYMBOLS = [
  '<',
  '>',
  '/',
  '@',
  '!',
  '$',
  '|',
  '-',
  '_',
  '~',
  '"',
  '`',
  "'",
  '\\',
  '{',
  '}',
  '[',
  ']',
  '&&',
] as const;

const ARROWS: Partial<Record<TerminalKey, string>> = {
  up: 'A',
  down: 'B',
  right: 'C',
  left: 'D',
  home: 'H',
  end: 'F',
};
const FIXED: Partial<Record<TerminalKey, string>> = {
  esc: '\x1b',
  doubleEsc: '\x1b',
  tab: '\t',
  shiftTab: '\x1b[Z',
  shiftUp: '\x1b[1;2A',
  shiftDown: '\x1b[1;2B',
  shiftRight: '\x1b[1;2C',
  shiftLeft: '\x1b[1;2D',
  pageUp: '\x1b[5~',
  pageDown: '\x1b[6~',
  enter: '\r',
  shiftEnter: '\x1b\r',
  altLt: '\x1b<',
  altGt: '\x1b>',
  interrupt: '\x03',
  eof: '\x04',
  clearScreen: '\x0c',
  reverseSearch: '\x12',
  killLine: '\x15',
  killWord: '\x17',
};

const MISSION_NAVIGATION_AND_INTERRUPT = new Set([
  '\x03',
  '\x15',
  '\x1b',
  '\t',
  '\x1b[Z',
  '\x1b[A',
  '\x1b[B',
  '\x1b[C',
  '\x1b[D',
  '\x1bOA',
  '\x1bOB',
  '\x1bOC',
  '\x1bOD',
  '\x1b[1;2A',
  '\x1b[1;2B',
  '\x1b[1;2C',
  '\x1b[1;2D',
  '\x1b[H',
  '\x1b[F',
  '\x1bOH',
  '\x1bOF',
  '\x1b[5~',
  '\x1b[6~',
  '\x1b<',
  '\x1b>',
]);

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

/** Alt/Meta plus a character, encoded as ESC prefix for portable PTYs. */
export function altSequence(character: string): string {
  return character ? `\x1b${character}` : '';
}

/** During an ambiguous Mission, allow inspection and interruption, never submit or type. */
export function isMissionNavigationOrInterrupt(data: string): boolean {
  return MISSION_NAVIGATION_AND_INTERRUPT.has(data);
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
