import React from 'react';
import { useTranslation } from 'react-i18next';
import { Dialog } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { Agent, Project } from '../../types';
import { useCompactViewport } from '../../shared/useCompactViewport';
import { PhoneDiffReview } from './PhoneDiffReview';
import { ReviewPanel } from './review/ReviewPanel';

interface ProjectDiffDialogProps {
  open: boolean;
  onClose: () => void;
  project: Project;
  agents: Agent[];
  /** Folder to review first; the project's own folder when absent. */
  workspace?: string;
  onSentToAgent?: (agent: Agent) => void;
}

/** The review over the current screen; on a phone, one file at a time. */
export const ProjectDiffDialog: React.FC<ProjectDiffDialogProps> = (props) => {
  const { open, onClose, project, agents, workspace, onSentToAgent } = props;
  const { t } = useTranslation();
  const compact = useCompactViewport();
  if (!open) return null;
  if (compact) return <PhoneDiffReview {...props} />;
  return (
    <Dialog open onClose={onClose} title={t('agents.diffDialog.title')} wide>
      <ReviewPanel
        project={project}
        agents={asArray<Agent>(agents)}
        workspace={workspace}
        onSentToAgent={(agent) => {
          onSentToAgent?.(agent);
          onClose();
        }}
      />
    </Dialog>
  );
};
