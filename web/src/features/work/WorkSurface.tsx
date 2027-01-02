import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert, Spinner } from '../../design-system';
import type {
  Agent,
  ContextReadiness,
  ContextReadinessState,
  MissionRun,
  Project,
  PromptArtifact,
  WorkPlan,
} from '../../types';
import { nexus } from '../../nexus/api';
import { asArray } from '../../lib/safeArray';
import { ComposerSurface } from './ComposerSurface';
import { ComposerReadOnlyHistory } from './ComposerReadOnlyHistory';
import { composerGateForReadiness } from './composerModel';
import styles from './WorkSurface.module.scss';

const FLOW_DRAFT_KEY = (projectId: string) => `iapro:nexus:flow-draft:${projectId}`;

/**
 * Composer is the prompt refinery. Flow Studio (missions) receives the handoff draft.
 */
export const WorkSurface: React.FC<{
  project: Project;
  agents: Agent[];
  onDirect: (agent: Agent) => void;
  onFlowRun?: (run: MissionRun) => void;
  onOpenFlowDrafts?: (plan: WorkPlan) => void;
  onOpenIntelligenceSettings?: () => void;
}> = ({ project, onOpenFlowDrafts, onOpenIntelligenceSettings }) => {
  const { t } = useTranslation();
  const [readiness, setReadiness] = useState<ContextReadiness | null>(null);
  const [readinessBusy, setReadinessBusy] = useState(false);
  const [error, setError] = useState('');
  const [intelligence, setIntelligence] = useState<{
    available: boolean;
    label?: string;
    error?: string;
  } | null>(null);
  const [memoryCount, setMemoryCount] = useState<number | null>(null);
  const [flowError, setFlowError] = useState('');

  const refreshContext = useCallback(async () => {
    try {
      setReadiness(await nexus.getContextReadiness(project.id));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, [project.id]);

  const refreshIntelligence = useCallback(async () => {
    try {
      const status = await nexus.getIntelligence(project.id);
      setIntelligence({
        available: status.available,
        label: status.model || (status.mode === 'CLI' ? status.provider : ''),
        error: status.error,
      });
    } catch (err) {
      setIntelligence({
        available: false,
        error: err instanceof Error ? err.message : String(err),
      });
    }
  }, [project.id]);

  const refreshMemories = useCallback(async () => {
    try {
      const items = await nexus.listIntelligenceMemories(project.id);
      setMemoryCount(asArray(items).length);
    } catch {
      setMemoryCount(null);
    }
  }, [project.id]);

  useEffect(() => {
    void refreshContext();
    void refreshIntelligence();
    void refreshMemories();
  }, [refreshContext, refreshIntelligence, refreshMemories]);

  const state: ContextReadinessState = readiness?.state ?? 'MISSING';
  const gate = {
    ...composerGateForReadiness(state),
    detail: state === 'FAILED' ? readiness?.error : undefined,
  };
  const intelligenceLabel = intelligence?.label || t('work.intelligenceReady');

  const prepareContext = async (createContext = false) => {
    setReadinessBusy(true);
    setError('');
    try {
      setReadiness(await nexus.prepareContext(project.id, createContext));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setReadinessBusy(false);
    }
  };

  // Composer is a model-assisted planning experience, not a static form.
  // Avoid showing a misleading "not configured" state while the status loads.
  if (intelligence === null) {
    return (
      <div className={`nx-surface-scroll nx-composer-surface ${styles.workbench}`}>
        <Spinner label={t('work.composer.checkingIntelligence')} />
      </div>
    );
  }
  // Keep history readable even when AI is OFF, unauthenticated or offline.
  // All mutating Composer routes are guarded independently on the backend.
  if (!intelligence.available) {
    return (
      <ComposerReadOnlyHistory
        projectId={project.id}
        reason={intelligence.error}
        onOpenSettings={onOpenIntelligenceSettings}
        onRetry={() => void refreshIntelligence()}
      />
    );
  }

  const refreshReadiness = () =>
    void prepareContext(
      gate.action === 'PREPARE' ||
        Boolean(readiness?.error?.includes('durable project context is missing')),
    );

  const materializeFlow = async (artifact: PromptArtifact, owner?: 'MAESTRO') => {
    setFlowError('');
    try {
      const plan = await nexus.materializePromptArtifact(artifact.id, owner);
      try {
        window.sessionStorage.setItem(FLOW_DRAFT_KEY(project.id), plan.id);
      } catch {
        /* ignore */
      }
      onOpenFlowDrafts?.(plan);
    } catch (err) {
      setFlowError(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div
      className={`nx-surface-scroll nx-composer-surface nx-composer-workbench ${styles.workbench}`}
    >
      {error || flowError ? (
        <div className={styles.notice}>
          <InlineAlert
            tone="danger"
            title={flowError ? t('work.flowMaterializeFailed') : undefined}
          >
            {flowError || error}
          </InlineAlert>
        </div>
      ) : null}

      <div
        className={`nx-composer-flow-region ${styles.flowRegion}`}
        data-gate={gate.canMaterialize ? 'ready' : 'destinations-blocked'}
      >
        <ComposerSurface
          project={project}
          destinationGate={gate}
          intelligenceLabel={intelligenceLabel}
          memoryCount={memoryCount}
          contextRefreshing={readinessBusy}
          onRefreshContext={refreshReadiness}
          onTransformFlow={(artifact, owner) => void materializeFlow(artifact, owner)}
          onOpenIntelligenceSettings={onOpenIntelligenceSettings}
        />
      </div>
    </div>
  );
};

export { FLOW_DRAFT_KEY };
