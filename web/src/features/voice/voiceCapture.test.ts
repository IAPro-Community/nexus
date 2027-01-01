import { afterEach, describe, expect, it, vi } from 'vitest';
import { chooseVoiceMimeType, extensionForVoiceMime, startVoiceCapture } from './voiceCapture';

describe('voice capture capability selection', () => {
  it('prefers opus/webm when the runtime supports it', () => {
    expect(chooseVoiceMimeType((mime) => mime === 'audio/webm;codecs=opus')).toBe(
      'audio/webm;codecs=opus',
    );
  });

  it('falls back to a supported cross-platform container', () => {
    expect(chooseVoiceMimeType((mime) => mime === 'audio/mp4')).toBe('audio/mp4');
  });

  it('does not invent a MIME when the WebView exposes no supported preference', () => {
    expect(chooseVoiceMimeType(() => false)).toBe('');
  });

  it('maps MIME containers to upload file extensions', () => {
    expect(extensionForVoiceMime('audio/ogg;codecs=opus')).toBe('ogg');
    expect(extensionForVoiceMime('audio/mp4')).toBe('m4a');
    expect(extensionForVoiceMime('audio/webm')).toBe('webm');
  });
});

const bridge = vi.hoisted(() => vi.fn());
vi.mock('../../platform/platformBridge', () => ({
  getPlatformBridge: bridge,
}));

describe('microphone lifecycle', () => {
  const stream = { getTracks: () => [{ stop: release }] };
  const release = vi.fn();
  class Recorder extends EventTarget {
    static isTypeSupported = (type: string) => type === 'audio/mp4';
    static instance: Recorder;
    state = 'recording';
    mimeType = '';
    constructor(_stream: MediaStream, options?: MediaRecorderOptions) {
      super();
      if (options?.mimeType) throw new DOMException('Unsupported', 'NotSupportedError');
      Recorder.instance = this;
    }
    start() {}
    stop() {
      this.state = 'inactive';
    }
  }
  const setup = () => {
    vi.stubGlobal('navigator', {
      mediaDevices: { getUserMedia: vi.fn().mockResolvedValue(stream) },
    });
    vi.stubGlobal('MediaRecorder', Recorder);
  };
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    vi.useRealTimers();
    bridge.mockReset();
    release.mockClear();
  });

  it('does not retry through the native bridge after browser denial', async () => {
    const startNativeVoiceCapture = vi.fn();
    bridge.mockReturnValue({
      kind: 'desktop',
      getCapabilities: () => ({ nativeVoiceCapture: true }),
      startNativeVoiceCapture,
      stopNativeVoiceCapture: vi.fn(),
    });
    vi.stubGlobal('MediaRecorder', Recorder);
    vi.stubGlobal('navigator', {
      mediaDevices: { getUserMedia: vi.fn().mockRejectedValue({ name: 'NotAllowedError' }) },
    });
    await expect(startVoiceCapture()).rejects.toMatchObject({ name: 'NotAllowedError' });
    expect(startNativeVoiceCapture).not.toHaveBeenCalled();
  });

  it('releases a late stream without ever starting it', async () => {
    setup();
    const start = vi.spyOn(Recorder.prototype, 'start');
    const controller = new AbortController();
    const request = startVoiceCapture({ signal: controller.signal });
    controller.abort();
    await expect(request).rejects.toMatchObject({ name: 'AbortError' });
    expect(start).not.toHaveBeenCalled();
    expect(release).toHaveBeenCalledOnce();
  });

  it('uses the emitted MIME after browser fallback and drains the final chunk once', async () => {
    setup();
    const session = await startVoiceCapture();
    const result = session.stop();
    expect(session.stop()).toBe(result);
    Recorder.instance.dispatchEvent(
      Object.assign(new Event('dataavailable'), { data: new Blob(['a'], { type: 'audio/mp4' }) }),
    );
    Recorder.instance.dispatchEvent(new Event('stop'));
    const audio = await result;
    expect(audio.mimeType).toBe('audio/mp4');
    expect(audio.blob.size).toBe(1);
    expect(release).toHaveBeenCalledOnce();
  });

  it.each(['error', 'stop'])(
    'reports unexpected %s and releases before a manual stop',
    async (type) => {
      setup();
      const onError = vi.fn();
      const session = await startVoiceCapture({ onError });
      Recorder.instance.dispatchEvent(new Event(type));
      session.cancel();
      expect(onError).toHaveBeenCalledOnce();
      expect(release).toHaveBeenCalledOnce();
    },
  );

  it.each(['start', 'stop'] as const)('cleans up when %s throws', async (method) => {
    setup();
    vi.spyOn(Recorder.prototype, method).mockImplementation(() => {
      throw new Error('recorder');
    });
    await expect(startVoiceCapture().then((session) => session.stop())).rejects.toThrow();
    expect(release).toHaveBeenCalledOnce();
  });

  it('leaves the paused time out of the duration', async () => {
    setup();
    vi.spyOn(performance, 'now').mockReturnValue(0);
    Object.assign(Recorder.prototype, {
      pause(this: { state: string }) {
        this.state = 'paused';
      },
      resume(this: { state: string }) {
        this.state = 'recording';
      },
    });
    const session = await startVoiceCapture();
    const at = (ms: number) => vi.mocked(performance.now).mockReturnValue(ms);
    at(1000);
    session.pause?.();
    at(9000);
    session.resume?.();
    at(9500);
    const result = session.stop();
    Recorder.instance.dispatchEvent(new Event('stop'));
    expect((await result).durationMs).toBe(1500);
    delete (Recorder.prototype as { pause?: unknown }).pause;
    delete (Recorder.prototype as { resume?: unknown }).resume;
  });

  it('rejects an interrupted stop instead of leaving it pending', async () => {
    setup();
    const session = await startVoiceCapture();
    const result = session.stop();
    session.cancel();
    await expect(result).rejects.toMatchObject({ name: 'AbortError' });
    expect(release).toHaveBeenCalledOnce();
  });

  it('releases a recorder that never dispatches the stop event', async () => {
    setup();
    vi.useFakeTimers();
    const session = await startVoiceCapture();
    const result = expect(session.stop()).rejects.toThrow();
    vi.runAllTimers();
    await result;
    expect(release).toHaveBeenCalledOnce();
  });
});
