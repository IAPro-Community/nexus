import React, { useEffect, useRef } from 'react';
import { Check, TriangleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../../design-system';
import type { Project, ToolConversation, ToolImportResult } from '../../../types';
import styles from './ToolImport.module.scss';

const folderOf = (path: string) => path.split(/[/\\]/).filter(Boolean).pop() ?? path;

/** What happened with each thing the person chose, one by one. */
export const ToolImportResults: React.FC<{
  results: ToolImportResult[];
  projects: Project[];
  conversations: ToolConversation[];
  onOpen: (project: Project) => void;
}> = ({ results, projects, conversations, onOpen }) => {
  const { t } = useTranslation();
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  const opened = results.some((item) => item.result === 'opened');
  return (
    <>
      <h3 ref={heading} tabIndex={-1} className={styles.resultTitle}>
        {t('toolImport.resultTitle')}
      </h3>
      <ul className={styles.results}>
        {results.map((item, index) => {
          const refused = item.result === 'refused';
          const talk = conversations.find((entry) => entry.id === item.conversation_id);
          const project = projects.find((entry) => entry.id === item.project_id);
          const Icon = refused ? TriangleAlert : Check;
          return (
            <li key={index} className={styles.result} data-refused={refused || undefined}>
              <Icon size={15} aria-hidden="true" />
              <span className={styles.talk}>
                <strong>{project?.name ?? folderOf(item.path)}</strong>
                {item.conversation_id ? (
                  <span>{talk?.title || t('toolImport.untitled')}</span>
                ) : null}
                <small>
                  {refused ? t(`apiErrors.${item.code}`) : t(`toolImport.${item.result}`)}
                </small>
              </span>
            </li>
          );
        })}
      </ul>
      {opened ? <p className={styles.hint}>{t('toolImport.where')}</p> : null}
      {projects.length > 0 ? (
        <div className={styles.openProjects}>
          {projects.map((project) => (
            <Button key={project.id} onClick={() => onOpen(project)}>
              {t('toolImport.openProject', { name: project.name })}
            </Button>
          ))}
        </div>
      ) : null}
    </>
  );
};
