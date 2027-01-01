import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  extensionForVoiceMime,
  isVoicePermissionDenied,
  startVoiceCapture,
  type VoiceCaptureSession,
} from './voiceCapture';
import { voiceFailureKey } from './voiceFailure';
import type { VoiceSettingsView, VoiceTranscribeResult } from './voiceModel';
import { toWav } from './wav';
import {
  cachedVoiceSettings,
  invalidateVoiceSettingsCache,
  loadVoiceSettings,
  transcribesHere,
  voiceSettingsForAudio,
} from './voiceSettingsCache';
import { voiceTransport } from './voiceTransport';

export type VoicePhase = 'idle' | 'requesting' | 'recording' | 'paused' | 'transcribing' | 'error';

/** How long a paused microphone stays open before it is closed. */
const PAUSE_LIMIT_MS = 120_000;

type Attempt = {
  controller: AbortController;
  capture?: VoiceCaptureSession;
  timer?: number;
  finishing?: boolean;
  /** Time already recorded, and when the current stretch began. */
  recordedMs: number;
  since?: number;
};

/** What a failed attempt left behind, so asking again costs no new speech. */
type Kept = { form: FormData; result?: VoiceTranscribeResult };

type Options = {
  context: string;
  sessionKey?: string;
  disabled: boolean;
  onFeedback?: (message: string) => void;
  onTranscript: (text: string, result: VoiceTranscribeResult) => void | Promise<void>;
  /** False once the button is no longer drawn: a hidden or minimised screen. */
  isOnScreen: () => boolean;
};

