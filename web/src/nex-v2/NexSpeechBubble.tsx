import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { VolumeX, X } from 'lucide-react';
import './nexCompanionMessages';
import type { NexSpeech } from './useNexVoice';
import styles from './NexNotificationBubble.module.scss';

export interface NexSpeechBubbleProps {
  speech: NexSpeech;
  onDismiss: () => void;
  onHush: () => void;
}

/** Long enough to read calmly, never longer than twelve seconds. */
export function speechDurationMs(text: string): number {
  return Math.min(12_000, 5_000 + text.length * 70);
}

/**
 * A remark that leaves on its own. It is not a live region: small talk must not
 * interrupt a screen reader. Warnings use NexNotificationBubble.
 */
export const NexSpeechBubble: React.FC<NexSpeechBubbleProps> = ({ speech, onDismiss, onHush }) => {
  const { t } = useTranslation('nexCompanion');
  const [held, setHeld] = useState(false);
  useEffect(() => {
    if (held) return;
    const timer = window.setTimeout(onDismiss, speechDurationMs(speech.text));
    return () => window.clearTimeout(timer);
  }, [held, onDismiss, speech]);

  return (
    <aside
      className={`${styles.bubble} ${styles.speech}`}
      aria-label={t('speech')}
      data-nex-speech={speech.id}
      onPointerEnter={() => setHeld(true)}
      onPointerLeave={() => setHeld(false)}
      onFocus={() => setHeld(true)}
      onBlur={() => setHeld(false)}
    >
      <p className={styles.words}>{speech.text}</p>
      <div className={styles.actions}>
        <button
          type="button"
          className={styles.dismissBtn}
          aria-label={t('hush')}
          title={t('hush')}
          data-nex-speech-hush
          onClick={onHush}
        >
          <VolumeX size={14} aria-hidden="true" />
        </button>
        <button
          type="button"
          className={styles.dismissBtn}
          aria-label={t('close')}
          onClick={onDismiss}
        >
          <X size={14} aria-hidden="true" />
        </button>
      </div>
    </aside>
  );
};
