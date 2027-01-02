import React, { useState } from 'react';
import { FolderGit2, FolderPlus, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, EmptyState, IconButton, SearchInput } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { Agent, Project, RuntimeSession } from '../../types';
import { ProjectDiffDialog } from '../agents/ProjectDiffDialog';
import { FeatureTour } from '../work';
import { ToolImportButton } from './toolImport/ToolImportButton';
import { AddProjectModal } from './AddProjectModal';
import { DeleteProjectDialog } from './DeleteProjectDialog';
import { ProjectBranchDialog } from './ProjectBranchDialog';
import { ProjectSettingsDialog } from './ProjectSettingsDialog';
import { ProjectsTable } from './ProjectsTable';
import { ProjectWorktrees } from './ProjectWorktrees';
import { ReleaseDeskCard } from './ReleaseDeskCard';
import { ShareGrantsCard } from './ShareGrantsCard';
import { linkedGitWorktrees } from './gitWorktrees';
import { searchProjects } from './projectRowModel';
import { useAgentCounts } from './useAgentCounts';
import { useProjectsGit } from './useProjectsGit';
import styles from './ProjectManagerSurface.module.scss';

/** Below this, everything is visible at once and a search field is noise. */
const SEARCH_FROM = 6;

type OpenDialog =
  | { kind: 'add' }
  | { kind: 'settings' | 'branch' | 'remove'; project: Project }
  | { kind: 'review'; project: Project; worktree: string };

export const ProjectManagerSurface: React.FC<{
  projects: Project[];
  selectedProject: Project;
  agents: Agent[];
  runtimes: RuntimeSession[];
  onSelectProject: (project: Project) => void;
  onProjectCreated: (project: Project) => void;
  onProjectUpdated: (project: Project) => void;
  onOpenOverview: () => void;
}> = ({
  projects,
  selectedProject,
  agents,
  runtimes,
  onSelectProject,
  onProjectCreated,
  onProjectUpdated,
  onOpenOverview,
}) => {
  const { t } = useTranslation();
  const [query, setQuery] = useState('');
  const [revision, setRevision] = useState(0);
  const [dialog, setDialog] = useState<OpenDialog | null>(null);
  const [extrasOpen, setExtrasOpen] = useState(false);
  const { git, refresh } = useProjectsGit(projects);
  const agentCounts = useAgentCounts(revision);
  const visible = searchProjects(projects, query, git);
  const selectedGit = git.get(selectedProject.id);
  const worktrees = selectedGit?.kind === 'ready' ? linkedGitWorktrees(selectedGit.worktrees) : [];

  const reload = () => {
    setRevision((value) => value + 1);
    void refresh();
  };
  const close = () => setDialog(null);
  const closeAndReload = () => {
    close();
    reload();
  };
  const report = (reason: unknown) =>
    toast.error(reason instanceof Error ? reason.message : String(reason));

  return (
    <div className="nx-surface-scroll" data-feature-tour-scope>
      <div className={styles.page}>
        <h1 className="nx-sr-only">{t('projectManager.desktopsTitle')}</h1>
        <div className={styles.toolbar}>
          <Button tone="brand" onClick={() => setDialog({ kind: 'add' })}>
            <FolderPlus size={15} aria-hidden="true" /> {t('projectManager.addBtn')}
          </Button>
          <ToolImportButton
            onDone={(_, chosen) => {
              if (chosen) {
                onProjectCreated(chosen);
                onSelectProject(chosen);
              } else reload();
            }}
          />
          {projects.length >= SEARCH_FROM ? (
            <div className={styles.search}>
              <SearchInput
                value={query}
                onChange={setQuery}
                placeholder={t('projectManager.searchPlaceholder')}
              />
            </div>
          ) : null}
          <IconButton
            className={styles.refresh}
            label={t('projectManager.refresh')}
            onClick={reload}
          >
            <RefreshCw size={15} aria-hidden="true" />
          </IconButton>
        </div>

        {visible.length > 0 ? (
          <ProjectsTable
            projects={visible}
            selectedId={selectedProject.id}
            git={git}
            agentCounts={agentCounts}
            runtimes={runtimes}
            canRemove={projects.length > 1}
            onOpen={(project) =>
              project.id === selectedProject.id ? onOpenOverview() : onSelectProject(project)
            }
            actions={{
              onReview: (project) => setDialog({ kind: 'review', project, worktree: '' }),
              onSwitchBranch: (project) => setDialog({ kind: 'branch', project }),
              onConfigure: (project) => setDialog({ kind: 'settings', project }),
              onRemove: (project) => setDialog({ kind: 'remove', project }),
              onOpenInOS: (project, action) =>
                void nexus.openProjectInOS(project.id, action).catch(report),
              onCopyPath: (project) =>
                void navigator.clipboard
                  .writeText(project.canonical_path)
                  .then(() => toast.success(t('projectManager.pathCopied')), report),
            }}
          />
        ) : (
          <EmptyState
            icon={<FolderGit2 size={28} aria-hidden="true" />}
            title={t('projectManager.noProjects')}
            action={<Button onClick={() => setQuery('')}>{t('projectManager.clearSearch')}</Button>}
          />
        )}

        {worktrees.length > 0 ? (
          <ProjectWorktrees
            project={selectedProject}
            worktrees={worktrees}
            agents={agents}
            runtimes={runtimes}
            revision={revision}
            onReview={(worktree) =>
              setDialog({ kind: 'review', project: selectedProject, worktree })
            }
          />
        ) : null}

        <details
          className={styles.extras}
          data-tour="workspace-sharing-card"
          onToggle={(event) => setExtrasOpen(event.currentTarget.open)}
        >
          <summary>
            <strong>{t('projectManager.extrasTitle', { name: selectedProject.name })}</strong>
            <span>{t('projectManager.extrasHint')}</span>
          </summary>
          {extrasOpen ? (
            <div className={styles.extrasBody}>
              <ReleaseDeskCard projectId={selectedProject.id} />
              <ShareGrantsCard projectId={selectedProject.id} />
            </div>
          ) : null}
        </details>
        <FeatureTour projectId={selectedProject.id} surface="projects" compact />
      </div>

      <AddProjectModal
        open={dialog?.kind === 'add'}
        onClose={close}
        onCreated={(project) => {
          onProjectCreated(project);
          onSelectProject(project);
        }}
      />
      {dialog?.kind === 'settings' ? (
        <ProjectSettingsDialog
          project={dialog.project}
          onClose={close}
          onSaved={onProjectUpdated}
        />
      ) : null}
      {dialog?.kind === 'branch' ? (
        <ProjectBranchDialog project={dialog.project} onClose={closeAndReload} />
      ) : null}
      {dialog?.kind === 'review' ? (
        <ProjectDiffDialog
          open
          project={dialog.project}
          workspace={dialog.worktree || undefined}
          agents={dialog.project.id === selectedProject.id ? agents : []}
          onClose={closeAndReload}
        />
      ) : null}
      <DeleteProjectDialog
        project={dialog?.kind === 'remove' ? dialog.project : null}
        onClose={close}
        onDeleted={() => {
          close();
          window.setTimeout(() => window.location.reload(), 600);
        }}
      />
    </div>
  );
};
