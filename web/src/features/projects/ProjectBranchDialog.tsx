import React from 'react';
import { useProjectHead } from '../../nexus/useProjectHead';
import type { Project } from '../../types';
import { BranchSwitcherModal } from './BranchSwitcherModal';

/** The branch switcher of the taskbar, for any project of the list. */
export const ProjectBranchDialog: React.FC<{ project: Project; onClose: () => void }> = ({
  project,
  onClose,
}) => {
  const head = useProjectHead(project.id);
  return <BranchSwitcherModal head={head} project={project} onClose={onClose} />;
};
