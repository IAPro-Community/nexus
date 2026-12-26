import React, { useState } from 'react';
import { Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog, IconButton } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import type { ComposerSession } from '../../types';
import {
  composerSessionStateKey,
  formatComposerRelativeTime,
  formatComposerSessionTitle,
} from './composerModel';
import styles from './ComposerStart.module.scss';

const FIRST = 6;
const titleOf = (session: ComposerSession) =>
  formatComposerSessionTitle(session.title, session.id, session.created_at);

/** Plans saved in this project, ready to open again. */
export const ComposerSessions: React.FC<{
  sessions: ComposerSession[];
  busy: boolean;
  openId?: string;
  onOpen: (id: string) => void;
  onDelete: (id: string, revision: number) => void;
}> = ({ sessions, busy, openId, onOpen, onDelete }) => {
  const { t, i18n } = useTranslation();
  const [all, setAll] = useState(false);
  const [deleting, setDeleting] = useState<ComposerSession | null>(null);

  return (
    <SettingsCard title={t('work.composer.previousSessions')}>
      {(all ? sessions : sessions.slice(0, FIRST)).map((session) => (
        <div key={session.id} className={styles.session}>
          <button
            type="button"
            disabled={busy}
            aria-current={session.id === openId || undefined}
            onClick={() => onOpen(session.id)}
          >
            <strong>{titleOf(session)}</strong>
            <span>
              {t(composerSessionStateKey(session.state), session.state)}
              {', '}
              {formatComposerRelativeTime(session.updated_at, Date.now(), i18n.language)}
            </span>
          </button>
          <IconButton
            label={t('work.composer.deleteNamed', { title: titleOf(session) })}
            disabled={busy}
            onClick={() => setDeleting(session)}
          >
            <Trash2 size={14} aria-hidden="true" />
          </IconButton>
        </div>
      ))}
      {sessions.length > FIRST && !all ? (
        <div>
          <Button tone="ghost" onClick={() => setAll(true)}>
            {t('work.composer.showAll', { count: sessions.length })}
          </Button>
        </div>
      ) : null}
      <ConfirmDialog
        open={deleting !== null}
        title={t('work.composer.deleteElaboration')}
        description={t('work.composer.deleteElaborationConfirm', {
          title: deleting ? titleOf(deleting) : '',
        })}
        confirmLabel={t('work.composer.deleteElaboration')}
        onCancel={() => setDeleting(null)}
        onConfirm={() => {
          if (deleting) onDelete(deleting.id, deleting.revision);
          setDeleting(null);
        }}
      />
    </SettingsCard>
  );
};
