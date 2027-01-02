import type { Terminal } from 'xterm';
import { reviewText } from './terminalKeys';
import {
  shouldForwardTerminalInput,
  stripEmbeddedTerminalMetadata,
} from '../../nexus/terminalInput';
import { connectPhoneKeyboard, type PhoneKeyboardSend } from './phoneTerminalKeyboard';

export function setPhoneInputMode(term: Terminal, enabled: boolean) {
  term.options.disableStdin = !enabled;
  const field = term.textarea;
  if (!field) return;
  field.readOnly = !enabled;
  field.inputMode = enabled ? 'text' : 'none';
  field.tabIndex = enabled ? 0 : -1;
  field.autocapitalize = 'off';
  field.setAttribute('autocorrect', 'off');
  field.autocomplete = 'off';
  field.spellcheck = false;
  if (!enabled) {
    field.blur();
    field.value = '';
  }
}

/** Only mounted for the active writer, while the optional editor is closed. */
export function connectPhoneInput(
  term: Terminal,
  label: string,
  send: PhoneKeyboardSend,
  reviewPaste: (text: string) => void,
) {
  const field = term.textarea;
  const host = term.element;
  if (!field || !host) return;
  field.setAttribute('aria-label', label);
  setPhoneInputMode(term, true);
  const input = term.onData((data) => {
    if (document.activeElement !== field || !shouldForwardTerminalInput(data)) return;
    const clean = stripEmbeddedTerminalMetadata(data);
    if (clean.length > 1 && /[\r\n]/.test(clean)) reviewPaste(clean);
    else if (clean) send(clean);
  });
  // xterm handles real keys. What the on-screen keyboard writes is read from the
  // field, so correction and prediction neither lose nor repeat letters.
  const keyboard = connectPhoneKeyboard(field, host, send, reviewPaste);
  // Let users review pasted commands before any line breaks can reach a shell.
  const paste = (event: ClipboardEvent) => {
    const text = event.clipboardData?.getData('text/plain');
    if (!text || (!/[\r\n]/.test(text) && reviewText(text) === text)) return;
    event.preventDefault();
    event.stopPropagation();
    reviewPaste(text);
  };
  // Use the browser's normal paste event even for xterm's clipboard shortcuts.
  // An asynchronous clipboard read would bypass review and outlive the lease.
  const clipboardShortcut = (event: KeyboardEvent) => {
    if (event.key.toLowerCase() === 'v' && (event.metaKey || (event.ctrlKey && event.shiftKey))) {
      event.stopPropagation();
    }
  };
  const focus = () => {
    if (!term.hasSelection()) term.focus();
  };
  host.addEventListener('paste', paste, true);
  host.addEventListener('keydown', clipboardShortcut, true);
  host.addEventListener('click', focus);
  focus();
  return {
    /** Call after a button writes to the terminal. */
    forget: keyboard.forget,
    dispose: () => {
      input.dispose();
      keyboard.dispose();
      host.removeEventListener('paste', paste, true);
      host.removeEventListener('keydown', clipboardShortcut, true);
      host.removeEventListener('click', focus);
      setPhoneInputMode(term, false);
    },
  };
}
