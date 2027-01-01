// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { PhoneTerminalScreen } from './PhoneTerminalScreen';
import { markHandledTerminalPromotion } from './terminalDraft';
import { recentCommands } from './terminalCommandMemory';

const testState = vi.hoisted(() => ({
  locale: 'pt-BR',
  onPromotion: undefined as
    | undefined
    | ((promotion: {
        role: string;
        code: string;
        id?: string;
        admissionId?: string;
        data?: string;
        prompt?: string;
      }) => void),
  terminal: {
    status: 'typing' as 'typing' | 'watching' | 'reconnecting',
    errorCode: '',
    promotion: null as null | { role: string; code: string; id?: string; prompt?: string },
    whole: false,
    canZoom: true,
    scrolledUp: false,
    frameRef: { current: null },
    stageRef: { current: null },
    hostRef: { current: null },
    bundleRef: { current: null },
    modes: vi.fn(() => ({ applicationCursorKeysMode: false, bracketedPasteMode: true })),
    deliver: vi.fn(),
    send: vi.fn(() => true),
    acquire: vi.fn(() => true),
    copyText: vi.fn(() => ''),
    scrollbackLines: vi.fn<() => string[]>(() => []),
    release: vi.fn(),
    retry: vi.fn(),
    scrollToEnd: vi.fn(),
    scrollPage: vi.fn(() => true),
    toggleWhole: vi.fn(),
    answerPromotion: vi.fn(() => true),
    cancelMissionAdmission: vi.fn(() => true),
    dismissPromotion: vi.fn(),
    takePromotion: vi.fn((): { role: string; code: string } | null => null),
  },
}));

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => `${testState.locale}:${key}` }),
}));
vi.mock('./usePhoneTerminal', () => ({
  usePhoneTerminal: (
    _runtimeId: string,
    _onRuntimeChanged: (runtimeId: string) => void,
    handlePromotion?: (promotion: {
      role: string;
      code: string;
      id?: string;
      admissionId?: string;
      data?: string;
      prompt?: string;
    }) => void,
  ) => {
    testState.onPromotion = handlePromotion;
    return testState.terminal;
  },
}));
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));
vi.mock('./PhoneTerminalSwitcher', () => ({ PhoneTerminalSwitcher: () => null }));
vi.mock('../voice/VoiceCaptureButton', () => ({ VoiceCaptureButton: () => null }));
vi.mock('./TerminalKeyRow', async () => {
  const ReactModule = await import('react');
  return {
    TerminalKeyRow: ({
      children,
      onKey,
    }: {
      children: React.ReactNode;
      onKey: (id: string) => void;
    }) =>
      ReactModule.createElement(
        ReactModule.Fragment,
        null,
        ReactModule.createElement(
          'button',
          { type: 'button', onClick: () => onKey('enter'), 'data-testid': 'key-enter' },
          'enter',
        ),
        children,
      ),
  };
});
vi.mock('./TerminalComposer', async () => {
  const ReactModule = await import('react');
  return {
    TerminalComposer: ({
      sending,
      onSend,
    }: {
      sending: boolean;
      onSend: (submit: boolean) => void;
    }) =>
      ReactModule.createElement(
        'button',
        { type: 'button', disabled: sending, onClick: () => onSend(true), 'data-testid': 'send' },
        'send',
      ),
  };
});

