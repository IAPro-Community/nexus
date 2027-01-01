import { getPlatformBridge, type PlatformBridge } from '../../platform/platformBridge';

export const preferredVoiceMimeTypes = [
  'audio/webm;codecs=opus',
  'audio/webm',
  'audio/ogg;codecs=opus',
  'audio/ogg',
  'audio/mp4',
] as const;

export type VoiceRecording = {
  blob: Blob;
  mimeType: string;
  durationMs: number;
};

export type VoiceCaptureSession = {
  stop: () => Promise<VoiceRecording>;
  cancel: () => void;
  /** Only where the recorder can: the computer's own capture cannot. */
  pause?: () => void;
  resume?: () => void;
};

export const chooseVoiceMimeType = (
  supported: (mime: string) => boolean = (mime) =>
    typeof MediaRecorder !== 'undefined' && Boolean(MediaRecorder.isTypeSupported?.(mime)),
): string => preferredVoiceMimeTypes.find((mime) => supported(mime)) || '';

const supportsWebVoiceCapture = () =>
  typeof navigator !== 'undefined' &&
  Boolean(navigator.mediaDevices?.getUserMedia) &&
  typeof MediaRecorder !== 'undefined';

const nativeVoiceBridge = (): PlatformBridge | null => {
  try {
    const bridge = getPlatformBridge();
    const capabilities = bridge.getCapabilities();
    if (
      bridge.kind === 'desktop' &&
      capabilities.nativeVoiceCapture &&
      bridge.startNativeVoiceCapture &&
      bridge.stopNativeVoiceCapture
    ) {
      return bridge;
    }
  } catch {
    // Platform bridge may not be initialized during early bootstrap/tests.
  }
  return null;
};

export const supportsVoiceCapture = () => supportsWebVoiceCapture() || Boolean(nativeVoiceBridge());

const base64ToBlob = (dataBase64: string, mimeType: string) => {
  const binary = atob(dataBase64);
  const bytes = new Uint8Array(binary.length);
  for (let index = 0; index < binary.length; index += 1) {
    bytes[index] = binary.charCodeAt(index);
  }
  return new Blob([bytes], { type: mimeType });
};

const startNativeVoiceCapture = async (): Promise<VoiceCaptureSession> => {
  const bridge = nativeVoiceBridge();
  const start = bridge?.startNativeVoiceCapture;
  const stop = bridge?.stopNativeVoiceCapture;
  if (!bridge || !start || !stop) {
    throw new Error('Captura nativa de microfone indisponível.');
  }

  await start.call(bridge);
  let done = false;

  return {
    stop: async () => {
      if (done) throw new Error('A captura de voz já foi encerrada.');
      done = true;
      const recording = await stop.call(bridge);
      const mimeType = recording.mimeType || 'audio/wav';
      return {
        blob: base64ToBlob(recording.dataBase64, mimeType),
        mimeType,
        durationMs: recording.durationMs,
      };
    },
    cancel: () => {
      if (done) return;
      done = true;
      const release = bridge.cancelNativeVoiceCapture?.() ?? stop.call(bridge);
      void release.catch(() => undefined);
    },
  };
};

// DOMException is not necessarily an Error across windows or WebViews.
export const isVoicePermissionDenied = (error: unknown) =>
  typeof error === 'object' &&
  error !== null &&
  'name' in error &&
  (error.name === 'NotAllowedError' || error.name === 'SecurityError');

function checkCancellation(signal?: AbortSignal) {
  if (signal?.aborted) throw new DOMException('Recording cancelled', 'AbortError');
}

type CaptureOptions = {
  signal?: AbortSignal;
  onError?: () => void;
};

