import React, { useState } from 'react';
import { Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, ConfirmDialog, IconButton } from '../../design-system';
import { formatOpenedAgo } from '../../shared/relativeTime';
import table from '../../shared/listTable.module.scss';
import type { WorkPlan } from '../../types';
import { asArray } from '../../lib/safeArray';

const stepsOf = (plan: WorkPlan) =>
  asArray<WorkPlan['phases'][number]>(plan.phases).reduce(
    (total, phase) => total + asArray(phase?.packages).length,
    0,
  );

/** Plans that have not run yet. */
export const FlowPlanList: React.FC<{
  plans: WorkPlan[];
  busy: boolean;
  onOpen: (plan: WorkPlan) => void;
  onDelete: (plan: WorkPlan) => void;
}> = ({ plans, busy, onOpen, onDelete }) => {
  const { t, i18n } = useTranslation();
  const [deleting, setDeleting] = useState<WorkPlan | null>(null);
  const titleOf = (plan: WorkPlan) => plan.title || plan.description || t('flow.untitled');

  return (
    <div className={table.frame} data-tour="flow-drafts">
      <table className={table.table}>
        <thead>
          <tr>
            <th scope="col">{t('flow.list.plan')}</th>
            <th scope="col" className={table.wide}>
              {t('flow.list.changed')}
            </th>
            <th scope="col" className={table.status}>
              {t('flow.list.state')}
            </th>
            <th scope="col">
              <span className="nx-sr-only">{t('flow.list.actions')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {plans.map((plan) => {
            const badge =
              plan.status === 'DRAFT' ? (
                <Badge>{t('flow.list.draft')}</Badge>
              ) : (
                <Badge tone="brand">{t('flow.list.approved')}</Badge>
              );
            const changed = formatOpenedAgo(plan.updated_at, i18n.language, '');
            return (
              <tr key={plan.id} data-flow-plan={plan.id}>
                <th scope="row" className={table.identity}>
                  <button type="button" className={table.name} onClick={() => onOpen(plan)}>
                    {titleOf(plan)}
                  </button>
                  <span className={table.phoneStatus}>{badge}</span>
                  <small className={table.note}>
                    {t('flow.stepCount', { count: stepsOf(plan) })}{' '}
                    {plan.execution_owner === 'MAESTRO' ? t('flow.list.byMaestro') : ''}
                  </small>
                  {changed ? (
                    <small className={`${table.note} ${table.compact}`}>
                      {t('flow.list.changedAgo', { time: changed })}
                    </small>
                  ) : null}
                </th>
                <td className={`${table.wide} ${table.muted}`}>{changed || '—'}</td>
                <td className={table.status}>{badge}</td>
                <td>
                  <div className={table.actions}>
                    <IconButton
                      label={t('flow.list.deleteNamed', { title: titleOf(plan) })}
                      disabled={busy}
                      onClick={() => setDeleting(plan)}
                    >
                      <Trash2 size={14} aria-hidden="true" />
                    </IconButton>
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      <ConfirmDialog
        open={deleting !== null}
        title={t('flow.delete')}
        description={t('flow.deleteConfirm', { title: deleting ? titleOf(deleting) : '' })}
        confirmLabel={t('flow.delete')}
        onCancel={() => setDeleting(null)}
        onConfirm={() => {
          if (deleting) onDelete(deleting);
          setDeleting(null);
        }}
      />
    </div>
  );
};
