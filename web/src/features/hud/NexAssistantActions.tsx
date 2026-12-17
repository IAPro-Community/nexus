import React from 'react';
import { useTranslation } from 'react-i18next';
import { durableActivityTimestamp } from '../../app/activityModel';
import { nexus } from '../../nexus/api';
import type { MissionSchedule, WorkPlan } from '../../types';
import styles from './NexAssistantPanel.module.scss';

interface NexAssistantActionsProps {
  active: boolean;
  projectId?: string;
  allowProjectContext: boolean;
  onResult: (message: string) => void;
}

/** Explicit Nexus capabilities, never instructions silently executed by an LLM. */
export const NexAssistantActions: React.FC<NexAssistantActionsProps> = ({
  active,
  projectId,
  allowProjectContext,
  onResult,
}) => {
  const [busy, setBusy] = React.useState(false);
  const [plans, setPlans] = React.useState<WorkPlan[]>([]);
  const [schedules, setSchedules] = React.useState<MissionSchedule[]>([]);
  const [scheduleOpen, setScheduleOpen] = React.useState(false);
  const [planId, setPlanId] = React.useState('');
  const [when, setWhen] = React.useState('');
  const [confirmPlan, setConfirmPlan] = React.useState(false);
  const [confirmCancel, setConfirmCancel] = React.useState<string | null>(null);
  const busyRef = React.useRef(false);
  const { t } = useTranslation();

  React.useEffect(() => {
    setPlans([]);
    setSchedules([]);
    setScheduleOpen(false);
    setPlanId('');
    setWhen('');
    setConfirmPlan(false);
  }, [projectId]);

  if (!active) return null;

  const perform = async (run: () => Promise<void>) => {
    if (busyRef.current) return;
    busyRef.current = true;
    setBusy(true);
    try {
      await run();
    } catch {
      onResult(t('hud.actions.failed'));
    } finally {
      busyRef.current = false;
      setBusy(false);
    }
  };

  const resumeProject = () =>
    perform(async () => {
      if (!projectId) return;
      const [events, sessions] = await Promise.all([
        nexus.listProjectEvents(projectId, 20),
        nexus.listComposerSessions(projectId),
      ]);
      const recent = [...events]
        .map((event) => ({ ...event, at: durableActivityTimestamp(event) }))
        .sort((a, b) => b.at.localeCompare(a.at))[0];
      const composer = [...sessions].sort((a, b) => b.updated_at.localeCompare(a.updated_at))[0];
      const lines = [t('hud.actions.resumeIntro')];
      if (recent) {
        lines.push(
          t('hud.actions.lastActivity', {
            at: new Date(recent.at).toLocaleString(),
            summary: (recent.summary ?? '').slice(0, 250),
          }),
        );
      } else {
        lines.push(t('hud.actions.resumeNoEvents'));
      }
      if (composer) {
        lines.push(
          t('hud.actions.latestComposer', { title: composer.title, state: composer.state }),
        );
      } else {
        lines.push(t('hud.actions.resumeNoSessions'));
      }
      lines.push(t('hud.actions.resumeNext'));
      onResult(lines.join('\n'));
    });

  const diagnose = () =>
    perform(async () => {
      const report = await nexus.getSystemDoctor();
      const problems = (report.checks || []).filter(
        (check) => check.status === 'FAIL' || check.status === 'WARN',
      );
      if (!problems.length) {
        onResult(t('hud.actions.diagnoseClean'));
        return;
      }
      const details = problems
        .slice(0, 4)
        .map(
          (check) =>
            `[${check.status}] ${check.summary}${check.remediation ? ` — ${check.remediation}` : ''}`,
        );
      onResult(
        `${t('hud.actions.diagnoseResult', { count: problems.length })}\n${details.join('\n')}`,
      );
    });

  const scan = () =>
    perform(async () => {
      if (!projectId) return;
      const result = await nexus.requestProjectIntelligenceScan(projectId);
      onResult(t('hud.actions.scanRequested', { state: result.state, id: result.id }));
    });

  const suggestImprovements = () =>
    perform(async () => {
      if (!projectId || !allowProjectContext) return;
      const view = await nexus.getProjectIntelligence(projectId);
      if (!view.current_snapshot) {
        onResult(t('hud.actions.noSnapshot'));
        return;
      }
      const reply = await nexus.askNexAssistant({
        project_id: projectId,
        history: [],
        include_project_context: true,
        message: t('hud.actions.improvePrompt'),
      });
      onResult(reply.answer);
    });

  const refreshResources = () =>
    perform(async () => {
      const result = await nexus.refreshResources();
      onResult(t('hud.actions.refreshRequested', { count: result.accounts.length }));
    });

  const openSchedules = () =>
    perform(async () => {
      if (!projectId) return;
      const [allPlans, allSchedules] = await Promise.all([
        nexus.getPlans(projectId),
        nexus.getSchedules(projectId),
      ]);
      setPlans(allPlans.filter((plan) => plan.status === 'READY' && plan.current_revision > 0));
      setSchedules(allSchedules);
      setScheduleOpen(true);
      setConfirmPlan(false);
    });

  const schedule = () =>
    perform(async () => {
      if (!planId || !when || !projectId) return;
      const selectedPlan = plans.find((plan) => plan.id === planId);
      if (!selectedPlan || selectedPlan.current_revision < 1) {
        onResult(t('hud.actions.reviewGone'));
        return;
      }
      const whenDate = new Date(when);
      if (!Number.isFinite(whenDate.getTime()) || whenDate.getTime() <= Date.now()) {
        onResult(t('hud.actions.chooseFutureTime'));
        return;
      }
      const result = await nexus.schedulePlan(planId, 'AT', {
        scheduledFor: whenDate.toISOString(),
        planRevision: selectedPlan.current_revision,
      });
      setSchedules((current) => [...current, result]);
      setConfirmPlan(false);
      onResult(t('hud.actions.scheduleRegistered', { id: result.id, status: result.status }));
    });

  const cancelSchedule = (scheduleId: string) =>
    perform(async () => {
      await nexus.cancelSchedule(scheduleId);
      setSchedules((current) =>
        current.map((row) =>
          row.id === scheduleId ? { ...row, status: 'CANCELED' as const } : row,
        ),
      );
      setConfirmCancel(null);
      onResult(t('hud.actions.cancelRequested', { id: scheduleId }));
    });

  return (
    <div className={styles.actions} aria-label={t('hud.actions.label')}>
      <div className={styles.actionGrid}>
        <button
          type="button"
          className={styles.send}
          disabled={busy || !projectId}
          onClick={resumeProject}
        >
          {t('hud.actions.resume')}
        </button>
        <button type="button" className={styles.send} disabled={busy} onClick={diagnose}>
          {t('hud.actions.diagnose')}
        </button>
        <button type="button" className={styles.send} disabled={busy || !projectId} onClick={scan}>
          {t('hud.actions.scan')}
        </button>
        <button
          type="button"
          className={styles.send}
          disabled={busy || !projectId || !allowProjectContext}
          onClick={suggestImprovements}
          title={!allowProjectContext ? t('hud.actions.authorizeStatic') : undefined}
        >
          {t('hud.actions.suggest')}
        </button>
        <button type="button" className={styles.send} disabled={busy} onClick={refreshResources}>
          {t('hud.actions.refresh')}
        </button>
        <button
          type="button"
          className={styles.send}
          disabled={busy || !projectId}
          onClick={openSchedules}
        >
          {t('hud.actions.schedules')}
        </button>
      </div>
      {scheduleOpen && (
        <div className={styles.scheduleBox}>
          <strong>{t('hud.actions.existingSchedules')}</strong>
          {schedules.length === 0 && <span>{t('hud.actions.noSchedules')}</span>}
          {schedules.map((row) => (
            <div className={styles.scheduleItem} key={row.id}>
              <span>
                {row.mode} · {row.status}
              </span>
              {row.scheduled_for && <small>{new Date(row.scheduled_for).toLocaleString()}</small>}
              {row.status === 'PENDING' &&
                (confirmCancel === row.id ? (
                  <button
                    type="button"
                    className={styles.send}
                    disabled={busy}
                    onClick={() => cancelSchedule(row.id)}
                  >
                    {t('hud.actions.confirmCancel')}
                  </button>
                ) : (
                  <button
                    type="button"
                    className={styles.send}
                    disabled={busy}
                    onClick={() => setConfirmCancel(row.id)}
                  >
                    {t('hud.actions.cancel')}
                  </button>
                ))}
            </div>
          ))}
          <strong>{t('hud.actions.scheduleReady')}</strong>
          {plans.length === 0 ? (
            <span>{t('hud.actions.noReadyPlans')}</span>
          ) : (
            <>
              <label className={styles.setting}>
                {t('hud.actions.plan')}
                <select
                  className={styles.input}
                  value={planId}
                  onChange={(event) => {
                    setPlanId(event.target.value);
                    setConfirmPlan(false);
                  }}
                >
                  <option value="">{t('hud.actions.select')}</option>
                  {plans.map((plan) => (
                    <option value={plan.id} key={plan.id}>
                      {plan.title}
                    </option>
                  ))}
                </select>
              </label>
              <label className={styles.setting}>
                {t('hud.actions.when')}
                <input
                  className={styles.input}
                  type="datetime-local"
                  value={when}
                  onChange={(event) => {
                    setWhen(event.target.value);
                    setConfirmPlan(false);
                  }}
                />
              </label>
              {confirmPlan ? (
                <div className={styles.scheduleBox}>
                  <span>{t('hud.actions.confirmScheduleHint')}</span>
                  <button type="button" className={styles.send} disabled={busy} onClick={schedule}>
                    {t('hud.actions.confirmSchedule')}
                  </button>
                  <button
                    type="button"
                    className={styles.send}
                    onClick={() => setConfirmPlan(false)}
                  >
                    {t('hud.actions.back')}
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  className={styles.send}
                  disabled={busy || !planId || !when}
                  onClick={() => setConfirmPlan(true)}
                >
                  {t('hud.actions.reviewSchedule')}
                </button>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
};
