import React, { useState } from 'react';
import { History, Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog } from '../../design-system';
import type { ComposerSession } from '../../types';
import { ComposerSessions } from './ComposerSessions';
import styles from './ComposerSurface.module.scss';

/** Moving between plans. On the start screen the saved ones are already listed below. */
export const ComposerTopBar: React.FC<{
  sessions: ComposerSession[];
  busy: boolean;
  /** Empty while no plan is open. */
  openId: string;
  onOpen: (id: string) => void;
  onNew: () => void;
  onDelete: (id: string, revision: number) => void;
}> = ({ sessions, busy, openId, onOpen, onNew, onDelete }) => {
  const { t } = useTranslation();
  const [listing, setListing] = useState(false);
  return (
    <div className={styles.topBar}>
      {openId ? (
        <>
          <Button onClick={() => setListing(true)}>
            <History size={14} aria-hidden="true" /> {t('work.composer.savedPlans')}
          </Button>
          <Button tone="brand" disabled={busy} onClick={onNew}>
            <Plus size={14} aria-hidden="true" /> {t('work.composer.newElaboration')}
          </Button>
        </>
      ) : null}
      <Dialog
        open={listing}
        title={t('work.composer.savedPlans')}
        onClose={() => setListing(false)}
      >
        <ComposerSessions
          sessions={sessions}
          busy={busy}
          openId={openId}
          onOpen={(id) => {
            setListing(false);
            if (id !== openId) onOpen(id);
          }}
          onDelete={onDelete}
        />
      </Dialog>
    </div>
  );
};
