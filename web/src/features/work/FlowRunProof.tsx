import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge } from '../../design-system';
import { asArray, asStringArray } from '../../lib/safeArray';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import type {
  CoordinationRequest,
  MissionEvidenceBundle,
  MissionRun,
  PackageRun,
  WorkReceipt,
} from '../../types';
import styles from './FlowEditor.module.scss';
import { readExecutionSummary } from './flowRunPresentation';

/** What proves the delivery, then the technical record for whoever needs it. */
export const FlowRunProof: React.FC<{
  run: MissionRun;
  step?: PackageRun;
  /** Null when the server could not put the proof together. */
  bundle: MissionEvidenceBundle | null;
  total: number;
  team?: string;
}> = ({ run, step, bundle, total, team }) => {
  const { t } = useTranslation();
  const requests = asArray<CoordinationRequest>(run.coordination_requests);
  const missing = asStringArray(bundle?.missing_evidence);
  const missingLabel = (item: string) => {
    const [code, id] = item.split(':');
    const label = t(`flowRun.missingItem.${code}`, { defaultValue: code });
    const title = asArray<PackageRun>(run.package_runs).find((s) => s.package_id === id)?.title;
    return id ? `${label}: ${title || id}` : label;
  };
  const summary = readExecutionSummary(step);
  const chain = bundle?.validation?.chain_verified;
  return (
    <SettingsCard
      title={t('flowRun.proof')}
      badge={
        bundle ? (
          <Badge tone={bundle.evidence_complete ? 'success' : 'default'}>
            {t(bundle.evidence_complete ? 'flowRun.proofComplete' : 'flowRun.proofIncomplete')}
          </Badge>
        ) : undefined
      }
    >
      {bundle ? (
        <>
          <SettingsRow label={t('flowRun.proofSteps')}>
            <b>
              {t('flowRun.proofCount', {
                done: asArray<WorkReceipt>(bundle.receipts).filter(
                  (receipt) => receipt.status === 'VERIFIED',
                ).length,
                count: total,
              })}
            </b>
          </SettingsRow>
          <SettingsRow label={t('flowRun.chain')}>
            <b>{t(chain ? 'flowRun.chainYes' : 'flowRun.chainNo')}</b>
          </SettingsRow>
          {missing.length ? (
            <div className={styles.fact}>
              <h3>{t('flowRun.missing')}</h3>
              <ul>
                {missing.map((item) => (
                  <li key={item}>{missingLabel(item)}</li>
                ))}
              </ul>
            </div>
          ) : null}
        </>
      ) : (
        <p>{t('flowRun.proofUnread')}</p>
      )}
      {requests.length ? (
        <div className={styles.fact}>
          <h3>{t('flowRun.requests')}</h3>
          <ul>
            {requests.map((request) => (
              <li key={request.id} data-coordination-status={request.status}>
                {request.subject}: {t(`flowRun.requestState.${request.status}`, request.status)}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      <details className={styles.more}>
        <summary>{t('flowRun.technical')}</summary>
        <dl>
          <dt>{t('flowRun.runId')}</dt>
          <dd>{run.id}</dd>
          <dt>{t('flowRun.planVersion')}</dt>
          <dd>{run.plan_revision}</dd>
          {run.execution_snapshot_id ? (
            <>
              <dt>{t('flowRun.snapshot')}</dt>
              <dd>{run.execution_snapshot_id}</dd>
            </>
          ) : null}
          {team ? (
            <>
              <dt>{t('flowRun.team')}</dt>
              <dd>{team}</dd>
            </>
          ) : null}
          <dt>{t('flowRun.rounds')}</dt>
          <dd>
            {run.total_iterations}
            {run.contract?.max_total_iterations ? ` / ${run.contract.max_total_iterations}` : ''}
          </dd>
          {summary?.isolation ? (
            <>
              <dt>{t('flowRun.folder')}</dt>
              <dd>{summary.isolation}</dd>
            </>
          ) : null}
          {summary?.skillsText ? (
            <>
              <dt>{t('flowRun.skills')}</dt>
              <dd>{summary.skillsText}</dd>
            </>
          ) : null}
        </dl>
      </details>
    </SettingsCard>
  );
};
