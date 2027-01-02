import React, { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert, Spinner } from '../../design-system';
import type { ComposerSessionView } from '../../types';
import { composerAiMissedLastTurn, composerPlanSections } from './composerPlanModel';
import styles from './ComposerPlan.module.scss';

/** The plan as a document: what is agreed so far, part by part. */
export const ComposerPlan: React.FC<{
  view: ComposerSessionView;
  /** A message is being answered: what is below may change. */
  updating?: boolean;
}> = ({ view, updating = false }) => {
  const { t } = useTranslation();
  const planId = useId();
  return (
    <div className={styles.plan} aria-busy={updating}>
      {updating ? <Spinner label={t('work.composer.updatingPlan')} /> : null}
      {composerAiMissedLastTurn(view) ? (
        <InlineAlert tone="warning" title={t('work.composer.aiMissedTitle')}>
          {t('work.composer.aiMissedHint')}
        </InlineAlert>
      ) : null}
      {composerPlanSections(view).map(({ id, lines }) => (
        <section key={id} aria-labelledby={`${planId}-${id}`}>
          <h3 id={`${planId}-${id}`}>{t(`work.composer.plan.${id}`)}</h3>
          {lines.length === 1 ? (
            <p>{lines[0]}</p>
          ) : (
            <ul>
              {lines.map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          )}
        </section>
      ))}
    </div>
  );
};