export function useVoiceCapture({
  context,
  sessionKey,
  disabled,
  onFeedback,
  onTranscript,
  isOnScreen,
}: Options) {
  const { t } = useTranslation();
  const [settings, setSettings] = useState<VoiceSettingsView | null>(cachedVoiceSettings);
  const [state, setState] = useState<VoicePhase>('idle');
  const [detail, setDetail] = useState('');
  const [elapsedMs, setElapsedMs] = useState(0);
  const [canRetry, setCanRetry] = useState(false);
  const [canPause, setCanPause] = useState(false);
  const active = useRef<Attempt | null>(null);
  const kept = useRef<Kept | null>(null);
  const callbacks = useRef({ onFeedback, onTranscript, isOnScreen });
  useLayoutEffect(() => {
    callbacks.current = { onFeedback, onTranscript, isOnScreen };
  }, [onFeedback, onTranscript, isOnScreen]);
  const hideRef = useRef(() => {});

  const report = useCallback((phase: VoicePhase, message: string) => {
    setState(phase);
    setDetail(message);
    callbacks.current.onFeedback?.(message);
  }, []);

  const keep = useCallback((next: Kept | null) => {
    kept.current = next;
    setCanRetry(next !== null);
  }, []);

  const discard = useCallback(() => {
    keep(null);
    const job = active.current;
    active.current = null;
    if (!job) return;
    window.clearTimeout(job.timer);
    job.controller.abort();
    job.capture?.cancel();
  }, [keep]);

  useLayoutEffect(() => {
    setState('idle');
    setDetail('');
    const reset = () => {
      discard();
      report('idle', '');
    };
    window.addEventListener('pagehide', reset);
    return () => {
      window.removeEventListener('pagehide', reset);
      discard();
      callbacks.current.onFeedback?.('');
    };
  }, [context, sessionKey, disabled, discard, report]);

  useEffect(() => {
    let version = 0;
    const refresh = () => {
      const current = ++version;
      void loadVoiceSettings()
        .then((next) => {
          if (current === version) setSettings(next);
        })
        .catch(() => {
          if (current === version) report('error', t('mobile.voiceCapture.settingsFailed'));
        });
    };
    const changed = () => {
      discard();
      report('idle', '');
      setSettings(null);
      if (cachedVoiceSettings()) invalidateVoiceSettingsCache();
      refresh();
    };
    refresh();
    window.addEventListener('nexus:voice-settings', changed);
    return () => {
      version++;
      window.removeEventListener('nexus:voice-settings', changed);
    };
  }, [discard, report, t]);

  useEffect(() => {
    if (state !== 'recording') return;
    const tick = () => {
      const job = active.current;
      if (job?.since) setElapsedMs(job.recordedMs + Date.now() - job.since);
      if (!callbacks.current.isOnScreen()) hideRef.current();
    };
    const id = window.setInterval(tick, 250);
    return () => window.clearInterval(id);
  }, [state]);

  /** Transcribes what was recorded and hands the text over. */
  const send = async (job: Attempt, audio: Kept) => {
    report('transcribing', t('mobile.voiceCapture.transcribing'));
    let result = audio.result;
    try {
      result ??= await voiceTransport().transcribe(audio.form, job.controller.signal);
      if (active.current !== job) return;
      const text = result.text?.trim();
      if (!text) {
        report('error', t('mobile.voiceCapture.noText'));
        return;
      }
      await callbacks.current.onTranscript(text, result);
      if (active.current === job) report('idle', t('mobile.voiceCapture.done'));
    } catch (error) {
      if (active.current !== job) return;
      // A spoken command that was refused, or stopped halfway, must not run again.
      const command = context === 'nexus' && result !== undefined;
      if (!command) keep({ form: audio.form, result });
      const cause = command ? 'commandFailed' : result ? 'deliveryFailed' : voiceFailureKey(error);
      report('error', t(`mobile.voiceCapture.${cause}`));
    } finally {
      if (active.current === job) active.current = null;
    }
  };

  const finish = async () => {
    const job = active.current;
    if (!job?.capture || job.finishing) return;
    job.finishing = true;
    window.clearTimeout(job.timer);
    report('transcribing', t('mobile.voiceCapture.transcribing'));
    let recording;
    try {
      recording = await job.capture.stop();
    } catch {
      if (active.current !== job) return;
      active.current = null;
      report('error', t('mobile.voiceCapture.captureFailed'));
      return;
    }
    if (active.current !== job) return;
    if (!recording.blob.size) {
      active.current = null;
      report('error', t('mobile.voiceCapture.empty'));
      return;
    }
    const form = new FormData();
    const current = await voiceSettingsForAudio().catch(() => settings);
    if (active.current !== job) return;
    if (transcribesHere(current)) {
      let wav: Blob;
      try {
        wav = await toWav(recording.blob);
      } catch {
        if (active.current !== job) return;
        active.current = null;
        report('error', t('mobile.voiceCapture.captureFailed'));
        return;
      }
      if (active.current !== job) return;
      form.append('audio', wav, 'nexus-voice.wav');
    } else {
      form.append(
        'audio',
        recording.blob,
        `nexus-voice.${extensionForVoiceMime(recording.mimeType)}`,
      );
    }
    form.append('duration_ms', String(recording.durationMs));
    if (settings?.language) form.append('language', settings.language);
    await send(job, { form });
  };

  const finishRef = useRef(finish);
  useLayoutEffect(() => {
    finishRef.current = finish;
  });

  // The limit counts recorded time, so a pause does not eat into it.
  const arm = (job: Attempt) => {
    const limit = Math.max(5, settings?.max_capture_seconds || 60) * 1000;
    job.since = Date.now();
    job.timer = window.setTimeout(() => void finishRef.current(), limit - job.recordedMs);
  };
  const start = async (unavailable: string) => {
    if (disabled || active.current) return;
    if (unavailable) return report('error', unavailable);
    keep(null);
    setElapsedMs(0);
    const job: Attempt = { controller: new AbortController(), recordedMs: 0 };
    active.current = job;
    report('requesting', t('mobile.voiceCapture.request'));
    const fail = (error?: unknown) => {
      if (active.current !== job) return;
      discard();
      report(
        'error',
        isVoicePermissionDenied(error)
          ? t('mobile.voiceCapture.permission')
          : t('mobile.voiceCapture.captureFailed'),
      );
    };
    try {
      const capture = await startVoiceCapture({ signal: job.controller.signal, onError: fail });
      if (active.current !== job) {
        capture.cancel();
        return;
      }
      job.capture = capture;
      setCanPause(Boolean(capture.pause));
      report('recording', t('mobile.voiceCapture.recording'));
      arm(job);
    } catch (error) {
      fail(error);
    }
  };

  const togglePause = () => {
    const job = active.current;
    if (!job?.capture?.pause || job.finishing) return;
    if (job.since) {
      job.capture.pause();
      window.clearTimeout(job.timer);
      job.recordedMs += Date.now() - job.since;
      job.since = undefined;
      setElapsedMs(job.recordedMs);
      job.timer = window.setTimeout(() => {
        discard();
        report('error', t('mobile.voiceCapture.pauseExpired'));
      }, PAUSE_LIMIT_MS);
      report('paused', t('mobile.voiceCapture.paused'));
    } else {
      window.clearTimeout(job.timer);
      job.capture.resume?.();
      report('recording', t('mobile.voiceCapture.recording'));
      arm(job);
    }
  };

  const retry = async () => {
    const audio = kept.current;
    if (!audio || active.current || disabled) return;
    keep(null);
    const job: Attempt = { controller: new AbortController(), recordedMs: 0, finishing: true };
    active.current = job;
    await send(job, audio);
  };

  const cancel = () => {
    discard();
    report('idle', t('mobile.voiceCapture.cancelled'));
  };

  const dismiss = () => {
    discard();
    report('idle', '');
  };

  // Nobody sees the microphone any more: stop listening, and send nothing.
  useLayoutEffect(() => {
    hideRef.current = () => {
      const job = active.current;
      if (!job?.since || job.finishing) return;
      if (job.capture?.pause) togglePause();
      else cancel();
    };
  });

  return {
    settings,
    state,
    detail,
    elapsedMs,
    canRetry,
    canPause,
    start,
    finish,
    togglePause,
    retry,
    cancel,
    dismiss,
  };
}
