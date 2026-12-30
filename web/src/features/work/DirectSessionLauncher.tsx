import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Bot, Play, ShieldAlert, TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  Badge,
  Button,
  ChoiceGroup,
  ChoiceOption,
  Dialog,
  EmptyState,
  Input,
  InlineAlert,
  Spinner,
  Select,
} from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { Agent, Project, RecommendationResult } from '../../types';
import {
  buildDirectAgentName,
  directAccountTitle,
  directQuotaDisplay,
  eligibleDirectResources,
  entryPosition,
  quotaTruthState,
  recommendedDirectAccountId,
  directSchedulerContext,
} from './directSessionModel';
import resourceStyles from '../../nexus/ResourcePicker.module.scss';
import contextualStyles from './ContextualResourceSelection.module.scss';
import { DirectSessionSetupError, startDirectSession } from './directSessionLifecycle';
import { FeatureTour } from './FeatureTour';

type DirectTaskKind = 'coding' | 'planning' | 'review' | 'security';
const taskRole: Record<DirectTaskKind, string> = {
  coding: 'implementer',
  planning: 'architect',
  review: 'reviewer',
  security: 'reviewer',
};
const modelIdValid = (value: string) =>
  !value || (value.length <= 128 && /^[\w./:+-]+$/.test(value));

interface DirectResource {
  id: string;
  provider: string;
  profile: string;
  display_name?: string;
  authenticated: boolean;
  available: boolean;
  health?: string;
  rate_limited?: boolean;
  quota_remaining?: number;
  avail_reasons?: { unknown_quota?: boolean; exhausted_windows?: string[]; rate_limited?: boolean };
  quota_view?: {
    status?: string;
    fetched_at?: string;
    model_groups?: Array<{
      key?: string;
      name?: string;
      windows?: Array<{ kind?: string; remaining?: number }>;
    }>;
  };
}

export interface DirectSessionRequest {
  mode: 'direct' | 'assisted';
  prompt: string;
}

