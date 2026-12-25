import React, { useEffect, useState } from 'react';
import { FileDiff } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { GitDiffFile, GitDiffResult } from '../../types';
import { OverviewCard } from './OverviewCard';
import rows from './OverviewRows.module.scss';

type Reading = { state: 'loading' | 'failed' } | { state: 'read'; diff: GitDiffResult };

/** Changes waiting in the project folder. A failed reading is never "clean". */
export const ReviewCard: React.FC<{
  projectId: string;
  branch: string;
  /** Changes whenever the diff may have changed, such as when the dialog closes. */
  revision: number;
  onReview: () => void;
}> = ({ projectId, branch, revision, onReview }) => {
  const { t } = useTranslation();
  const [reading, setReading] = useState<Reading>({ state: 'loading' });

  useEffect(() => {
    let active = true;
    nexus
      .getProjectGitDiff(projectId)
      .then((diff) => active && setReading({ state: 'read', diff }))
      .catch(() => active && setReading({ state: 'failed' }));
    return () => {
      active = false;
    };
  }, [projectId, revision]);

  const files = reading.state === 'read' ? asArray<GitDiffFile>(reading.diff.files) : [];
  const sum = (key: 'additions' | 'deletions') =>
    files.reduce((total, file) => total + (file[key] || 0), 0);

  return (
    <OverviewCard id="overview-review-title" title={t('overview.review')}>
      <div className={rows.stack}>
        <strong>{branch}</strong>
        {files.length > 0 ? (
          <span className={rows.muted}>
            {t('overview.startOfDayModified', { count: files.length })}{' '}
            <span className={rows.added}>+{sum('additions')}</span>{' '}
            <span className={rows.removed}>−{sum('deletions')}</span>
          </span>
        ) : (
          <span className={rows.muted}>
            {reading.state === 'loading'
              ? t('common.loading')
              : reading.state === 'failed'
                ? t('overview.reviewUnknown')
                : t('overview.startOfDayClean')}
          </span>
        )}
        {files.length > 0 || reading.state === 'failed' ? (
          <div className={rows.actions}>
            <Button size="sm" onClick={onReview}>
              <FileDiff size={14} aria-hidden="true" /> {t('overview.reviewGitDiff')}
            </Button>
          </div>
        ) : null}
      </div>
    </OverviewCard>
  );
};
