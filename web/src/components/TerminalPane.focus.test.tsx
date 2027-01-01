// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';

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
vi.mock('../nexus/terminalFactory', () => ({
  createTerminalBundle: () => ({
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

class Socket {
  static OPEN = 1;
  static last: Socket;
  readyState = 1;
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  send = vi.fn();
  close = vi.fn();
  constructor() {
    Socket.last = this;
  }
}

let host: HTMLDivElement;
let field: HTMLInputElement;
let root: Root;
const promote = () =>
  act(async () => {
    Socket.last.onmessage?.({ data: JSON.stringify({ type: 'lease', role: 'CONTROL' }) });
    await new Promise((resolve) => requestAnimationFrame(() => resolve(null)));
  });

beforeEach(async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  terminal.focus.mockClear();
  vi.stubGlobal('WebSocket', Socket);
  field = document.body.appendChild(document.createElement('input'));
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
  await act(async () => root.render(<TerminalPane runtimeId="r" provider="codex" profile="p" />));
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
  field.remove();
  vi.unstubAllGlobals();
});

describe('TerminalPane focus', () => {
  it('does not pull the keyboard from another field when control arrives', async () => {
    field.focus();
    await promote();
    expect(terminal.focus).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(field);
  });

  it('takes the keyboard when nothing else holds it', async () => {
    await promote();
    expect(terminal.focus).toHaveBeenCalled();
  });
});
