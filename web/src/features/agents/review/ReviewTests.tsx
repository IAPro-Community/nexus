import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, EmptyState } from '../../../design-system';
import type { GitDiffVerification } from '../../../types';
import { checkState, orderedChecks } from './reviewModel';
import { ReviewVerification } from './ReviewVerification';
import styles from './ReviewEvidence.module.scss';

const TONES = { passed: 'success', failed: 'danger', skipped: 'warning' } as const;

/** Commands that ran on this folder. Text written by an agent never appears as a pass. */
export const ReviewTests: React.FC<{ verification?: GitDiffVerification }> = ({ verification }) => {
  const { t, i18n } = useTranslation();
  const checks = orderedChecks(verification);
  if (checks.length === 0 && verification?.status !== 'pending') {
    return <EmptyState title={t('review.noTests')} hint={t('review.noTestsHint')} />;
  }
  const seconds = new Intl.NumberFormat(i18n.language, {
    style: 'unit',
    unit: 'second',
    maximumFractionDigits: 1,
  });
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' });
  return (
    <div className={styles.evidence}>
      {verification ? <ReviewVerification verification={verification} /> : null}
      <ul className={styles.checks} aria-label={t('review.tests')}>
        {checks.map((check, index) => {
          const state = checkState(check);
          return (
            <li key={`${check.command}:${index}`} data-check-state={state}>
              <div className={styles.check}>
                <code>{check.command || t('review.unnamedCheck')}</code>
                <Badge tone={TONES[state]}>{t(`review.check.${state}`)}</Badge>
              </div>
              <small>
                {t('review.exitCode', { code: check.exit_code })}
                {check.duration_ms ? ` · ${seconds.format(check.duration_ms / 1000)}` : ''}
                {check.verified_at ? ` · ${date.format(new Date(check.verified_at))}` : ''}
              </small>
              {check.output_snippet ? (
                <details open={state === 'failed'}>
                  <summary>{t('review.output')}</summary>
                  <pre tabIndex={0}>{check.output_snippet}</pre>
                </details>
              ) : null}
            </li>
          );
        })}
      </ul>
    </div>
  );
};
