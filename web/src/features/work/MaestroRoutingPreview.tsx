import { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexusApi } from '../../nexus/api';
import type {
  MaestroRoutePreviewResult,
  MaestroRoutingProvider,
  MaestroRunAck,
  MaestroWorkAssignmentInput,
  Project,
  WorkPlan,
} from '../../types';
import type { FlowDraftModel, FlowStepModel } from './flowModel';
import {
  readMaestroRoutingAssignments,
  type MaestroRouteAssignmentDraft,
} from './maestroRoutingDraft';
import styles from './MaestroRoutingPreview.module.scss';

type SelectedProvider = MaestroRoutingProvider | '';
type AssignmentDraft = MaestroRouteAssignmentDraft;

const PROVIDERS: MaestroRoutingProvider[] = ['agy', 'opencode', 'codex', 'claude'];
const LABELS: Record<MaestroRoutingProvider, string> = {
  agy: 'Antigravity',
  opencode: 'OpenCode',
  codex: 'Codex',
  claude: 'Claude',
};
const defaultSandbox = (providerId: SelectedProvider): MaestroWorkAssignmentInput['sandbox'] =>
  providerId === 'agy' ? 'enabled' : providerId === 'codex' ? 'read-only' : 'none';

function suggested(step: FlowStepModel): AssignmentDraft {
  const provider = PROVIDERS.find((id) => id === step.provider) || '';
  return {
    providerId: provider,
    // Flow profile identifies an account/profile, not a provider model.
    // Model selection remains explicitly editable in this preview.
    model: '',
    sandbox: defaultSandbox(provider),
    worktreePath: '',
  };
}

function workPackageProposal(flow: FlowDraftModel) {
  return {
    tasks: flow.steps.map((step) => ({
      id: step.id,
      title: step.title,
      objective: step.goal,
      dependsOn: step.dependencies,
      acceptanceCriteria: step.acceptanceCriteria,
      requiredCapabilities: [step.role || 'engineering'],
    })),
  };
}

/**
 * User-controlled preview and approval. Execution stays disabled until Maestro owns a
 * durable async Run. Do not use Nexus MissionRunner as a hidden fallback.
 */
