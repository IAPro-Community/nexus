import type { Terminal } from 'xterm';
import { reviewText } from './terminalKeys';
import {
  shouldForwardTerminalInput,
  stripEmbeddedTerminalMetadata,
} from '../../nexus/terminalInput';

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
  send: (data: string) => void,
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
  // xterm handles hardware keys and IME composition. Some virtual keyboards
  // instead send only an editing intent, even when the helper field is empty.
  const beforeInput = (event: InputEvent) => {
    if (!event.cancelable || event.defaultPrevented || event.isComposing) return;
    if (document.activeElement !== field) return;
    const sequence = mobileEditingKey(event.inputType);
    if (sequence) {
      event.preventDefault();
      send(sequence);
    }
  };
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
  field.addEventListener('beforeinput', beforeInput);
  host.addEventListener('paste', paste, true);
  host.addEventListener('keydown', clipboardShortcut, true);
  host.addEventListener('click', focus);
  focus();
  return () => {
    input.dispose();
    field.removeEventListener('beforeinput', beforeInput);
    host.removeEventListener('paste', paste, true);
    host.removeEventListener('keydown', clipboardShortcut, true);
    host.removeEventListener('click', focus);
    setPhoneInputMode(term, false);
  };
}

function mobileEditingKey(type: string): string {
  switch (type) {
    case 'deleteContentBackward':
      return '\x7f';
    case 'deleteContentForward':
      return '\x1b[3~';
    case 'insertParagraph':
    case 'insertLineBreak':
      return '\r';
    default:
      return '';
  }
}
