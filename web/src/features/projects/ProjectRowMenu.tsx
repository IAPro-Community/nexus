import React from 'react';
import {
  Code2,
  Copy,
  FolderOpen,
  GitBranch,
  GitCompare,
  MoreHorizontal,
  Settings,
  Terminal,
  Trash2,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu, IconButton } from '../../design-system';
import styles from '../../shared/rowMenu.module.scss';
import type { Project } from '../../types';

export type ProjectOSAction = 'filemanager' | 'terminal' | 'editor';

export interface ProjectRowActions {
  onReview: (project: Project) => void;
  onSwitchBranch: (project: Project) => void;
  onConfigure: (project: Project) => void;
  onOpenInOS: (project: Project, action: ProjectOSAction) => void;
  onCopyPath: (project: Project) => void;
  onRemove: (project: Project) => void;
}

/** Everything a row can do beyond opening the project. */
export const ProjectRowMenu: React.FC<{
  project: Project;
  /** Branch and changes only exist where Git answered. */
  hasGit: boolean;
  folderMissing: boolean;
  canRemove: boolean;
  actions: ProjectRowActions;
}> = ({ project, hasGit, folderMissing, canRemove, actions }) => {
  const { t } = useTranslation();
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <IconButton
          className={styles.trigger}
          label={t('projectManager.actionsNamed', { name: project.name || project.id })}
        >
          <MoreHorizontal size={16} aria-hidden="true" />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          className={styles.menu}
          align="end"
          sideOffset={4}
          collisionPadding={8}
        >
          {hasGit ? (
            <>
              <DropdownMenu.Item className={styles.item} onSelect={() => actions.onReview(project)}>
                <GitCompare size={15} aria-hidden="true" /> {t('projectManager.review')}
              </DropdownMenu.Item>
              <DropdownMenu.Item
                className={styles.item}
                onSelect={() => actions.onSwitchBranch(project)}
              >
                <GitBranch size={15} aria-hidden="true" /> {t('git.switchBranch')}
              </DropdownMenu.Item>
            </>
          ) : null}
          <DropdownMenu.Item className={styles.item} onSelect={() => actions.onConfigure(project)}>
            <Settings size={15} aria-hidden="true" /> {t('projectManager.configTitle')}
          </DropdownMenu.Item>
          <DropdownMenu.Separator className={styles.separator} />
          {folderMissing ? null : (
            <>
              <DropdownMenu.Item
                className={styles.item}
                onSelect={() => actions.onOpenInOS(project, 'filemanager')}
              >
                <FolderOpen size={15} aria-hidden="true" /> {t('projectManager.openInFM')}
              </DropdownMenu.Item>
              <DropdownMenu.Item
                className={styles.item}
                onSelect={() => actions.onOpenInOS(project, 'terminal')}
              >
                <Terminal size={15} aria-hidden="true" /> {t('projectManager.openInTerm')}
              </DropdownMenu.Item>
              <DropdownMenu.Item
                className={styles.item}
                onSelect={() => actions.onOpenInOS(project, 'editor')}
              >
                <Code2 size={15} aria-hidden="true" /> {t('projectManager.openInEditor')}
              </DropdownMenu.Item>
            </>
          )}
          <DropdownMenu.Item className={styles.item} onSelect={() => actions.onCopyPath(project)}>
            <Copy size={15} aria-hidden="true" /> {t('projectManager.copyPath')}
          </DropdownMenu.Item>
          {canRemove ? (
            <>
              <DropdownMenu.Separator className={styles.separator} />
              <DropdownMenu.Item
                className={styles.item}
                data-tone="danger"
                onSelect={() => actions.onRemove(project)}
              >
                <Trash2 size={15} aria-hidden="true" /> {t('projectManager.remove')}
              </DropdownMenu.Item>
            </>
          ) : null}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};
