import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge } from '../../design-system';
import { formatOpenedAgo } from '../../shared/relativeTime';
import table from '../../shared/listTable.module.scss';
import type { MissionRun, PackageRun, WorkPlan } from '../../types';
import { asArray } from '../../lib/safeArray';
import { flowRunStateFromMission } from './flowRunModel';
import { toneFor } from './flowRunPresentation';

/** Runs of this project, newest first. */
export const FlowRunList: React.FC<{
  runs: MissionRun[];
  plans: WorkPlan[];
  onOpen: (run: MissionRun) => void;
  /** Extra control for each run, such as choosing it for a comparison. */
  renderAction?: (run: MissionRun) => React.ReactNode;
}> = ({ runs, plans, onOpen, renderAction }) => {
  const { t, i18n } = useTranslation();
  const byId = new Map(plans.map((plan) => [plan.id, plan]));
  // Column titles over no row say nothing; the screen says why it is empty.
  if (runs.length === 0) return null;
  return (
    <div className={table.frame}>
      <table className={table.table}>
        <thead>
          <tr>
            <th scope="col">{t('flow.list.run')}</th>
            <th scope="col" className={table.wide}>
              {t('flow.list.started')}
            </th>
            <th scope="col" className={table.status}>
              {t('flow.list.state')}
            </th>
          </tr>
        </thead>
        <tbody>
          {runs.map((run) => {
            const state = flowRunStateFromMission(run.state || '');
            const plan = byId.get(run.plan_id);
            const badge = <Badge tone={toneFor(state)}>{t(`flow.state.${state}`)}</Badge>;
            const started = formatOpenedAgo(run.started_at, i18n.language, t('flow.list.noTime'));
            const steps = asArray<PackageRun>(run.package_runs);
            return (
              <tr key={run.id} data-flow-run={run.id}>
                <th scope="row" className={table.identity}>
                  <button type="button" className={table.name} onClick={() => onOpen(run)}>
                    {plan?.title ||
                      plan?.description ||
                      t('flow.list.runOf', { id: run.id.slice(-8) })}
                  </button>
                  <span className={table.phoneStatus}>{badge}</span>
                  {steps.length ? (
                    <small className={table.note}>
                      {t('flowRun.stepsDone', {
                        done: steps.filter((step) => step.state === 'VERIFIED').length,
                        count: steps.length,
                      })}
                    </small>
                  ) : null}
                  <small className={`${table.note} ${table.compact}`}>
                    {t('flow.list.startedAgo', { time: started })}
                  </small>
                  {renderAction?.(run)}
                </th>
                <td className={`${table.wide} ${table.muted}`}>{started}</td>
                <td className={table.status}>{badge}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};
