import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import type { ComposerSessionView, Project, PromptArtifact } from '../../types';
import { ConversationSurface } from '../conversation';
import { ClarificationPrompt } from './ClarificationPrompt';
import { ComposerContextCard } from './ComposerContextCard';
import { ComposerDestinations } from './ComposerDestinations';
import { ComposerHeader, type ComposerViewMode } from './ComposerHeader';
import { composerActionPhase, type ComposerGate } from './composerModel';
import { ComposerNextStep } from './ComposerNextStep';
import { ComposerPlan } from './ComposerPlan';
import { ComposerPromptPreview } from './ComposerPromptPreview';
import { ComposerRefine } from './ComposerRefine';
import { ComposerSkills } from './ComposerSkills';
import styles from './ComposerSurface.module.scss';
import type { useComposerSession } from './useComposerSession';
import { useComposerThread } from './useComposerThread';

/** An open plan: the document, the decision it waits for and what can be done with it. */
export const ComposerSession: React.FC<{
  view: ComposerSessionView;
  project: Project;
  composer: ReturnType<typeof useComposerSession>;
  gate?: ComposerGate;
  intelligenceLabel: string;
  memoryCount: number | null;
  contextRefreshing: boolean;
  onRefreshContext?: () => void;
  onTransformFlow: (artifact: PromptArtifact, owner?: 'MAESTRO') => void;
}> = ({
  view,
  project,
  composer,
  gate,
  intelligenceLabel,
  memoryCount,
  contextRefreshing,
  onRefreshContext,
  onTransformFlow,
}) => {
  const { t } = useTranslation();
  const [mode, setMode] = useState<ComposerViewMode>('plan');
  const [sideOpen, setSideOpen] = useState(() => window.matchMedia('(min-width: 768px)').matches);
  const [answerRequest, setAnswerRequest] = useState(0);
  const { runtime, attachments, running } = useComposerThread(view, composer);
  const { artifact, busy, error, nextUnknown } = composer;
  const finalized = view.session.state === 'FINALIZED';

  const side = (
    <div className={styles.side} data-tour="composer-inspector">
      <ComposerNextStep
        view={view}
        phase={composerActionPhase(view, Boolean(artifact))}
        busy={busy}
        confirmGaps={composer.confirmGaps}
        onAnswer={() => {
          if (!window.matchMedia('(min-width: 768px)').matches) setSideOpen(false);
          setAnswerRequest((count) => count + 1);
        }}
        onFinalize={(withGaps) => void composer.finalize(withGaps)}
      >
        <ComposerDestinations
          artifact={artifact}
          agents={composer.agents}
          selectedAgentId={composer.selectedAgentId}
          onSelectAgent={composer.setSelectedAgentId}
          busy={busy}
          gate={gate}
          suitability={view.flow_suitability}
          projectId={project.id}
          contextRefreshing={contextRefreshing}
          onRefreshContext={onRefreshContext}
          onCopy={() => void composer.copy()}
          onTransformFlow={(owner) => artifact && onTransformFlow(artifact, owner)}
          onSendToAgent={composer.sendToAgent}
        />
      </ComposerNextStep>
      <ComposerContextCard
        view={view}
        project={project}
        busy={busy}
        readOnly={finalized}
        memoryCount={memoryCount}
        intelligenceLabel={intelligenceLabel}
        onAttach={(path) => void composer.attachContext(path)}
        onDetach={(path) => void composer.detachContext(path)}
      />
      <ComposerSkills
        skills={view.skills || []}
        catalog={composer.skillCatalog}
        busy={busy}
        readOnly={finalized}
        onUpdateSkill={(id, state) => void composer.updateSkill(id, state)}
        onSearchCatalog={composer.searchSkillCatalog}
        onSelectCatalogSkill={(id) => void composer.selectCatalogSkill(id)}
      />
      <ComposerPromptPreview preview={view.brief.preview} artifact={artifact} />
    </div>
  );

  return (
    <div className={styles.session} data-tour="composer-conversation">
      <ConversationSurface
        variant="plain"
        framed
        runtime={runtime}
        document={mode === 'plan' ? <ComposerPlan view={view} updating={running} /> : undefined}
        documentLabel={t('work.composer.viewPlan')}
        placeholder={t(
          mode === 'plan' ? 'work.composer.adjustPlaceholder' : 'work.composer.messagePlaceholder',
        )}
        readOnly={finalized}
        emptyLabel={t('work.composer.emptyTurns')}
        inspector={side}
        inspectorOpen={sideOpen}
        onToggleInspector={() => setSideOpen((open) => !open)}
        hideInspectorChrome
        inspectorTitle={t('work.composer.inspector')}
        pendingAttachments={attachments.pending}
        onAddFiles={finalized ? undefined : attachments.addFiles}
        onRemoveAttachment={attachments.remove}
        header={
          <>
            <ComposerHeader
              view={view}
              mode={mode}
              onMode={setMode}
              busy={busy}
              onDelete={() => void composer.deleteSession(view.session.id, view.session.revision)}
            >
              <div className={styles.details}>
                <Button onClick={() => setSideOpen(true)}>{t('conversation.showDetails')}</Button>
              </div>
            </ComposerHeader>
            {error ? (
              <div className={styles.alert}>
                <InlineAlert tone="danger">{error}</InlineAlert>
              </div>
            ) : null}
          </>
        }
        threadEndFocusRequest={answerRequest}
        threadEnd={
          nextUnknown && !finalized ? (
            <ClarificationPrompt
              title={t('work.composer.yourDecision')}
              item={nextUnknown}
              busy={busy}
              allowDismiss={nextUnknown.severity !== 'BLOCKING'}
              showRemember
              onAnswer={(answer) =>
                void composer.resolveUnknown(nextUnknown.id, 'ANSWERED', answer)
              }
              onDismiss={() => void composer.resolveUnknown(nextUnknown.id, 'DISMISSED', '')}
              onRemember={(answer) => void composer.rememberUnknown(nextUnknown, answer)}
            />
          ) : null
        }
        footer={
          finalized && artifact ? (
            <ComposerRefine version={artifact.version} busy={busy} onRefine={composer.refine} />
          ) : null
        }
      />
    </div>
  );
};
