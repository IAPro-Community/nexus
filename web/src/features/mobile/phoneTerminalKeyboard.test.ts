// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { connectPhoneKeyboard } from './phoneTerminalKeyboard';

const DEL = '\x7f';
let host: HTMLDivElement;
let field: HTMLTextAreaElement;
let sent: string[];
let reviewed: string[];
let accept: boolean;
let keyboard: ReturnType<typeof connectPhoneKeyboard>;

beforeEach(() => {
  host = document.createElement('div');
  field = document.createElement('textarea');
  host.appendChild(field);
  document.body.appendChild(host);
  field.focus();
  sent = [];
  reviewed = [];
  accept = true;
  keyboard = connectPhoneKeyboard(
    field,
    host,
    (data) => {
      if (accept) sent.push(data);
      return accept;
    },
    (text) => reviewed.push(text),
  );
});
afterEach(() => {
  keyboard.dispose();
  host.remove();
});

/** What a browser does when the on-screen keyboard changes the field. */
function type(value: string, inputType = 'insertCompositionText') {
  field.dispatchEvent(new InputEvent('beforeinput', { inputType, bubbles: true }));
  field.value = value;
  field.dispatchEvent(new InputEvent('input', { inputType, bubbles: true }));
}

describe('phone keyboard', () => {
  it('sends each letter once while the keyboard composes a word', () => {
    for (const value of ['o', 'ol', 'ola', 'ola ']) type(value);
    expect(sent.join('')).toBe('ola ');
  });

  it('erases only what a correction replaced', () => {
    type('teh');
    type('the ', 'insertReplacementText');
    expect(sent).toEqual(['teh', `${DEL}${DEL}he `]);
  });

  it('does not repeat a word the keyboard composes again', () => {
    type('git st');
    type('git status', 'insertCompositionText');
    expect(sent.join('')).toBe('git status');
  });

  it('erases one character for an emoji', () => {
    type('a😀', 'insertText');
    type('a', 'deleteContentBackward');
    expect(sent).toEqual(['a😀', DEL]);
  });

  it('adopts a field the terminal emptied instead of erasing the line', () => {
    type('abc');
    field.value = '';
    type('x', 'insertText');
    expect(sent).toEqual(['abc', 'x']);
  });

  // Space and capitals: the terminal sends them on key down, and the browser
  // still writes them into the field.
  it('leaves the text of a real key to the terminal', () => {
    for (const key of [' ', 'M']) {
      field.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
      type(field.value + key, 'insertText');
      field.dispatchEvent(new KeyboardEvent('keyup', { key, bubbles: true }));
    }
    expect(sent).toEqual([]);
  });

  it('reads the field again once the real key is released', () => {
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'a', bubbles: true }));
    field.dispatchEvent(new KeyboardEvent('keyup', { key: 'a', bubbles: true }));
    type('b', 'insertText');
    expect(sent).toEqual(['b']);
  });

  it('starts over after a real key and lets the terminal handle it', () => {
    const terminal = vi.fn();
    field.addEventListener('keydown', terminal);
    type('ab');
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', keyCode: 9, bubbles: true }));
    expect(terminal).toHaveBeenCalledOnce();
    expect(field.value).toBe('');
    field.dispatchEvent(new KeyboardEvent('keyup', { key: 'Tab', keyCode: 9, bubbles: true }));
    type('c', 'insertText');
    expect(sent).toEqual(['ab', 'c']);
  });

  it('keeps the on-screen keyboard events away from the terminal', () => {
    const terminal = vi.fn();
    for (const name of ['keydown', 'compositionstart', 'compositionend', 'input'])
      field.addEventListener(name, terminal);
    field.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Unidentified', keyCode: 229, bubbles: true }),
    );
    field.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
    field.dispatchEvent(new CompositionEvent('compositionend', { bubbles: true }));
    type('a', 'insertText');
    expect(terminal).not.toHaveBeenCalled();
  });

  it('deletes and breaks the line when the field has nothing to change', () => {
    for (const inputType of ['deleteContentBackward', 'insertLineBreak']) {
      const event = new InputEvent('beforeinput', { inputType, cancelable: true, bubbles: true });
      field.dispatchEvent(event);
      expect(event.defaultPrevented).toBe(true);
    }
    expect(sent).toEqual([DEL, '\r']);
  });

  it('forgets text the computer did not receive', () => {
    type('a', 'insertText');
    accept = false;
    type('ab', 'insertText');
    expect(field.value).toBe('a');
  });

  it('asks before sending dictation with several lines', () => {
    type('um\ndois', 'insertText');
    expect(reviewed).toEqual(['um\ndois']);
    expect(sent).toEqual([]);
  });

  it('leaves pasted text to the paste handler', () => {
    type('colado', 'insertFromPaste');
    expect(sent).toEqual([]);
    expect(field.value).toBe('');
  });
});
