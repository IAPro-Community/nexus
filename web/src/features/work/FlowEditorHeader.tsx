import React, { useState } from 'react';
import { MoreHorizontal, PenLine, Play, Save, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog, DropdownMenu, IconButton } from '../../design-system';
import menu from '../../shared/rowMenu.module.scss';
import styles from './FlowEditor.module.scss';
import type { FlowDraftEditorController } from './useFlowDraftEditor';

/** The plan, in one sentence, and the only button that leads to running it. */
export const FlowEditorHeader: React.FC<{
  flow: FlowDraftEditorController;
  onRequestChange?: () => void;
}> = ({ flow, onRequestChange }) => {
  const { t } = useTranslation();
  const [deleting, setDeleting] = useState(false);
  const { plan, steps, dirty, busy, maestroReview, review } = flow;
  const title = plan.title || t('flow.untitled');

  return (
    <header className={styles.header}>
      <div className={styles.title}>
        <h2>{title}</h2>
        <p>
          {t('flow.stepCount', { count: steps.length })}{' '}
          {t('flow.version', { n: plan.current_revision })}{' '}
          {dirty ? <strong>{t('flow.unsaved')}</strong> : t('flow.nothingRuns')}
        </p>
        {maestroReview ? (
          <p role="status">
            {t(flow.maestroOwned ? 'flow.maestroReviewHint' : 'flow.maestroPlanReviewOnly')}
          </p>
        ) : null}
      </div>
      <div className={styles.buttons}>
        {dirty ? (
          <Button disabled={busy} onClick={flow.discard}>
            {t('flow.discard')}
          </Button>
        ) : onRequestChange ? (
          <Button disabled={busy} onClick={onRequestChange}>
            <PenLine size={14} aria-hidden="true" /> {t('flow.requestChange')}
          </Button>
        ) : null}
        {dirty || maestroReview ? (
          <Button
            data-tour={maestroReview ? 'flow-maestro-save' : undefined}
            tone={maestroReview ? 'brand' : 'default'}
            disabled={!flow.canSave}
            aria-busy={flow.saving}
            onClick={() => void flow.save()}
          >
            <Save size={14} aria-hidden="true" /> {t('flow.save')}
          </Button>
        ) : null}
        {maestroReview ? null : (
          <Button
            tone="brand"
            disabled={busy || steps.length === 0 || flow.problems.length > 0}
            onClick={() => void review.start()}
          >
            <Play size={14} aria-hidden="true" />{' '}
            {t(review.busy ? 'flow.review.reading' : 'flow.approveAndRun')}
          </Button>
        )}
        <DropdownMenu.Root>
          <DropdownMenu.Trigger asChild>
            <IconButton label={t('flow.actions')} className={menu.trigger}>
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
                <Trash2 size={14} aria-hidden="true" /> {t('flow.delete')}
              </DropdownMenu.Item>
            </DropdownMenu.Content>
          </DropdownMenu.Portal>
        </DropdownMenu.Root>
      </div>
      <ConfirmDialog
        open={deleting}
        title={t('flow.delete')}
        description={t('flow.deleteConfirm', { title })}
        confirmLabel={t('flow.delete')}
        onCancel={() => setDeleting(false)}
        onConfirm={() => {
          setDeleting(false);
          void flow.remove();
        }}
      />
    </header>
  );
};
