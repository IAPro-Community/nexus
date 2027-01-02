import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { FolderGit2, GitBranch, Wifi, AlertTriangle, RotateCcw, RefreshCw } from 'lucide-react';
import { nexus } from '../nexus/api';
import type { ProjectHead } from '../nexus/useProjectHead';
import { BranchSwitcherModal } from '../features/projects/BranchSwitcherModal';
import { FeatureTour } from '../features/work/FeatureTour';
import { Tooltip } from '../design-system';
import type { Agent, Project } from '../types';
import type { SystemUpdateInfo } from '../app/useSystemInfo';
import { WorkspaceSnapshotsControl } from './WorkspaceSnapshotsControl';
import styles from './WorkspaceTaskbar.module.scss';

export const WorkspaceTaskbar: React.FC<{
  project: Project;
  head: ProjectHead;
  agents?: Agent[];
  sysInfo?: SystemUpdateInfo | null;
  onOpenUpdates?: () => void;
  onFocusAgent?: (agentId: string) => void;
  onRestoreWorkspace?: () => void;
  restoringWorkspace?: boolean;
}> = ({
  project,
  head,
  agents = [],
  sysInfo: externalSysInfo,
  onOpenUpdates,
  onFocusAgent,
  onRestoreWorkspace,
  restoringWorkspace = false,
}) => {
  const { t } = useTranslation();
  const [branchModalProject, setBranchModalProject] = useState<string | null>(null);
  const closeBranchModal = React.useCallback(() => setBranchModalProject(null), []);
  const [localSysInfo, setLocalSysInfo] = useState<SystemUpdateInfo | null>(null);
  const sysInfo = externalSysInfo !== undefined ? externalSysInfo : localSysInfo;

  const [intelligence, setIntelligence] = useState<{
    available: boolean;
    provider?: string;
  } | null>(null);

  useEffect(() => {
    if (externalSysInfo === undefined) {
      nexus
        .getSystemUpdates()
        .then(setLocalSysInfo)
        .catch(() => undefined);
    }
    nexus
      .getIntelligence(project?.id)
      .then(setIntelligence)
      .catch(() => undefined);
  }, [externalSysInfo, project?.id]);

  useEffect(() => {
    setBranchModalProject(null);
    const open = () => setBranchModalProject(project.id);
    window.addEventListener('nexus:open-branch-switcher', open);
    return () => window.removeEventListener('nexus:open-branch-switcher', open);
  }, [project.id]);

  const working = agents.filter((a) => a.status === 'WORKING').length;
  // Agent health (FAILED/STALE/…) is not the same as Radar "needs you" waits.
  const degraded = agents.filter((a) =>
    ['FAILED', 'STALE', 'RECOVERABLE', 'RATE_LIMITED'].includes(a.status),
  ).length;

  return (
    <div
      className={`nx-workspace-statusbar ${styles.statusbar}`}
      data-tour="taskbar"
      data-feature-tour-scope="workspace"
      role="status"
      aria-label={t('workspace.statusBar')}
    >
      {/* Left: Project & Branch */}
      <div className="nx-statusbar-left">
        {project && (
          <>
            <Tooltip content={project.canonical_path} side="top">
              <span className={`nx-statusbar-item nx-statusbar-project ${styles.projectItem}`}>
                <FolderGit2 size={12} className={styles.projectIcon} />
                <span className={styles.projectName}>{project.name}</span>
                {project.canonical_path && (
                  <span className={styles.canonicalPath}>{project.canonical_path}</span>
                )}
              </span>
            </Tooltip>
            <Tooltip
              content={t('git.switchBranchTooltip', 'Clique para alternar ou criar branches Git')}
              side="top"
            >
              <button
                type="button"
                className="nx-statusbar-item nx-statusbar-branch nx-statusbar-btn"
                onClick={() => setBranchModalProject(project.id)}
              >
                <GitBranch size={11} />
                <span>{head.label}</span>
              </button>
            </Tooltip>

            {branchModalProject === project.id && (
              <BranchSwitcherModal onClose={closeBranchModal} project={project} head={head} />
            )}
          </>
        )}
        {project?.id && <WorkspaceSnapshotsControl projectId={project.id} />}
      </div>

      {/* Center: Agents status */}
      <div className="nx-statusbar-center">
        {degraded > 0 ? (
          <>
            <Tooltip content={t('statusBar.focusDegradedTooltip')} side="top">
              <button
                type="button"
                className={`nx-statusbar-item nx-statusbar-btn ${styles.degradedButton}`}
                onClick={() => {
                  const degradedAgent = agents.find((a) =>
                    ['FAILED', 'STALE', 'RECOVERABLE', 'RATE_LIMITED'].includes(a.status),
                  );
                  if (degradedAgent && onFocusAgent) {
                    onFocusAgent(degradedAgent.id);
                  }
                }}
              >
                <AlertTriangle size={12} />
                <span>{t('statusBar.degraded', { count: degraded })}</span>
              </button>
            </Tooltip>
            {onRestoreWorkspace && (
              <button
                type="button"
                className="nx-statusbar-item nx-statusbar-btn"
                disabled={restoringWorkspace}
                onClick={onRestoreWorkspace}
              >
                {restoringWorkspace ? (
                  <RefreshCw size={11} className="nx-spin-slow" aria-hidden="true" />
                ) : (
                  <RotateCcw size={11} aria-hidden="true" />
                )}
                <span>
                  {restoringWorkspace
                    ? t('terminalsView.restoring')
                    : t('workspace.autoRestore.taskbarAction')}
                </span>
              </button>
            )}
          </>
        ) : working > 0 ? (
          <span className="nx-statusbar-item nx-statusbar-working">
            <span className="nx-status-dot nx-status-dot--working" />
            <span>{t('statusBar.working', { count: working })}</span>
          </span>
        ) : (
          <span className="nx-statusbar-item">
            <span className="nx-status-dot nx-status-dot--idle" />
            <span>{t('statusBar.ready')}</span>
          </span>
        )}
      </div>

      {/* Right: Versions & Connection */}
      <div className="nx-statusbar-right">
        <Tooltip content={t('statusBar.coreRuntimeTooltip')} side="top">
          {onOpenUpdates ? (
            <button
              type="button"
              className="nx-statusbar-item nx-statusbar-btn nx-statusbar-version"
              onClick={onOpenUpdates}
            >
              <strong>Nexus</strong>
              {/* Never render "vunknown": the server reports that before a build
                  stamps its version. */}
              {sysInfo?.nexus_version && sysInfo.nexus_version !== 'unknown'
                ? ` v${sysInfo.nexus_version}`
                : ''}
            </button>
          ) : (
            <span className="nx-statusbar-item nx-statusbar-version">
              <strong>Nexus</strong>
              {/* Never render "vunknown": the server reports that before a build
                  stamps its version. */}
              {sysInfo?.nexus_version && sysInfo.nexus_version !== 'unknown'
                ? ` v${sysInfo.nexus_version}`
                : ''}
            </span>
          )}
        </Tooltip>
        {intelligence?.available && (
          <Tooltip
            content={t('statusBar.intelligenceActiveTooltip', {
              provider: intelligence.provider || 'default',
            })}
            side="top"
          >
            <span className={`nx-statusbar-item ${styles.intelligenceStatus}`}>
              <span className={`nx-status-dot ${styles.accentDot}`} />
              <span>{intelligence.provider || t('workspace.intelligence')}</span>
            </span>
          </Tooltip>
        )}
        <span className="nx-statusbar-item nx-statusbar-local">
          <Wifi size={11} />
          <span>{t('statusBar.local')}</span>
        </span>
        {project?.id && <FeatureTour projectId={project.id} surface="workspace" compact />}
      </div>
    </div>
  );
};
