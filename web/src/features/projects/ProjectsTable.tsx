import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import type { Project, RuntimeSession } from '../../types';
import { ProjectRowMenu, type ProjectRowActions } from './ProjectRowMenu';
import { projectActivity, type ProjectGit } from './projectRowModel';
import styles from './ProjectsTable.module.scss';

export const ProjectsTable: React.FC<{
  projects: Project[];
  selectedId: string;
  git: ReadonlyMap<string, ProjectGit>;
  /** Agents registered per project; null when that could not be read. */
  agentCounts: ReadonlyMap<string, number> | null;
  runtimes: RuntimeSession[];
  canRemove: boolean;
  onOpen: (project: Project) => void;
  actions: ProjectRowActions;
}> = ({ projects, selectedId, git, agentCounts, runtimes, canRemove, onOpen, actions }) => {
  const { t } = useTranslation();

  const branchOf = (read: ProjectGit) => {
    if (read.kind !== 'ready') return t(`projectManager.folder.${read.kind}`);
    const branch = read.branch || t('git.branchUnknown');
    return read.detached ? t('projectManager.detachedAt', { commit: branch }) : branch;
  };
  const changesOf = (read: ProjectGit) => {
    if (read.kind !== 'ready') return '';
    return read.changes > 0
      ? t('projectManager.changedFiles', { count: read.changes })
      : t('projectManager.noChanges');
  };
  const agentsOf = (project: Project, waiting: number) => {
    if (!agentCounts) return t('projectManager.agentsUnread');
    const count = agentCounts.get(project.id) ?? 0;
    // The question comes from a terminal without an agent.
    if (count === 0 && waiting > 0) return '';
    return count > 0 ? t('projectManager.agentsCount', { count }) : t('projectManager.agentsNone');
  };

  return (
    <div className={styles.frame} data-tour="projects-list">
      <table className={styles.table}>
        <caption className="nx-sr-only">{t('projectManager.desktopsTitle')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('projectManager.column.project')}</th>
            <th scope="col" className={styles.wide}>
              {t('projectManager.column.branch')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('projectManager.column.agents')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('projectManager.column.changes')}
            </th>
            <th scope="col">
              <span className="nx-sr-only">{t('projectManager.column.actions')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {projects.map((project) => {
            const name = project.name || project.id;
            const current = project.id === selectedId;
            const read = git.get(project.id) ?? { kind: 'reading' };
            const { waiting, working } = projectActivity(project.id, runtimes);
            const branch =
              read.kind === 'missing' ? (
                <Badge tone="warning">{branchOf(read)}</Badge>
              ) : (
                <span className={read.kind === 'ready' ? styles.branch : styles.muted}>
                  {branchOf(read)}
                </span>
              );
            const activity =
              waiting > 0 ? (
                <Badge tone="warning">{t('projectManager.waiting', { count: waiting })}</Badge>
              ) : working > 0 ? (
                <span className={styles.muted}>
                  {t('projectManager.working', { count: working })}
                </span>
              ) : null;
            return (
              <tr
                key={project.id}
                data-project-id={project.id}
                aria-current={current ? 'true' : undefined}
              >
                <th scope="row" className={styles.identity}>
                  <span className={styles.title}>
                    <strong>{name}</strong>
                    {current ? <Badge tone="info">{t('projectManager.active')}</Badge> : null}
                  </span>
                  <span className={styles.path}>{project.canonical_path}</span>
                  <span className={styles.compact}>
                    {branch}
                    {read.kind === 'ready' ? <span>{changesOf(read)}</span> : null}
                    <span>{agentsOf(project, waiting)}</span>
                    {activity}
                  </span>
                </th>
                <td className={styles.wide}>{branch}</td>
                <td className={styles.wide}>
                  <span className={styles.agents}>
                    {agentsOf(project, waiting)}
                    {activity}
                  </span>
                </td>
                <td className={styles.wide}>{changesOf(read)}</td>
                <td>
                  <div className={styles.actions}>
                    <Button
                      size="sm"
                      aria-label={t('projectManager.openNamed', { name })}
                      onClick={() => onOpen(project)}
                    >
                      {t('projectManager.open')}
                    </Button>
                    <ProjectRowMenu
                      project={project}
                      hasGit={read.kind === 'ready'}
                      folderMissing={read.kind === 'missing'}
                      canRemove={canRemove && !current}
                      actions={actions}
                    />
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};
