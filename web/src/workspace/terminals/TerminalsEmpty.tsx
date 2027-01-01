import React from 'react';
import { Plus, Sparkles, TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState } from '../../design-system';
import type { WorkspaceCreateActions } from '../WorkspaceRenderer';
import { RunningTerminals } from './RunningTerminals';
import styles from './TerminalsHost.module.scss';

export const TerminalsEmpty: React.FC<{ createActions?: WorkspaceCreateActions }> = ({
  createActions,
}) => {
  const { t } = useTranslation();
  const { onNewAgent, onNewAISession, running } = createActions ?? {};
  return (
    <div className={`nx-terminals-empty ${styles.empty}`} role="status">
      <EmptyState
        icon={<TerminalSquare size={26} aria-hidden="true" />}
        title={t('workspace.noTerminalsOpen')}
        hint={t('workspace.noTerminalsDesc')}
        action={
          onNewAgent || onNewAISession ? (
            <div className={styles.emptyActions}>
              {onNewAISession ? (
                <Button size="sm" onClick={onNewAISession}>
                  <Sparkles size={15} aria-hidden="true" /> {t('workspace.newAISession')}
                </Button>
              ) : null}
              {onNewAgent ? (
                <Button size="sm" onClick={onNewAgent}>
                  <Plus size={15} aria-hidden="true" /> {t('workspace.newAgent')}
                </Button>
              ) : null}
            </div>
          ) : undefined
        }
      />
      {running?.length ? <RunningTerminals terminals={running} /> : null}
    </div>
  );
};