export function MaestroRoutingPreview({
  project,
  plan,
  draft,
  dirty,
  onAssign,
}: {
  project: Project;
  plan: WorkPlan;
  draft: FlowDraftModel;
  dirty: boolean;
  /** Keeps the choice in the plan being edited; it is saved with the plan. */
  onAssign: (stepId: string, assignment: MaestroRouteAssignmentDraft) => void;
}) {
  const { t } = useTranslation();
  const artifactId = plan.structured_facts?.['nexus.source_artifact_id'] || '';
  const assignments = useMemo(() => readMaestroRoutingAssignments(draft), [draft]);
  const [preview, setPreview] = useState<MaestroRoutePreviewResult | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  // Durable submission into the Maestro queue. The ACK is a queued receipt;
  // dispatch stays Maestro-owned and requires the external worker.
  const [submitConsent, setSubmitConsent] = useState(false);
  const [submitBudget, setSubmitBudget] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState('');
  const [submitErrorCode, setSubmitErrorCode] = useState('');
  const [ack, setAck] = useState<MaestroRunAck | null>(null);
  const requestVersion = useRef(0);
  const draftFingerprint = JSON.stringify({
    id: draft.id,
    revision: draft.revision,
    steps: draft.steps.map((step) => [
      step.id,
      step.title,
      step.goal,
      step.dependencies,
      step.acceptanceCriteria,
      step.role,
      step.provider,
    ]),
  });

  useEffect(() => {
    requestVersion.current += 1;
    setPreview(null);
    setError('');
    setAck(null);
    setSubmitError('');
    setSubmitErrorCode('');
    setSubmitConsent(false);
    setSubmitBudget('');
  }, [
    draftFingerprint,
    plan.current_revision,
    artifactId,
    project.id,
    plan.id,
    plan.status,
    plan.execution_owner,
    dirty,
  ]);

  // Routing choices belong to this approval, never to the local runner's
  // resource policy. A persisted provider is only an initial suggestion.
  const selected = (step: FlowStepModel) => assignments[step.id] ?? suggested(step);
  const patchAssignment = (step: FlowStepModel, patch: Partial<AssignmentDraft>) => {
    requestVersion.current += 1;
    setPreview(null);
    setError('');
    setSubmitConsent(false);
    setSubmitError('');
    setAck(null);
    onAssign(step.id, { ...selected(step), ...patch });
  };

  const hasCriteria = draft.steps.every((step) =>
    step.acceptanceCriteria?.some((item) => item.trim().length >= 3),
  );
  const hasSelections =
    draft.steps.length > 0 &&
    draft.steps.every((step) => {
      const row = selected(step);
      return row.providerId !== '' && row.worktreePath.trim().length > 0;
    });
  const canPreview =
    Boolean(artifactId) &&
    !dirty &&
    hasCriteria &&
    hasSelections &&
    !loading &&
    draft.steps.length <= 32;

  const choices = () =>
    draft.steps.map((step): MaestroWorkAssignmentInput => {
      const choice = selected(step);
      // canPreview requires an explicit selection from the operator.
      return {
        taskId: step.id,
        providerId: choice.providerId as MaestroRoutingProvider,
        model: choice.model.trim() || undefined,
        sandbox: choice.sandbox,
        worktreePath: choice.worktreePath.trim(),
      };
    });
  const eligible = plan.execution_owner === 'MAESTRO' && plan.status === 'READY';
  const budget = Number(submitBudget);
  const validBudget =
    submitBudget.trim() !== '' && Number.isFinite(budget) && budget >= 0 && budget <= 100;
  const review =
    eligible && validBudget
      ? { plan_id: plan.id, revision: plan.current_revision, max_cost_usd: budget }
      : undefined;
  const runPreview = async () => {
    if (!canPreview || submitting) return;
    setSubmitConsent(false);
    setSubmitError('');
    setAck(null);
    const version = ++requestVersion.current;
    setError('');
    setPreview(null);
    setLoading(true);
    try {
      const result = await nexusApi.previewMaestroRouting(
        project.id,
        artifactId,
        workPackageProposal(draft),
        choices(),
        review,
      );
      if (version === requestVersion.current) setPreview(result);
    } catch {
      if (version === requestVersion.current) setError(t('flow.maestroPreviewError'));
    } finally {
      // Only one preview can run at a time. Edits invalidate its result, but
      // must never leave the submit control stuck in a loading state.
      setLoading(false);
    }
  };

  const submitMission = async () => {
    if (!canSubmit || !preview?.confirmation_token || !review || !submitConsent) return;
    const version = ++requestVersion.current;
    setSubmitting(true);
    setSubmitError('');
    setSubmitErrorCode('');
    try {
      const result = await nexusApi.submitMaestroRun(project.id, {
        artifact_id: artifactId,
        ...review,
        confirmation_token: preview.confirmation_token,
        approved_model_use: true,
        assignments: choices(),
      });
      if (version === requestVersion.current) setAck(result);
    } catch (reason) {
      if (version === requestVersion.current) {
        const code =
          reason && typeof reason === 'object' && 'code' in reason
            ? String((reason as { code?: unknown }).code ?? '')
            : '';
        setSubmitErrorCode(code);
        setSubmitError(t('flow.maestroSubmitError'));
      }
    } finally {
      if (version === requestVersion.current) setSubmitConsent(false);
      setSubmitting(false);
    }
  };

  const canSubmit =
    Boolean(preview?.ready && preview.confirmation_token && review) &&
    !ack &&
    !submitError &&
    Boolean(artifactId) &&
    !dirty &&
    !submitting &&
    Boolean(plan.id);

  return (
    <Card className={styles.panel}>
      <details>
        <summary className={styles.summary}>
          {t('flow.maestroAgentsTitle', 'Agentes por tarefa · Maestro')}
        </summary>
        <p className={styles.description}>{t('flow.maestroAgentsDescription')}</p>
        {!artifactId ? (
          <InlineAlert
            tone="warning"
            title={t('flow.maestroNeedsComposer', 'Origem do Composer obrigatória')}
          >
            {t(
              'flow.maestroNeedsComposerText',
              'Use um Flow derivado de um PromptArtifact finalizado no Composer para validar sua origem.',
            )}
          </InlineAlert>
        ) : (
          <>
            {draft.steps.map((step) => {
              const item = selected(step);
              return (
                <fieldset className={styles.step} key={step.id} disabled={loading || submitting}>
                  <legend>{step.title}</legend>
                  <div className={styles.fields}>
                    <label>
                      {t('flow.maestroExecutor', 'Agente executor')}
                      <select
                        value={item.providerId}
                        onChange={(event) => {
                          const provider = event.target.value as SelectedProvider;
                          patchAssignment(step, {
                            providerId: provider,
                            sandbox: defaultSandbox(provider),
                            model: '',
                          });
                        }}
                      >
                        <option value="">{t('flow.selectProvider', 'Selecione…')}</option>
                        {PROVIDERS.map((provider) => (
                          <option key={provider} value={provider}>
                            {LABELS[provider]}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label>
                      {t('flow.maestroModel', 'Modelo (opcional)')}
                      <input
                        type="text"
                        value={item.model}
                        maxLength={128}
                        placeholder={t('flow.maestroDefaultModel', 'Padrão do agente')}
                        onChange={(event) => patchAssignment(step, { model: event.target.value })}
                      />
                    </label>
                    <label>
                      {t('flow.maestroSandbox', 'Isolamento')}
                      <select
                        value={item.sandbox}
                        onChange={(event) =>
                          patchAssignment(step, {
                            sandbox: event.target.value as AssignmentDraft['sandbox'],
                          })
                        }
                      >
                        <option value="none">
                          {t('flow.maestroSandboxNone', 'Sem sandbox declarado')}
                        </option>
                        {item.providerId === 'agy' && (
                          <option value="enabled">{t('flow.maestroSandboxAgy')}</option>
                        )}
                        {item.providerId === 'codex' && (
                          <>
                            <option value="read-only">{t('flow.maestroSandboxRead')}</option>
                            <option value="workspace-write">{t('flow.maestroSandboxWrite')}</option>
                          </>
                        )}
                      </select>
                    </label>
                    <label className={styles.worktree}>
                      {t('flow.maestroWorktree', 'Caminho da worktree Git')}
                      <input
                        type="text"
                        value={item.worktreePath}
                        placeholder={project.canonical_path}
                        autoComplete="off"
                        onChange={(event) =>
                          patchAssignment(step, { worktreePath: event.target.value })
                        }
                      />
                    </label>
                  </div>
                </fieldset>
              );
            })}
            <p className={styles.hint}>
              {t(
                'flow.maestroIsolationHint',
                'Tarefas independentes precisam de worktrees separadas. Antigravity e OpenCode não são trocados por outro agente automaticamente.',
              )}
            </p>
            {dirty && (
              <InlineAlert tone="warning" title={t('flow.maestroUnsaved', 'Revisão não salva')}>
                {t('flow.maestroUnsavedHint')}
              </InlineAlert>
            )}
            {!hasCriteria && (
              <InlineAlert
                tone="warning"
                title={t('flow.maestroMissingCriteria', 'Critérios de aceite incompletos')}
              >
                {t('flow.maestroMissingCriteriaHint')}
              </InlineAlert>
            )}
            {eligible && (
              <label className={styles.worktree}>
                {t('flow.maestroSubmitBudget')}
                <input
                  type="number"
                  min="0"
                  max="100"
                  step="any"
                  disabled={loading || submitting}
                  value={submitBudget}
                  aria-invalid={submitBudget !== '' && !validBudget}
                  placeholder={t('flow.maestroSubmitBudgetHint')}
                  onChange={(event) => {
                    setSubmitBudget(event.target.value);
                    setSubmitConsent(false);
                    setPreview(null);
                    setSubmitError('');
                    setAck(null);
                  }}
                />
              </label>
            )}
            <Button
              disabled={
                !canPreview || submitting || (eligible && submitBudget !== '' && !validBudget)
              }
              onClick={() => void runPreview()}
            >
              {loading
                ? t('flow.maestroValidating', 'Validando com Maestro…')
                : t('flow.maestroPreview', 'Pré-validar atribuições')}
            </Button>
            {error && (
              <InlineAlert
                tone="danger"
                title={t('flow.maestroPreviewFailed', 'Pré-validação indisponível')}
              >
                {error}
              </InlineAlert>
            )}
            {preview && (
              <div className={styles.result} aria-live="polite">
                <strong>
                  {preview.ready
                    ? t('flow.maestroReviewReady', 'Pronto para revisão — não executado')
                    : t('flow.maestroReviewBlocked', 'Atribuições bloqueadas')}
                </strong>
                <ul>
                  {asArray<MaestroRoutePreviewResult['assignments'][number]>(
                    preview.assignments,
                  ).map((assignment) => (
                    <li key={assignment.taskId}>
                      {assignment.taskId}: {LABELS[assignment.providerId]} — {assignment.status}
                      {assignment.branch && assignment.headCommit && (
                        <code>
                          {' '}
                          {assignment.branch} · {assignment.headCommit.slice(0, 8)}
                        </code>
                      )}
                      {assignment.code ? ` (${assignment.code})` : ''}
                    </li>
                  ))}
                  {asArray<MaestroRoutePreviewResult['blockers'][number]>(preview.blockers).map(
                    (blocker, index) => (
                      <li key={`${blocker.code}-${blocker.taskId || index}`}>
                        {blocker.taskId ? `${blocker.taskId}: ` : ''}
                        {blocker.code}
                        {blocker.message ? ` — ${blocker.message}` : ''}
                      </li>
                    ),
                  )}
                </ul>
                <p className={styles.hint}>
                  {t(
                    'flow.maestroPreviewOnly',
                    'Este resultado não autoriza execução. O despacho durável permanece no Maestro; não há fallback local do Nexus.',
                  )}
                </p>
              </div>
            )}
            {preview?.ready && !preview.confirmation_token && (
              <p className={styles.hint}>{t('flow.maestroSubmitUnavailable')}</p>
            )}
            {preview?.ready && preview.confirmation_token && (
              <fieldset className={styles.step} disabled={submitting}>
                <legend>{t('flow.maestroSubmitTitle', 'Admitir missão durável · Maestro')}</legend>
                <p className={styles.description}>
                  {t(
                    'flow.maestroSubmitDescription',
                    'Cria uma submissão durável na fila do Maestro. O despacho só acontece com o worker do Maestro em execução (maestro runs worker); o Nexus não executa por conta própria.',
                  )}
                </p>
                <label>
                  <input
                    type="checkbox"
                    disabled={Boolean(ack || submitError)}
                    checked={submitConsent}
                    onChange={(event) => setSubmitConsent(event.target.checked)}
                  />{' '}
                  {t('flow.maestroSubmitConsent')}
                </label>
                <Button
                  disabled={!submitConsent || !canSubmit}
                  onClick={() => void submitMission()}
                >
                  {submitting
                    ? t('flow.maestroSubmitting', 'Admitindo no Maestro…')
                    : t('flow.maestroSubmit', 'Admitir missão')}
                </Button>
                {submitError && (
                  <InlineAlert tone="danger" title={t('flow.maestroSubmitFailed')}>
                    {submitError}{' '}
                    {submitErrorCode && t(`flow.maestroBlocker.${submitErrorCode}`, '')}
                  </InlineAlert>
                )}
                {ack && (
                  <div className={styles.result} aria-live="polite">
                    <strong>
                      {ack.replayed
                        ? t(
                            'flow.maestroAckReplayed',
                            'Submissão existente reutilizada (idempotente)',
                          )
                        : t('flow.maestroAckTitle', 'Missão admitida na fila do Maestro')}
                    </strong>
                    <ul>
                      <li>
                        {t('flow.maestroAckSubmission', 'Submissão')}: {ack.submissionId}
                      </li>
                      <li>
                        {t('flow.maestroAckStatus', 'Estado')}: {ack.status}
                      </li>
                      <li>
                        {t('flow.maestroAckBranch', 'Branch')}: {ack.branch}
                      </li>
                      <li>
                        {t('flow.maestroAckManifest', 'Manifesto')}: {ack.manifestId}
                      </li>
                    </ul>
                    <p className={styles.hint}>
                      {t(
                        'flow.maestroAckHint',
                        'O estado permanece PENDING_WORKER até o worker do Maestro reivindicar a submissão. Acompanhe em Missões do Maestro abaixo.',
                      )}
                    </p>
                  </div>
                )}
              </fieldset>
            )}
          </>
        )}
      </details>
    </Card>
  );
}
