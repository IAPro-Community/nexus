import type { Terminal } from 'xterm';
import { isEditing, isKeyboardOpen } from '../../shared/useVisibleViewport';

/** Below this the letters of a 13 px terminal can no longer be read. */
export const READABLE_SCALE = 0.62;
/** Below this distance a touch counts as a tap/long-press instead of a pan. */
export const TAP_DEADZONE_PX = 8;
const MAX_SCALE = 2;

export function fitScale(frameWidth: number, contentWidth: number): number {
  return contentWidth > 0 ? Math.min(1, frameWidth / contentWidth) : 1;
}

/** Whole width when it stays readable; otherwise readable, scrolling sideways. */
export function initialScale(frameWidth: number, contentWidth: number): number {
  return Math.max(fitScale(frameWidth, contentWidth), READABLE_SCALE);
}

export function clampScale(scale: number, fit: number): number {
  return Math.min(MAX_SCALE, Math.max(fit, scale));
}

export interface Grid {
  cols: number;
  rows: number;
}

/**
 * The grid to use while writing. Resizing a program makes it draw everything
 * again, which repeats text, so the keyboard coming and going keeps the grid.
 */
export function typingGrid(current: Grid | null, next: Grid, keyboardOpen: boolean): Grid {
  if (!keyboardOpen || !current || current.cols !== next.cols) return next;
  return { cols: next.cols, rows: Math.max(current.rows, next.rows) };
}

/** Where to scroll so the last written line shows without losing the cursor. */
export function followTop(cursor: number, last: number, cell: number, height: number): number {
  return Math.min(cursor * cell, Math.max(0, (last + 1) * cell - height));
}

/** Tells whether the on-screen keyboard is taking part of the screen. */
export function keyboardWatcher(view: Window = window): () => boolean {
  let width = 0;
  let tallest = 0;
  const open = () => {
    const visible = view.visualViewport;
    const current = visible?.width ?? view.innerWidth;
    const height = visible?.height ?? view.innerHeight;
    if (Math.abs(current - width) > 1) {
      width = current;
      tallest = height;
    }
    tallest = Math.max(tallest, height);
    return isKeyboardOpen(tallest, height, isEditing());
  };
  open();
  return open;
}

/** Reads selected text or visible viewport lines (joining wrapped lines) for copying on mobile. */
export function readTerminalCopyText(term: Terminal | null | undefined): string {
  if (!term) return '';
  const selected = term.getSelection?.() ?? '';
  if (selected.trim()) return selected;
  const buf = term.buffer?.active;
  if (!buf) return '';
  const lines: string[] = [];
  const end = Math.min(buf.length, buf.viewportY + term.rows);
  for (let row = buf.viewportY; row < end; row += 1) {
    const line = buf.getLine(row);
    if (!line) continue;
    const text = line.translateToString(true);
    if (line.isWrapped && lines.length > 0) {
      lines[lines.length - 1] += text;
    } else {
      lines.push(text);
    }
  }
  while (lines.length > 0 && lines[lines.length - 1].trim() === '') lines.pop();
  return lines.join('\n');
}

/** Reads up to the last `maxLines` scrollback rows (joining wrapped lines) for reading & copying. */
export function readTerminalScrollbackLines(
  term: Terminal | null | undefined,
  maxLines = 500,
): string[] {
  if (!term) return [];
  const buf = term.buffer?.active;
  if (!buf || buf.length <= 0) return [];
  const lines: string[] = [];
  const start = Math.max(0, buf.length - Math.max(1, maxLines));
  for (let row = start; row < buf.length; row += 1) {
    const line = buf.getLine(row);
    if (!line) continue;
    const text = line.translateToString(true);
    if (line.isWrapped && lines.length > 0) {
      lines[lines.length - 1] += text;
    } else {
      lines.push(text);
    }
  }
  while (lines.length > 0 && lines[lines.length - 1].trim() === '') lines.pop();
  return lines;
}

/**
 * Shows a terminal at another computer's width: scales the drawing instead of
 * the grid, so looking at it never asks the program to change its layout.
 */
export class PhoneTerminalViewport {
  private scale = 0;
  private chosen = false;
  private carry = 0;
  private touch: { x: number; y: number; startX: number; startY: number; at: number } | null = null;
  private moved = false;
  private scrolledAway = false;
  private pinch: { distance: number; scale: number } | null = null;
  private velocity = 0;
  private frameRequest = 0;
  private readonly scrollSub?: { dispose: () => void };
  private readonly writeSub?: { dispose: () => void };
  /** The person scrolled away; output no longer moves the view. */
  private panned = false;
  /** Typing uses the phone's own grid; there is nothing to zoom. */
  native = false;

