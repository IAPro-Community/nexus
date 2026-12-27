import React from 'react';
import { LoaderCircle, Square } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconButton } from '../../design-system';
import { StopAgentDialog } from './StopAgentDialog';
import { useAgentStop } from './useAgentStop';
import styles from './StopAgentButton.module.scss';

/** Stops one agent from wherever it is shown: one tap, one confirmation. */
export const StopAgentButton: React.FC<{
  runtimeId: string;
  agentId?: string;
  name: string;
  projectName?: string;
  onStopped: () => void;
}> = ({ runtimeId, agentId, name, projectName, onStopped }) => {
  const { t } = useTranslation();
  const { state, stop, ask, dismiss } = useAgentStop({ runtimeId, agentId }, () => {
    toast.success(t('mobile.stop.done', { agent: name }));
    onStopped();
  });
  const stopping = state === 'stopping';
  return (
    <>
      <IconButton
        label={
          stopping
            ? t('mobile.stop.stopping', { agent: name })
            : t('mobile.stop.action', { agent: name })
        }
        className={styles.button}
        data-stop-state={state}
        aria-busy={stopping}
        disabled={stopping}
        onClick={ask}
      >
        {stopping ? (
          <LoaderCircle size={17} className={styles.spinner} aria-hidden="true" />
        ) : (
          <Square size={16} strokeWidth={2} aria-hidden="true" />
        )}
        <span className={styles.word} aria-hidden="true">
          {t('mobile.stop.word')}
        </span>
      </IconButton>
      <StopAgentDialog
        state={state}
        name={name}
        projectName={projectName}
        onConfirm={() => void stop()}
        onDismiss={dismiss}
      />
    </>
  );
};
