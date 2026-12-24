import React, { useCallback, useEffect, useRef, useState } from 'react';
import { ArrowLeft, ChevronLeft, ChevronRight, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  Button,
  Dialog,
  EmptyState,
  IconButton,
  InlineAlert,
  Select,
  Spinner,
} from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import { useSessionRole } from '../../shared/useSessionRole';
import type {
  Agent,
  GitDiffFile,
  GitDiffFilePatch,
  GitDiffResult,
  GitWorktree,
  Project,
} from '../../types';
import { PhoneDiffAsk } from './PhoneDiffAsk';
import { PhoneDiffCommit } from './PhoneDiffCommit';
import { PhoneDiffFile } from './PhoneDiffFile';
import styles from './PhoneDiffReview.module.scss';

/** The changes of a project on a phone: the files, then one file at a time. */
export const PhoneDiffReview: React.FC<{
  project: Project;
  /** The agent whose work is being reviewed, and the folder it worked in. */
  agentId?: string;
  workspace?: string;
  onClose: () => void;
  onSentToAgent?: (agent: Agent) => void;
}> = ({ project, agentId, workspace, onClose, onSentToAgent }) => {
  const { t } = useTranslation();
  const canChange = useSessionRole() === 'controller';
  const [agents, setAgents] = useState<Agent[]>([]);
  const [worktrees, setWorktrees] = useState<GitWorktree[]>([]);
  // null until the folder of the agent is known.
  const [worktree, setWorktree] = useState<string | null>(null);
  const [diff, setDiff] = useState<GitDiffResult | null>(null);
  const [path, setPath] = useState('');
  const [error, setError] = useState('');
  const request = useRef(0);

  useEffect(() => {
    let active = true;
    void Promise.allSettled([
      nexus.getProjectBranches(project.id),
      nexus.listAgents(project.id),
    ]).then(([branches, list]) => {
      if (!active) return;
      const known =
        branches.status === 'fulfilled' ? asArray<GitWorktree>(branches.value.worktrees) : [];
      setWorktrees(known);
      setWorktree(
        workspace && workspace !== project.canonical_path
          ? (known.find((entry) => entry.path === workspace)?.path ?? '')
          : '',
      );
      if (list.status === 'fulfilled') setAgents(asArray<Agent>(list.value));
    });
    return () => {
      active = false;
    };
  }, [project.canonical_path, project.id, workspace]);

  const load = useCallback(async () => {
    if (worktree === null) return;
    const id = ++request.current;
    setError('');
    try {
      const next = await nexus.getProjectGitDiff(project.id, worktree || undefined);
      if (id === request.current) setDiff(next);
    } catch (reason) {
      if (id === request.current) setError(reason instanceof Error ? reason.message : `${reason}`);
    }
  }, [project.id, worktree]);

  useEffect(() => {
    void load();
    return () => {
      request.current += 1;
    };
  }, [load]);

  const files = asArray<GitDiffFile>(diff?.files);
  const index = files.findIndex((file) => file.path === path);
  const file = files[index];
  const patch = asArray<GitDiffFilePatch>(diff?.file_patches).find(
    (entry) => entry.path === path,
  )?.patch;

  return (
    <Dialog open full title={t('mobile.review.title')} onClose={onClose}>
      <div className={styles.review} data-tour="mobile-diff-review">
        {file ? (
          <div className={styles.fileBar}>
            <IconButton label={t('mobile.review.backToFiles')} onClick={() => setPath('')}>
              <ArrowLeft size={20} />
            </IconButton>
            <strong>{file.path}</strong>
            <IconButton
              label={t('mobile.review.previous')}
              disabled={index === 0}
              onClick={() => setPath(files[index - 1].path)}
            >
              <ChevronLeft size={20} />
            </IconButton>
            <IconButton
              label={t('mobile.review.next')}
              disabled={index === files.length - 1}
              onClick={() => setPath(files[index + 1].path)}
            >
              <ChevronRight size={20} />
            </IconButton>
          </div>
        ) : (
          <div className={styles.fileBar}>
            <p>
              {project.name}
              {diff?.branch ? `, ${diff.branch}` : ''}
            </p>
            <IconButton label={t('common.refresh')} onClick={() => void load()}>
              <RefreshCw size={18} />
            </IconButton>
          </div>
        )}
        {!file && worktrees.length > 1 ? (
          <Select
            value={worktree ?? ''}
            aria-label={t('agents.diffDialog.worktreeLabel')}
            onChange={(next) => {
              setDiff(null);
              setWorktree(next);
            }}
            options={[
              { value: '', label: t('agents.diffDialog.primaryWorktree') },
              ...worktrees
                .filter((entry) => entry.path !== project.canonical_path)
                .map((entry) => ({ value: entry.path, label: entry.branch || entry.path })),
            ]}
          />
        ) : null}
        {error ? (
          <InlineAlert tone="danger">
            {error} <Button onClick={() => void load()}>{t('common.refresh')}</Button>
          </InlineAlert>
        ) : null}
        {!diff && !error ? <Spinner /> : null}
        {diff?.truncated ? (
          <InlineAlert tone="warning">{t('agents.diffDialog.truncated')}</InlineAlert>
        ) : null}
        {diff && files.length === 0 ? (
          <EmptyState
            title={t('mobile.review.emptyTitle')}
            hint={t('agents.diffDialog.cleanHint')}
          />
        ) : null}
        {file ? (
          <PhoneDiffFile patch={patch} />
        ) : files.length > 0 ? (
          <ul className={styles.files} aria-label={t('agents.diffDialog.filesLabel')}>
            {files.map((entry) => {
              const cut = entry.path.lastIndexOf('/') + 1;
              return (
                <li key={entry.path}>
                  <button type="button" onClick={() => setPath(entry.path)}>
                    <span>
                      <strong>{entry.path.slice(cut)}</strong>
                      {cut > 0 ? <small>{entry.path.slice(0, cut)}</small> : null}
                    </span>
                    {entry.index_status === '?' ? (
                      <small>{t('agents.diffDialog.untrackedLabel')}</small>
                    ) : (
                      <small className={styles.counts}>
                        <ins>+{entry.additions}</ins> <del>-{entry.deletions}</del>
                      </small>
                    )}
                    <ChevronRight size={18} aria-hidden="true" />
                  </button>
                </li>
              );
            })}
          </ul>
        ) : null}
        {diff && files.length > 0 && canChange ? (
          <>
            <PhoneDiffAsk
              diff={diff}
              file={file?.path}
              agents={agents}
              agentId={agentId}
              onSent={(agent) => {
                onClose();
                onSentToAgent?.(agent);
              }}
            />
            {file ? null : (
              <PhoneDiffCommit
                diff={diff}
                files={files}
                projectId={project.id}
                worktree={worktree || undefined}
                onChanged={load}
              />
            )}
          </>
        ) : null}
      </div>
    </Dialog>
  );
};