  constructor(
    private readonly term: Terminal,
    private readonly frame: HTMLElement,
    private readonly stage: HTMLElement,
    private readonly host: HTMLElement,
    private readonly onScale: (whole: boolean, canZoom?: boolean) => void,
    private readonly onTap?: () => void,
    private readonly onScrollAway?: (away: boolean) => void,
    private readonly onAlternateScroll?: (lines: number) => boolean,
  ) {
    const options = { capture: true, passive: false } as const;
    frame.addEventListener('touchstart', this.start, options);
    frame.addEventListener('touchmove', this.move, options);
    frame.addEventListener('touchend', this.end, options);
    frame.addEventListener('touchcancel', this.end, options);
    frame.addEventListener('wheel', this.wheel, { passive: false });
    if (typeof term.onScroll === 'function') {
      this.scrollSub = term.onScroll(() => this.reportScroll());
    }
    if (typeof term.onWriteParsed === 'function') {
      this.writeSub = term.onWriteParsed(() => {
        if (this.native && !this.panned) this.frame.scrollTop = this.followTarget();
      });
    }
  }

  dispose(): void {
    cancelAnimationFrame(this.frameRequest);
    this.scrollSub?.dispose();
    this.writeSub?.dispose();
    this.frame.removeEventListener('touchstart', this.start, true);
    this.frame.removeEventListener('touchmove', this.move, true);
    this.frame.removeEventListener('touchend', this.end, true);
    this.frame.removeEventListener('touchcancel', this.end, true);
    this.frame.removeEventListener('wheel', this.wheel);
  }

  layout(): void {
    if (this.native) {
      this.scale = 1;
      this.stage.style.cssText = '';
      this.host.style.cssText = '';
      this.onScale(true, false);
      return;
    }
    const screen = this.host.querySelector<HTMLElement>('.xterm-screen');
    if (!screen || !this.frame.clientWidth) return;
    const { offsetWidth: width, offsetHeight: height } = screen;
    const fit = fitScale(this.frame.clientWidth, width);
    if (!this.chosen) this.scale = initialScale(this.frame.clientWidth, width);
    this.scale = clampScale(this.scale, fit);
    this.host.style.width = `${width}px`;
    this.host.style.height = `${height}px`;
    this.host.style.transform = `scale(${this.scale})`;
    this.stage.style.width = `${width * this.scale}px`;
    this.stage.style.height = `${height * this.scale}px`;
    this.onScale(this.scale <= fit + 0.001, fit < 0.99);
  }

  /** While writing, a grid taller than the screen scrolls to the cursor. */
  fitGrid(): void {
    const screen = this.host.querySelector<HTMLElement>('.xterm-screen');
    if (!this.native || !screen) return;
    if (screen.offsetHeight > this.frame.clientHeight + 1) {
      this.host.style.height = `${screen.offsetHeight}px`;
      this.stage.style.height = `${screen.offsetHeight}px`;
    }
    this.showEnd();
  }

  private followTarget(): number {
    const screen = this.host.querySelector<HTMLElement>('.xterm-screen');
    const buffer = this.term.buffer?.active;
    if (!screen || !buffer || screen.offsetHeight <= this.frame.clientHeight) return 0;
    let last = this.term.rows - 1;
    while (last > buffer.cursorY && !buffer.getLine(buffer.baseY + last)?.translateToString(true))
      last -= 1;
    return followTop(
      buffer.cursorY,
      last,
      screen.offsetHeight / this.term.rows,
      this.frame.clientHeight,
    );
  }

  /** The same as pinching, for one finger and for assistive technology. */
  toggleWhole(whole: boolean): void {
    this.chosen = true;
    this.scale = whole ? 0 : Math.max(READABLE_SCALE, this.scale * 1.6);
    this.layout();
  }

  isScrolledUp(): boolean {
    const buf = this.term.buffer?.active;
    const bufferUp = buf ? buf.baseY - buf.viewportY > 1 : false;
    const end = this.native
      ? this.followTarget()
      : this.frame.scrollHeight - this.frame.clientHeight;
    return bufferUp || end - this.frame.scrollTop > 24;
  }

  private reportScroll(): void {
    const away = this.isScrolledUp();
    if (away === this.scrolledAway) return;
    this.scrolledAway = away;
    this.onScrollAway?.(away);
  }

  showEnd(): void {
    this.panned = false;
    this.term.scrollToBottom();
    this.frame.scrollTop = this.native ? this.followTarget() : this.frame.scrollHeight;
    this.reportScroll();
  }

