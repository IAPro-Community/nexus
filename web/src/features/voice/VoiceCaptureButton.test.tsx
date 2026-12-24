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
});