const startWebVoiceCapture = async ({
  signal,
  onError,
}: CaptureOptions): Promise<VoiceCaptureSession> => {
  const stream = await navigator.mediaDevices.getUserMedia({
    audio: {
      echoCancellation: true,
      noiseSuppression: true,
      autoGainControl: true,
    },
  });
  const cleanup = () => stream.getTracks().forEach((track) => track.stop());
  let recorder: MediaRecorder;
  try {
    // A permission prompt can resolve after the terminal has lost control.
    checkCancellation(signal);
    const mimeType = chooseVoiceMimeType();
    try {
      recorder = new MediaRecorder(stream, mimeType ? { mimeType } : undefined);
    } catch (error) {
      // Some WebViews advertise formats they cannot actually construct.
      if (!mimeType) throw error;
      recorder = new MediaRecorder(stream);
    }
  } catch (error) {
    cleanup();
    throw error;
  }

  const chunks: Blob[] = [];
  const startedAt = performance.now();
  let pausedAt = 0;
  let pausedMs = 0;
  let settled = false;
  let stopPromise: Promise<VoiceRecording> | undefined;
  let resolveStop: ((recording: VoiceRecording) => void) | undefined;
  let rejectStop: ((error: Error) => void) | undefined;
  let stopTimeout: ReturnType<typeof setTimeout> | undefined;

  const close = () => {
    settled = true;
    clearTimeout(stopTimeout);
    cleanup();
  };
  const fail = () => {
    if (settled) return;
    close();
    if (rejectStop) rejectStop(new Error('Voice capture failed'));
    else onError?.();
  };
  recorder.addEventListener('dataavailable', (event) => {
    if (!settled && event.data.size > 0) chunks.push(event.data);
  });
  recorder.addEventListener('error', fail, { once: true });
  recorder.addEventListener(
    'stop',
    () => {
      if (settled) return;
      if (!resolveStop) {
        // Disconnect or permission revocation isn't consent to upload.
        fail();
        return;
      }
      close();
      const mimeType = chunks[0]?.type || recorder.mimeType || 'application/octet-stream';
      resolveStop({
        blob: new Blob(chunks, { type: mimeType }),
        mimeType,
        durationMs: Math.max(1, Math.round((pausedAt || performance.now()) - startedAt - pausedMs)),
      });
    },
    { once: true },
  );
  try {
    recorder.start(250);
  } catch (error) {
    close();
    throw error;
  }

  const stop = () => {
    if (stopPromise) return stopPromise;
    if (settled) return Promise.reject(new Error('Voice capture ended'));
    stopPromise = new Promise<VoiceRecording>((resolve, reject) => {
      resolveStop = resolve;
      rejectStop = reject;
    });
    stopTimeout = setTimeout(fail, 5000);
    try {
      if (recorder.state === 'inactive') fail();
      else recorder.stop();
    } catch {
      fail();
    }
    return stopPromise;
  };
  const cancel = () => {
    if (settled) return;
    close();
    rejectStop?.(new DOMException('Recording cancelled', 'AbortError'));
    try {
      if (recorder.state !== 'inactive') recorder.stop();
    } catch {
      // Tracks have already been released.
    }
  };
  if (typeof recorder.pause !== 'function') return { stop, cancel };
  const pause = () => {
    if (settled || stopPromise || recorder.state !== 'recording') return;
    recorder.pause();
    pausedAt = performance.now();
  };
  const resume = () => {
    if (settled || stopPromise || recorder.state !== 'paused') return;
    recorder.resume();
    pausedMs += performance.now() - pausedAt;
    pausedAt = 0;
  };
  return { stop, cancel, pause, resume };
};

export async function startVoiceCapture(
  options: CaptureOptions = {},
): Promise<VoiceCaptureSession> {
  checkCancellation(options.signal);
  if (supportsWebVoiceCapture()) {
    try {
      return await startWebVoiceCapture(options);
    } catch (error) {
      checkCancellation(options.signal);
      // Do not route around a denied browser permission via the native bridge.
      if (isVoicePermissionDenied(error)) throw error;
      if (!nativeVoiceBridge()) throw error;
    }
  }
  if (!nativeVoiceBridge()) throw new Error('Voice capture unavailable');
  const capture = await startNativeVoiceCapture();
  if (options.signal?.aborted) {
    capture.cancel();
    checkCancellation(options.signal);
  }
  return capture;
}

export const extensionForVoiceMime = (mime: string) => {
  const normalized = mime.toLowerCase();
  if (normalized.includes('ogg')) return 'ogg';
  if (normalized.includes('mp4') || normalized.includes('m4a')) return 'm4a';
  if (normalized.includes('mpeg')) return 'mp3';
  if (normalized.includes('wav')) return 'wav';
  return 'webm';
};
