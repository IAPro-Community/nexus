import React, { useState } from 'react';
import { LayoutGrid, Pencil, Trash2, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  ContextMenu,
  IconButton,
  type ContextMenuItem,
  type ContextMenuPoint,
} from '../../design-system';
import type { Agent, AttentionItem, Project } from '../../types';
import { AddProjectModal } from './AddProjectModal';
import { DeleteProjectDialog } from './DeleteProjectDialog';
import { ProjectSwitcher } from './ProjectSwitcher';
import { RailNav } from './RailNav';
import type { RailSurface } from './railTools';
import { RenameProjectDialog } from './RenameProjectDialog';
import { useProjectRailOutline } from './useProjectRailOutline';
import styles from './ProjectRail.module.scss';

type RailMenu =
  | { kind: 'project'; project: Project; point: ContextMenuPoint }
  | { kind: 'agent'; agent: Agent; point: ContextMenuPoint };

export const ProjectRail: React.FC<{
  projects: Project[];
  selected?: Project | null;
  /** Surface on screen, marked as the current page in the menu. */
  activeSurface?: string;
  /** Agents and plans of the selected project waiting for an answer. */
  decisions?: number;
  /** Installed Nexus version reported by the backend; never fabricated. */
  version?: string;
  updateAvailable?: boolean;
  onOpenVersion?: () => void;
  open: boolean;
  onClose: () => void;
  onSelect: (project: Project) => void;
  onCreated: (project: Project) => void;
  onProjectUpdated?: (project: Project) => void;
  onProjectDeleted?: (project: Project) => void;
  onOpenGlobal: (kind: RailSurface) => void;
  onOpenAgent?: (agent: Agent) => void;
  onOpenAttention?: (project: Project, item: AttentionItem) => void;
}> = ({
  projects,
  selected,
  activeSurface,
  decisions,
  version,
  updateAvailable = false,
  onOpenVersion,
  open,
  onClose,
  onSelect,
  onCreated,
  onProjectUpdated,
  onProjectDeleted,
  onOpenGlobal,
  onOpenAgent,
  onOpenAttention,
}) => {
  const { t } = useTranslation();
  const outline = useProjectRailOutline();
  const [addOpen, setAddOpen] = useState(false);
  const [renaming, setRenaming] = useState<Project | null>(null);
  const [deleting, setDeleting] = useState<Project | null>(null);
  const [menu, setMenu] = useState<RailMenu | null>(null);

  const selectProject = (project: Project) => {
    onSelect(project);
    onClose();
  };
  const openAgent = (agent: Agent) => {
    onOpenAgent?.(agent);
    onClose();
  };

  const menuItems = (): ContextMenuItem[] => {
    if (!menu) return [];
    if (menu.kind === 'agent') {
      return [
        {
          type: 'item',
          id: 'open-agent',
          label: t('workspace.openAgent'),
          onSelect: () => openAgent(menu.agent),
        },
      ];
    }
    const { project } = menu;
    return [
      {
        type: 'item',
        id: 'open-project',
        label: t('workspace.openProject'),
        icon: <LayoutGrid size={14} />,
        onSelect: () => selectProject(project),
      },
      {
        type: 'item',
        id: 'expand-project',
        label: outline.expandedIds.has(project.id)
          ? t('rail.collapseProject')
          : t('rail.expandProject'),
        onSelect: () => outline.toggleExpanded(project.id),
      },
      { type: 'separator', id: 'project-actions-separator' },
      {
        type: 'item',
        id: 'rename-project',
        label: t('rail.rename'),
        icon: <Pencil size={14} />,
        onSelect: () => setRenaming(project),
      },
      {
        type: 'item',
        id: 'delete-project',
        label: t('rail.delete'),
        icon: <Trash2 size={14} />,
        danger: true,
        onSelect: () => setDeleting(project),
      },
    ];
  };

  const knownVersion = version && version !== 'unknown' ? version : '';
  const versionLabel = updateAvailable
    ? t('shell.versionPillUpdateLabel', { version: knownVersion })
    : t('shell.versionPillLabel', { version: knownVersion });

  return (
    <>
      <aside
        className={`${styles.rail} nx-project-rail`}
        data-open={open ? 'true' : 'false'}
        data-tour="projects"
        aria-label={t('rail.aria')}
      >
        <div className={styles.brand}>
          <img src="./nexus-icon.png" alt="" className={styles.logo} />
          <strong>Nexus</strong>
          {knownVersion ? (
            <button
              type="button"
              className={styles.versionPill}
              data-update={updateAvailable ? 'true' : undefined}
              data-testid="rail-version-pill"
              title={versionLabel}
              aria-label={versionLabel}
              onClick={() => {
                onOpenVersion?.();
                onClose();
              }}
            >
              {updateAvailable ? <span className={styles.updateDot} aria-hidden="true" /> : null}
              <span className={styles.versionText}>{`v${knownVersion}`}</span>
            </button>
          ) : null}
          <IconButton className={styles.close} label={t('rail.close')} onClick={onClose}>
            <X size={15} />
          </IconButton>
        </div>
        <ProjectSwitcher
          projects={projects}
          selected={selected}
          outline={outline}
          onSelect={selectProject}
          onAdd={() => setAddOpen(true)}
          onOpenAgent={openAgent}
          onOpenAttention={(project, item) => {
            onOpenAttention?.(project, item);
            onClose();
          }}
          onProjectContextMenu={(project, point) => setMenu({ kind: 'project', project, point })}
          onAgentContextMenu={(agent, point) => setMenu({ kind: 'agent', agent, point })}
        />
        <RailNav
          active={activeSurface}
          decisions={decisions}
          onOpen={(surface) => {
            onOpenGlobal(surface);
            onClose();
          }}
        />
      </aside>

      <ContextMenu
        open={menu?.point ?? null}
        onClose={() => setMenu(null)}
        label={t('workspace.menu')}
        items={menuItems()}
      />

      <div
        className="nx-project-rail-overlay"
        data-open={open ? 'true' : 'false'}
        onClick={onClose}
      />

      <AddProjectModal
        open={addOpen}
        onClose={() => setAddOpen(false)}
        onCreated={(project) => {
          onCreated(project);
          setAddOpen(false);
          void outline.refreshOutline();
        }}
      />
      <RenameProjectDialog
        project={renaming}
        onClose={() => setRenaming(null)}
        onRenamed={(project) => onProjectUpdated?.(project)}
      />
      <DeleteProjectDialog
        project={deleting}
        onClose={() => setDeleting(null)}
        onDeleted={(removed) => {
          onProjectDeleted?.(removed);
          setDeleting(null);
        }}
      />
    </>
  );
};
