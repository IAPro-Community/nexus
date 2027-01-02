import React from 'react';
import { useTranslation } from 'react-i18next';
import type { Project } from '../../types';
import styles from './FlowEditor.module.scss';
import { MaestroComposePreview } from './MaestroComposePreview';
import { draftFromMaestroComposition } from './maestroComposeFlow';
import { MaestroMissionPanel } from './MaestroMissionPanel';
import { updateMaestroRoutingAssignment } from './maestroRoutingDraft';
import { MaestroRoutingPreview } from './MaestroRoutingPreview';
import type { FlowDraftEditorController } from './useFlowDraftEditor';

/** Handing the plan to Maestro, which runs it on its own queue. */
export const FlowMaestroSection: React.FC<{
  project: Project;
  flow: FlowDraftEditorController;
}> = ({ project, flow }) => {
  const { t } = useTranslation();
  return (
    <section className={styles.maestro} aria-label={t('flow.maestroSection')}>
      <h2>{t('flow.maestroSection')}</h2>
      <MaestroComposePreview
        project={project}
        plan={flow.plan}
        onApply={(preview) => {
          if (flow.busy) return;
          flow.setDraft((current) =>
            draftFromMaestroComposition(current, preview, t('flow.maestroDraftPhaseTitle')),
          );
          flow.setSelectedStepId(preview.tasks?.[0]?.id || '');
        }}
      />
      <MaestroRoutingPreview
        project={project}
        plan={flow.plan}
        draft={flow.draft}
        dirty={flow.planEdited}
        onAssign={(stepId, assignment) => {
          if (flow.busy) return;
          flow.setDraft((current) => updateMaestroRoutingAssignment(current, stepId, assignment));
        }}
      />
      <MaestroMissionPanel key={project.id} project={project} />
    </section>
  );
};