describe('PhoneTerminalScreen delayed paste submit', () => {
  let host: HTMLDivElement;
  let root: Root;

  const show = (initialPrompt = 'echo locale-safe') =>
    act(() =>
      root.render(
        <PhoneTerminalScreen
          runtimeId="runtime-1"
          draftKey="agent-1"
          initialPrompt={initialPrompt}
          projectId="project-1"
          sessions={[]}
          onBack={() => undefined}
          onSelect={() => undefined}
          onRuntimeChanged={() => undefined}
          onStopped={() => undefined}
        />,
      ),
    );

  beforeEach(() => {
    vi.useFakeTimers();
    localStorage.clear();
    testState.locale = 'pt-BR';
    testState.terminal.status = 'typing';
    testState.terminal.errorCode = '';
    testState.terminal.scrolledUp = false;
    testState.terminal.promotion = null;
    testState.terminal.acquire.mockReset().mockReturnValue(true);
    testState.terminal.copyText.mockReset().mockReturnValue('');
    testState.terminal.scrollbackLines.mockReset().mockReturnValue([]);
    testState.terminal.retry.mockReset();
    testState.terminal.scrollToEnd.mockReset();
    testState.terminal.scrollPage.mockReset().mockReturnValue(true);
    testState.terminal.send.mockReset().mockReturnValue(true);
    testState.terminal.cancelMissionAdmission.mockReset().mockReturnValue(true);
    testState.terminal.deliver.mockReset().mockResolvedValue('delivered');
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.useRealTimers();
  });

  it('offers to send only the Enter when the text arrived and the Enter did not', async () => {
    testState.terminal.deliver
      .mockResolvedValueOnce('delivered')
      .mockResolvedValueOnce('unconfirmed')
      .mockResolvedValueOnce('delivered');
    await show();
    const button = (label: string) =>
      Array.from(host.querySelectorAll('button')).find((item) => item.textContent === label);
    expect(button('pt-BR:mobile.sendEnterOnly')).toBeUndefined();
    await act(async () => button('pt-BR:mobile.type')?.click());
    await act(async () => host.querySelector<HTMLButtonElement>('[data-testid="send"]')?.click());
    await act(async () => vi.advanceTimersByTimeAsync(1000));
    await act(async () => button('pt-BR:mobile.sendEnterOnly')?.click());
    expect(testState.terminal.deliver).toHaveBeenLastCalledWith('\r');
    expect(testState.terminal.deliver).toHaveBeenCalledTimes(3);
    expect(button('pt-BR:mobile.sendEnterOnly')).toBeUndefined();
    expect(recentCommands()).toEqual(['echo locale-safe']);
  });

  const pasteWithoutEnter = async () => {
    await show();
    await act(async () => button('pt-BR:mobile.type')?.click());
    await act(async () => host.querySelector<HTMLButtonElement>('[data-testid="send"]')?.click());
    await act(async () => vi.advanceTimersByTimeAsync(1000));
  };
  const button = (label: string) =>
    Array.from(host.querySelectorAll('button')).find((item) => item.textContent === label);

  it('sends a single Enter when the button is tapped twice', async () => {
    testState.terminal.deliver
      .mockResolvedValueOnce('delivered')
      .mockResolvedValueOnce('unconfirmed')
      .mockImplementation(() => new Promise(() => undefined));
    await pasteWithoutEnter();
    await act(async () => button('pt-BR:mobile.sendEnterOnly')?.click());
    await act(async () => button('pt-BR:mobile.sendEnterOnly')?.click());
    expect(testState.terminal.deliver).toHaveBeenCalledTimes(3);
  });

  it('withdraws the offer once the person presses a key on their own', async () => {
    testState.terminal.deliver
      .mockResolvedValueOnce('delivered')
      .mockResolvedValueOnce('unconfirmed');
    await pasteWithoutEnter();
    expect(button('pt-BR:mobile.sendEnterOnly')).toBeDefined();
    await act(async () =>
      host.querySelector<HTMLButtonElement>('[data-testid="key-enter"]')?.click(),
    );
    expect(button('pt-BR:mobile.sendEnterOnly')).toBeUndefined();
  });

  it('says so when the lone Enter is not confirmed either', async () => {
    testState.terminal.deliver
      .mockResolvedValueOnce('delivered')
      .mockResolvedValueOnce('unsent')
      .mockResolvedValueOnce('unconfirmed');
    await pasteWithoutEnter();
    await act(async () => button('pt-BR:mobile.sendEnterOnly')?.click());
    expect(host.querySelector('[role="status"]')?.textContent).toBe('pt-BR:mobile.unconfirmed');
  });

  it('does not offer the lone Enter when the computer refused it for a Mission', async () => {
    testState.terminal.deliver.mockResolvedValueOnce('delivered').mockResolvedValueOnce('unsent');
    testState.terminal.takePromotion
      .mockReturnValueOnce(null)
      .mockReturnValueOnce(null)
      .mockReturnValueOnce({ role: 'BLOCKED', code: 'MISSION_ADMISSION_BLOCKED' });
    await pasteWithoutEnter();
    expect(button('pt-BR:mobile.sendEnterOnly')).toBeUndefined();
  });

  it('still submits Enter when the locale changes during the paste delay', async () => {
    show();
    const send = host.querySelector<HTMLButtonElement>('[data-testid="send"]');
    expect(send).not.toBeNull();

    await act(async () => {
      send?.click();
      await Promise.resolve();
    });
    expect(testState.terminal.deliver).toHaveBeenCalledTimes(1);
    expect(send?.disabled).toBe(true);

    testState.locale = 'en';
    show();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(120);
    });

    expect(testState.terminal.deliver).toHaveBeenCalledTimes(2);
    expect(testState.terminal.deliver.mock.calls[1]?.[0]).toBe('\r');
    expect(host.querySelector<HTMLButtonElement>('[data-testid="send"]')?.disabled).toBe(false);
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toBeNull();
  });

  it('lets a keyboard reach the terminal area while watching, without taking focus from typing', () => {
    const area = () => host.querySelector('[role="group"][aria-label="pt-BR:mobile.terminalArea"]');
    testState.terminal.status = 'watching';
    show('');
    expect(area()?.getAttribute('tabindex')).toBe('0');
    testState.terminal.status = 'typing';
    show('');
    expect(area()?.hasAttribute('tabindex')).toBe(false);
  });

  it('offers explicit Mission cancellation after reconnecting in watch mode', () => {
    testState.terminal.status = 'watching';
    testState.terminal.promotion = {
      role: 'STARTING',
      code: '',
      id: 'mission-1',
      prompt: 'run mission check',
    };
    show();

    const cancel = host.querySelector<HTMLButtonElement>('[data-tour="terminal-mission-cancel"]');
    expect(cancel).not.toBeNull();
    expect(cancel?.disabled).toBe(false);
    act(() => cancel?.click());
    expect(testState.terminal.cancelMissionAdmission).toHaveBeenCalledTimes(1);
  });

  it('explains when Mission cancellation is refused for a different session', () => {
    testState.terminal.status = 'watching';
    testState.terminal.errorCode = 'MISSION_ADMISSION_NOT_OWNER';
    show('');
    expect(host.textContent).toContain('pt-BR:terminal.promotion.cancelNotOwner');
  });

  it('ignores a replayed terminal CANCELLED promotion after its prompt was cleared', () => {
    show();
    const cancelled = {
      role: 'CANCELLED',
      code: 'MISSION_ADMISSION_CANCELLED',
      id: '',
      admissionId: 'mission-gen-7',
      prompt: 'run mission once',
    };
    act(() => {
      testState.onPromotion?.(cancelled);
    });
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toContain(
      'run mission once',
    );
    localStorage.removeItem('iapro:nexus:mobile-draft:v1:agent-1');
    act(() => {
      testState.onPromotion?.(cancelled);
    });
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toBeNull();
  });

  it('does not let MISSION_ADMISSION_UNKNOWN suppress a subsequent settled outcome', () => {
    show();
    act(() => {
      testState.onPromotion?.({
        role: 'BLOCKED',
        code: 'MISSION_ADMISSION_UNKNOWN',
        admissionId: 'adm-u',
        prompt: 'check admission state',
      });
    });
    expect(
      localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-pending:agent-1'),
    ).not.toBeNull();

    act(() => {
      testState.onPromotion?.({
        role: 'PROMOTED',
        code: '',
        admissionId: 'adm-u',
        data: 'Mission started',
      });
    });
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-pending:agent-1')).toBeNull();
  });

  it('clears the submitted draft when PROMOTED is replayed after a remount', () => {
    show('');
    act(() => {
      testState.onPromotion?.({
        role: 'STARTING',
        code: '',
        id: 'mission-reloaded',
        prompt: 'run this once',
      });
    });
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toContain('run this once');
    act(() => root.unmount());
    root = createRoot(host);
    show('');

    act(() => {
      testState.onPromotion?.({
        role: 'PROMOTED',
        code: '',
        id: 'mission-reloaded',
        admissionId: 'mission-reloaded',
        prompt: 'run this once',
      });
    });

    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toBeNull();
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-pending:agent-1')).toBeNull();
  });

  it('runs idempotent draft cleanup when another tab already handled the outcome', () => {
    show('');
    act(() => {
      testState.onPromotion?.({
        role: 'STARTING',
        code: '',
        id: 'mission-other-tab',
        prompt: 'run from another tab',
      });
    });
    act(() => root.unmount());
    markHandledTerminalPromotion('agent-1', 'mission-other-tab');
    root = createRoot(host);
    show('');

    act(() => {
      testState.onPromotion?.({
        role: 'PROMOTED',
        code: '',
        id: 'mission-other-tab',
        admissionId: 'mission-other-tab',
        prompt: 'run from another tab',
      });
    });

    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toBeNull();
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-pending:agent-1')).toBeNull();
  });

  it('offers manual retry while reconnecting', () => {
    testState.terminal.status = 'reconnecting';
    show();
    const retryBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.retryNow'),
    );
    expect(retryBtn).toBeDefined();
    act(() => retryBtn?.click());
    expect(testState.terminal.retry).toHaveBeenCalledTimes(1);
  });

  it('shows acquiring state after tapping Type until control changes', () => {
    testState.terminal.status = 'watching';
    show();
    const typeBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.type'),
    );
    expect(typeBtn?.disabled).toBe(false);
    act(() => typeBtn?.click());
    expect(testState.terminal.acquire).toHaveBeenCalledTimes(1);
    const busyBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.acquiring'),
    );
    expect(busyBtn?.disabled).toBe(true);
    expect(busyBtn?.getAttribute('aria-busy')).toBe('true');

    testState.terminal.status = 'typing';
    show();
    expect(host.textContent).not.toContain('mobile.acquiring');
  });

  it('renders jump-to-bottom button when scrolled up and calls scrollToEnd', () => {
    testState.terminal.scrolledUp = true;
    show();
    const jumpBtn = host.querySelector<HTMLButtonElement>('[data-testid="jump-bottom"]');
    expect(jumpBtn).not.toBeNull();
    act(() => jumpBtn?.click());
    expect(testState.terminal.scrollToEnd).toHaveBeenCalledTimes(1);
  });

  it('allows clearing a saved draft while watching without acquiring control', () => {
    testState.terminal.status = 'watching';
    show();
    const clearBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.clearDraft'),
    );
    expect(clearBtn).toBeDefined();
    act(() => clearBtn?.click());
    expect(testState.terminal.acquire).not.toHaveBeenCalled();
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toBeNull();
  });

  it('does not let a replayed settled outcome clobber a newer active Mission admission', () => {
    show();
    act(() => {
      testState.onPromotion?.({
        role: 'PROMOTED',
        code: '',
        id: 'adm-1',
        admissionId: 'adm-1',
        prompt: 'first',
      });
    });
    act(() => {
      testState.onPromotion?.({
        role: 'STARTING',
        code: '',
        id: 'adm-2',
        admissionId: 'adm-2',
        prompt: 'second',
      });
    });
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toContain('second');
    expect(
      localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-pending:agent-1'),
    ).not.toBeNull();

    // Replay of already-handled adm-1 must not strip adm-2's draft or clear pending guard.
    act(() => {
      testState.onPromotion?.({
        role: 'PROMOTED',
        code: '',
        id: 'adm-1',
        admissionId: 'adm-1',
        prompt: 'first',
      });
    });
    expect(localStorage.getItem('iapro:nexus:mobile-draft:v1:agent-1')).toContain('second');
    expect(
      localStorage.getItem('iapro:nexus:mobile-draft:v1:mission-pending:agent-1'),
    ).not.toBeNull();
  });

  it('unlocks Type button and shows controlUnavailable when acquire returns false', () => {
    testState.terminal.status = 'watching';
    testState.terminal.acquire.mockReturnValue(false);
    show();
    const typeBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.type'),
    );
    expect(typeBtn).toBeDefined();
    act(() => typeBtn?.click());
    expect(typeBtn?.disabled).toBe(false);
    expect(host.textContent).toContain('mobile.controlUnavailable');
    expect(host.textContent).not.toContain('mobile.acquiring');
  });

  it('unlocks Type button after timeout if server never grants control', () => {
    testState.terminal.status = 'watching';
    show();
    const typeBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.type'),
    );
    act(() => typeBtn?.click());
    const busyBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.acquiring'),
    );
    expect(busyBtn?.disabled).toBe(true);

    act(() => {
      vi.advanceTimersByTime(5000);
    });
    const recoveredBtn = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.type'),
    );
    expect(recoveredBtn?.disabled).toBe(false);
    expect(host.textContent).toContain('mobile.controlUnavailable');
  });

  it('opens the read-and-copy sheet when clicking the header copy button', async () => {
    vi.useRealTimers();
    testState.terminal.copyText.mockReturnValue('echo ok\nok');
    testState.terminal.scrollbackLines.mockReturnValue(['echo ok', 'ok']);
    show();
    const copyBtn = host.querySelector<HTMLButtonElement>(
      'button[aria-label="pt-BR:mobile.copyTerminal"]',
    );
    expect(copyBtn).not.toBeNull();
    act(() => copyBtn?.click());
    await vi.waitFor(() => {
      expect(document.body.textContent).toContain('mobile.reader.title');
    });
  });

  it('exposes watch-mode scroll buttons and hints when alternate screen needs control', () => {
    testState.terminal.status = 'watching';
    testState.terminal.scrollPage.mockReturnValue(false);
    show('');
    const upBtn = host.querySelector<HTMLButtonElement>(
      'button[aria-label="pt-BR:mobile.scrollUp"]',
    );
    const downBtn = host.querySelector<HTMLButtonElement>(
      'button[aria-label="pt-BR:mobile.scrollDown"]',
    );
    expect(upBtn).not.toBeNull();
    expect(downBtn).not.toBeNull();
    act(() => upBtn?.click());
    expect(testState.terminal.scrollPage).toHaveBeenCalledWith(-1);
    expect(host.textContent).toContain('pt-BR:mobile.scrollNeedsControl');

    testState.terminal.scrollPage.mockReturnValue(true);
    act(() => downBtn?.click());
    expect(testState.terminal.scrollPage).toHaveBeenCalledWith(1);
  });

  it('hides the zoom toggle when the terminal already fits at 1:1', () => {
    testState.terminal.status = 'watching';
    testState.terminal.canZoom = false;
    show('');
    expect(host.querySelector('button[aria-label="pt-BR:mobile.zoomOut"]')).toBeNull();
    expect(host.querySelector('button[aria-label="pt-BR:mobile.zoomIn"]')).toBeNull();
    testState.terminal.canZoom = true;
  });
});
