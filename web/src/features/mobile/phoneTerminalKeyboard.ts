/**
 * Turns what an on-screen keyboard does to a text field into terminal input.
 *
 * Phone keyboards compose, correct and recompose words; guessing each keystroke
 * loses and repeats letters. The field holds what the terminal already got, and
 * only the difference is sent: erase what changed, then type the new end.
 */
const DEL = '\x7f';
/** The code every on-screen keyboard reports while it is writing. */
const COMPOSING_KEY = 229;
const MODIFIERS = new Set(['Shift', 'Control', 'Alt', 'Meta', 'CapsLock']);

/** Returns false when the text did not leave the phone. */
export type PhoneKeyboardSend = (data: string) => boolean | void;

export function connectPhoneKeyboard(
  field: HTMLTextAreaElement,
  host: HTMLElement,
  send: PhoneKeyboardSend,
  reviewPaste: (text: string) => void,
) {
  let known = '';
  // While a real key is down the terminal sends its text, even though the
  // browser may also write it into the field.
  let realKey = false;
  const forget = () => {
    known = '';
    field.value = '';
  };

  const sync = () => {
    const before = Array.from(known);
    const after = Array.from(field.value);
    let same = 0;
    while (same < before.length && same < after.length && before[same] === after[same]) same += 1;
    const added = after.slice(same).join('');
    if (/[\r\n]/.test(added)) {
      field.value = known;
      reviewPaste(added);
      return;
    }
    const data = DEL.repeat(before.length - same) + added;
    if (!data) return;
    const previous = known;
    // Set first: sending may call forget().
    known = field.value;
    if (send(data) === false) {
      known = previous;
      field.value = previous;
    }
  };

  // Capture on the parent keeps the terminal's own guessing away from these.
  const listeners: Record<string, (event: Event) => void> = {
    keydown: (event) => {
      const key = event as KeyboardEvent;
      realKey = key.keyCode !== COMPOSING_KEY && !MODIFIERS.has(key.key);
      if (key.keyCode === COMPOSING_KEY) event.stopPropagation();
      // A real key changes the line in ways the field cannot know.
      else if (realKey) forget();
    },
    keyup: (event) => {
      realKey = false;
      if ((event as KeyboardEvent).keyCode === COMPOSING_KEY) event.stopPropagation();
    },
    compositionstart: (event) => {
      realKey = false;
      event.stopPropagation();
    },
    compositionupdate: (event) => event.stopPropagation(),
    compositionend: (event) => event.stopPropagation(),
    beforeinput: (event) => {
      const input = event as InputEvent;
      // The terminal empties or fills the field on its own now and then.
      if (field.value !== known) known = field.value;
      if (!input.cancelable || input.defaultPrevented || input.isComposing) return;
      const lineBreak =
        input.inputType === 'insertParagraph' || input.inputType === 'insertLineBreak';
      let sequence = '';
      if (lineBreak) sequence = '\r';
      else if (input.inputType === 'deleteContentForward') sequence = '\x1b[3~';
      else if (input.inputType === 'deleteContentBackward' && !field.value) sequence = DEL;
      if (!sequence) return;
      input.preventDefault();
      if (lineBreak) forget();
      send(sequence);
    },
    input: (event) => {
      if (realKey) {
        forget();
        return;
      }
      event.stopPropagation();
      const type = (event as InputEvent).inputType;
      if (type === 'insertFromPaste' || type === 'insertFromDrop') forget();
      else sync();
    },
    focusout: () => {
      realKey = false;
      forget();
    },
  };
  for (const [name, listener] of Object.entries(listeners))
    host.addEventListener(name, listener, true);
  forget();

  return {
    /** Call after anything else writes to the terminal. */
    forget,
    dispose: () => {
      for (const [name, listener] of Object.entries(listeners))
        host.removeEventListener(name, listener, true);
    },
  };
}
