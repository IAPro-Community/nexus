import React, { useCallback, useEffect, useRef, useState } from 'react';
import { ArrowLeft, ChevronLeft, ChevronRight, RefreshCw, SquareTerminal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  Button,
  Dialog,
  EmptyState,
  IconButton,
  InlineAlert,
  Segmented,
  Select,
  Spinner,
} from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { NexusRequestError } from '../../api';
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
import { checksCount } from './review/reviewModel';
import { ReviewLock } from './review/ReviewLock';
import { ReviewProof } from './review/ReviewProof';
import { ReviewSecondOpinion } from './review/ReviewSecondOpinion';
import { ReviewTests } from './review/ReviewTests';
import { ReviewVerification } from './review/ReviewVerification';
import styles from './PhoneDiffReview.module.scss';
import { useLastAgentInFolder } from './review/useLastAgentInFolder';

/** The changes of a project on a phone: the files, then one file at a time. */
export const PhoneDiffReview: React.FC<{
  project: Project;
  /** The agent whose work is being reviewed, and the folder it worked in. */
  agentId?: string;
  workspace?: string;
  onClose: () => void;
  onSentToAgent?: (agent: Agent) => void;
  /** Opens the terminal whose work is being reviewed. */
  onTerminal?: () => void;
}> = ({ project, agentId, workspace, onClose, onSentToAgent, onTerminal }) => {
  const { t } = useTranslation();
  const origin = workspace && workspace !== project.canonical_path ? workspace : '';
  const canChange = useSessionRole() === 'controller';
  const [agents, setAgents] = useState<Agent[]>([]);
  const [worktrees, setWorktrees] = useState<GitWorktree[]>([]);
  // null until the folder of the agent is known.
  const [worktree, setWorktree] = useState<string | null>(null);
  const author = useLastAgentInFolder(worktree || project.canonical_path);
  const [diff, setDiff] = useState<GitDiffResult | null>(null);
  const [path, setPath] = useState('');
  const [tab, setTab] = useState('changes');
  const [unlocked, setUnlocked] = useState(false);
  const editable = canChange && unlocked;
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
      // The Git API validates the requested folder. Never substitute the
      // primary worktree when the agent's folder is absent from the list.
      setWorktree(origin);
      if (list.status === 'fulfilled') setAgents(asArray<Agent>(list.value));
    });
    return () => {
      active = false;
    };
  }, [origin, project.id]);

  const load = useCallback(async () => {
    if (worktree === null) return;
    const id = ++request.current;
    setError('');
    try {
      const next = await nexus.getProjectGitDiff(project.id, worktree || undefined);
      if (id === request.current) setDiff(next);
    } catch (reason) {
      if (id === request.current) {
        setError(
          reason instanceof NexusRequestError && reason.code === 'WORKTREE_NOT_REGISTERED'
            ? t('mobile.review.worktreeUnavailable')
            : t('mobile.review.loadFailed'),
        );
      }
    }
  }, [project.id, t, worktree]);

  // A commit can finish after another folder was chosen: reload what is shown.
  const latestLoad = useRef(load);
  useEffect(() => {
    latestLoad.current = load;
  }, [load]);

  useEffect(() => {
    void load();
    return () => {
      request.current += 1;
    };
  }, [load]);

  const files = asArray<GitDiffFile>(diff?.files);
  const totalAdditions = files.reduce((sum, entry) => sum + (entry.additions || 0), 0);
  const totalDeletions = files.reduce((sum, entry) => sum + (entry.deletions || 0), 0);
  const index = files.findIndex((file) => file.path === path);
  const file = files[index];
  const changes = tab === 'changes' ? diff : null;
  const patch = asArray<GitDiffFilePatch>(diff?.file_patches).find(
    (entry) => entry.path === path,
  )?.patch;

  // A request quotes what was read: if that changed meanwhile, show it first.
  const stillCurrent = async () => {
    const id = request.current;
    const next = await nexus.getProjectGitDiff(project.id, worktree || undefined);
    const seen = (value: GitDiffResult | null) => {
      const patches = asArray<GitDiffFilePatch>(value?.file_patches);
      return JSON.stringify(path ? patches.find((entry) => entry.path === path) : patches);
    };
    if (seen(next) === seen(diff)) return true;
    // Another folder or a refresh meanwhile owns the screen.
    if (id === request.current) {
      setDiff(next);
      setError(t('mobile.review.diffChanged'));
    }
    return false;
  };

  return (
    <Dialog open full title={t('mobile.review.title')} onClose={onClose}>
      <div className={styles.review} data-feature-tour-scope data-tour="mobile-diff-review">
        {file ? (
          <div className={styles.fileBar}>
            <IconButton label={t('mobile.review.backToFiles')} onClick={() => setPath('')}>
              <ArrowLeft size={20} />
            </IconButton>
            <strong>{file.path}</strong>
            <small>
              {index + 1}/{files.length}
            </small>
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
              {files.length > 0
                ? ` · ${t('mobile.review.summaryCounts', {
                    count: files.length,
                    additions: totalAdditions,
                    deletions: totalDeletions,
                  })}`
                : ''}
            </p>
            {onTerminal ? (
              <IconButton label={t('review.openTerminal')} onClick={onTerminal}>
                <SquareTerminal size={18} />
              </IconButton>
            ) : null}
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
              setUnlocked(false);
              setWorktree(next);
            }}
            options={[
              { value: '', label: t('agents.diffDialog.primaryWorktree') },
              ...(worktree && !worktrees.some((entry) => entry.path === worktree)
                ? [{ value: worktree, label: worktree }]
                : []),
              ...worktrees
                .filter((entry) => entry.path !== project.canonical_path)
                .map((entry) => ({ value: entry.path, label: entry.branch || entry.path })),
            ]}
          />
        ) : null}
        {!file ? (
          <Segmented
            ariaLabel={t('review.sections')}
            value={tab}
            onChange={setTab}
            options={[
              { value: 'changes', label: t('review.changes') },
              {
                value: 'tests',
                label: `${t('review.tests')} ${checksCount(diff?.verification)}`.trim(),
              },
              { value: 'proof', label: t('review.proof') },
            ]}
          />
        ) : null}
        {error ? (
          <InlineAlert tone="danger">
            {error} <Button onClick={() => void load()}>{t('common.refresh')}</Button>
          </InlineAlert>
        ) : null}
        {!diff && !error ? <Spinner /> : null}
        {diff?.verification && tab === 'changes' ? (
          <ReviewVerification verification={diff.verification} />
        ) : null}
        {diff?.truncated ? (
          <InlineAlert tone="warning">{t('agents.diffDialog.truncated')}</InlineAlert>
        ) : null}
        {diff && !file && tab === 'tests' ? <ReviewTests verification={diff.verification} /> : null}
        {diff && !file && tab === 'proof' ? (
          <ReviewProof runId={diff.verification?.run_id} revision={diff.verification?.updated_at} />
        ) : null}
        {changes && files.length === 0 ? (
          <EmptyState
            title={t('mobile.review.emptyTitle')}
            hint={t('agents.diffDialog.cleanHint')}
          />
        ) : null}
        {file ? (
          <PhoneDiffFile patch={patch} />
        ) : changes && files.length > 0 ? (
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
        {changes && files.length > 0 && canChange && (
          <PhoneDiffAsk
            key={`${worktree ?? ''}:${file?.path ?? ''}`}
            diff={changes}
            scope={`${project.id}:${worktree}`}
            stillCurrent={stillCurrent}
            file={file?.path}
            agents={agents}
            agentId={(worktree === origin ? agentId : undefined) ?? author}
            onSent={(agent) => {
              if (onSentToAgent) onSentToAgent(agent);
              else onClose();
            }}
          />
        )}
        {changes && files.length > 0 && canChange && (
          // Hidden, not removed, so a consultation under way is not lost.
          <details className={styles.ask} hidden={Boolean(file)}>
            <summary>{t('review.secondOpinion.title')}</summary>
            <ReviewSecondOpinion
              key={worktree ?? ''}
              projectId={project.id}
              worktree={worktree ?? ''}
              authorId={author}
              receiverId={(worktree === origin ? agentId : undefined) ?? author}
              agents={agents}
              question=""
            />
          </details>
        )}
        {changes && files.length > 0 && !file ? (
          <div className={styles.lock}>
            <ReviewLock canChange={canChange} unlocked={editable} onChange={setUnlocked} />
          </div>
        ) : null}
        {changes && files.length > 0 && editable && !file ? (
          <PhoneDiffCommit
            key={worktree ?? ''}
            diff={changes}
            files={files}
            projectId={project.id}
            worktree={worktree || undefined}
            onChanged={() => latestLoad.current()}
          />
        ) : null}
      </div>
    </Dialog>
  );
};
