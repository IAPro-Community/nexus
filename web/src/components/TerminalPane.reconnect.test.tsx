// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../i18n';

const terminal = vi.hoisted(() => ({
  paste: vi.fn(),
  focus: vi.fn(),
  scrollToBottom: vi.fn(),
  write: vi.fn(),
  options: { disableStdin: true },
  buffer: { active: { viewportY: 0, baseY: 0 } },
  cols: 80,
  rows: 24,
  onData: vi.fn(() => ({ dispose: vi.fn() })),
  onScroll: vi.fn(() => ({ dispose: vi.fn() })),
  onTitleChange: vi.fn(() => ({ dispose: vi.fn() })),
}));
const sizes = vi.hoisted(() => [] as number[]);
const server = vi.hoisted(() => vi.fn());
vi.mock('../nexus/terminalFactory', () => ({
  createTerminalBundle: ({ fontSize }: { fontSize: number }) => ({
    ...(sizes.push(fontSize), {}),
    term: terminal,
    fit: { fit: vi.fn() },
    search: { findNext: vi.fn(), findPrevious: vi.fn(), clearDecorations: vi.fn() },
    dispose: vi.fn(),
  }),
}));
vi.mock('../nexus/terminalFitController', () => ({
  createTerminalFitController: () => ({
    start: vi.fn(),
    fitAndResize: vi.fn(),
    scheduleRedrawPulse: vi.fn(),
    resetLastSentSize: vi.fn(),
    dispose: vi.fn(),
  }),
}));
vi.mock('./terminalPaneResize', () => ({ observeTerminalPaneResize: () => vi.fn() }));
vi.mock('../workspace/PtyLiveChromeContext', () => ({ usePtyLiveChromeOptional: () => undefined }));
vi.mock('../features/voice/VoiceCaptureButton', () => ({ VoiceCaptureButton: () => null }));
vi.mock('../nexus/TerminalActionDialog', () => ({ TerminalActionDialog: () => null }));

import { TerminalPane } from './TerminalPane';
import { storeTerminalFontSize } from '../nexus/terminalSettings';

class Socket {
  static OPEN = 1;
  static last: Socket;
  static made = 0;
  readyState = 1;
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  send = vi.fn();
  close = vi.fn();
  onclose: (() => void) | null = null;
  constructor() {
    Socket.last = this;
    Socket.made += 1;
  }
}

let host: HTMLDivElement;
let root: Root;
const drop = async (ms: number) => {
  await act(async () => Socket.last.onclose?.());
  await act(async () => vi.advanceTimersByTimeAsync(ms));
};
const live = () =>
  act(async () => {
    Socket.last.onopen?.();
    Socket.last.onmessage?.({ data: JSON.stringify({ type: 'lease', role: 'CONTROL' }) });
    Socket.last.onmessage?.({ data: JSON.stringify({ type: 'replay_complete' }) });
  });

beforeEach(async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  vi.useFakeTimers();
  Socket.made = 0;
  sizes.length = 0;
  localStorage.clear();
  vi.stubGlobal('WebSocket', Socket);
  server.mockReset().mockResolvedValue({ status: 200 });
  vi.stubGlobal('fetch', server);
  terminal.focus.mockReset();
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
  await act(async () => root.render(<TerminalPane runtimeId="r" provider="codex" profile="p" />));
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('TerminalPane after the connection drops', () => {
  it('comes back by itself and does not claim the process stopped', async () => {
    await live();
    await act(async () => Socket.last.onclose?.());
    expect(host.textContent).not.toContain(i18n.t('terminal.hostNotRunning'));
    expect(host.textContent).toContain(i18n.t('terminal.connectionLost'));
    await act(async () => vi.advanceTimersByTimeAsync(500));
    expect(Socket.made).toBe(2);
  });

  it('keeps trying for a terminal that was live, and tries at once when the network returns', async () => {
    await live();
    for (let attempt = 0; attempt < 8; attempt += 1) await drop(16_000);
    expect(Socket.made).toBe(9);
    await act(async () => Socket.last.onclose?.());
    await act(async () => {
      window.dispatchEvent(new Event('online'));
    });
    expect(Socket.made).toBe(10);
  });

  it('keeps the chosen text size in the terminal rebuilt by a reconnection', async () => {
    await live();
    await act(async () => {
      storeTerminalFontSize(19);
    });
    await drop(500);
    expect(sizes.at(-1)).toBe(19);
  });

  it('stops after a few attempts when the terminal never attached', async () => {
    for (let attempt = 0; attempt < 8; attempt += 1) await drop(16_000);
    expect(Socket.made).toBe(6);
  });

  it('keeps the last screen while the computer does not answer', async () => {
    await live();
    server.mockRejectedValue(new TypeError('offline'));
    await drop(60_000);
    expect(Socket.made).toBe(1);
    expect(sizes).toHaveLength(1);
    server.mockResolvedValue({ status: 200 });
    await act(async () => vi.advanceTimersByTimeAsync(16_000));
    expect(Socket.made).toBe(2);
  });

  it('does not take the keyboard from another field when it comes back', async () => {
    await live();
    const field = document.body.appendChild(document.createElement('input'));
    field.focus();
    await drop(500);
    terminal.focus.mockReset();
    await act(async () => Socket.last.onopen?.());
    expect(terminal.focus).not.toHaveBeenCalled();
    field.remove();
  });

  it('does not loop when only the role announced before the attach arrives', async () => {
    for (let attempt = 0; attempt < 8; attempt += 1) {
      await act(async () => {
        Socket.last.onopen?.();
        Socket.last.onmessage?.({ data: JSON.stringify({ type: 'lease', role: 'VIEW_ONLY' }) });
      });
      await drop(16_000);
    }
    expect(Socket.made).toBe(6);
  });

  it('says the process stopped only when the backend confirmed it, and stops trying', async () => {
    await live();
    await act(async () =>
      root.render(<TerminalPane runtimeId="r" provider="codex" profile="p" hostDefinitelyDead />),
    );
    const made = Socket.made;
    await drop(60_000);
    expect(host.textContent).toContain(i18n.t('terminal.hostNotRunning'));
    expect(Socket.made).toBe(made);
  });
});
