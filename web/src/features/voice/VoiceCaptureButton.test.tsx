// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { invalidateVoiceSettingsCache, VoiceCaptureButton } from './VoiceCaptureButton';

const mocks = vi.hoisted(() => ({
  settings: vi.fn(),
  transcribe: vi.fn(),
  start: vi.fn(),
  stop: vi.fn(),
  cancel: vi.fn(),
  transcript: vi.fn(),
  feedback: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({
  nexus: { getVoiceSettings: mocks.settings, transcribeVoice: mocks.transcribe },
}));
vi.mock('../../app/composerFlowFlag', () => ({
  useOptionalFeatures: () => ({ VOICE_ACTIONS_ENABLED: true }),
}));
vi.mock('react-i18next', () => {
  const t = (key: string) => key;
  return { useTranslation: () => ({ t }) };
});
vi.mock('./voiceCapture', async (original) => ({
  ...(await original<typeof import('./voiceCapture')>()),
  startVoiceCapture: mocks.start,
  supportsVoiceCapture: () => true,
}));

describe('VoiceCaptureButton', () => {
  let host: HTMLDivElement;
  let root: Root;
  const capture = { stop: mocks.stop, cancel: mocks.cancel };
  const render = (sessionKey = 'a', disabled = false) =>
    act(async () => {
      root.render(
        <VoiceCaptureButton
          context="terminal"
          onTranscript={mocks.transcript}
          onFeedback={mocks.feedback}
          sessionKey={sessionKey}
          disabled={disabled}
        />,
      );
    });
  const click = (index = 0) =>
    act(async () => {
      host.querySelectorAll('button')[index].click();
    });
  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.useFakeTimers();
    invalidateVoiceSettingsCache();
    vi.resetAllMocks();
    mocks.settings.mockResolvedValue({
      enabled: true,
      terminal_enabled: true,
      max_capture_seconds: 5,
      language: 'pt-BR',
      providers: [{ enabled: true, configured: true }],
    });
    mocks.start.mockResolvedValue(capture);
    mocks.stop.mockResolvedValue({
      blob: new Blob(['audio']),
      durationMs: 800,
      mimeType: 'audio/mp4',
    });
    mocks.transcribe.mockResolvedValue({ text: ' hi ' });
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it('sends one multipart recording after repeated stop and clears auto-stop', async () => {
    await render();
    await click();
    expect(mocks.feedback).toHaveBeenLastCalledWith('mobile.voiceCapture.recording');
    await act(async () => {
      host.querySelector('button')?.click();
      host.querySelector('button')?.click();
    });
    await act(async () => {
      vi.advanceTimersByTime(5000);
    });
    expect(mocks.stop).toHaveBeenCalledOnce();
    expect(mocks.transcribe).toHaveBeenCalledOnce();
    const form: FormData = mocks.transcribe.mock.calls[0][0];
    expect((form.get('audio') as File).name).toBe('nexus-voice.m4a');
    expect(form.get('duration_ms')).toBe('800');
    expect(form.get('language')).toBe('pt-BR');
    expect(mocks.transcript).toHaveBeenCalledWith('hi', { text: ' hi ' });
  });
  it('stops automatically at the configured limit', async () => {
    await render();
    await click();
    await act(async () => {
      vi.advanceTimersByTime(5000);
    });
    expect(mocks.transcript).toHaveBeenCalledOnce();
  });
  it('cancels a late permission prompt without a second capture', async () => {
    let grant!: () => void;
    mocks.start.mockReturnValueOnce(
      new Promise((resolve) => {
        grant = () => resolve(capture);
      }),
    );
    await render();
    await click();
    await click();
    expect(mocks.start).toHaveBeenCalledOnce();
    await click(1);
    await act(async () => grant());
    expect(mocks.cancel).toHaveBeenCalledOnce();
    expect(mocks.transcribe).not.toHaveBeenCalled();
    expect(mocks.feedback).toHaveBeenLastCalledWith('mobile.voiceCapture.cancelled');
  });
  it('releases the microphone on loss of control', async () => {
    await render();
    await click();
    await render('a', true);
    await act(async () => {
      vi.runAllTimers();
    });
    expect(mocks.cancel).toHaveBeenCalledOnce();
    expect(mocks.transcribe).not.toHaveBeenCalled();
  });
  it('never inserts a late response in a different session', async () => {
    let reply!: () => void;
    mocks.transcribe.mockReturnValueOnce(
      new Promise((resolve) => {
        reply = () => resolve({ text: 'late' });
      }),
    );
    await render();
    await click();
    await click();
    const signal: AbortSignal = mocks.transcribe.mock.calls[0][1];
    expect(signal.aborted).toBe(false);
    await render('b');
    expect(signal.aborted).toBe(true);
    await act(async () => reply());
    expect(mocks.transcript).not.toHaveBeenCalled();
  });
  it('aborts an in-flight upload when the user cancels', async () => {
    const pending = Promise.withResolvers<{ text: string }>();
    mocks.transcribe.mockReturnValueOnce(pending.promise);
    await render();
    await click();
    await click();
    await click(1);
    expect(mocks.transcribe.mock.calls[0][1].aborted).toBe(true);
    await act(async () => pending.resolve({ text: 'late' }));
    expect(mocks.transcript).not.toHaveBeenCalled();
  });

  it('reports denied permission, empty audio and provider errors without exposing raw exceptions', async () => {
    mocks.start.mockRejectedValueOnce(new DOMException('device', 'NotAllowedError'));
    mocks.stop.mockResolvedValueOnce({ blob: new Blob() });
    mocks.transcribe.mockRejectedValueOnce(new Error('private'));
    await render();
    await click();
    expect(mocks.feedback).toHaveBeenLastCalledWith('mobile.voiceCapture.permission');
    await click();
    await click();
    expect(mocks.feedback).toHaveBeenLastCalledWith('mobile.voiceCapture.empty');
    expect(mocks.transcribe).not.toHaveBeenCalled();
    await click();
    await click();
    expect(mocks.feedback).toHaveBeenLastCalledWith('mobile.voiceCapture.failed');
    expect(mocks.transcript).not.toHaveBeenCalled();
  });

  const button = (label: string) =>
    [...host.querySelectorAll('button')].find(
      (node) => node.getAttribute('aria-label') === `mobile.voiceCapture.${label}`,
    );
  const press = (label: string) => act(async () => button(label)?.click());
  const pass = (ms: number) => act(async () => void vi.advanceTimersByTime(ms));

  it('counts the time, and a pause stops both the clock and the limit', async () => {
    const pause = vi.fn();
    const resume = vi.fn();
    mocks.start.mockResolvedValue({ ...capture, pause, resume });
    await render();
    await click();
    await pass(3000);
    expect(host.textContent).toContain('0:03');
    await press('pause');
    expect(pause).toHaveBeenCalledOnce();
    await pass(60_000);
    expect(host.textContent).toContain('0:03');
    expect(mocks.stop).not.toHaveBeenCalled();
    await press('resume');
    expect(resume).toHaveBeenCalledOnce();
    await pass(1999);
    expect(mocks.stop).not.toHaveBeenCalled();
    await pass(1);
    expect(mocks.stop).toHaveBeenCalledOnce();
  });

  it('offers no pause where the recorder cannot', async () => {
    await render();
    await click();
    expect(button('pause')).toBeUndefined();
  });

  it('sends the same audio again after a failure, and only once it is asked', async () => {
    mocks.transcribe.mockRejectedValueOnce(new TypeError('Failed to fetch'));
    await render();
    await click();
    await click();
    expect(mocks.feedback).toHaveBeenLastCalledWith('mobile.voiceCapture.offline');
    await press('retry');
    expect(mocks.start).toHaveBeenCalledOnce();
    expect(mocks.transcribe).toHaveBeenCalledTimes(2);
    expect(mocks.transcribe.mock.calls[1][0]).toBe(mocks.transcribe.mock.calls[0][0]);
    expect(mocks.transcript).toHaveBeenCalledWith('hi', { text: ' hi ' });
    expect(button('retry')).toBeUndefined();
  });

  it('delivers an already transcribed text again without paying twice', async () => {
    mocks.transcript.mockRejectedValueOnce(new Error('no control'));
    await render();
    await click();
    await click();
    await press('retry');
    expect(mocks.transcribe).toHaveBeenCalledOnce();
    expect(mocks.transcript).toHaveBeenCalledTimes(2);
  });

  it('forgets the audio when it is discarded or the session changes', async () => {
    mocks.transcribe.mockRejectedValue(new Error('x'));
    await render();
    await click();
    await click();
    expect(button('retry')).toBeDefined();
    await press('discard');
    expect(button('retry')).toBeUndefined();
    await click();
    await click();
    await render('b');
    expect(button('retry')).toBeUndefined();
  });

  it.each([
    [['AUTH_ERROR'], 'errorKey'],
    [['RATE_LIMITED'], 'errorLimit'],
    [['QUOTA_EXHAUSTED'], 'errorLimit'],
    [['TEMPORARILY_UNAVAILABLE'], 'errorUnavailable'],
    [['MISCONFIGURED'], 'errorMisconfigured'],
    [['INVALID_REQUEST'], 'errorAudio'],
    [['MISCONFIGURED', 'RATE_LIMITED'], 'errorLimit'],
  ])('says why it failed: %s', async (statuses, key) => {
    mocks.transcribe.mockRejectedValueOnce({
      status: 502,
      payload: { attempts: statuses.map((status) => ({ status })) },
    });
    await render();
    await click();
    await click();
    expect(mocks.feedback).toHaveBeenLastCalledWith(`mobile.voiceCapture.${key}`);
  });

  it('dictates into a text field whenever voice is on', async () => {
    mocks.settings.mockResolvedValue({
      enabled: true,
      terminal_enabled: false,
      nexus_control_enabled: false,
      providers: [{ enabled: true, configured: true }],
    });
    await act(async () => {
      root.render(<VoiceCaptureButton context="field" onTranscript={mocks.transcript} />);
    });
    expect(button('field')).toBeDefined();
  });

  it('lets a failure shown beside the button be closed', async () => {
    mocks.start.mockRejectedValueOnce(new DOMException('device', 'NotAllowedError'));
    await act(async () => {
      root.render(<VoiceCaptureButton context="field" onTranscript={mocks.transcript} />);
    });
    await click();
    expect(host.textContent).toContain('mobile.voiceCapture.permission');
    await press('dismiss');
    expect(host.textContent).not.toContain('mobile.voiceCapture.permission');
    expect(button('dismiss')).toBeUndefined();
  });

  const field = () =>
    act(async () => {
      root.render(<VoiceCaptureButton context="field" onTranscript={mocks.transcript} />);
    });

  it('does not leave a paused microphone open for ever', async () => {
    mocks.start.mockResolvedValue({ ...capture, pause: vi.fn(), resume: vi.fn() });
    await field();
    await click();
    await press('pause');
    await pass(120_000);
    expect(mocks.cancel).toHaveBeenCalledOnce();
    expect(mocks.transcribe).not.toHaveBeenCalled();
    expect(host.textContent).toContain('mobile.voiceCapture.pauseExpired');
  });

  it('pauses when the button is no longer on screen', async () => {
    const pause = vi.fn();
    mocks.start.mockResolvedValue({ ...capture, pause, resume: vi.fn() });
    await field();
    await click();
    let shown = true;
    HTMLElement.prototype.checkVisibility = () => shown;
    await pass(500);
    expect(pause).not.toHaveBeenCalled();
    shown = false;
    await pass(500);
    expect(pause).toHaveBeenCalledOnce();
    delete (HTMLElement.prototype as Partial<HTMLElement>).checkVisibility;
  });

  it('cancels, without sending, a hidden recording that cannot pause', async () => {
    await field();
    await click();
    HTMLElement.prototype.checkVisibility = () => false;
    await pass(500);
    expect(mocks.cancel).toHaveBeenCalledOnce();
    expect(mocks.transcribe).not.toHaveBeenCalled();
    delete (HTMLElement.prototype as Partial<HTMLElement>).checkVisibility;
  });

  it('keeps Escape from reaching a dialog around it', async () => {
    const dialog = vi.fn();
    const listen = (event: KeyboardEvent) => event.key === 'Escape' && dialog();
    document.addEventListener('keydown', listen, { capture: true });
    await field();
    await click();
    await act(async () => {
      host
        .querySelector('button')
        ?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    });
    document.removeEventListener('keydown', listen, { capture: true });
    expect(dialog).not.toHaveBeenCalled();
    expect(mocks.cancel).toHaveBeenCalledOnce();
  });

  it('keeps the keyboard focus on the microphone', async () => {
    mocks.transcribe.mockReturnValueOnce(new Promise(() => {}));
    await field();
    await click();
    await act(async () => host.querySelector('button')?.focus());
    await click();
    const main = host.querySelector('button');
    expect(main?.disabled).toBe(false);
    expect(main?.getAttribute('aria-disabled')).toBe('true');
    const cancel = button('cancel') ?? [...host.querySelectorAll('button')].at(-1);
    await act(async () => cancel?.click());
    expect(document.activeElement).toBe(host.querySelector('button'));
  });

  it('does not offer to run a refused voice command again', async () => {
    mocks.settings.mockResolvedValue({
      enabled: true,
      nexus_control_enabled: true,
      providers: [{ enabled: true, configured: true }],
    });
    mocks.transcript.mockRejectedValue(new Error('unknown command'));
    await act(async () => {
      root.render(<VoiceCaptureButton context="nexus" onTranscript={mocks.transcript} />);
    });
    await click();
    await click();
    expect(button('retry')).toBeUndefined();
    expect(host.textContent).toContain('mobile.voiceCapture.commandFailed');
  });

  it('draws the reason over the page, below a button near the top', async () => {
    mocks.start.mockRejectedValue(new Error('no microphone'));
    const box = vi
      .spyOn(HTMLElement.prototype, 'getBoundingClientRect')
      .mockReturnValue({ top: 8, bottom: 36, left: 700, right: 730 } as DOMRect);
    await field();
    await click();
    const notice = [...document.body.querySelectorAll('[aria-hidden="true"]')].find((node) =>
      node.textContent?.includes('mobile.voiceCapture.captureFailed'),
    );
    expect(notice).toBeDefined();
    expect(host.contains(notice ?? null)).toBe(false);
    expect(notice?.getAttribute('data-side')).toBe('below');
    box.mockRestore();
  });
});
