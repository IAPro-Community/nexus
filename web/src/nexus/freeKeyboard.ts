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

const NOT_TYPING = new Set([
  'Shift',
  'Control',
  'Alt',
  'AltGraph',
  'Meta',
  'CapsLock',
  'Tab',
  'PageUp',
  'PageDown',
  'Insert',
  'PrintScreen',
  'ContextMenu',
]);
const ZOOM = new Set(['+', '-', '=', '0']);

interface KeyPress {
  key: string;
  ctrlKey?: boolean;
  shiftKey?: boolean;
  altKey?: boolean;
  metaKey?: boolean;
}

/**
 * Whether a key press means to write. Moving around the page, copying and
 * zooming are what someone watching does, so they take no keyboard.
 */
export function isTypingKey(event: KeyPress): boolean {
  if (NOT_TYPING.has(event.key) || /^F\d{1,2}$/.test(event.key)) return false;
  if (event.metaKey) return false;
  if (!event.ctrlKey || event.altKey) return true;
  return !event.shiftKey && !ZOOM.has(event.key);
}
