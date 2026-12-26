import React from 'react';
import { useTranslation } from 'react-i18next';
import { Spinner } from '../../design-system';
import type { Project, PromptArtifact } from '../../types';
import type { ComposerGate } from './composerModel';
import { ComposerSession } from './ComposerSession';
import { ComposerStart } from './ComposerStart';
import styles from './ComposerSurface.module.scss';
import { ComposerTopBar } from './ComposerTopBar';
import { FeatureTour } from './FeatureTour';
import { useComposerSession } from './useComposerSession';

/** Composer: start a plan, or keep working on the one that is open. */
export const ComposerSurface: React.FC<{
  project: Project;
  onTransformFlow: (artifact: PromptArtifact, owner?: 'MAESTRO') => void;
  destinationGate?: ComposerGate;
  intelligenceLabel: string;
  /** Absent when the memories could not be read. */
  memoryCount: number | null;
  contextRefreshing?: boolean;
  onRefreshContext?: () => void;
  onOpenIntelligenceSettings?: () => void;
}> = ({
  project,
  onTransformFlow,
  destinationGate,
  intelligenceLabel,
  memoryCount,
  contextRefreshing = false,
  onRefreshContext,
  onOpenIntelligenceSettings,
}) => {
  const { t } = useTranslation();
  const composer = useComposerSession(project);
  const { view, sessions, busy } = composer;
  const surface = view ? 'composer-session' : 'composer-start';

  if (!composer.loaded) {
    return (
      <div className={styles.waiting}>
        <Spinner label={t('common.loading')} />
      </div>
    );
  }
  return (
    <div className={styles.surface} data-feature-tour-scope>
      <h1 className="nx-sr-only">{t('work.composerEyebrow')}</h1>
      <ComposerTopBar
        sessions={sessions}
        busy={busy}
        openId={view?.session.id ?? ''}
        onOpen={(id) => void composer.loadSession(id)}
        onNew={composer.resetSession}
        onDelete={(id, revision) => void composer.deleteSession(id, revision)}
      />
      {view ? (
        <ComposerSession
          key={view.session.id}
          view={view}
          project={project}
          composer={composer}
          gate={destinationGate}
          intelligenceLabel={intelligenceLabel}
          memoryCount={memoryCount}
          contextRefreshing={contextRefreshing}
          onRefreshContext={onRefreshContext}
          onTransformFlow={onTransformFlow}
        />
      ) : (
        <ComposerStart
          projectId={project.id}
          onOpenIntelligenceSettings={onOpenIntelligenceSettings}
          sessions={sessions}
          sessionsFailed={composer.sessionsFailed}
          onRetrySessions={() => void composer.retrySessions()}
          busy={busy}
          error={composer.error}
          activity={composer.bootstrapActivity}
          onCancel={composer.cancelConversation}
          onCreate={(args) => void composer.create(args)}
          onResumeSession={(id) => void composer.loadSession(id)}
          onDeleteSession={(id, revision) => void composer.deleteSession(id, revision)}
        />
      )}
      <div className={styles.tour}>
        <FeatureTour key={surface} projectId={project.id} surface={surface} />
      </div>
    </div>
  );
};
