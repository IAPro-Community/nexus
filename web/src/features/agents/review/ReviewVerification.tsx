import React from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert } from '../../../design-system';
import type { GitDiffVerification } from '../../../types';

const TONES = {
  passed: 'success',
  failed: 'danger',
  stale: 'warning',
  pending: 'info',
  missing: 'info',
} as const;

/** Whether the recorded checks still describe the code on screen. */
export const ReviewVerification: React.FC<{ verification: GitDiffVerification }> = ({
  verification,
}) => {
  const { t } = useTranslation();
  const passed = verification.passed_count ?? 0;
  const failed = verification.failed_count ?? 0;
  const command = verification.command || '';
  const messages = {
    passed: () => t('mobile.review.verificationPassed', { count: passed, command }),
    failed: () =>
      t('mobile.review.verificationFailed', { failed, total: passed + failed, command }),
    pending: () => t('mobile.review.verificationPending'),
    stale: () =>
      t('mobile.review.verificationStale', { sha: (verification.commit_sha ?? '').slice(0, 7) }),
    missing: () => t('mobile.review.verificationMissing'),
  };
  const status = verification.status in TONES ? verification.status : 'missing';
  return (
    <div data-verification-status={status}>
      <InlineAlert tone={TONES[status]}>{messages[status]()}</InlineAlert>
    </div>
  );
};
