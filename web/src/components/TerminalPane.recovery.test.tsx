// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';

const terminalState = vi.hoisted(() => ({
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
    term: terminalState,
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
import { writeTerminalMissionRecovery } from '../nexus/agentTerminalModel';

class FakeWebSocket {
  static CONNECTING = 0;
  static OPEN = 1;
  static instances: FakeWebSocket[] = [];
  readyState = FakeWebSocket.CONNECTING;
  onopen: ((event: Event) => void) | null = null;
  onmessage: ((event: MessageEvent) => void) | null = null;
  onerror: ((event: Event) => void) | null = null;
  onclose: ((event: CloseEvent) => void) | null = null;
  send = vi.fn();

  constructor() {
    FakeWebSocket.instances.push(this);
    queueMicrotask(() => {
      this.readyState = FakeWebSocket.OPEN;
      this.onopen?.(new Event('open'));
    });
  }

  close() {
    this.readyState = 3;
  }
}

describe('TerminalPane Mission recovery', () => {
  let host: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    FakeWebSocket.instances = [];
    terminalState.paste.mockClear();
    sessionStorage.clear();
    vi.stubGlobal('WebSocket', FakeWebSocket);
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('keeps a restored prompt available after an unrelated idless promotion', async () => {
    const prompt = 'Review the interrupted request';
    writeTerminalMissionRecovery('runtime:runtime-recovery-test', {
      id: '',
      prompt,
      noticeKey: 'terminal.promotion.admissionInterrupted',
    });

    await act(async () => {
      root.render(
        <TerminalPane runtimeId="runtime-recovery-test" provider="codex" profile="default" />,
      );
      await Promise.resolve();
    });
    const socket = FakeWebSocket.instances[0];
    expect(socket).toBeDefined();

    await act(async () => {
      socket.onmessage?.({
        data: JSON.stringify({
          type: 'promotion',
          role: 'PROMOTED',
          id: '',
          prompt: 'A different Mission request',
        }),
      } as MessageEvent);
      socket.onmessage?.({
        data: JSON.stringify({ type: 'lease', role: 'CONTROL' }),
      } as MessageEvent);
    });

    expect(host.querySelector('pre')?.textContent).toBe(prompt);
    const restoreButton = Array.from(host.querySelectorAll('button')).find((button) =>
      /put request back|reinserir pedido|devolver la solicitud/i.test(button.textContent || ''),
    );
    expect(restoreButton).toBeDefined();
    await act(async () => restoreButton?.click());
    expect(terminalState.paste).toHaveBeenCalledWith(prompt);
    expect(
      sessionStorage.getItem(
        'iapro:nexus:terminal-mission-recovery:v1:runtime%3Aruntime-recovery-test',
      ),
    ).toBeNull();
  });
});
