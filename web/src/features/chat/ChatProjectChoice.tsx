import React, { useRef, useState } from 'react';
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
  const [chosen, setChosen] = useState(projectId);
  // Some systems choose at every arrow key. The project opens only when the
  // person is done, or nobody could go past the next one with a keyboard.
  const browsing = useRef(false);
  const settle = () => {
    browsing.current = false;
    if (chosen !== projectId) onProject(chosen);
  };
  return (
    <label
      className={styles.choice}
      data-chat-project
      onPointerDown={() => {
        browsing.current = false;
      }}
      onKeyDown={(event) => {
        if (event.key === 'Enter') settle();
        else if (event.key !== 'Tab') browsing.current = true;
      }}
      onBlur={settle}
    >
      <span>{t('workspaceChat.newInProject')}</span>
      <Select
        value={chosen}
        disabled={locked}
        onChange={(next) => {
          setChosen(next);
          if (!browsing.current && next !== projectId) onProject(next);
        }}
        options={projects.map(({ id, name }) => ({ value: id, label: name || id }))}
      />
      {locked ? <small>{t('workspaceChat.projectLocked')}</small> : null}
    </label>
  );
};
