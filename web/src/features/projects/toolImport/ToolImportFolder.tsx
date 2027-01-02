import React, { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Spinner } from '../../../design-system';
import type { ToolFolder } from '../../../types';
import { ToolImportConversation } from './ToolImportConversation';
import { FIRST_CONVERSATIONS, toggleFolder, type ToolSelection } from './toolImportModel';
import type { FolderConversations } from './useFolderConversations';
import styles from './ToolImport.module.scss';

export const ToolImportFolder: React.FC<{
  folder: ToolFolder;
  conversations: FolderConversations;
  withConversations: boolean;
  selection: ToolSelection;
  disabled: boolean;
  onChange: (next: ToolSelection) => void;
}> = ({ folder, conversations, withConversations, selection, disabled, onChange }) => {
  const { t } = useTranslation();
  const reason = useId();
  const [all, setAll] = useState(false);
  const kind =
    folder.kind === 'worktree'
      ? t('toolImport.worktree', { name: folder.worktree_of })
      : folder.kind === 'home'
        ? t('toolImport.home')
        : '';
  const title = (
    <span className={styles.name}>
      <strong>{folder.name}</strong>
      {folder.project_id ? <Badge tone="success">{t('toolImport.known')}</Badge> : null}
      {kind ? <Badge>{kind}</Badge> : null}
      <code title={folder.path}>{folder.path}</code>
    </span>
  );
  const list = Array.isArray(conversations) ? conversations : [];
  const visible = all ? list : list.slice(0, FIRST_CONVERSATIONS);
  return (
    <li className={styles.folder}>
      {folder.project_id && !folder.blocked ? (
        <div className={styles.row}>{title}</div>
      ) : (
        <label className={styles.row}>
          <input
            type="checkbox"
            checked={selection.folders.includes(folder.path)}
            disabled={disabled || Boolean(folder.blocked)}
            aria-describedby={folder.blocked ? reason : undefined}
            onChange={() => onChange(toggleFolder(selection, folder))}
          />
          {title}
        </label>
      )}
      {folder.blocked ? (
        <p id={reason} className={styles.reason}>
          {t(`apiErrors.${folder.blocked}`)}
        </p>
      ) : !withConversations ? null : conversations === undefined ? (
        <div className={styles.reading}>
          <Spinner label={t('toolImport.reading')} />
        </div>
      ) : conversations === 'failed' ? (
        <p className={styles.reason}>{t('toolImport.conversationsFailed')}</p>
      ) : list.length === 0 ? (
        <p className={styles.reason}>{t('toolImport.noConversations')}</p>
      ) : (
        <>
          <ul
            className={styles.conversations}
            aria-label={t('toolImport.conversations', { name: folder.name })}
          >
            {visible.map((conversation) => (
              <ToolImportConversation
                key={`${conversation.provider}:${conversation.id}`}
                folder={folder}
                conversation={conversation}
                selection={selection}
                disabled={disabled}
                onChange={onChange}
              />
            ))}
          </ul>
          {visible.length < list.length ? (
            <div className={styles.more}>
              <Button size="sm" tone="ghost" onClick={() => setAll(true)}>
                {t('toolImport.more', { count: list.length - visible.length })}
              </Button>
            </div>
          ) : null}
        </>
      )}
    </li>
  );
};
