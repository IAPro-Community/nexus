import React, { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { LoaderCircle, Mic, Square, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { nexus } from '../../nexus/api';
import {
  extensionForVoiceMime,
  isVoicePermissionDenied,
  startVoiceCapture,
  supportsVoiceCapture,
  type VoiceCaptureSession,
} from './voiceCapture';
import type { VoiceSettingsView, VoiceTranscribeResult } from './voiceModel';
import styles from './VoiceCaptureButton.module.scss';

let cachedSettings: VoiceSettingsView | null = null;
let settingsPromise: Promise<VoiceSettingsView> | null = null;

function loadSettings() {
  if (cachedSettings) return Promise.resolve(cachedSettings);
  if (settingsPromise) return settingsPromise;
  const request = nexus
    .getVoiceSettings()
    .then((settings) => {
      if (settingsPromise === request) cachedSettings = settings;
      return settings;
    })
    .finally(() => {
      if (settingsPromise === request) settingsPromise = null;
    });
  settingsPromise = request;
  return request;
}

export const invalidateVoiceSettingsCache = () => {
  cachedSettings = null;
  settingsPromise = null;
};

type VoiceCaptureButtonProps = {
  context: 'terminal' | 'nexus';
  sessionKey?: string;
  disabled?: boolean;
  showLabel?: boolean;
  className?: string;
  onFeedback?: (message: string) => void;
  onTranscript: (text: string, result: VoiceTranscribeResult) => void | Promise<void>;
};

type Attempt = {
  controller: AbortController;
  capture?: VoiceCaptureSession;
  timer?: number;
  finishing?: boolean;
};
type Phase = 'idle' | 'requesting' | 'recording' | 'transcribing' | 'error';

const EnabledVoiceCaptureButton: React.FC<VoiceCaptureButtonProps> = ({
  context,
  sessionKey,
  disabled = false,
  showLabel = false,
  className = '',
  onFeedback,
  onTranscript,
}) => {
  const { t } = useTranslation();
  const [settings, setSettings] = useState<VoiceSettingsView | null>(cachedSettings);
  const [state, setState] = useState<Phase>('idle');
  const [detail, setDetail] = useState('');
  const active = useRef<Attempt | null>(null);
  const callbacks = useRef({ onFeedback, onTranscript });
  useLayoutEffect(() => {
    callbacks.current = { onFeedback, onTranscript };
  }, [onFeedback, onTranscript]);

  const report = useCallback((phase: Phase, message: string) => {
    setState(phase);
    setDetail(message);
    callbacks.current.onFeedback?.(message);
  }, []);

  const discard = useCallback(() => {
    const job = active.current;
    active.current = null;
    if (!job) return;
    window.clearTimeout(job.timer);
    job.controller.abort();
    job.capture?.cancel();
  }, []);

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
      void loadSettings()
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
      if (cachedSettings) invalidateVoiceSettingsCache();
      refresh();
    };
    refresh();
    window.addEventListener('nexus:voice-settings', changed);
    return () => {
      version++;
      window.removeEventListener('nexus:voice-settings', changed);
    };
  }, [discard, report, t]);

  const finish = async (job: Attempt) => {
    if (job !== active.current || !job.capture || job.finishing) return;
    job.finishing = true;
    window.clearTimeout(job.timer);
    report('transcribing', t('mobile.voiceCapture.transcribing'));
    let failure = t('mobile.voiceCapture.captureFailed');
    try {
      const recording = await job.capture.stop();
      if (active.current !== job) return;
      if (!recording.blob.size) {
        report('error', t('mobile.voiceCapture.empty'));
        return;
      }
      const form = new FormData();
      form.append(
        'audio',
        recording.blob,
        `nexus-voice.${extensionForVoiceMime(recording.mimeType)}`,
      );
      form.append('duration_ms', String(recording.durationMs));
      if (settings?.language) form.append('language', settings.language);
      failure = t('mobile.voiceCapture.failed');
      const result = await nexus.transcribeVoice(form, job.controller.signal);
      if (active.current !== job) return;
      const text = result.text?.trim();
      if (!text) {
        report('error', t('mobile.voiceCapture.noText'));
        return;
      }
      failure = t('mobile.voiceCapture.deliveryFailed');
      await callbacks.current.onTranscript(text, result);
      if (active.current === job) report('idle', t('mobile.voiceCapture.done'));
    } catch {
      if (active.current === job) report('error', failure);
    } finally {
      if (active.current === job) active.current = null;
    }
  };

  if (
    !settings?.enabled ||
    !(context === 'terminal' ? settings.terminal_enabled : settings.nexus_control_enabled)
  )
    return null;
  const unavailable = !supportsVoiceCapture()
    ? t('mobile.voiceCapture.unavailable')
    : !settings.providers?.some((p) => p.enabled && p.configured)
      ? t('mobile.voiceCapture.provider')
      : '';

  const start = async () => {
    if (disabled || active.current) return;
    if (unavailable) return report('error', unavailable);
    const job: Attempt = { controller: new AbortController() };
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
      report('recording', t('mobile.voiceCapture.recording'));
      job.timer = window.setTimeout(
        () => void finish(job),
        Math.max(5, settings.max_capture_seconds || 60) * 1000,
      );
    } catch (error) {
      fail(error);
    }
  };

  const recording = state === 'recording';
  const busy = state === 'transcribing' || state === 'requesting';
  const cancellable = recording || busy;
  const cancel = () => {
    discard();
    report('idle', t('mobile.voiceCapture.cancelled'));
  };
  const cancelLabel =
    state === 'transcribing' ? t('mobile.cancelTranscription') : t('mobile.voiceCapture.cancel');
  const label = recording
    ? t('mobile.voiceCapture.stop')
    : busy
      ? detail
      : unavailable ||
        (context === 'terminal'
          ? t('mobile.voiceCapture.terminal')
          : t('mobile.voiceCapture.nexus'));
  return (
    <span
      className={`${styles.wrap} ${className}`}
      onKeyDown={(event) => {
        if (cancellable && event.key === 'Escape') {
          event.stopPropagation();
          cancel();
        }
      }}
    >
      <button
        type="button"
        className={styles.button}
        data-state={state}
        aria-label={label}
        title={detail || label}
        aria-pressed={recording}
        disabled={disabled || busy}
        onClick={() => {
          if (recording && active.current) void finish(active.current);
          else void start();
        }}
      >
        {busy ? (
          <LoaderCircle size={14} className={styles.spin} />
        ) : recording ? (
          <Square size={12} />
        ) : (
          <Mic size={14} />
        )}
        {showLabel && (
          <span>
            {recording
              ? t('mobile.voiceCapture.stopShort')
              : busy
                ? detail
                : t('mobile.voiceCapture.voice')}
          </span>
        )}
      </button>
      {cancellable && (
        <button
          type="button"
          className={styles.button}
          title={cancelLabel}
          aria-label={cancelLabel}
          onClick={cancel}
        >
          <X size={14} aria-hidden="true" />
        </button>
      )}
      {!onFeedback && (
        <span className={styles.srStatus} role="status" aria-live="polite">
          {detail}
        </span>
      )}
    </span>
  );
};

export const VoiceCaptureButton: React.FC<VoiceCaptureButtonProps> = (props) => {
  const { VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  return VOICE_ACTIONS_ENABLED ? <EnabledVoiceCaptureButton {...props} /> : null;
};
