import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { asStringArray } from '../../lib/safeArray';
import type { ComposerSessionView } from '../../types';
import { openComposerUnknowns, type ComposerActionPhase } from './composerModel';
import styles from './ComposerSide.module.scss';

/** One card that always says what to do now, and why something cannot be done yet. */
export const ComposerNextStep: React.FC<{
  view: ComposerSessionView;
  phase: ComposerActionPhase;
  busy: boolean;
  confirmGaps: boolean;
  onAnswer: () => void;
  onFinalize: (withGaps?: boolean) => void;
  /** Where a finished plan can go. */
  children: React.ReactNode;
}> = ({ view, phase, busy, confirmGaps, onAnswer, onFinalize, children }) => {
  const { t } = useTranslation();
  const pending = openComposerUnknowns(view).length;
  const missing = asStringArray(view.prompt_review?.missing);
  const contradictions = asStringArray(view.prompt_review?.contradictions);
  const summary =
    pending > 0
      ? t('work.composer.pendingDecision', { count: pending })
      : t(phase === 'elaborating' ? 'work.composer.stillDrafting' : 'work.composer.readyForReview');

  return (
    <SettingsCard title={t('work.composer.destinations')}>
      {phase === 'finalized' ? (
        children
      ) : (
        <div className={styles.stack}>
          <p role="status">{summary}</p>
          {missing.length ? (
            <p>
              {t('work.composer.promptReviewMissing')}: {missing.join(', ')}
            </p>
          ) : null}
          {contradictions.length ? (
            <p>
              {t('work.composer.promptReviewContradictions')}: {contradictions.join(', ')}
            </p>
          ) : null}
          {pending > 0 ? (
            <Button onClick={onAnswer}>{t('work.composer.answerToContinue')}</Button>
          ) : null}
          <Button
            tone={pending > 0 ? 'default' : 'brand'}
            disabled={busy}
            onClick={() => onFinalize()}
          >
            {t(busy ? 'work.composer.finalizing' : 'work.composer.reviewAndFinish')}
          </Button>
          {confirmGaps ? (
            <Button tone="warning" disabled={busy} onClick={() => onFinalize(true)}>
              {t('work.composer.finalizeWithGaps')}
            </Button>
          ) : null}
          <small>{t('work.composer.afterReview')}</small>
        </div>
      )}
    </SettingsCard>
  );
};
