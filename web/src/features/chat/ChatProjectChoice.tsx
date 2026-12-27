import React from 'react';
import { useTranslation } from 'react-i18next';
import { Select } from '../../design-system';
import styles from './ChatProjectChoice.module.scss';

/** Which project a conversation that has not started yet belongs to. */
export const ChatProjectChoice: React.FC<{
  projectId: string;
  projects: { id: string; name: string }[];
  /** Files were chosen: they do not follow to another project. */
  locked: boolean;
  onProject: (projectId: string) => void;
}> = ({ projectId, projects, locked, onProject }) => {
  const { t } = useTranslation();
  return (
    <label className={styles.choice} data-chat-project>
      <span>{t('workspaceChat.newInProject')}</span>
      <Select
        value={projectId}
        disabled={locked}
        onChange={onProject}
        options={projects.map(({ id, name }) => ({ value: id, label: name || id }))}
      />
      {locked ? <small>{t('workspaceChat.projectLocked')}</small> : null}
    </label>
  );
};
