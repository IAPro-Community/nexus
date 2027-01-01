import React, { useState } from 'react';
import { Check, Undo2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, EmptyState, IconButton, Segmented, Spinner } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import type { GitDiffFile, GitDiffFilePatch } from '../../../types';
import { SideBySideDiff } from '../SideBySideDiff';
import { isStaged, isUntracked } from './reviewModel';
import type { ProjectDiff } from './useProjectDiff';
import styles from './ReviewChanges.module.scss';

/** Changed files and the patch of the chosen one. Staging needs `editable`. */
export const ReviewChanges: React.FC<{
  source: ProjectDiff;
  editable: boolean;
  selectedFile: string;
  onSelectFile: (path: string) => void;
  /** Starts a note about a line of the file on screen. */
  onPickLine?: (path: string, line: number) => void;
}> = ({ source, editable, selectedFile, onSelectFile, onPickLine }) => {
  const { t } = useTranslation();
  const [view, setView] = useState('side-by-side');
  const { diff, loading, indexBusy, runIndex } = source;
  if (!diff) return loading ? <Spinner /> : null;

  const files = asArray<GitDiffFile>(diff.files);
  if (files.length === 0 && !diff.diff_text) {
    return (
      <EmptyState
        title={t(diff.is_clean ? 'agents.diffDialog.cleanTitle' : 'agents.diffDialog.scopeEmpty')}
        hint={diff.is_clean ? t('agents.diffDialog.cleanHint') : undefined}
      />
    );
  }
  const patches = asArray<GitDiffFilePatch>(diff.file_patches);
  const chosen = selectedFile || files[0]?.path;
  const patch = patches.find((entry) => entry.path === chosen)?.patch;

  return (
    <div className={styles.layout}>
      <ul className={styles.files} aria-label={t('agents.diffDialog.filesLabel')}>
        {files.map((file) => {
          const staged = isStaged(file);
          return (
            <li key={file.path}>
              <button
                type="button"
                className={styles.file}
                aria-current={file.path === chosen ? 'true' : undefined}
                onClick={() => onSelectFile(file.path)}
                title={file.path}
              >
                <span className={styles.path}>{file.path}</span>
                <span className={styles.stats}>
                  {isUntracked(file) ? (
                    <Badge>{t('agents.diffDialog.untrackedLabel')}</Badge>
                  ) : (
                    <>
                      {staged ? (
                        <Badge tone="success">{t('agents.diffDialog.stagedLabel')}</Badge>
                      ) : null}
                      {file.worktree_status?.trim() ? (
                        <Badge tone="warning">{t('agents.diffDialog.unstagedLabel')}</Badge>
                      ) : null}
                    </>
                  )}
                  +{file.additions} -{file.deletions}
                </span>
              </button>
              {editable ? (
                <IconButton
                  label={t(
                    staged ? 'agents.diffDialog.unstageFile' : 'agents.diffDialog.stageFile',
                    { path: file.path },
                  )}
                  onClick={() => void runIndex(staged ? 'unstage' : 'stage', [file.path])}
                  disabled={indexBusy !== ''}
                >
                  {staged ? <Undo2 size={13} /> : <Check size={13} />}
                </IconButton>
              ) : null}
            </li>
          );
        })}
      </ul>
      <div className={styles.patch}>
        <Segmented
          ariaLabel={t('agents.diffDialog.viewMode')}
          value={view}
          onChange={setView}
          options={[
            { value: 'side-by-side', label: t('agents.diffDialog.sideBySide') },
            { value: 'unified', label: t('agents.diffDialog.unified') },
          ]}
        />
        <div className={styles.code} tabIndex={0} role="region" aria-label={chosen}>
          {patch && view === 'side-by-side' ? (
            <SideBySideDiff
              patch={patch}
              onPickLine={onPickLine && chosen ? (line) => onPickLine(chosen, line) : undefined}
            />
          ) : (
            <pre>{patch || (patches.length === 0 && diff.diff_text) || t('review.noPatch')}</pre>
          )}
        </div>
      </div>
    </div>
  );
};
