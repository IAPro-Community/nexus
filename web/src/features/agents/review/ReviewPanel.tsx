import React, { useEffect, useState } from 'react';
import { RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, IconButton, InlineAlert, Segmented, Select } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { useSessionRole } from '../../../shared/useSessionRole';
import type { Agent, GitDiffFile, GitDiffScope, Project } from '../../../types';
import { ReviewAsk, type PickedLine } from './ReviewAsk';
import { ReviewChanges } from './ReviewChanges';
import { ReviewCommit } from './ReviewCommit';
import { ReviewLock } from './ReviewLock';
import { ReviewProof } from './ReviewProof';
import { ReviewTests } from './ReviewTests';
import { checksCount } from './reviewModel';
import { useProjectDiff } from './useProjectDiff';
import styles from './ReviewPanel.module.scss';

const SCOPES = [
  { value: 'all', label: 'agents.diffDialog.scopeAll' },
  { value: 'staged', label: 'agents.diffDialog.scopeStaged' },
  { value: 'unstaged', label: 'agents.diffDialog.scopeUnstaged' },
] as const;

const counted = (label: string, count: string | number) => (count ? `${label} ${count}` : label);

/** Changes, tests and proof of one folder, in a window beside the terminal or a dialog. */
export const ReviewPanel: React.FC<{
  project: Project;
  agents: Agent[];
  /** Folder to review first; the project's own folder when absent. */
  workspace?: string;
  onWorkspaceChange?: (workspace: string) => void;
  onSentToAgent?: (agent: Agent) => void;
  /** A file asked for from outside; `at` tells one request from the next. */
  focus?: { workspace: string; file: string; at: string };
}> = ({ project, agents, workspace = '', onWorkspaceChange, onSentToAgent, focus }) => {
  const { t } = useTranslation();
  const canChange = useSessionRole() === 'controller';
  const [worktree, setWorktree] = useState(workspace);
  const [scope, setScope] = useState<GitDiffScope>('all');
  const [tab, setTab] = useState('changes');
  const [selectedFile, setSelectedFile] = useState('');
  const [pickedLine, setPickedLine] = useState<PickedLine>();
  // Notes belong to a folder and stay while its scope or tab changes.
  const [notes, setNotes] = useState<Record<string, string[]>>({});
  const [unlocked, setUnlocked] = useState(false);
  const source = useProjectDiff(project.id, worktree, scope);
  const { diff, worktrees, loading, error, reload } = source;
  useEffect(() => {
    if (!focus?.file) return;
    setWorktree(focus.workspace === project.canonical_path ? '' : focus.workspace);
    setScope('all');
    setTab('changes');
    setSelectedFile(focus.file);
    setPickedLine(undefined);
    // Asking to see a file never releases a folder for changes.
    setUnlocked(false);
    // Only a new request moves the panel; later renders keep what the person chose.
  }, [focus?.at]);
  const files = asArray<GitDiffFile>(diff?.files);
  const verification = diff?.verification;
  const editable = canChange && unlocked;
  // A committed file leaves the list; its selection goes with it.
  const chosenFile = files.some((file) => file.path === selectedFile) ? selectedFile : '';

  const folders = [
    { value: '', label: t('agents.diffDialog.primaryWorktree') },
    ...worktrees
      .filter((entry) => entry.path !== project.canonical_path)
      .map((entry) => ({ value: entry.path, label: entry.branch || entry.path })),
  ];
  // The server decides whether a folder is allowed; never swap it for another.
  if (!folders.some((entry) => entry.value === worktree)) {
    folders.push({ value: worktree, label: worktree });
  }

  return (
    <div className={styles.panel} data-feature-tour-scope data-review-panel>
      <div className={styles.row}>
        <Badge>{diff?.branch || project.default_branch || t('git.branchUnknown')}</Badge>
        {folders.length > 1 ? (
          <Select
            aria-label={t('agents.diffDialog.worktreeLabel')}
            value={worktree}
            onChange={(next) => {
              setSelectedFile('');
              setPickedLine(undefined);
              // The release was given for the folder that was on screen.
              setUnlocked(false);
              setWorktree(next);
              onWorkspaceChange?.(next);
            }}
            options={folders}
          />
        ) : null}
        <span className={styles.end}>
          <ReviewLock canChange={canChange} unlocked={editable} onChange={setUnlocked} />
          <IconButton label={t('common.refresh')} disabled={loading} onClick={() => void reload()}>
            <RefreshCw size={14} className={loading ? 'nx-spin' : undefined} />
          </IconButton>
        </span>
      </div>
      <div className={styles.row}>
        <Segmented
          ariaLabel={t('review.sections')}
          value={tab}
          onChange={setTab}
          options={[
            { value: 'changes', label: counted(t('review.changes'), files.length) },
            { value: 'tests', label: counted(t('review.tests'), checksCount(verification)) },
            { value: 'proof', label: t('review.proof') },
          ]}
        />
        {tab === 'changes' ? (
          <Select
            aria-label={t('agents.diffDialog.diffScope')}
            value={scope}
            onChange={(next) => {
              setSelectedFile('');
              setPickedLine(undefined);
              setScope(next as GitDiffScope);
            }}
            options={SCOPES.map((entry) => ({ value: entry.value, label: t(entry.label) }))}
          />
        ) : null}
      </div>
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      <div className={styles.body}>
        {tab === 'changes' ? (
          <>
            {diff?.truncated ? (
              <InlineAlert tone="warning">{t('agents.diffDialog.truncated')}</InlineAlert>
            ) : null}
            <ReviewChanges
              source={source}
              editable={editable}
              selectedFile={chosenFile}
              onSelectFile={setSelectedFile}
              onPickLine={
                canChange && agents.length
                  ? (path, line) => {
                      setSelectedFile(path);
                      setPickedLine({ path, line, at: Date.now() });
                    }
                  : undefined
              }
            />
          </>
        ) : null}
        {tab === 'tests' && diff ? <ReviewTests verification={verification} /> : null}
        {tab === 'proof' && diff ? (
          <ReviewProof runId={verification?.run_id} revision={verification?.updated_at} />
        ) : null}
      </div>
      {editable && tab === 'changes' ? <ReviewCommit key={worktree} source={source} /> : null}
      {canChange ? (
        <ReviewAsk
          // What was written about one set of changes must not travel to another.
          key={`${worktree}\n${scope}`}
          diff={diff}
          agents={agents}
          selectedFile={chosenFile}
          pickedLine={pickedLine}
          notes={notes[worktree] ?? []}
          onNotes={(update) =>
            setNotes((all) => ({ ...all, [worktree]: update(all[worktree] ?? []) }))
          }
          folder={worktree || project.canonical_path}
          onSent={onSentToAgent}
          consult={{ projectId: project.id, worktree }}
        />
      ) : null}
    </div>
  );
};
