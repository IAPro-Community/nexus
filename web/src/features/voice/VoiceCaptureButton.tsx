import React, { useCallback, useEffect, useState } from 'react';
import { LoaderCircle, Mic, Pause, Play, RotateCcw, Square, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { transcribesHere } from './voiceSettingsCache';
import { useVoiceCapture } from './useVoiceCapture';
import { supportsVoiceCapture } from './voiceCapture';
import type { VoiceTranscribeResult } from './voiceModel';
import { VoiceNotice } from './VoiceNotice';
import styles from './VoiceCaptureButton.module.scss';

export { invalidateVoiceSettingsCache } from './voiceSettingsCache';

type VoiceCaptureButtonProps = {
  /** Where the text goes: 'field' is a text box the person reviews before sending. */
  context: 'terminal' | 'nexus' | 'field';
  sessionKey?: string;
  disabled?: boolean;
  showLabel?: boolean;
  className?: string;
  onFeedback?: (message: string) => void;
  onTranscript: (text: string, result: VoiceTranscribeResult) => void | Promise<void>;
};

const LABELS = { terminal: 'terminal', nexus: 'nexus', field: 'field' } as const;

const clock = (ms: number) => {
  const seconds = Math.floor(ms / 1000);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
};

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
  const [wrap, setWrap] = useState<HTMLSpanElement | null>(null);
  const isOnScreen = useCallback(() => wrap?.checkVisibility?.() !== false, [wrap]);
  const voice = useVoiceCapture({
    context,
    sessionKey,
    disabled,
    onFeedback,
    onTranscript,
    isOnScreen,
  });
  const { settings, state, detail, cancel } = voice;
  const capturing = state === 'recording' || state === 'paused';
  const busy = state === 'transcribing' || state === 'requesting';
  const cancellable = capturing || busy;

  // A dialog around the button listens for Escape on the document and would
  // close before the recording was cancelled.
  useEffect(() => {
    if (!cancellable || !wrap) return;
    const escape = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || !wrap.contains(event.target as Node)) return;
      event.stopPropagation();
      event.preventDefault();
      cancel();
    };
    window.addEventListener('keydown', escape, true);
    return () => window.removeEventListener('keydown', escape, true);
  }, [cancellable, cancel, wrap]);

  if (
    !settings?.enabled ||
    (context === 'terminal' && !settings.terminal_enabled) ||
    (context === 'nexus' && !settings.nexus_control_enabled)
  )
    return null;
  const unavailable = !supportsVoiceCapture()
    ? t('mobile.voiceCapture.unavailable')
    : !transcribesHere(settings) && !settings.providers?.some((p) => p.enabled && p.configured)
      ? t('mobile.voiceCapture.provider')
      : '';

  const label = capturing
    ? t('mobile.voiceCapture.stop')
    : busy
      ? detail
      : unavailable || t(`mobile.voiceCapture.${LABELS[context]}`);
  const control = (name: string, action: () => void, icon: React.ReactNode) => (
    <button type="button" className={styles.button} title={name} aria-label={name} onClick={action}>
      {icon}
    </button>
  );
  // These buttons leave the screen once used: the focus goes back to the microphone.
  const leaving = (name: string, action: () => void, icon: React.ReactNode) =>
    control(
      name,
      () => {
        wrap?.querySelector('button')?.focus();
        action();
      },
      icon,
    );
  return (
    <span ref={setWrap} className={`${styles.wrap} ${className}`}>
      <button
        type="button"
        className={styles.button}
        data-state={state}
        aria-label={label}
        title={detail || label}
        aria-pressed={capturing}
        disabled={disabled}
        aria-disabled={busy || undefined}
        onClick={() => {
          if (!busy) void (capturing ? voice.finish() : voice.start(unavailable));
        }}
      >
        {busy ? (
          <LoaderCircle size={14} className={styles.spin} />
        ) : capturing ? (
          <Square size={12} />
        ) : (
          <Mic size={14} />
        )}
        {showLabel && (
          <span>
            {capturing
              ? t('mobile.voiceCapture.stopShort')
              : busy
                ? detail
                : t(`mobile.voiceCapture.${context === 'field' ? 'dictate' : 'voice'}`)}
          </span>
        )}
      </button>
      {capturing && (
        <span className={styles.time} data-paused={state === 'paused' || undefined}>
          {clock(voice.elapsedMs)}
        </span>
      )}
      {capturing &&
        voice.canPause &&
        (state === 'paused'
          ? control(t('mobile.voiceCapture.resume'), voice.togglePause, <Play size={14} />)
          : control(t('mobile.voiceCapture.pause'), voice.togglePause, <Pause size={14} />))}
      {voice.canRetry &&
        leaving(t('mobile.voiceCapture.retry'), () => void voice.retry(), <RotateCcw size={14} />)}
      {cancellable &&
        leaving(
          state === 'transcribing'
            ? t('mobile.cancelTranscription')
            : t('mobile.voiceCapture.cancel'),
          voice.cancel,
          <X size={14} />,
        )}
      {voice.canRetry &&
        !cancellable &&
        leaving(t('mobile.voiceCapture.discard'), voice.cancel, <X size={14} />)}
      {!onFeedback &&
        !voice.canRetry &&
        state === 'error' &&
        leaving(t('mobile.voiceCapture.dismiss'), voice.dismiss, <X size={14} />)}
      {/* Without someone else showing it, a failure has to be readable here. */}
      {!onFeedback && (
        <span className={styles.srStatus} role="status" aria-live="polite">
          {detail}
        </span>
      )}
      {!onFeedback && state === 'error' && wrap && <VoiceNotice anchor={wrap} text={detail} />}
    </span>
  );
};

export const VoiceCaptureButton: React.FC<VoiceCaptureButtonProps> = (props) => {
  const { VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  return VOICE_ACTIONS_ENABLED ? <EnabledVoiceCaptureButton {...props} /> : null;
};
