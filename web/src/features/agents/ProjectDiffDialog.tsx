import React, { useCallback, useEffect, useRef, useState } from 'react';
import { Check, Copy, FileDiff, RefreshCw, Send, Undo2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Badge, Button, Dialog, EmptyState, IconButton, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type {
  Agent,
  GitDiffFile,
  GitDiffFilePatch,
  GitDiffResult,
  GitDiffScope,
  GitWorktree,
  Project,
} from '../../types';
import { useCompactViewport } from '../../shared/useCompactViewport';
import { buildDiffCommentPrompt } from './diffCommentPrompt';
import { PhoneDiffReview } from './PhoneDiffReview';
import { SideBySideDiff } from './SideBySideDiff';
import styles from './ProjectDiffDialog.module.scss';

interface ProjectDiffDialogProps {
  open: boolean;
  onClose: () => void;
  project: Project;
  agents: Agent[];
  /** Folder to review first; the project's own folder when absent. */
  workspace?: string;
  onSentToAgent?: (agent: Agent) => void;
}

/** Two columns on a computer; one file at a time on a phone. */
export const ProjectDiffDialog: React.FC<ProjectDiffDialogProps> = (props) => {
  const compact = useCompactViewport();
  if (!compact) return <DesktopDiffDialog {...props} />;
  return props.open ? <PhoneDiffReview {...props} /> : null;
};

const DesktopDiffDialog: React.FC<ProjectDiffDialogProps> = ({
  open,
  onClose,
  project,
  agents,
  workspace = '',
  onSentToAgent,
}) => {
  const { t } = useTranslation();
  const safeAgents = asArray<Agent>(agents);
  const [worktrees, setWorktrees] = useState<GitWorktree[]>([]);
  const [selectedWorktree, setSelectedWorktree] = useState(workspace);
  const [scope, setScope] = useState<GitDiffScope>('all');
  const [diff, setDiff] = useState<GitDiffResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const [selectedFile, setSelectedFile] = useState('');
  const [targetAgentId, setTargetAgentId] = useState('');
  const [comment, setComment] = useState('');
  const [indexBusy, setIndexBusy] = useState('');
  const [commitMessage, setCommitMessage] = useState('');
  const [diffView, setDiffView] = useState<'side-by-side' | 'unified'>('side-by-side');
  const requestId = useRef(0);

  useEffect(() => {
    if (!targetAgentId && safeAgents.length > 0) {
      setTargetAgentId(safeAgents[0].id);
    }
  }, [safeAgents, targetAgentId]);

  const loadDiff = useCallback(
    async (wt?: string) => {
      const id = ++requestId.current;
      setLoading(true);
      setDiff(null);
      setError('');
      try {
        const [diffRes, branchesRes] = await Promise.all([
          nexus.getProjectGitDiff(project.id, wt, scope),
          nexus.getProjectBranches(project.id),
        ]);
        if (id !== requestId.current) return;
        setDiff(diffRes);
        setWorktrees(asArray<GitWorktree>(branchesRes.worktrees));
      } catch (err) {
        if (id === requestId.current) {
          setError(err instanceof Error ? err.message : String(err));
        }
      } finally {
        if (id === requestId.current) setLoading(false);
      }
    },
    [project.id, scope],
  );

  useEffect(() => {
    if (!open) return;
    void loadDiff(selectedWorktree || undefined);
    return () => {
      requestId.current += 1;
    };
  }, [loadDiff, open, selectedWorktree]);

  const files = asArray<GitDiffFile>(diff?.files);
  const filePatches = asArray<GitDiffFilePatch>(diff?.file_patches);
  const patchByPath = new Map(filePatches.map((entry) => [entry.path, entry.patch]));
  const selectedPatch = selectedFile ? patchByPath.get(selectedFile) : undefined;
  const sideBySidePatch = selectedPatch || (filePatches.length === 1 ? filePatches[0].patch : '');

  // Index mutation (stage/unstage/commit) through the admitted SDK endpoint.
  // Every outcome reloads the diff from the store: the UI never assumes the
  // git operation succeeded beyond what the server confirms.
  const runIndex = async (
    action: 'stage' | 'unstage' | 'commit',
    paths?: string[],
    message?: string,
  ) => {
    setIndexBusy(action);
    setError('');
    try {
      await nexus.gitIndex(
        project.id,
        action,
        paths,
        message,
        selectedWorktree || undefined,
        action === 'commit' && diff?.index_head && diff.index_fingerprint
          ? { head: diff.index_head, fingerprint: diff.index_fingerprint }
          : undefined,
      );
      if (action === 'commit') {
        setCommitMessage('');
        toast.success(t('agents.diffDialog.commitDone'));
      } else {
        toast.success(
          action === 'stage'
            ? t('agents.diffDialog.stagedDone')
            : t('agents.diffDialog.unstagedDone'),
        );
      }
      await loadDiff(selectedWorktree || undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setIndexBusy('');
    }
  };

  const stagedPaths = files
    .filter((f) => f.index_status?.trim() && f.index_status !== '?')
    .map((f) => f.path);
  const unstagedPaths = files
    .filter((f) => f.worktree_status?.trim() || f.index_status === '?')
    .map((f) => f.path);

  const handleSelectFile = (path: string) => {
    setSelectedFile(path);
    setComment((prev) => {
      const marker = `@${path} `;
      return prev.includes(marker) ? prev : `${marker}${prev}`;
    });
  };

  const handleSend = async () => {
    const target = safeAgents.find((a) => a.id === targetAgentId);
    if (!target || !comment.trim() || !diff) return;
    setSending(true);
    setError('');
    try {
      const prompt = buildDiffCommentPrompt(diff, comment, selectedFile || undefined);
      await nexus.askAgent(target.id, prompt, true);
      toast.success(t('agents.diffDialog.sentToast', { name: target.name }));
      setComment('');
      onSentToAgent?.(target);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setSending(false);
    }
  };

  return (
    <Dialog open={open} onClose={onClose} title={t('agents.diffDialog.title')} wide>
      <div className={styles.container}>
        <div className={styles.toolbar}>
          <div className={styles.metaRow}>
            <FileDiff size={15} />
            <Badge tone="default">{diff?.branch || project.default_branch || 'main'}</Badge>
            <span>{t('agents.diffDialog.filesCount', { count: files.length })}</span>
            {diff?.truncated ? (
              <Badge tone="warning">{t('agents.diffDialog.truncated')}</Badge>
            ) : null}
          </div>
          <div className={styles.feedbackRow}>
            <select
              aria-label={t('agents.diffDialog.diffScope')}
              className={styles.selectInput}
              value={scope}
              onChange={(e) => {
                const value = e.currentTarget.value;
                if (value === 'all' || value === 'staged' || value === 'unstaged') {
                  setDiff(null);
                  setSelectedFile('');
                  setComment('');
                  setScope(value);
                }
              }}
            >
              <option value="all">{t('agents.diffDialog.scopeAll')}</option>
              <option value="staged">{t('agents.diffDialog.scopeStaged')}</option>
              <option value="unstaged">{t('agents.diffDialog.scopeUnstaged')}</option>
            </select>
            {worktrees.length > 1 ? (
              <select
                aria-label={t('agents.diffDialog.worktreeLabel')}
                className={styles.selectInput}
                value={selectedWorktree}
                onChange={(e) => {
                  setDiff(null);
                  setSelectedFile('');
                  setComment('');
                  setSelectedWorktree(e.currentTarget.value);
                }}
              >
                <option value="">{t('agents.diffDialog.primaryWorktree')}</option>
                {worktrees.map((wt) => (
                  <option key={wt.path} value={wt.path}>
                    {wt.branch || wt.path}
                  </option>
                ))}
              </select>
            ) : null}
            <Button
              size="sm"
              tone="ghost"
              disabled={loading}
              onClick={() => void loadDiff(selectedWorktree || undefined)}
            >
              <RefreshCw size={13} /> {t('common.refresh')}
            </Button>
          </div>
        </div>

        {error ? <p className={styles.errorText}>{error}</p> : null}

        {loading && !diff ? (
          <Spinner />
        ) : diff && files.length === 0 && !diff.diff_text ? (
          <EmptyState
            title={t(
              diff.is_clean ? 'agents.diffDialog.cleanTitle' : 'agents.diffDialog.scopeEmpty',
            )}
            hint={diff.is_clean ? t('agents.diffDialog.cleanHint') : undefined}
          />
        ) : (
          <div className={styles.layout}>
            <div className={styles.fileList} aria-label={t('agents.diffDialog.filesLabel')}>
              {files.map((file) => {
                const isStaged = Boolean(file.index_status?.trim() && file.index_status !== '?');
                const isUntracked = file.index_status === '?';
                return (
                  <div key={file.path} className={styles.fileRow}>
                    <button
                      type="button"
                      className={styles.fileButton}
                      onClick={() => handleSelectFile(file.path)}
                      title={file.path}
                    >
                      <span className={styles.filePath}>{file.path}</span>
                      <span className={styles.fileStats}>
                        {isUntracked ? (
                          <Badge tone="default">{t('agents.diffDialog.untrackedLabel')}</Badge>
                        ) : (
                          <>
                            {isStaged && (
                              <Badge tone="success">{t('agents.diffDialog.stagedLabel')}</Badge>
                            )}
                            {file.worktree_status?.trim() && (
                              <Badge tone="warning">{t('agents.diffDialog.unstagedLabel')}</Badge>
                            )}
                          </>
                        )}
                        +{file.additions} -{file.deletions}
                      </span>
                    </button>
                    <span className={styles.fileActions}>
                      {isStaged ? (
                        <IconButton
                          label={t('agents.diffDialog.unstageFile', { path: file.path })}
                          onClick={() => void runIndex('unstage', [file.path])}
                          disabled={indexBusy !== ''}
                        >
                          <Undo2 size={13} />
                        </IconButton>
                      ) : (
                        <IconButton
                          label={t('agents.diffDialog.stageFile', { path: file.path })}
                          onClick={() => void runIndex('stage', [file.path])}
                          disabled={indexBusy !== ''}
                        >
                          <Check size={13} />
                        </IconButton>
                      )}
                    </span>
                  </div>
                );
              })}
            </div>
            <div className={styles.diffPane}>
              <div
                className={styles.diffViewToggle}
                role="group"
                aria-label={t('agents.diffDialog.viewMode')}
              >
                <button
                  type="button"
                  onClick={() => setDiffView('side-by-side')}
                  aria-pressed={diffView === 'side-by-side'}
                  className={diffView === 'side-by-side' ? styles.viewToggleActive : undefined}
                >
                  {t('agents.diffDialog.sideBySide')}
                </button>
                <button
                  type="button"
                  onClick={() => setDiffView('unified')}
                  aria-pressed={diffView === 'unified'}
                  className={diffView === 'unified' ? styles.viewToggleActive : undefined}
                >
                  {t('agents.diffDialog.unified')}
                </button>
              </div>
              {diffView === 'side-by-side' && sideBySidePatch ? (
                <div className={styles.diffCode}>
                  <SideBySideDiff patch={sideBySidePatch} />
                </div>
              ) : (
                <pre className={styles.diffCode}>
                  {diff?.diff_text || t('agents.diffDialog.untrackedOnly')}
                </pre>
              )}
            </div>
          </div>
        )}

        {!loading && !error && diff ? (
          <div className={styles.feedbackForm}>
            <div className={styles.feedbackRow}>
              {stagedPaths.length > 0 ? (
                <Button
                  size="sm"
                  tone="ghost"
                  disabled={indexBusy !== ''}
                  onClick={() => void runIndex('unstage', stagedPaths)}
                >
                  <Undo2 size={13} />{' '}
                  {t('agents.diffDialog.unstageAll', { count: stagedPaths.length })}
                </Button>
              ) : null}
              {unstagedPaths.length > 0 ? (
                <Button
                  size="sm"
                  tone="ghost"
                  disabled={indexBusy !== ''}
                  onClick={() => void runIndex('stage', unstagedPaths)}
                >
                  <Check size={13} />{' '}
                  {t('agents.diffDialog.stageAll', { count: unstagedPaths.length })}
                </Button>
              ) : null}
              {diff.commit_draft?.message ? (
                <>
                  <strong>{t('agents.diffDialog.commitSuggestion')}</strong>
                  <code>{diff.commit_draft.message}</code>
                  <Button
                    size="sm"
                    tone="ghost"
                    onClick={() => setCommitMessage(diff.commit_draft?.message || commitMessage)}
                  >
                    <Copy size={13} /> {t('agents.diffDialog.useSuggestion')}
                  </Button>
                </>
              ) : null}
            </div>
            <div className={styles.feedbackRow}>
              <label htmlFor="diff-commit-message" className="nx-sr-only">
                {t('agents.diffDialog.commitMessageLabel')}
              </label>
              <input
                id="diff-commit-message"
                type="text"
                className={styles.selectInput}
                placeholder={t('agents.diffDialog.commitMessageLabel')}
                value={commitMessage}
                onChange={(e) => setCommitMessage(e.currentTarget.value)}
                disabled={indexBusy !== '' || stagedPaths.length === 0}
              />
              <Button
                size="sm"
                tone="brand"
                disabled={
                  indexBusy !== '' ||
                  stagedPaths.length === 0 ||
                  !commitMessage.trim() ||
                  !diff?.index_head ||
                  !diff.index_fingerprint
                }
                onClick={() => void runIndex('commit', undefined, commitMessage.trim())}
              >
                {indexBusy === 'commit' ? (
                  <RefreshCw size={13} className={styles.spin} />
                ) : (
                  <Check size={13} />
                )}
                {t('agents.diffDialog.commitButton', { count: stagedPaths.length })}
              </Button>
            </div>
          </div>
        ) : null}

        <div className={styles.feedbackForm}>
          <div className={styles.feedbackRow}>
            <label htmlFor="diff-review-agent" className="nx-sr-only">
              {t('agents.diffDialog.agentLabel')}
            </label>
            <select
              id="diff-review-agent"
              className={styles.selectInput}
              value={targetAgentId}
              onChange={(e) => setTargetAgentId(e.currentTarget.value)}
            >
              {safeAgents.map((agent) => (
                <option key={agent.id} value={agent.id}>
                  {agent.name} ({agent.role || 'developer'})
                </option>
              ))}
            </select>
            <Button
              size="sm"
              tone="brand"
              disabled={sending || !targetAgentId || !comment.trim() || !diff}
              onClick={() => void handleSend()}
            >
              <Send size={13} /> {t('agents.diffDialog.sendToAgent')}
            </Button>
          </div>
          <textarea
            className={styles.textarea}
            aria-label={t('agents.diffDialog.commentLabel')}
            placeholder={t('agents.diffDialog.commentPlaceholder')}
            value={comment}
            onChange={(e) => setComment(e.currentTarget.value)}
          />
        </div>
      </div>
    </Dialog>
  );
};
