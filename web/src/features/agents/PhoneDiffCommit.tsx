import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, ConfirmDialog, InlineAlert, Input } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { GitDiffFile, GitDiffResult } from '../../types';
import styles from './PhoneDiffReview.module.scss';

const isStaged = (file: GitDiffFile) =>
  Boolean(file.index_status?.trim() && file.index_status !== '?');

/** Commits what is staged, only after an explicit confirmation. */
export const PhoneDiffCommit: React.FC<{
  diff: GitDiffResult;
  files: GitDiffFile[];
  projectId: string;
  worktree?: string;
  onChanged: () => Promise<void>;
}> = ({ diff, files, projectId, worktree, onChanged }) => {
  const { t } = useTranslation();
  const [message, setMessage] = useState(diff.commit_draft?.message ?? '');
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const staged = files.filter(isStaged).length;
  const pending = files
    .filter((file) => !isStaged(file) || file.worktree_status?.trim())
    .map((file) => file.path);

  const run = async (action: 'stage' | 'commit') => {
    setConfirming(false);
    setBusy(true);
    setError('');
    try {
      await (action === 'stage'
        ? nexus.gitIndex(projectId, 'stage', pending, undefined, worktree)
        : nexus.gitIndex(
            projectId,
            'commit',
            undefined,
            message.trim(),
            worktree,
            diff.index_head && diff.index_fingerprint
              ? { head: diff.index_head, fingerprint: diff.index_fingerprint }
              : undefined,
          ));
      toast.success(
        t(action === 'stage' ? 'agents.diffDialog.stagedDone' : 'agents.diffDialog.commitDone'),
      );
      await onChanged();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  };

  return (
    <details className={styles.ask}>
      <summary>{t('mobile.review.commit')}</summary>
      {pending.length > 0 ? (
        <Button disabled={busy} onClick={() => void run('stage')}>
          {t('agents.diffDialog.stageAll', { count: pending.length })}
        </Button>
      ) : null}
      <Input
        value={message}
        onChange={setMessage}
        placeholder={t('agents.diffDialog.commitMessageLabel')}
        aria-label={t('agents.diffDialog.commitMessageLabel')}
      />
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      <Button
        tone="brand"
        disabled={
          busy || staged === 0 || !message.trim() || !diff.index_head || !diff.index_fingerprint
        }
        onClick={() => setConfirming(true)}
      >
        {t('agents.diffDialog.commitButton', { count: staged })}
      </Button>
      <ConfirmDialog
        open={confirming}
        title={t('mobile.review.confirmTitle', { count: staged })}
        description={message.trim()}
        confirmLabel={t('mobile.review.confirm')}
        onConfirm={() => void run('commit')}
        tone="brand"
        onCancel={() => setConfirming(false)}
      />
    </details>
  );
};
