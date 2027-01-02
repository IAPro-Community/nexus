import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Square } from 'lucide-react';
import { toast } from 'sonner';
import { timelinePhase } from '../../app/activityModel';
import { translateStatus } from '../../i18n';
import { Button } from '../../design-system';
import { nexus, type AgentObservation } from '../../nexus/api';
import type {
  Agent,
  DirectorActionKind,
  DirectorAgentProjection,
  DirectorAvailability,
} from '../../types';
import styles from './DirectorAgentPanel.module.scss';
import { RuntimeHealthSection } from './RuntimeHealthSection';
import { useDirectorPolling } from './useDirectorPolling';

const kinds: readonly DirectorActionKind[] = [
  'INSPECT',
  'DIRECTIVE',
  'STEER',
  'QUEUE_NEXT',
  'WAIT',
  'CANCEL',
];

const availabilityOptions: readonly DirectorAvailability[] = [
  'SUPPORTED',
  'PREPARE_ONLY',
  'OBSERVE_ONLY',
  'TERMINAL_ONLY',
  'UNSUPPORTED',
];

export function DirectorAgentPanel({
  agent,
  onPrepare,
  onTerminal,
  onDetach,
}: {
  agent: Agent;
  /** Absent where there is nowhere to write a task. */
  onPrepare?: () => void;
  onTerminal: () => void;
  /** Absent when this already is a window of its own. */
  onDetach?: () => void;
}) {
  const { t, i18n } = useTranslation();
  const [view, setView] = useState<DirectorAgentProjection | null>(null);
  const [observation, setObservation] = useState<AgentObservation | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [refreshing, setRefreshing] = useState(false);
  const [lastObservedAt, setLastObservedAt] = useState<string | null>(null);
  const [cancelling, setCancelling] = useState(false);
  const { revision, refresh } = useDirectorPolling(loading || refreshing);

  const handleCancel = async () => {
    if (cancelling) return;
    setCancelling(true);
    try {
      await nexus.cancelDirectorAgent(agent.project_id, agent.id);
      toast.success(t('director.cancelDone'));
      await refresh();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setCancelling(false);
    }
  };

  useEffect(() => {
    let active = true;
    setRefreshing(true);
    setError('');

    Promise.all([
      nexus.getDirectorAgent(agent.project_id, agent.id),
      nexus.getAgentObservation(agent.project_id, agent.id).catch(() => null),
    ])
      .then(([result, observed]) => {
        if (active) {
          setView(result);
          setObservation(observed);
          setLastObservedAt(new Date().toISOString());
        }
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : t('director.error'));
      })
      .finally(() => {
        if (active) {
          setLoading(false);
          setRefreshing(false);
        }
      });

    return () => {
      active = false;
    };
  }, [agent.id, agent.project_id, revision, t]);

  const quotaValue = (value?: string) =>
    !value || value === 'UNKNOWN' ? t('director.quotaUnknown') : value;
  const directiveAvailable = view?.actions.some(
    (action) => action.kind === 'DIRECTIVE' && action.availability === 'PREPARE_ONLY',
  );
  const canPrepare = !error && directiveAvailable;
  const canAttach = !error && view?.process_state === 'LIVE' && Boolean(view.runtime_id);
  const metadata = view
    ? [
        { label: t('director.agent'), value: agent.name },
        { label: t('director.persisted'), value: translateStatus(view.agent_status) },
        {
          label: t('director.process'),
          value: t('director.processStates.' + view.process_state),
        },
        {
          label: t('director.evidence'),
          value: t('director.processEvidence.' + view.process_evidence),
        },
        {
          label: t('director.provider'),
          value: view.provider
            ? `${view.provider} / ${view.profile || t('director.notAvailable')}`
            : t('director.notAvailable'),
        },
        {
          label: t('director.generation'),
          value: view.generation_id || t('director.notAvailable'),
        },
        { label: t('director.runtime'), value: view.runtime_id || t('director.notAvailable') },
        ...(view.workspace ? [{ label: t('director.workspace'), value: view.workspace }] : []),
        ...(view.worktree ? [{ label: t('director.worktree'), value: view.worktree }] : []),
      ]
    : [];

  return (
    <section className={styles.panel} aria-label={t('director.title')}>
      <p className={styles.subtitle}>{t('director.subtitle')}</p>
      <div className={styles.controls}>
        <Button size="sm" tone="ghost" disabled={loading || refreshing} onClick={refresh}>
          {t('director.refresh')}
        </Button>
        {onPrepare && (
          <Button size="sm" tone="brand" disabled={loading || !canPrepare} onClick={onPrepare}>
            {t('director.prepare')}
          </Button>
        )}
        <Button size="sm" tone="ghost" disabled={loading || !canAttach} onClick={onTerminal}>
          {t('director.terminal')}
        </Button>
        {onDetach && (
          <Button size="sm" tone="ghost" onClick={onDetach}>
            {t('director.detach')}
          </Button>
        )}
      </div>
      {loading && <p role="status">{t('director.loading')}</p>}
      {refreshing && !loading && (
        <p role="status" className={styles.notice}>
          {t('director.refreshing')}
        </p>
      )}
      {lastObservedAt && !loading && (
        <p className={styles.notice}>
          {t('director.lastChecked', {
            time: new Date(lastObservedAt).toLocaleTimeString(i18n.language),
          })}
        </p>
      )}
      {error && !loading && (
        <p role="alert" className={styles.error}>
          {error}
        </p>
      )}
      {view && !loading && (
        <>
          <dl className={styles.metadata}>
            {metadata.map(({ label, value }) => (
              <div key={label}>
                <dt>{label}</dt>
                <dd>{value}</dd>
              </div>
            ))}
          </dl>
          <h3 className={styles.heading}>{t('director.quotaTitle')}</h3>
          <dl className={styles.metadata}>
            <div>
              <dt>{t('director.quotaStatus')}</dt>
              <dd>{quotaValue(view.quota?.status)}</dd>
            </div>
            <div>
              <dt>{t('director.quotaSource')}</dt>
              <dd>{quotaValue(view.quota?.source)}</dd>
            </div>
            {view.quota?.remaining_percent !== undefined && (
              <div>
                <dt>{t('director.quotaRemaining')}</dt>
                <dd>
                  {`${view.quota.remaining_percent.toFixed(1)}%${
                    view.quota.window ? ` · ${view.quota.window}` : ''
                  }`}
                </dd>
              </div>
            )}
          </dl>
          <h3 className={styles.heading}>{t('director.lineageTitle')}</h3>
          {view.lineage?.length ? (
            <ol className={styles.events}>
              {view.lineage.map((entry) => (
                <li key={entry.id} className={styles.event}>
                  <strong>{entry.relation}</strong>
                  <code>{`${entry.source_runtime} → ${entry.target_runtime}`}</code>
                  {entry.checkpoint_id && (
                    <code className={styles.eventCorrelation}>{entry.checkpoint_id}</code>
                  )}
                </li>
              ))}
            </ol>
          ) : (
            <p className={styles.notice}>{t('director.lineageEmpty')}</p>
          )}
          {view.runtime_id && (
            <RuntimeHealthSection runtimeId={view.runtime_id} revision={revision} />
          )}
          {observation && (
            <>
              <h3 className={styles.heading}>{t('director.observedTitle')}</h3>
              <dl className={styles.metadata}>
                <div>
                  <dt>{t('director.observedState')}</dt>
                  <dd>{observation.agent_state}</dd>
                </div>
                <div>
                  <dt>{t('director.observedSource')}</dt>
                  <dd>{observation.signal_source}</dd>
                </div>
                <div>
                  <dt>{t('director.observedReason')}</dt>
                  <dd>
                    <code>{observation.reason_code}</code>
                  </dd>
                </div>
              </dl>
              <p className={styles.notice}>{t('director.observedDisclaimer')}</p>
            </>
          )}
          <h3 className={styles.heading}>{t('director.controls')}</h3>
          <p className={styles.notice}>{t('director.preparationNotice')}</p>
          {/* CANCEL is the one verified mutation: same stop path as Agents. */}
          {view.process_state === 'LIVE' && (
            <div className={styles.cancelRow}>
              <Button
                tone="danger"
                onClick={handleCancel}
                disabled={cancelling}
                aria-label={t('director.actions.CANCEL')}
              >
                {cancelling ? <span className="nx-spin-slow">◌</span> : <Square size={14} />}
                {t('director.cancelCta')}
              </Button>
            </div>
          )}
          <ul className={styles.actions}>
            {kinds.map((kind) => {
              const action = view.actions.find((item) => item.kind === kind);
              const availability = action?.availability;
              const state =
                availability && availabilityOptions.includes(availability)
                  ? availability
                  : 'UNSUPPORTED';
              return (
                <li key={kind} className={styles.action}>
                  <strong>{t('director.actions.' + kind)}</strong>
                  <span>{t('director.states.' + state)}</span>
                </li>
              );
            })}
          </ul>
          <p className={styles.notice}>{t('director.notCertified')}</p>
          <h3 className={styles.heading} data-tour="agent-timeline">
            {t('director.recentActivity')}
          </h3>
          {view.recent_events?.length ? (
            <ol className={styles.events}>
              {view.recent_events.map((event) => {
                const phase = timelinePhase(event.kind);
                return (
                  <li key={event.id} className={styles.event}>
                    <strong>{event.kind}</strong>
                    {phase && <span>{t(`director.timelinePhases.${phase}`)}</span>}
                    <time dateTime={event.ts}>
                      {new Date(event.ts).toLocaleString(i18n.language)}
                    </time>
                    {event.source && (
                      <span>
                        {t('director.timelineSource')}: {event.source}
                      </span>
                    )}
                    {event.runtime_generation_id && (
                      <span>
                        {t('director.timelineGeneration')}: {event.runtime_generation_id}
                      </span>
                    )}
                    {event.correlation_id && (
                      <span>
                        {t('director.timelineCorrelation')}: {event.correlation_id}
                      </span>
                    )}
                  </li>
                );
              })}
            </ol>
          ) : (
            <p className={styles.notice}>{t('director.noRecentActivity')}</p>
          )}
        </>
      )}
    </section>
  );
}
