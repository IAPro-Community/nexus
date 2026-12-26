import React from 'react';
import { useTranslation } from 'react-i18next';
import { Card } from '../../design-system';
import { asStringArray } from '../../lib/safeArray';
import type { WorkPlan } from '../../types';

export interface ComposerHandoffContract {
  version: number;
  session_id: string;
  artifact_id: string;
  artifact_version: number;
  artifact_hash: string;
  goal: string;
  approved_answers?: Record<string, string>;
  assumptions?: Array<{ value?: string; status?: string }>;
  recommendations?: Array<{ value?: string; status?: string }>;
  unresolved?: Array<{ question?: string; severity?: string; status?: string }>;
  acceptance?: string[];
  risks?: string[];
  route?: { result?: string; reasons?: string[]; signals?: string[] };
}

/** Treat stored JSON as untrusted input. Never convert malformed payloads into
 * an implied approval, and never fetch or execute anything from the panel. */
export function readComposerHandoff(plan: WorkPlan | null): ComposerHandoffContract | null {
  const raw = plan?.structured_facts?.['composer.handoff.v1'];
  if (!raw) return null;
  try {
    const value: unknown = JSON.parse(raw);
    if (!value || typeof value !== 'object') return null;
    const contract = value as Partial<ComposerHandoffContract>;
    if (
      contract.version !== 1 ||
      typeof contract.artifact_id !== 'string' ||
      typeof contract.goal !== 'string'
    )
      return null;
    return contract as ComposerHandoffContract;
  } catch {
    return null;
  }
}

export function countComposerBlockingDecisions(handoff: ComposerHandoffContract): number {
  return (Array.isArray(handoff.unresolved) ? handoff.unresolved : []).filter(
    (item) => item?.status === 'OPEN' && item?.severity === 'BLOCKING',
  ).length;
}

/** Shared between Flow Draft and Mission Run: always a projection of WorkPlan
 * facts, never a second mutable copy of the original Composer session. */
export const ComposerHandoffSummary: React.FC<{
  plan: WorkPlan | null;
  execution?: boolean;
}> = ({ plan, execution = false }) => {
  const { t } = useTranslation();
  const handoff = readComposerHandoff(plan);
  if (!handoff) return null;
  const pending = countComposerBlockingDecisions(handoff);
  const approved = Object.entries(handoff.approved_answers || {});
  const assumptions = (Array.isArray(handoff.assumptions) ? handoff.assumptions : []).filter(
    (item) => Boolean(item?.value),
  );
  const recommendations = (
    Array.isArray(handoff.recommendations) ? handoff.recommendations : []
  ).filter((item) => Boolean(item?.value) && item?.status !== 'DISMISSED');
  const routeExplanation = (
    Array.isArray(handoff.route?.reasons) ? handoff.route.reasons : []
  ).join('. ');

  return (
    <Card>
      <section aria-label={t('work.handoff.label')}>
        <strong>{t('work.handoff.title', { version: handoff.artifact_version })}</strong>
        <p>{handoff.goal}</p>
        {routeExplanation && <p>{t('work.handoff.route', { reasons: routeExplanation })}</p>}
        {pending > 0 && <p role="alert">{t('work.handoff.pending', { count: pending })}</p>}
        <details>
          <summary>{t('work.handoff.details')}</summary>
          {approved.length > 0 && (
            <div>
              <strong>{t('work.handoff.answered')}</strong>
              <ul>
                {approved.map(([key, value]) => (
                  <li key={key}>
                    {key}: {value}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {assumptions.length > 0 && (
            <div>
              <strong>{t('work.handoff.assumptions')}</strong>
              <ul>
                {assumptions.map((item, index) => (
                  <li key={index}>{item.value}</li>
                ))}
              </ul>
            </div>
          )}
          {recommendations.length > 0 && (
            <div>
              <strong>{t('work.handoff.recommendations')}</strong>
              <ul>
                {recommendations.map((item, index) => (
                  <li key={index}>{item.value}</li>
                ))}
              </ul>
            </div>
          )}
          {asStringArray(handoff.acceptance).length > 0 && (
            <div>
              <strong>{t('work.composer.plan.criteria')}</strong>
              <ul>
                {asStringArray(handoff.acceptance).map((item, index) => (
                  <li key={index}>{item}</li>
                ))}
              </ul>
            </div>
          )}
          <p>{t(execution ? 'work.handoff.frozen' : 'work.handoff.independent')}</p>
        </details>
      </section>
    </Card>
  );
};
