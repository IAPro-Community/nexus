import React, { useRef, useState } from 'react';
import { MoreHorizontal, Pencil, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu, IconButton } from '../../design-system';
import type { WorkspaceChatSession } from '../../nexus/api';
import { formatOpenedAgo } from '../../shared/relativeTime';
import menu from '../../shared/rowMenu.module.scss';
import styles from './ChatSurface.module.scss';

export const ChatThreadRow: React.FC<{
  session: WorkspaceChatSession;
  current: boolean;
  onOpen: () => void;
  onRename: (title: string) => void;
  onDelete: () => void;
  /** A read-only device opens conversations and changes none. */
  readOnly?: boolean;
  /** The words a search found inside the conversation. */
  note?: string;
}> = ({ session, current, onOpen, onRename, onDelete, readOnly = false, note }) => {
  const { t, i18n } = useTranslation();
  const [draft, setDraft] = useState<string | null>(null);
  const renaming = useRef(false);
  const title = session.title || t('workspaceChat.untitled');

  const save = () => {
    const next = draft?.trim();
    setDraft(null);
    if (next && next !== session.title) onRename(next);
  };

  return (
    <li className={styles.row} data-current={current || undefined}>
      {draft === null ? (
        <button
          type="button"
          className={styles.open}
          aria-current={current || undefined}
          onClick={onOpen}
        >
          <strong>{title}</strong>
          <span>
            {session.active_run
              ? t('workspaceChat.answeringNow')
              : formatOpenedAgo(session.updated_at, i18n.language, '')}
          </span>
          {note ? <small className={styles.found}>{note}</small> : null}
        </button>
      ) : (
        <form
          onSubmit={(event) => {
            event.preventDefault();
            save();
          }}
        >
          <input
            autoFocus
            maxLength={200}
            value={draft}
            aria-label={t('workspaceChat.renameThread')}
            onChange={(event) => setDraft(event.target.value)}
            onBlur={save}
            onKeyDown={(event) => {
              if (event.key === 'Escape') setDraft(null);
            }}
          />
        </form>
      )}
      {readOnly ? null : (
        <DropdownMenu.Root>
          <DropdownMenu.Trigger asChild>
            <IconButton
              label={t('workspaceChat.threadActions', { name: title })}
              className={menu.trigger}
            >
              <MoreHorizontal size={16} aria-hidden="true" />
            </IconButton>
          </DropdownMenu.Trigger>
          <DropdownMenu.Portal>
            <DropdownMenu.Content
              className={menu.menu}
              side="bottom"
              align="end"
              onCloseAutoFocus={(event) => {
                // The name field takes the focus instead of the menu button.
                if (renaming.current) event.preventDefault();
                renaming.current = false;
              }}
            >
              <DropdownMenu.Item
                className={menu.item}
                onSelect={() => {
                  renaming.current = true;
                  // After the menu lets go of the focus, or the field would lose it at once.
                  window.setTimeout(() => setDraft(session.title), 0);
                }}
              >
                <Pencil size={14} aria-hidden="true" />
                {t('workspaceChat.renameThread')}
              </DropdownMenu.Item>
              <DropdownMenu.Item className={menu.item} data-tone="danger" onSelect={onDelete}>
                <Trash2 size={14} aria-hidden="true" />
                {t('workspaceChat.deleteThread')}
              </DropdownMenu.Item>
            </DropdownMenu.Content>
          </DropdownMenu.Portal>
        </DropdownMenu.Root>
      )}
    </li>
  );
};
