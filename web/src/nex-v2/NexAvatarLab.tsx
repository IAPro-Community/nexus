import React from 'react';
import { useTranslation } from 'react-i18next';
import { NEX_ACTS, type NexActId } from './motion/nexActs';
import type { NexOperationalMood } from './motion/nexBrain';
import styles from './NexAvatarView.module.scss';

const MOODS: readonly NexOperationalMood[] = [
  'idle',
  'working',
  'attention',
  'critical',
  'offline',
];
const ACTS = Object.keys(NEX_ACTS) as NexActId[];

export interface NexAvatarLabProps {
  mood: NexOperationalMood;
  act: NexActId | null;
  still: boolean;
  onMood: (mood: NexOperationalMood) => void;
  onAct: (act: NexActId) => void;
  onToggleStill: () => void;
}

/** Buttons that force each state and gesture; only in the lab window. */
export const NexAvatarLab: React.FC<NexAvatarLabProps> = ({
  mood,
  act,
  still,
  onMood,
  onAct,
  onToggleStill,
}) => {
  const { t } = useTranslation();
  return (
    <section className={styles.labPanel} aria-label={t('nexV2.labTitle')}>
      <div className={styles.labRow}>
        <span>{t('nexV2.moodLabel')}</span>
        <div className={styles.labChips}>
          {MOODS.map((id) => (
            <button
              key={id}
              type="button"
              data-lab-mood={id}
              aria-pressed={mood === id}
              onClick={() => onMood(id)}
            >
              {id}
            </button>
          ))}
        </div>
      </div>
      <div className={styles.labRow}>
        <span>{t('nexV2.behaviorLabel')}</span>
        <div className={styles.labChips}>
          {ACTS.map((id) => (
            <button
              key={id}
              type="button"
              data-lab-behavior={id}
              aria-pressed={act === id}
              onClick={() => onAct(id)}
            >
              {id}
            </button>
          ))}
        </div>
      </div>
      <div className={styles.labRow}>
        <button type="button" data-lab-reduced-motion aria-pressed={still} onClick={onToggleStill}>
          {t('nexV2.reducedMotionLabel')}
        </button>
      </div>
    </section>
  );
};

export default NexAvatarLab;
