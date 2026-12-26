import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Check, GitBranch, Plus, RefreshCw } from 'lucide-react';
import { linkedGitWorktrees, linkedWorktreeForBranch } from './gitWorktrees';
import styles from './BranchSwitcherModal.module.scss';
import {
  Button,
  Dialog,
  Input,
  SearchInput,
  Badge,
  Spinner,
  InlineAlert,
} from '../../design-system';
import { nexus } from '../../nexus/api';
import type { ProjectHead } from '../../nexus/useProjectHead';
import type { GitBranchesResult, Project } from '../../types';

interface BranchSwitcherModalProps {
  head: ProjectHead;
  onClose: () => void;
  project: Project;
}

export const BranchSwitcherModal: React.FC<BranchSwitcherModalProps> = ({
  head,
  onClose,
  project,
}) => {
  const { t } = useTranslation();
  const [data, setData] = useState<GitBranchesResult | null>(null);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(false);
  const [switching, setSwitching] = useState(false);
  const [showCreate, setShowCreate] = useState(false);
  const [newBranchName, setNewBranchName] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const { read } = head;
  const mounted = useRef(false);
  const loadBranches = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      setData(await read());
    } catch (err) {
      setData(null);
      setError(err instanceof Error ? err.message : t('git.listFailed'));
    } finally {
      setLoading(false);
    }
  }, [read, t]);

  useEffect(() => {
    mounted.current = true;
    void loadBranches();
    return () => {
      mounted.current = false;
    };
  }, [loadBranches]);

  useEffect(() => {
    if (!successMsg) return;
    const timer = window.setTimeout(onClose, 500);
    return () => window.clearTimeout(timer);
  }, [successMsg, onClose]);

  const handleCheckout = async (branchName: string, isNew = false) => {
    if (!branchName.trim() || switching) return;
    setSwitching(true);
    setError(null);
    setSuccessMsg(null);
    try {
      const res = await nexus.checkoutProjectBranch(project.id, branchName.trim(), isNew);
      if (res.success && mounted.current) {
        setSuccessMsg(t('git.switchedSuccess', { branch: res.current_branch }));
        head.onCheckout(res.current_branch);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : t('git.switchFailed'));
    } finally {
      setSwitching(false);
    }
  };

  const allBranches = data?.branches || [];
  const filtered = allBranches.filter((b) => b.toLowerCase().includes(search.toLowerCase().trim()));
  const linkedWorktrees = linkedGitWorktrees(data?.worktrees);

  return (
    <Dialog open onClose={onClose} title={`${t('git.switchBranch')} · ${project.name}`}>
      <div className="nx-branch-switcher">
        {/* Current status bar */}
        <div className="nx-branch-status-row">
          <div className="nx-branch-current">
            <GitBranch size={14} className="nx-accent-icon" />
            <span>{t('git.currentBranch')}:</span>
            <strong>{head.label}</strong>
          </div>
          {data && (
            <Badge tone={data.is_clean ? 'success' : 'warning'}>
              {data.is_clean
                ? t('git.cleanTree')
                : t('git.dirtyTree', { count: data.modified_count })}
            </Badge>
          )}
        </div>

        {error && (
          <InlineAlert tone="danger" title={t('git.error')}>
            {error}
          </InlineAlert>
        )}

        {successMsg && <InlineAlert tone="success">{successMsg}</InlineAlert>}

        {/* Search Input & Action */}
        <div className="nx-branch-search-row">
          <SearchInput
            value={search}
            onChange={setSearch}
            placeholder={t('git.searchBranches')}
            autoFocus
          />
          <Button
            size="sm"
            tone={showCreate ? 'brand' : 'default'}
            onClick={() => setShowCreate(!showCreate)}
            title={t('git.newBranch')}
          >
            <Plus size={13} /> {t('git.newBranchShort')}
          </Button>
          <Button size="sm" onClick={loadBranches} disabled={loading} title={t('common.refresh')}>
            <RefreshCw size={13} className={loading ? 'nx-spin' : ''} />
          </Button>
        </div>

        {/* Create new branch input form */}
        {showCreate && (
          <div className="nx-branch-create-box">
            <label className="nx-field-label">
              <span>{t('git.createAndCheckout')}</span>
              <div className="nx-branch-create-input-group">
                <Input
                  value={newBranchName}
                  onChange={setNewBranchName}
                  placeholder="ex: feature/nova-tela, fix/bug-123"
                  mono
                  onEnter={() => handleCheckout(newBranchName, true)}
                />
                <Button
                  tone="brand"
                  size="sm"
                  disabled={!newBranchName.trim() || switching}
                  onClick={() => handleCheckout(newBranchName, true)}
                >
                  {switching ? <Spinner label="" /> : t('git.create')}
                </Button>
              </div>
            </label>
          </div>
        )}

        {/* Branches list */}
        <div className="nx-branch-list-container">
          {loading && !data ? (
            <div className="nx-branch-loading">
              <Spinner label={t('git.loadingBranches')} />
            </div>
          ) : filtered.length === 0 ? (
            <div className="nx-branch-empty">
              <p>{t('git.noBranchesFound')}</p>
              {search.trim() && !allBranches.includes(search.trim()) && (
                <Button size="sm" tone="brand" onClick={() => handleCheckout(search.trim(), true)}>
                  <Plus size={12} /> {t('git.createBranchNamed', { name: search.trim() })}
                </Button>
              )}
            </div>
          ) : (
            <ul className="nx-branch-items" role="listbox" aria-label={t('git.branchesAriaLabel')}>
              {filtered.map((branch) => {
                const isActive = branch === head.branch;
                const occupied = linkedWorktreeForBranch(linkedWorktrees, branch);
                return (
                  <li key={branch}>
                    <button
                      type="button"
                      role="option"
                      aria-selected={isActive}
                      className={`nx-branch-item ${isActive ? 'nx-branch-item--active' : ''}`}
                      onClick={() => handleCheckout(branch, false)}
                      disabled={switching || isActive || Boolean(occupied)}
                      title={
                        occupied
                          ? t('git.branchInWorktreePath', { path: occupied.path })
                          : undefined
                      }
                    >
                      <div className="nx-branch-item-name">
                        <GitBranch size={13} className="nx-branch-icon" />
                        <span className="nx-branch-text">{branch}</span>
                      </div>
                      {occupied && (
                        <span className={styles.occupiedBadge}>{t('git.branchInWorktree')}</span>
                      )}
                      {isActive && (
                        <span className="nx-branch-active-badge">
                          <Check size={12} /> {t('git.active')}
                        </span>
                      )}
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>

        {data?.worktrees_available === false && (
          <InlineAlert tone="warning">{t('git.worktreesUnavailable')}</InlineAlert>
        )}

        {linkedWorktrees.length > 0 && (
          <section className={styles.worktreeSection} aria-label={t('git.linkedWorktrees')}>
            <div className={styles.worktreeHeading}>
              <strong>{t('git.linkedWorktrees')}</strong>
              <span>{linkedWorktrees.length}</span>
            </div>
            <p className={styles.worktreeHint}>{t('git.worktreeReadOnlyHint')}</p>
            <ul className={styles.worktreeList}>
              {linkedWorktrees.map((worktree) => (
                <li key={worktree.path} className={styles.worktreeRow}>
                  <span className={styles.worktreeBranch}>
                    <GitBranch size={13} aria-hidden />
                    {worktree.detached ? t('git.detachedHead') : worktree.branch}
                    {worktree.locked && <Badge tone="warning">{t('git.worktreeLocked')}</Badge>}
                    {worktree.prunable && <Badge tone="warning">{t('git.worktreePrunable')}</Badge>}
                  </span>
                  <code className={styles.worktreePath} title={worktree.path}>
                    {worktree.path}
                  </code>
                </li>
              ))}
            </ul>
          </section>
        )}

        {/* Remote branches hint */}
        {data && data.remote_branches && data.remote_branches.length > 0 && (
          <div className="nx-branch-footer-info">
            <small className="nx-muted-copy">
              {t('git.remotesDetected', { count: data.remote_branches.length })}
            </small>
          </div>
        )}

        <div className="nx-dialog-actions">
          <Button onClick={onClose}>{t('common.closeDialog')}</Button>
        </div>
      </div>
    </Dialog>
  );
};
