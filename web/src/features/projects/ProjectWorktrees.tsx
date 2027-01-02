import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { nexus } from '../../nexus/api';
import { folderName } from '../../shared/runtimeStatus';
import type {
  Agent,
  ChangeCollisionsReport,
  GitWorktree,
  Project,
  RuntimeSession,
} from '../../types';
import { agentsInFolder, worktreeChanges } from './projectRowModel';
import styles from './ProjectWorktrees.module.scss';

/** The other checkouts of the open project, who is in them and what changed. */
export const ProjectWorktrees: React.FC<{
  project: Project;
  worktrees: GitWorktree[];
  agents: Agent[];
  runtimes: RuntimeSession[];
  /** Changes when the person asks for a fresh read. */
  revision: number;
  onReview: (path: string) => void;
}> = ({ project, worktrees, agents, runtimes, revision, onReview }) => {
  const { t } = useTranslation();
  const [report, setReport] = useState<ChangeCollisionsReport | null>(null);
  const [reading, setReading] = useState(true);

  useEffect(() => {
    let active = true;
    setReading(true);
    nexus
      .getProjectChangeCollisions(project.id)
      .catch(() => null)
      .then((next) => {
        if (!active) return;
        setReport(next);
        setReading(false);
      });
    return () => {
      active = false;
    };
  }, [project.id, revision]);

  const changesOf = (path: string) => {
    if (reading) return t('projectManager.folder.reading');
    const count = worktreeChanges(report, path);
    if (count === null) return t('projectManager.changesUnread');
    return count > 0
      ? t('projectManager.changedFiles', { count })
      : t('projectManager.noTrackedChanges');
  };

  return (
    <section className={styles.card} aria-labelledby="project-worktrees-title">
      <h2 className={styles.title} id="project-worktrees-title">
        {t('projectManager.worktreesOf', { name: project.name || project.id })}
      </h2>
      <ul className={styles.list}>
        {worktrees.map((worktree) => {
          const label =
            worktree.detached || !worktree.branch ? folderName(worktree.path) : worktree.branch;
          const people = agentsInFolder(worktree.path, agents, runtimes);
          return (
            <li key={worktree.path} className={styles.row}>
              <span className={styles.identity}>
                <span className={styles.branch}>{label}</span>
                <span className={styles.path}>{worktree.path}</span>
              </span>
              <span className={styles.state}>
                {worktree.prunable ? (
                  <Badge tone="warning">{t('projectManager.folder.missing')}</Badge>
                ) : (
                  <>
                    {people.length > 0 ? <strong>{people.join(', ')}</strong> : null}
                    <span>{changesOf(worktree.path)}</span>
                  </>
                )}
              </span>
              {worktree.prunable ? null : (
                <Button
                  size="sm"
                  aria-label={t('projectManager.reviewNamed', { name: label })}
                  onClick={() => onReview(worktree.path)}
                >
                  {t('projectManager.review')}
                </Button>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
};