  isAlternateOrMouseMode(): boolean {
    if (this.term.buffer?.active?.type === 'alternate') return true;
    const tracking = this.term.modes?.mouseTrackingMode;
    return Boolean(tracking && tracking !== 'none');
  }

  scrollPage(direction: -1 | 1): boolean {
    if (this.isAlternateOrMouseMode()) {
      return Boolean(this.onAlternateScroll?.(direction * 5));
    }
    if (typeof this.term.scrollPages === 'function') {
      this.term.scrollPages(direction);
    } else {
      this.term.scrollLines(direction * Math.max(1, this.term.rows - 2));
    }
    this.reportScroll();
    return true;
  }

  private zoomTo(scale: number, x: number, y: number): void {
    const box = this.frame.getBoundingClientRect();
    const before = this.scale;
    const left = (this.frame.scrollLeft + x - box.left) / before;
    const top = (this.frame.scrollTop + y - box.top) / before;
    this.chosen = true;
    this.scale = scale;
    this.layout();
    this.frame.scrollLeft = left * this.scale - (x - box.left);
    this.frame.scrollTop = top * this.scale - (y - box.top);
  }

  /** Moves the drawing first and, at its edge, the terminal's history. */
  private pan(dx: number, dy: number): void {
    this.panned = true;
    this.frame.scrollLeft -= dx;
    const before = this.frame.scrollTop;
    this.frame.scrollTop -= dy;
    const left = -dy - (this.frame.scrollTop - before);
    const row =
      (this.host.offsetHeight / Math.max(1, this.term.rows)) * (this.native ? 1 : this.scale || 1);
    this.carry += left / Math.max(1, row);
    const lines = Math.trunc(this.carry);
    if (lines !== 0) {
      this.carry -= lines;
      if (this.isAlternateOrMouseMode()) {
        this.onAlternateScroll?.(lines);
      } else {
        this.term.scrollLines(lines);
      }
    }
    this.reportScroll();
  }

  private readonly wheel = (event: WheelEvent) => {
    if (event.ctrlKey || event.metaKey) return;
    if (event.deltaX === 0 && event.deltaY === 0) return;
    event.preventDefault();
    this.pan(-event.deltaX, -event.deltaY);
  };

  private readonly start = (event: TouchEvent) => {
    cancelAnimationFrame(this.frameRequest);
    this.velocity = 0;
    this.carry = 0;
    this.moved = false;
    const [a, b] = event.touches;
    if (b && !this.native) {
      event.stopPropagation();
      this.touch = null;
      this.pinch = {
        distance: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) || 1,
        scale: this.scale,
      };
      return;
    }
    this.pinch = null;
    if (!a) {
      this.touch = null;
      return;
    }
    this.touch = {
      x: a.clientX,
      y: a.clientY,
      startX: a.clientX,
      startY: a.clientY,
      at: event.timeStamp,
    };
  };

  private readonly move = (event: TouchEvent) => {
    const [a, b] = event.touches;
    if (this.pinch && b) {
      event.stopPropagation();
      event.preventDefault();
      const distance = Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY);
      this.zoomTo(
        (this.pinch.scale * distance) / this.pinch.distance,
        (a.clientX + b.clientX) / 2,
        (a.clientY + b.clientY) / 2,
      );
      return;
    }
    if (!this.touch || !a) return;
    if (!this.moved) {
      if (
        Math.hypot(a.clientX - this.touch.startX, a.clientY - this.touch.startY) < TAP_DEADZONE_PX
      ) {
        return;
      }
      this.moved = true;
    }
    event.stopPropagation();
    event.preventDefault();
    const dy = a.clientY - this.touch.y;
    this.velocity = dy / Math.max(1, event.timeStamp - this.touch.at);
    this.pan(a.clientX - this.touch.x, dy);
    this.touch = { ...this.touch, x: a.clientX, y: a.clientY, at: event.timeStamp };
  };

  private readonly end = (event: TouchEvent) => {
    const pinched = this.pinch !== null;
    const hadTouch = this.touch !== null;
    const wasTap = !pinched && hadTouch && !this.moved && event.touches.length === 0;
    this.pinch = null;
    this.touch = null;
    this.moved = false;
    if (wasTap) {
      if (event.type === 'touchend') this.onTap?.();
      return;
    }
    event.stopPropagation();
    if (pinched || event.touches.length > 0) return;
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches) return;
    const glide = () => {
      if (Math.abs(this.velocity) < 0.05) return;
      this.pan(0, this.velocity * 16);
      this.velocity *= 0.94;
      this.frameRequest = requestAnimationFrame(glide);
    };
    this.frameRequest = requestAnimationFrame(glide);
  };
}
