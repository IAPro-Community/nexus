// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../i18n';

const terminal = vi.hoisted(() => ({
  paste: vi.fn(),
  focus: vi.fn(),
  reset: vi.fn(),
  write: vi.fn(),
  scrollToBottom: vi.fn(),
  refresh: vi.fn(),
  options: { disableStdin: true },
  buffer: { active: { viewportY: 0, baseY: 0 } },
  cols: 80,
  rows: 24,
  onData: vi.fn(() => ({ dispose: vi.fn() })),
  onScroll: vi.fn(() => ({ dispose: vi.fn() })),
  onTitleChange: vi.fn(() => ({ dispose: vi.fn() })),
}));
vi.mock('./terminalFactory', () => ({
  createTerminalBundle: () => ({
    term: terminal,
    fit: { fit: vi.fn() },
    search: { findNext: vi.fn(), findPrevious: vi.fn(), clearDecorations: vi.fn() },
    dispose: vi.fn(),
  }),
}));
vi.mock('./terminalFitController', () => ({
  createTerminalFitController: () => ({
    start: vi.fn(),
    fitAndResize: vi.fn(),
    scheduleRedrawPulse: vi.fn(),
    resetLastSentSize: vi.fn(),
    dispose: vi.fn(),
  }),
}));
vi.mock('../components/terminalPaneResize', () => ({ observeTerminalPaneResize: () => vi.fn() }));
vi.mock('../features/voice/VoiceCaptureButton', () => ({ VoiceCaptureButton: () => null }));
vi.mock('./ExecutionRoleSelector', () => ({ ExecutionRoleSelector: () => null }));
vi.mock('../features/work', () => ({ FeatureTour: () => null }));
vi.mock('./api', () => ({
  nexus: { getAgentConfig: () => new Promise(() => undefined) },
}));

import { AgentTerminal } from './AgentTerminal';

class Socket {
  static OPEN = 1;
  static CONNECTING = 0;
  static last: Socket;
  static made = 0;
  readyState = 1;
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  onerror: (() => void) | null = null;
  onclose: ((event: { code: number; reason: string }) => void) | null = null;
  send = vi.fn();
  close = vi.fn();
  constructor() {
    Socket.last = this;
    Socket.made += 1;
  }
}

let host: HTMLDivElement;
let root: Root;
const drop = async (ms: number) => {
  await act(async () => Socket.last.onclose?.({ code: 1006, reason: '' }));
  await act(async () => vi.advanceTimersByTimeAsync(ms));
};
const button = (label: string) =>
  Array.from(host.querySelectorAll('button')).find((item) => item.textContent === label);

beforeEach(async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  vi.useFakeTimers();
  Socket.made = 0;
  localStorage.clear();
  vi.stubGlobal('WebSocket', Socket);
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
  await act(async () =>
    root.render(<AgentTerminal agentId="a" runtimeId="r" runtimeAvailable provider="codex" />),
  );
  await act(async () => vi.advanceTimersByTimeAsync(100));
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('AgentTerminal while it keeps retrying', () => {
  it('lets the person try at once or recover the agent', async () => {
    await act(async () => {
      Socket.last.onopen?.();
      Socket.last.onmessage?.({ data: JSON.stringify({ type: 'lease', role: 'CONTROL' }) });
      Socket.last.onmessage?.({ data: JSON.stringify({ type: 'replay_complete' }) });
    });
    expect(button(i18n.t('terminal.retryNow'))).toBeUndefined();
    for (let attempt = 0; attempt < 7; attempt += 1) await drop(16_000);
    await act(async () => Socket.last.onclose?.({ code: 1006, reason: '' }));
    expect(button(i18n.t('terminal.startOrRecoverAgent'))).toBeDefined();
    const made = Socket.made;
    await act(async () => button(i18n.t('terminal.retryNow'))?.click());
    await act(async () => vi.advanceTimersByTimeAsync(100));
    expect(Socket.made).toBe(made + 1);
  });

  it('stops when the role arrives but the attach never does', async () => {
    for (let attempt = 0; attempt < 8; attempt += 1) {
      await act(async () => {
        Socket.last.onmessage?.({ data: JSON.stringify({ type: 'lease', role: 'VIEW_ONLY' }) });
      });
      await drop(16_000);
    }
    expect(Socket.made).toBe(6);
  });

  it('keeps the last screen until the reattach has something to replay', async () => {
    const attach = () =>
      act(async () => {
        Socket.last.onopen?.();
        Socket.last.onmessage?.({ data: JSON.stringify({ type: 'replay_complete' }) });
      });
    await attach();
    await drop(16_000);
    terminal.write.mockClear();
    await act(async () => Socket.last.onopen?.());
    expect(terminal.write).not.toHaveBeenCalledWith('\x1bc');
    await act(async () =>
      Socket.last.onmessage?.({ data: JSON.stringify({ type: 'output', data: 'history' }) }),
    );
    expect(terminal.write.mock.calls[0]?.[0]).toBe('\x1bc');
  });
});
