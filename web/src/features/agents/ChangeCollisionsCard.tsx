import React, { useCallback, useEffect, useState } from 'react';
import { TriangleAlert } from 'lucide-react';
import { Badge, Button } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { ChangeCollisionsReport } from '../../types';
import { useTranslation } from 'react-i18next';
import {
  confidenceLabelKey,
  hasPartialCoverage,
  sortCollisions,
  summarizeCollisions,
  worktreeLabel,
} from './changeCollisionsModel';
import styles from './ChangeCollisionsCard.module.scss';

/**
 * Read-only surface for the change-collision detector. It shows which files
 * are being changed by more than one worktree and keeps the detector's
 * uncertainty explicit: same-file candidates are never presented as
 * confirmed conflicts, and the card never blocks merges by itself.
 */
export const ChangeCollisionsCard: React.FC<{
  projectId: string;
  /** Changes when the person asks for a fresh scan. */
  revision?: number;
  onCompare: () => void;
}> = ({ projectId, revision = 0, onCompare }) => {
  const { t } = useTranslation();
  const [report, setReport] = useState<ChangeCollisionsReport | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const scan = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      setReport(await nexus.getProjectChangeCollisions(projectId));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  useEffect(() => {
    void scan();
  }, [scan, revision]);

  const collisions = report ? sortCollisions(report.collisions || []) : [];
  const partial = report ? hasPartialCoverage(report) : false;
  // Nothing found and everything scanned: the page stays quiet.
  if (!error && collisions.length === 0 && !partial) return null;

  const likely = report ? summarizeCollisions(report).hunkOverlaps > 0 : false;
  return (
    <section
      className={styles.card}
      data-tone={likely ? 'danger' : 'warning'}
      data-testid="change-collisions-card"
      aria-label={t('agents.collisions.title')}
    >
      <div className={styles.header}>
        <TriangleAlert size={16} aria-hidden="true" className={styles.icon} />
        <div className={styles.copy} role="status">
          {error ? <strong>{t('agents.collisions.error', { message: error })}</strong> : null}
          {!error && collisions.length > 0 ? (
            <strong>{t('agents.collisions.found', { count: collisions.length })}</strong>
          ) : null}
          {!error && partial ? (
            <span>
              {t('agents.collisions.partial', { count: (report?.scan_errors || []).length })}
            </span>
          ) : null}
        </div>
        {error || collisions.length === 0 ? (
          <Button disabled={loading} onClick={() => void scan()}>
            {t('agents.collisions.retry')}
          </Button>
        ) : (
          <Button onClick={onCompare}>{t('agents.collisions.compare')}</Button>
        )}
      </div>

      {!error && collisions.length > 0 ? (
        <details>
          <summary className={styles.summary}>{t('agents.collisions.details')}</summary>
          <ul className={styles.list}>
            {collisions.map((collision) => (
              <li
                key={`${collision.file}:${collision.worktrees.join('|')}`}
                className={styles.item}
              >
                <span className={styles.itemHeader}>
                  <span className={styles.file}>{collision.file}</span>
                  <Badge tone={collision.confidence === 'hunk-overlap' ? 'danger' : 'warning'}>
                    {t(confidenceLabelKey(collision))}
                  </Badge>
                </span>
                <span className={styles.worktrees}>
                  {collision.worktrees
                    .map((path) =>
                      worktreeLabel(path, report?.worktrees.find((w) => w.path === path)?.branch),
                    )
                    .join(', ')}
                </span>
              </li>
            ))}
          </ul>
          <p className={styles.hint}>{t('agents.collisions.reviewHint')}</p>
        </details>
      ) : null}
    </section>
  );
};
