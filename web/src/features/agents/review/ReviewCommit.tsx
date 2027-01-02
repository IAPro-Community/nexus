import React, { useState } from 'react';
import { Check, Copy, Undo2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Input } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import type { GitDiffFile } from '../../../types';
import { stagedPaths, unstagedPaths } from './reviewModel';
import type { ProjectDiff } from './useProjectDiff';
import styles from './ReviewPanel.module.scss';

/** Stages and commits. Rendered only while the review is released for changes. */
export const ReviewCommit: React.FC<{ source: ProjectDiff }> = ({ source }) => {
  const { t } = useTranslation();
  const [message, setMessage] = useState('');
  const { diff, indexBusy, runIndex } = source;
  if (!diff) return null;
  const files = asArray<GitDiffFile>(diff.files);
  const staged = stagedPaths(files);
  const unstaged = unstagedPaths(files);
  const suggestion = diff.commit_draft?.message;
  const busy = indexBusy !== '';

  const commit = async () => {
    if (await runIndex('commit', undefined, message.trim())) setMessage('');
  };

  return (
    <div className={styles.section} data-review-commit>
      <div className={styles.row}>
        {staged.length > 0 ? (
          <Button size="sm" disabled={busy} onClick={() => void runIndex('unstage', staged)}>
            <Undo2 size={13} aria-hidden="true" />
            {t('agents.diffDialog.unstageAll', { count: staged.length })}
          </Button>
        ) : null}
        {unstaged.length > 0 ? (
          <Button size="sm" disabled={busy} onClick={() => void runIndex('stage', unstaged)}>
            <Check size={13} aria-hidden="true" />
            {t('agents.diffDialog.stageAll', { count: unstaged.length })}
          </Button>
        ) : null}
        {suggestion ? (
          <Button size="sm" title={suggestion} onClick={() => setMessage(suggestion)}>
            <Copy size={13} aria-hidden="true" /> {t('agents.diffDialog.useSuggestion')}
          </Button>
        ) : null}
      </div>
      <div className={styles.row}>
        <Input
          className={styles.grow}
          value={message}
          onChange={setMessage}
          placeholder={t('agents.diffDialog.commitMessageLabel')}
          aria-label={t('agents.diffDialog.commitMessageLabel')}
          disabled={busy || staged.length === 0}
        />
        <Button
          size="sm"
          tone="brand"
          disabled={
            busy ||
            staged.length === 0 ||
            !message.trim() ||
            !diff.index_head ||
            !diff.index_fingerprint
          }
          onClick={() => void commit()}
        >
          <Check size={13} aria-hidden="true" />
          {t('agents.diffDialog.commitButton', { count: staged.length })}
        </Button>
      </div>
    </div>
  );
};
