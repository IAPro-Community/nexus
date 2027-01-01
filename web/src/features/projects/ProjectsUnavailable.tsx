import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert } from '../../design-system/primitives';
import { ReopenViaConnect } from '../../shared/ReopenViaConnect';
import styles from './ProjectsUnavailable.module.scss';

/** Why the list of projects could not be read. */
export type ProjectsProblem = 'database' | 'unreachable';

/**
 * Shown instead of the empty hub when the projects could not be read. An empty
 * list would look like a new installation and invite the person to start over.
 */
export const ProjectsUnavailable: React.FC<{
  problem: ProjectsProblem;
  detail?: string;
  onRetry: () => Promise<unknown>;
}> = ({ problem, detail, onRetry }) => {
  const { t } = useTranslation();
  const [retrying, setRetrying] = useState(false);
  const database = problem === 'database';
  const [failedAgain, setFailedAgain] = useState(false);
  // The button stays focusable while it works, so the keyboard keeps its place.
  const retry = async () => {
    if (retrying) return;
    setRetrying(true);
    setFailedAgain(false);
    try {
      await onRetry();
    } finally {
      // Still on screen: the projects could not be read this time either.
      setRetrying(false);
      setFailedAgain(true);
    }
  };
  return (
    <main className={styles.root} data-testid="projects-unavailable">
      <Card className={styles.card}>
        <h1>
          {t(
            database ? 'projectsUnavailable.databaseTitle' : 'projectsUnavailable.unreachableTitle',
          )}
        </h1>
        <InlineAlert tone="info">{t('projectsUnavailable.nothingDeleted')}</InlineAlert>
        {database ? (
          <>
            <p>{t('projectsUnavailable.databaseExplain')}</p>
            <ol>
              <li>
                {t('projectsUnavailable.stepDoctor')} <code>nexus doctor</code>
              </li>
              <li>{t('projectsUnavailable.stepBackup')}</li>
              <li>{t('projectsUnavailable.stepRestart')}</li>
            </ol>
          </>
        ) : (
          <p>{t('projectsUnavailable.unreachableExplain')}</p>
        )}
        {detail && (
          <details>
            <summary>{t('projectsUnavailable.detail')}</summary>
            <code>{detail}</code>
          </details>
        )}
        <Button tone="brand" aria-disabled={retrying} onClick={() => void retry()}>
          {retrying ? t('projectsUnavailable.retrying') : t('common.errorBoundaryTryAgain')}
        </Button>
        {/* A remote address that changed never answers again. */}
        {!database && <ReopenViaConnect />}
        <p role="status">{failedAgain ? t('projectsUnavailable.failedAgain') : ''}</p>
      </Card>
    </main>
  );
};
