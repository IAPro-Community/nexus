import { isDesktopApp } from '../platform/wailsHost';
import { callController } from './nexTransport';

/** Pixels the pointer travels before a press on Nex becomes a drag. */
export const NEX_DRAG_THRESHOLD = 5;

export interface NexWindowDragPorts {
  /** Tells the shell that the person is moving Nex, which starts the drag. */
  start(): void;
}

/**
 * Nex is picked up by its body. A press that barely moves stays a click, and a
 * drag never ends as one.
 */
export class NexWindowDrag {
  private origin: { id: number; x: number; y: number } | null = null;
  private dragged = false;

  constructor(private readonly ports: NexWindowDragPorts) {}

  down(event: Pick<PointerEvent, 'pointerId' | 'button' | 'clientX' | 'clientY'>): void {
    this.dragged = false;
    this.origin =
      event.button === 0 ? { id: event.pointerId, x: event.clientX, y: event.clientY } : null;
  }

  /** True once, when the press turns into a drag. */
  move(event: Pick<PointerEvent, 'pointerId' | 'buttons' | 'clientX' | 'clientY'>): boolean {
    const { origin } = this;
    if (!origin || origin.id !== event.pointerId) return false;
    // The window took the pointer over: the release never reached the page.
    if (event.buttons === 0) {
      this.origin = null;
      return false;
    }
    if (Math.hypot(event.clientX - origin.x, event.clientY - origin.y) < NEX_DRAG_THRESHOLD) {
      return false;
    }
    this.origin = null;
    this.dragged = true;
    this.ports.start();
    return true;
  }

  up(): void {
    this.origin = null;
  }

  /** Whether the click that follows a press belongs to a drag. */
  consumeClick(): boolean {
    const { dragged } = this;
    this.dragged = false;
    return dragged;
  }
}

/** For the handle, whose drag the runtime starts by itself. */
export function announceNexDrag(): void {
  if (isDesktopApp()) void callController<boolean>('BeginUserMove').catch(() => undefined);
}

export const nexDesktopDragPorts: NexWindowDragPorts = {
  start() {
    if (!isDesktopApp()) return;
    void callController<boolean>('BeginUserMove')
      .then(async (pageStarts) => {
        if (!pageStarts) return;
        const { System } = await import('@wailsio/runtime');
        System.invoke('wails:drag');
      })
      .catch(() => undefined);
  },
};
