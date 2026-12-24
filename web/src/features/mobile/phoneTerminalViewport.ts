import type { Terminal } from 'xterm';

/** Below this the letters of a 13 px terminal can no longer be read. */
export const READABLE_SCALE = 0.62;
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

/**
 * Shows a terminal at another computer's width: scales the drawing instead of
 * the grid, so looking at it never asks the program to change its layout.
 */
export class PhoneTerminalViewport {
  private scale = 0;
  private chosen = false;
  private carry = 0;
  private touch: { x: number; y: number; at: number } | null = null;
  private pinch: { distance: number; scale: number } | null = null;
  private velocity = 0;
  private frameRequest = 0;
  /** Typing uses the phone's own grid; there is nothing to zoom. */
  native = false;

  constructor(
    private readonly term: Terminal,
    private readonly frame: HTMLElement,
    private readonly stage: HTMLElement,
    private readonly host: HTMLElement,
    private readonly onScale: (whole: boolean) => void,
  ) {
    const options = { capture: true, passive: false } as const;
    frame.addEventListener('touchstart', this.start, options);
    frame.addEventListener('touchmove', this.move, options);
    frame.addEventListener('touchend', this.end, options);
    frame.addEventListener('touchcancel', this.end, options);
  }

  dispose(): void {
    cancelAnimationFrame(this.frameRequest);
    this.frame.removeEventListener('touchstart', this.start, true);
    this.frame.removeEventListener('touchmove', this.move, true);
    this.frame.removeEventListener('touchend', this.end, true);
    this.frame.removeEventListener('touchcancel', this.end, true);
  }

  layout(): void {
    if (this.native) {
      this.stage.style.cssText = '';
      this.host.style.cssText = '';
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
    this.onScale(this.scale <= fit + 0.001);
  }

  /** The same as pinching, for one finger and for assistive technology. */
  toggleWhole(whole: boolean): void {
    this.chosen = true;
    this.scale = whole ? 0 : Math.max(READABLE_SCALE, this.scale * 1.6);
    this.layout();
  }

  showEnd(): void {
    this.term.scrollToBottom();
    this.frame.scrollTop = this.frame.scrollHeight;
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
    this.frame.scrollLeft -= dx;
    const before = this.frame.scrollTop;
    this.frame.scrollTop -= dy;
    const left = -dy - (this.frame.scrollTop - before);
    const row = (this.host.offsetHeight / Math.max(1, this.term.rows)) * (this.scale || 1);
    this.carry += left / Math.max(1, row);
    const lines = Math.trunc(this.carry);
    if (lines !== 0) {
      this.carry -= lines;
      this.term.scrollLines(lines);
    }
  }

  private readonly start = (event: TouchEvent) => {
    event.stopPropagation();
    cancelAnimationFrame(this.frameRequest);
    this.velocity = 0;
    this.carry = 0;
    const [a, b] = event.touches;
    if (b && !this.native) {
      this.touch = null;
      this.pinch = {
        distance: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) || 1,
        scale: this.scale,
      };
      return;
    }
    this.pinch = null;
    this.touch = { x: a.clientX, y: a.clientY, at: event.timeStamp };
  };

  private readonly move = (event: TouchEvent) => {
    event.stopPropagation();
    event.preventDefault();
    const [a, b] = event.touches;
    if (this.pinch && b) {
      const distance = Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY);
      this.zoomTo(
        (this.pinch.scale * distance) / this.pinch.distance,
        (a.clientX + b.clientX) / 2,
        (a.clientY + b.clientY) / 2,
      );
      return;
    }
    if (!this.touch) return;
    const dy = a.clientY - this.touch.y;
    this.velocity = dy / Math.max(1, event.timeStamp - this.touch.at);
    this.pan(a.clientX - this.touch.x, dy);
    this.touch = { x: a.clientX, y: a.clientY, at: event.timeStamp };
  };

  private readonly end = (event: TouchEvent) => {
    event.stopPropagation();
    const pinched = this.pinch !== null;
    this.pinch = null;
    this.touch = null;
    if (pinched || event.touches.length > 0) return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const glide = () => {
      if (Math.abs(this.velocity) < 0.05) return;
      this.pan(0, this.velocity * 16);
      this.velocity *= 0.94;
      this.frameRequest = requestAnimationFrame(glide);
    };
    this.frameRequest = requestAnimationFrame(glide);
  };
}
