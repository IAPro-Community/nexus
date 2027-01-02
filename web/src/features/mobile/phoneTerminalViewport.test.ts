// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import type { Terminal } from 'xterm';
import {
  PhoneTerminalViewport,
  READABLE_SCALE,
  TAP_DEADZONE_PX,
  clampScale,
  fitScale,
  followTop,
  initialScale,
  keyboardWatcher,
  typingGrid,
  readTerminalCopyText,
  readTerminalScrollbackLines,
} from './phoneTerminalViewport';

describe('terminal drawn on a phone', () => {
  it('fits narrow terminals and keeps wide ones readable', () => {
    expect(initialScale(390, 500)).toBeCloseTo(0.78);
    expect(initialScale(390, 1500)).toBe(READABLE_SCALE);
    expect(initialScale(390, 300)).toBe(1);
  });
  it('zooms from the whole width up to a limit', () => {
    const fit = fitScale(390, 1500);
    expect(clampScale(0, fit)).toBe(fit);
    expect(clampScale(9, fit)).toBe(2);
  });

  const touchEvent = (type: string, x: number, y: number, active = true) => {
    const event = new Event(type, { cancelable: true, bubbles: true }) as TouchEvent;
    const list = active ? [{ clientX: x, clientY: y }] : [];
    Object.defineProperty(event, 'touches', { value: list });
    Object.defineProperty(event, 'timeStamp', { value: Date.now() });
    return event;
  };

  it('treats small touch jitter as a tap without blocking focus or selection', () => {
    const frame = document.createElement('div');
    const stage = document.createElement('div');
    const host = document.createElement('div');
    const onTap = vi.fn();
    const term = {
      rows: 24,
      buffer: { active: { baseY: 0, viewportY: 0 } },
      scrollLines: vi.fn(),
      scrollToBottom: vi.fn(),
    } as unknown as Terminal;
    const viewport = new PhoneTerminalViewport(term, frame, stage, host, vi.fn(), onTap);

    frame.dispatchEvent(touchEvent('touchstart', 50, 50));
    const tinyMove = touchEvent('touchmove', 50 + TAP_DEADZONE_PX - 2, 50);
    frame.dispatchEvent(tinyMove);
    frame.dispatchEvent(touchEvent('touchend', 50 + TAP_DEADZONE_PX - 2, 50, false));

    expect(tinyMove.defaultPrevented).toBe(false);
    expect(onTap).toHaveBeenCalledOnce();
    viewport.dispose();
  });

  it('prevents default and skips onTap once touch movement crosses deadzone', () => {
    const frame = document.createElement('div');
    const stage = document.createElement('div');
    const host = document.createElement('div');
    const onTap = vi.fn();
    const term = {
      rows: 24,
      buffer: { active: { baseY: 0, viewportY: 0 } },
      scrollLines: vi.fn(),
      scrollToBottom: vi.fn(),
    } as unknown as Terminal;
    const viewport = new PhoneTerminalViewport(term, frame, stage, host, vi.fn(), onTap);

    frame.dispatchEvent(touchEvent('touchstart', 50, 50));
    const dragMove = touchEvent('touchmove', 50, 50 + TAP_DEADZONE_PX + 10);
    frame.dispatchEvent(dragMove);
    frame.dispatchEvent(touchEvent('touchend', 50, 50 + TAP_DEADZONE_PX + 10, false));

    expect(dragMove.defaultPrevented).toBe(true);
    expect(onTap).not.toHaveBeenCalled();
    viewport.dispose();
  });

  it('reports scroll-away state and resets on showEnd', () => {
    const frame = document.createElement('div');
    const stage = document.createElement('div');
    const host = document.createElement('div');
    const onScrollAway = vi.fn();
    let scrollListener: (() => void) | undefined;
    const active = { baseY: 20, viewportY: 10 };
    const term = {
      rows: 24,
      buffer: { active },
      onScroll: (cb: () => void) => {
        scrollListener = cb;
        return { dispose: vi.fn() };
      },
      scrollLines: vi.fn(),
      scrollToBottom: vi.fn(() => {
        active.viewportY = active.baseY;
      }),
    } as unknown as Terminal;
    const viewport = new PhoneTerminalViewport(
      term,
      frame,
      stage,
      host,
      vi.fn(),
      undefined,
      onScrollAway,
    );

    scrollListener?.();
    expect(onScrollAway).toHaveBeenLastCalledWith(true);
    viewport.showEnd();
    expect(onScrollAway).toHaveBeenLastCalledWith(false);
    viewport.dispose();
  });

  it('delegates pan and scrollPage to onAlternateScroll in alternate screen or mouse tracking', () => {
    const frame = document.createElement('div');
    Object.defineProperty(frame, 'scrollTop', { get: () => 0, set: () => undefined });
    const stage = document.createElement('div');
    const host = document.createElement('div');
    Object.defineProperty(host, 'offsetHeight', { value: 240, configurable: true });
    const onAlt = vi.fn(() => true);
    const scrollLines = vi.fn();
    const term = {
      rows: 24,
      buffer: { active: { type: 'alternate', baseY: 0, viewportY: 0 } },
      modes: { mouseTrackingMode: 'none' },
      scrollLines,
      scrollToBottom: vi.fn(),
    } as unknown as Terminal;
    const viewport = new PhoneTerminalViewport(
      term,
      frame,
      stage,
      host,
      vi.fn(),
      undefined,
      undefined,
      onAlt,
    );
    viewport.native = true;
    viewport.layout();

    frame.dispatchEvent(touchEvent('touchstart', 50, 100));
    frame.dispatchEvent(touchEvent('touchmove', 50, 140));
    frame.dispatchEvent(touchEvent('touchend', 50, 140, false));
    expect(scrollLines).not.toHaveBeenCalled();
    expect(onAlt).toHaveBeenCalledWith(-4);

    onAlt.mockClear();
    expect(viewport.scrollPage(-1)).toBe(true);
    expect(onAlt).toHaveBeenCalledWith(-5);
    viewport.dispose();
  });

  it('scrolls normal buffer with wheel and scrollPage and resets scale when native', () => {
    const frame = document.createElement('div');
    Object.defineProperty(frame, 'scrollTop', { get: () => 0, set: () => undefined });
    const stage = document.createElement('div');
    const host = document.createElement('div');
    const screen = document.createElement('div');
    screen.className = 'xterm-screen';
    Object.defineProperty(screen, 'offsetWidth', { value: 1000, configurable: true });
    Object.defineProperty(screen, 'offsetHeight', { value: 240, configurable: true });
    host.appendChild(screen);
    Object.defineProperty(frame, 'clientWidth', { value: 390, configurable: true });
    Object.defineProperty(host, 'offsetHeight', { value: 240, configurable: true });
    const scrollLines = vi.fn();
    const scrollPages = vi.fn();
    const onScale = vi.fn();
    const term = {
      rows: 24,
      buffer: { active: { type: 'normal', baseY: 50, viewportY: 50 } },
      modes: { mouseTrackingMode: 'none' },
      scrollLines,
      scrollPages,
      scrollToBottom: vi.fn(),
    } as unknown as Terminal;
    const viewport = new PhoneTerminalViewport(term, frame, stage, host, onScale);

    viewport.layout();
    expect(onScale).toHaveBeenLastCalledWith(false, true);

    viewport.native = true;
    viewport.layout();
    expect(onScale).toHaveBeenLastCalledWith(true, false);

    const wheelEvent = new Event('wheel', { cancelable: true, bubbles: true }) as WheelEvent;
    Object.defineProperty(wheelEvent, 'deltaX', { value: 0 });
    Object.defineProperty(wheelEvent, 'deltaY', { value: -50 });
    frame.dispatchEvent(wheelEvent);
    expect(wheelEvent.defaultPrevented).toBe(true);
    expect(scrollLines).toHaveBeenCalledWith(-5);

    expect(viewport.scrollPage(-1)).toBe(true);
    expect(scrollPages).toHaveBeenCalledWith(-1);
    viewport.dispose();
  });

  describe('readTerminalCopyText', () => {
    it('returns empty string for null or empty terminal', () => {
      expect(readTerminalCopyText(null)).toBe('');
      expect(readTerminalCopyText(undefined)).toBe('');
      expect(readTerminalCopyText({ rows: 4 } as unknown as Terminal)).toBe('');
    });

    it('prefers active selection when non-blank', () => {
      const term = {
        rows: 4,
        getSelection: () => 'selected output',
        buffer: { active: { viewportY: 0, length: 0, getLine: () => undefined } },
      } as unknown as Terminal;
      expect(readTerminalCopyText(term)).toBe('selected output');
    });

    it('reads visible viewport rows, joins wrapped lines, and trims trailing blanks', () => {
      const rows = [
        { text: 'skipped scrollback', isWrapped: false },
        { text: 'first line', isWrapped: false },
        { text: 'wrapped part', isWrapped: true },
        { text: 'second line', isWrapped: false },
        { text: '   ', isWrapped: false },
        { text: 'below viewport', isWrapped: false },
      ];
      const term = {
        rows: 4,
        getSelection: () => '   ',
        buffer: {
          active: {
            viewportY: 1,
            length: rows.length,
            getLine: (index: number) =>
              rows[index]
                ? {
                    isWrapped: rows[index].isWrapped,
                    translateToString: () => rows[index].text,
                  }
                : undefined,
          },
        },
      } as unknown as Terminal;
      expect(readTerminalCopyText(term)).toBe('first linewrapped part\nsecond line');
    });
  });

  describe('readTerminalScrollbackLines', () => {
    it('returns the last maxLines joined logical lines without trailing blanks', () => {
      const rows = [
        { text: 'oldest', isWrapped: false },
        { text: 'line A', isWrapped: false },
        { text: ' cont', isWrapped: true },
        { text: 'line B', isWrapped: false },
        { text: '   ', isWrapped: false },
      ];
      const term = {
        rows: 3,
        buffer: {
          active: {
            length: rows.length,
            getLine: (index: number) =>
              rows[index]
                ? {
                    isWrapped: rows[index].isWrapped,
                    translateToString: () => rows[index].text,
                  }
                : undefined,
          },
        },
      } as unknown as Terminal;
      expect(readTerminalScrollbackLines(term, 4)).toEqual(['line A cont', 'line B']);
      expect(readTerminalScrollbackLines(null)).toEqual([]);
    });
  });

  it('keeps the program size while the keyboard covers part of the screen', () => {
    const full = { cols: 48, rows: 32 };
    expect(typingGrid(null, full, false)).toEqual(full);
    expect(typingGrid(full, { cols: 48, rows: 19 }, true)).toEqual(full);
    // Closing a panel or turning the phone is a real change.
    expect(typingGrid(full, { cols: 48, rows: 28 }, false)).toEqual({ cols: 48, rows: 28 });
    expect(typingGrid(full, { cols: 90, rows: 14 }, true)).toEqual({ cols: 90, rows: 14 });
  });

  it('keeps the cursor line in the part that can be seen', () => {
    // A fresh shell writes at the top: stay there.
    expect(followTop(1, 1, 10, 200)).toBe(0);
    // A program that draws down to the last row shows its bottom.
    expect(followTop(29, 31, 10, 200)).toBe(120);
    // Never scroll the cursor itself out of view.
    expect(followTop(2, 31, 10, 200)).toBe(20);
  });

  it('notices the keyboard by the height it takes while writing', () => {
    const viewport = { width: 390, height: 760 };
    const field = document.createElement('textarea');
    document.body.appendChild(field);
    const open = keyboardWatcher({ visualViewport: viewport } as unknown as Window);
    expect(open()).toBe(false);
    field.focus();
    viewport.height = 420;
    expect(open()).toBe(true);
    // Turned sideways, the new height is the new normal.
    viewport.width = 760;
    viewport.height = 390;
    expect(open()).toBe(false);
    field.remove();
  });
});
