import React, { useState } from 'react';
import { MoreHorizontal, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, ConfirmDialog, DropdownMenu, IconButton, Segmented } from '../../design-system';
import menu from '../../shared/rowMenu.module.scss';
import type { ComposerSessionView } from '../../types';
import { formatComposerRelativeTime, formatComposerSessionTitle } from './composerModel';
import styles from './ComposerSurface.module.scss';

export type ComposerViewMode = 'plan' | 'conversation';

/** Which plan is open, when it was saved and how to look at it. */
export const ComposerHeader: React.FC<{
  view: ComposerSessionView;
  mode: ComposerViewMode;
  onMode: (mode: ComposerViewMode) => void;
  busy: boolean;
  onDelete: () => void;
  children?: React.ReactNode;
}> = ({ view, mode, onMode, busy, onDelete, children }) => {
  const { t, i18n } = useTranslation();
  const [deleting, setDeleting] = useState(false);
  const { session } = view;
  const title = formatComposerSessionTitle(session.title, session.id, session.created_at);
  const saved = formatComposerRelativeTime(session.updated_at, Date.now(), i18n.language);

  return (
    <header className={styles.header} data-tour="composer-session">
      <div className={styles.title}>
        <h2>{title}</h2>
        <p>
          {saved ? `${t('work.composer.savedAgo', { time: saved })} ` : ''}
          {t('work.composer.nothingRuns')}
        </p>
      </div>
      {session.state === 'FINALIZED' ? (
        <Badge tone="success">{t('work.composer.sessionState.FINALIZED')}</Badge>
      ) : null}
      <Segmented
        ariaLabel={t('work.composer.viewMode')}
        value={mode}
        onChange={(value) => onMode(value === 'conversation' ? value : 'plan')}
        options={[
          { value: 'plan', label: t('work.composer.viewPlan') },
          { value: 'conversation', label: t('work.composer.viewConversation') },
        ]}
      />
      {children}
      <DropdownMenu.Root>
        <DropdownMenu.Trigger asChild>
          <IconButton label={t('work.composer.planActions')} className={menu.trigger}>
            <MoreHorizontal size={16} aria-hidden="true" />
          </IconButton>
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content className={menu.menu} side="bottom" align="end">
            <DropdownMenu.Item
              className={menu.item}
              data-tone="danger"
              disabled={busy}
              onSelect={() => setDeleting(true)}
            >
              <Trash2 size={14} aria-hidden="true" />
              {t('work.composer.deleteElaboration')}
            </DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>
      <ConfirmDialog
        open={deleting}
        title={t('work.composer.deleteElaboration')}
        description={t('work.composer.deleteElaborationConfirm', { title })}
        confirmLabel={t('work.composer.deleteElaboration')}
        onCancel={() => setDeleting(false)}
        onConfirm={() => {
          setDeleting(false);
          onDelete();
        }}
      />
    </header>
  );
};
