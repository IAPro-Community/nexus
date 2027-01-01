/**
 * A terminal opened to watch takes no keyboard. When nobody holds it, typing is
 * what asks for it, and what was typed waits until it is granted.
 */
export class FreeKeyboard {
  private available = false;
  private wanted = false;
  private asked = false;
  private waiting = '';

  constructor(private readonly ask: () => void) {}

  get isFree(): boolean {
    return this.available;
  }

  /** Nobody holds the keyboard. The server may say so more than once. */
  free(): void {
    if (!this.available) this.asked = false;
    this.available = true;
    if (this.wanted) this.request();
  }

  /** The person pressed a key, pasted or composed text while it was free. */
  intend(): void {
    if (!this.available) return;
    this.wanted = true;
    this.request();
  }

  /** Keeps data typed while the request is on its way. */
  hold(data: string): boolean {
    if (!this.available || !this.asked) return false;
    this.waiting += data;
    return true;
  }

  /** The keyboard is ours: returns what waited for it. */
  granted(): string {
    const typed = this.waiting;
    this.forget();
    this.wanted = true;
    return typed;
  }

  /** Somebody else holds it: nothing typed here may be sent later. */
  taken(): void {
    this.forget();
    this.wanted = false;
  }

  /** The connection dropped: what waited is lost, the wish to type is not. */
  disconnected(): void {
    this.forget();
  }

  private forget(): void {
    this.available = false;
    this.asked = false;
    this.waiting = '';
  }

  private request(): void {
    if (this.asked) return;
    this.asked = true;
    this.ask();
  }
}

const MODIFIERS = new Set(['Shift', 'Control', 'Alt', 'AltGraph', 'Meta', 'CapsLock']);

/** Whether a key press writes to the terminal: anything but a modifier on its own. */
export function isTypingKey(event: { key: string }): boolean {
  return !MODIFIERS.has(event.key);
}
