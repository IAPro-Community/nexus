import React, { useContext, useId, useRef, useState } from 'react';
import { ChevronsUpDown, Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, type ContextMenuPoint } from '../../design-system';
import { ProjectHeadContext } from '../../nexus/useProjectHead';
import type { Agent, AttentionItem, Project } from '../../types';
import { filterProjects } from './projectFilter';
import { ProjectTreeItem } from './ProjectTreeItem';
import type { useProjectRailOutline } from './useProjectRailOutline';
import styles from './ProjectSwitcher.module.scss';

const FILTER_FROM = 4;

/** Shows the current project and branch; opens the tree of projects on demand. */
export const ProjectSwitcher: React.FC<{
  projects: Project[];
  selected?: Project | null;
  outline: ReturnType<typeof useProjectRailOutline>;
  onSelect: (project: Project) => void;
  onAdd: () => void;
  onOpenAgent: (agent: Agent) => void;
  onOpenAttention: (project: Project, item: AttentionItem) => void;
  onProjectContextMenu: (project: Project, point: ContextMenuPoint) => void;
  onAgentContextMenu: (agent: Agent, point: ContextMenuPoint) => void;
}> = ({
  projects,
  selected,
  outline,
  onSelect,
  onAdd,
  onOpenAgent,
  onOpenAttention,
  onProjectContextMenu,
  onAgentContextMenu,
}) => {
  const { t } = useTranslation();
  const head = useContext(ProjectHeadContext);
  const panelId = useId();
  const triggerRef = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState('');
  const visible = filterProjects(
    projects,
    query,
    outline.agentsByProject,
    outline.attentionByProject,
  );
  const elsewhere = projects.reduce(
    (total, project) =>
      project.id === selected?.id
        ? total
        : total + (outline.attentionByProject.get(project.id)?.needsYou.length ?? 0),
    0,
  );
  const close = () => {
    setOpen(false);
    setQuery('');
  };

  return (
    <div
      className={styles.root}
      onKeyDown={(event) => {
        if (event.key === 'Escape' && open) {
          event.stopPropagation();
          close();
          triggerRef.current?.focus();
        }
      }}
    >
      <button
        ref={triggerRef}
        type="button"
        className={styles.trigger}
        aria-expanded={open}
        aria-controls={panelId}
        onClick={() => (open ? close() : setOpen(true))}
      >
        <span className={styles.current}>
          <span className="nx-sr-only">{t('rail.switchProject')}</span>
          <strong>{selected?.name || t('rail.projects')}</strong>
          {selected ? (
            <small>{head?.projectId === selected.id ? head.label : t('git.branchUnknown')}</small>
          ) : null}
        </span>
        {elsewhere > 0 ? (
          <span className={styles.elsewhere} title={t('rail.needsYouCount', { count: elsewhere })}>
            <span aria-hidden="true">{elsewhere}</span>
            <span className="nx-sr-only">{t('rail.needsYouCount', { count: elsewhere })}</span>
          </span>
        ) : null}
        <ChevronsUpDown size={16} aria-hidden="true" />
      </button>

      <div id={panelId} className={styles.panel} hidden={!open}>
        {projects.length >= FILTER_FROM ? (
          <input
            type="search"
            className={styles.filter}
            placeholder={t('rail.filterPlaceholder')}
            aria-label={t('rail.filterPlaceholder')}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
        ) : null}
        <div className={styles.tree} role="tree" aria-label={t('rail.projects')}>
          {visible.map((project) => (
            <ProjectTreeItem
              key={project.id}
              project={project}
              selected={selected?.id === project.id}
              expanded={outline.expandedIds.has(project.id)}
              summary={outline.summaryMap.get(project.id)}
              attention={outline.attentionByProject.get(project.id)}
              agents={outline.agentsByProject.get(project.id) ?? []}
              agentsLoading={outline.loadingAgents.has(project.id)}
              onToggleExpand={() => outline.toggleExpanded(project.id)}
              onSelect={() => {
                close();
                onSelect(project);
              }}
              onOpenAgent={onOpenAgent}
              onOpenAttention={(item) => onOpenAttention(project, item)}
              onProjectContextMenu={onProjectContextMenu}
              onAgentContextMenu={onAgentContextMenu}
            />
          ))}
        </div>
        {visible.length === 0 ? (
          <p className={styles.empty}>{query ? t('rail.noProjectsFound') : t('rail.empty')}</p>
        ) : null}
        <Button size="sm" onClick={onAdd}>
          <Plus size={14} aria-hidden="true" /> {t('rail.add')}
        </Button>
      </div>
    </div>
  );
};