export const DirectSessionLauncher: React.FC<{
  open: boolean;
  project: Project;
  request: DirectSessionRequest | null;
  onClose: () => void;
  onStarted: (agent: Agent, prompt: string) => void | Promise<void>;
  refreshAgents: () => Promise<void>;
}> = ({ open, project, request, onClose, onStarted, refreshAgents }) => {
  const { t } = useTranslation();
  const [resources, setResources] = useState<DirectResource[]>([]);
  const [selectedID, setSelectedID] = useState('');
  const [name, setName] = useState('');
  const [taskKind, setTaskKind] = useState<DirectTaskKind>('coding');
  const [modelOverride, setModelOverride] = useState('');
  const [preferredProvider, setPreferredProvider] = useState(
    () => directSchedulerContext(project.resource_policy).preferProvider,
  );
  const [recommendation, setRecommendation] = useState<RecommendationResult | null>(null);
  const [recommendationError, setRecommendationError] = useState(false);
  const manualChoice = useRef(false);
  const submitInFlight = useRef(false);
  const cancellationRequestedRef = useRef(false);
  const [loading, setLoading] = useState(true);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [starting, setStarting] = useState(false);
  const [cancellationRequested, setCancellationRequested] = useState(false);
  const [error, setError] = useState('');
  const [needsAgentRecovery, setNeedsAgentRecovery] = useState(false);

  useEffect(() => {
    if (!open) return;
    manualChoice.current = false;
    cancellationRequestedRef.current = false;
    setCancellationRequested(false);
    setSelectedID('');
    setNeedsAgentRecovery(false);
    setModelOverride('');
    setPreferredProvider(directSchedulerContext(project.resource_policy).preferProvider);
    setName('');
    setError('');
  }, [open, project.id, project.resource_policy]);

  useEffect(() => {
    if (!open) return;
    let mounted = true;
    setLoading(true);
    setLoadFailed(false);
    // Preserve a recoverable start error: changing filters must not hide the
    // identity of an Agent whose runtime might already be alive.
    setRecommendation(null);
    setRecommendationError(false);
    const context = directSchedulerContext(project.resource_policy, preferredProvider);
    void Promise.allSettled([
      nexus.listResources(),
      nexus.recommendResources(
        {
          task_kind: taskKind,
          role: taskRole[taskKind],
          ...(taskKind === 'security' ? { domains: ['security'] } : {}),
          ...(context.preferProvider ? { prefer_provider: context.preferProvider } : {}),
          source: 'direct_session_launcher',
        },
        context.policy,
        project.canonical_path,
      ),
    ]).then(([resourcesResult, recommendationResult]) => {
      if (!mounted) return;
      if (resourcesResult.status !== 'fulfilled') {
        setLoadFailed(true);
        setResources([]);
        setSelectedID('');
      } else {
        const eligible = eligibleDirectResources(
          asArray<DirectResource>(resourcesResult.value.accounts),
        );
        setResources(eligible);
        const ranked =
          recommendationResult.status === 'fulfilled' ? recommendationResult.value : null;
        const suggested = recommendedDirectAccountId(eligible, ranked);
        setRecommendation(ranked);
        setRecommendationError(recommendationResult.status !== 'fulfilled');
        setSelectedID((previous) =>
          manualChoice.current && eligible.some((account) => account.id === previous)
            ? previous
            : suggested,
        );
        if (suggested && !manualChoice.current) {
          const preferred = eligible.find((account) => account.id === suggested);
          if (preferred)
            setName(
              (previous) =>
                previous.trim() ||
                buildDirectAgentName(
                  request?.prompt || '',
                  preferred.provider,
                  t('directSession.untitled'),
                ),
            );
        }
      }
      setLoading(false);
    });
    return () => {
      mounted = false;
    };
  }, [
    open,
    request?.prompt,
    taskKind,
    preferredProvider,
    project.resource_policy,
    project.canonical_path,
    attempt,
    t,
  ]);

  const selected = useMemo(
    () => resources.find((resource) => resource.id === selectedID) || null,
    [resources, selectedID],
  );

  useEffect(() => {
    if (!selected || name.trim()) return;
    setName(
      buildDirectAgentName(request?.prompt || '', selected.provider, t('directSession.untitled')),
    );
  }, [selected, request?.prompt, name, t]);

  const choose = (resource: DirectResource) => {
    manualChoice.current = true;
    setSelectedID(resource.id);
    setName(
      buildDirectAgentName(request?.prompt || '', resource.provider, t('directSession.untitled')),
    );
  };

  const start = async () => {
    if (
      submitInFlight.current ||
      needsAgentRecovery ||
      loading ||
      !selected ||
      !request ||
      !modelIdValid(modelOverride.trim())
    )
      return;
    submitInFlight.current = true;
    cancellationRequestedRef.current = false;
    setCancellationRequested(false);
    setStarting(true);
    setError('');
    let started: Agent | null = null;
    try {
      const result = await startDirectSession(
        nexus,
        {
          projectId: project.id,
          name:
            name.trim() ||
            buildDirectAgentName(request.prompt, selected.provider, t('directSession.untitled')),
          provider: selected.provider,
          profile: selected.profile,
          model: modelOverride.trim() || undefined,
          workspace: project.canonical_path || undefined,
        },
        () => cancellationRequestedRef.current,
      );
      if (!result) {
        await refreshAgents().catch(() => undefined);
        onClose();
        return;
      }
      started = result;
      await refreshAgents();
      await onStarted(started, request.prompt);
      onClose();
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err);
      if (err instanceof DirectSessionSetupError && err.recovery !== 'deleted') {
        setNeedsAgentRecovery(true);
        setError(t('directSession.recoverableStartError', { message, agentId: err.agentId }));
      } else if (started) {
        // The runtime is running; never offer to re-create it as a fresh session.
        setNeedsAgentRecovery(true);
        setError(t('directSession.startedButNotOpened', { message, agentId: started.id }));
      } else {
        setError(message);
      }
      await refreshAgents().catch(() => undefined);
    } finally {
      submitInFlight.current = false;
      setStarting(false);
    }
  };

  const healthBadge = (health?: string) => {
    if (health === 'healthy') return <Badge tone="success">{t('overview.healthy')}</Badge>;
    if (health === 'degraded') return <Badge tone="warning">{t('status.DEGRADED')}</Badge>;
    return null;
  };

  return (
    <Dialog
      open={open}
      onClose={() => {
        if (!starting) onClose();
      }}
      title={
        request?.mode === 'assisted' ? t('directSession.assistedTitle') : t('directSession.title')
      }
      wide
    >
      <div data-feature-tour-scope={`direct-session-${project.id}`}>
        {open && <FeatureTour projectId={project.id} surface="direct-session" compact />}
        <div className="nx-form-stack">
          {resources.length > 0 && (
            <>
              <Input
                value={name}
                onChange={setName}
                placeholder={t('directSession.namePlaceholder')}
                aria-label={t('directSession.name')}
              />

              <div className={contextualStyles.controls}>
                <label className={contextualStyles.field}>
                  <span>{t('directSession.preferProvider')}</span>
                  <Select
                    value={preferredProvider}
                    onChange={(provider) => {
                      manualChoice.current = false;
                      setSelectedID('');
                      setPreferredProvider(provider);
                    }}
                    options={[
                      { value: '', label: t('directSession.providerAutomatic') },
                      ...Array.from(new Set(resources.map((item) => item.provider)))
                        .sort()
                        .map((provider) => ({
                          value: provider,
                          label: provider,
                        })),
                    ]}
                  />
                </label>
                <label className={contextualStyles.field}>
                  <span>{t('directSession.taskKind')}</span>
                  <Select
                    value={taskKind}
                    onChange={(value) => {
                      manualChoice.current = false;
                      setSelectedID('');
                      setRecommendation(null);
                      setTaskKind(value as DirectTaskKind);
                    }}
                    options={(['coding', 'planning', 'review', 'security'] as const).map(
                      (kind) => ({
                        value: kind,
                        label: t(`directSession.task.${kind}`),
                      }),
                    )}
                  />
                </label>
                <label className={contextualStyles.field}>
                  <span>{t('directSession.modelOverride')}</span>
                  <Input
                    value={modelOverride}
                    onChange={setModelOverride}
                    placeholder={t('directSession.providerDefaultModel')}
                    aria-label={t('directSession.modelOverride')}
                  />
                </label>
              </div>
              <p className={contextualStyles.hint}>{t('directSession.modelHint')}</p>
              {recommendationError && (
                <InlineAlert tone="warning">
                  {t('directSession.recommendationUnavailable')}
                </InlineAlert>
              )}
              {recommendation && (
                <p className={contextualStyles.explanation}>
                  {recommendation.recommended
                    ? t('directSession.schedulerExplained', {
                        policy: recommendation.policy,
                        provider:
                          recommendation.recommended.account.display_name ||
                          recommendation.recommended.account.provider,
                      })
                    : t('directSession.schedulerNoCandidate')}
                </p>
              )}
              {recommendation?.recommended && recommendation.recommended.pros?.length > 0 && (
                <ul
                  className={contextualStyles.reasons}
                  aria-label={t('directSession.schedulerReasons')}
                >
                  {recommendation.recommended.pros.slice(0, 2).map((reason) => (
                    <li key={reason}>{reason}</li>
                  ))}
                </ul>
              )}
              {!modelIdValid(modelOverride.trim()) && (
                <InlineAlert tone="warning">{t('directSession.invalidModel')}</InlineAlert>
              )}
            </>
          )}
          {loading ? (
            <Spinner label={t('directSession.loading')} />
          ) : loadFailed ? (
            <InlineAlert tone="warning">{t('directSession.loadFailed')}</InlineAlert>
          ) : resources.length === 0 ? (
            <EmptyState
              icon={<Bot size={22} />}
              title={t('directSession.empty')}
              hint={t('directSession.localHint')}
            />
          ) : (
            <ChoiceGroup
              className="nx-direct-resource-list"
              ariaLabel={t('directSession.chooseAccount')}
            >
              {Object.entries(
                resources.reduce<Record<string, DirectResource[]>>((groups, resource) => {
                  (groups[resource.provider] ||= []).push(resource);
                  return groups;
                }, {}),
              ).map(([provider, providerResources]) => (
                <section className={resourceStyles.providerGroup} key={provider}>
                  <h3 className={resourceStyles.providerHeading}>
                    <span>{provider}</span>
                    <span className={resourceStyles.providerCount}>
                      {t('resources.accountCount', { count: providerResources.length })}
                    </span>
                  </h3>
                  {providerResources.map((resource) => {
                    const checked = resource.id === selectedID;
                    const quota = directQuotaDisplay(resource);
                    const quotaState = quotaTruthState(resource);
                    const recommended = recommendation?.recommended?.account.id === resource.id;
                    const position = entryPosition(
                      recommendation?.entry_order,
                      resource.provider,
                      resource.profile,
                    );
                    return (
                      <ChoiceOption
                        selected={checked}
                        onSelect={() => choose(resource)}
                        data-quota-state={quotaState}
                        className={`${resourceStyles.account} nx-direct-resource`}
                        key={resource.id}
                      >
                        <span className="nx-direct-resource__icon">
                          {resource.rate_limited ? (
                            <ShieldAlert size={17} />
                          ) : (
                            <TerminalSquare size={17} />
                          )}
                        </span>
                        <span className="nx-direct-resource__body">
                          <span className="nx-direct-resource__title">
                            <strong>{directAccountTitle(resource)}</strong>
                            {healthBadge(resource.health)}
                            {recommended && (
                              <Badge tone="success">{t('directSession.recommended')}</Badge>
                            )}
                            {position > 0 && (
                              <Badge>{t('usage.entryOrder.position', { position })}</Badge>
                            )}
                            <Badge
                              tone={
                                quotaState === 'confirmed'
                                  ? 'success'
                                  : quotaState === 'stale'
                                    ? 'warning'
                                    : 'danger'
                              }
                            >
                              {quotaState === 'confirmed'
                                ? t('resources.confirmed')
                                : quotaState === 'exhausted'
                                  ? t('resources.exhausted')
                                  : quotaState === 'blocked'
                                    ? t('resources.rateLimited')
                                    : quotaState === 'unauthenticated'
                                      ? t('resources.reauthRequired')
                                      : quotaState === 'stale'
                                        ? t('resources.stale')
                                        : t('resources.unknown')}
                            </Badge>
                          </span>
                          <small>
                            {quota === null
                              ? t('directSession.quotaUnknown')
                              : t('directSession.remainingLabel', { value: quota })}
                          </small>
                        </span>
                      </ChoiceOption>
                    );
                  })}
                </section>
              ))}
            </ChoiceGroup>
          )}

          {request?.prompt && (
            <div className="nx-direct-prompt-preview">
              <strong>{t('directSession.prompt')}</strong>
              <pre>{request.prompt}</pre>
            </div>
          )}
          {error && (
            <InlineAlert tone="danger" title={t('directSession.startError')}>
              {error}
            </InlineAlert>
          )}
          {cancellationRequested && (
            <InlineAlert tone="warning">{t('directSession.cancellingHint')}</InlineAlert>
          )}
          <div className="nx-dialog-actions">
            <Button
              disabled={cancellationRequested}
              data-tour="direct-session-cancel"
              onClick={() => {
                if (starting) {
                  cancellationRequestedRef.current = true;
                  setCancellationRequested(true);
                  return;
                }
                onClose();
              }}
            >
              {cancellationRequested ? t('directSession.cancelling') : t('directSession.cancel')}
            </Button>
            {!loading && resources.length === 0 && !needsAgentRecovery && (
              <Button onClick={() => setAttempt((previous) => previous + 1)}>
                {t('projects.readinessVerifyAgain')}
              </Button>
            )}
            {(resources.length > 0 || starting) && (
              <Button
                tone="brand"
                disabled={
                  !selected ||
                  needsAgentRecovery ||
                  starting ||
                  loading ||
                  !name.trim() ||
                  !modelIdValid(modelOverride.trim())
                }
                onClick={() => void start()}
              >
                <Play size={14} />{' '}
                {starting ? t('directSession.starting') : t('directSession.start')}
              </Button>
            )}
          </div>
        </div>
      </div>
    </Dialog>
  );
};
