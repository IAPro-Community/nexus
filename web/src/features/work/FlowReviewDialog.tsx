import React from 'react';
import { Play } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Dialog, InlineAlert, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { StepExecutionPreview } from '../../types';
import {
  planBlockers,
  previewAccount,
  previewAgent,
  previewBlockers,
  previewWarnings,
} from './executionPreviewDetails';
import styles from './FlowEditor.module.scss';
import type { NumberedStep } from './flowStepView';
import type { useFlowReview } from './useFlowReview';

/** The last look before agents start: who runs each step, with which account. */
export const FlowReviewDialog: React.FC<{
  review: ReturnType<typeof useFlowReview>;
  steps: NumberedStep[];
}> = ({ review, steps }) => {
  const { t } = useTranslation();
  const { preview, busy } = review;
  const byId = new Map(
    asArray<StepExecutionPreview>(preview?.steps).map((item) => [item.package_id, item]),
  );
  const blockers = preview ? planBlockers(preview, t) : [];
  const needsCost = Boolean(preview?.cost_confirmation_required);

  return (
    <Dialog open={review.open} onClose={review.close} title={t('flow.review.title')} wide>
      <div className={styles.review} data-flow-review={preview?.revision}>
        <p>{t('flow.review.intro')}</p>
        {review.changed ? (
          <InlineAlert tone="warning">{t('flow.review.changed')}</InlineAlert>
        ) : null}
        {review.error ? <InlineAlert tone="danger">{review.error}</InlineAlert> : null}
        {!preview && !review.failed ? <Spinner label={t('flow.review.reading')} /> : null}
        {preview && !preview.ready ? (
          <InlineAlert tone="warning" title={t('flow.review.blocked')}>
            {blockers.join(' ') || t('flow.review.blockedHint')}
          </InlineAlert>
        ) : null}
        {preview ? (
          <ol>
            {steps.map(({ step, number }) => {
              const item = byId.get(step.id);
              const reasons = previewBlockers(item, t);
              return (
                <li key={step.id}>
                  <div>
                    <strong>
                      {number}. {step.title}
                    </strong>
                    <span>
                      {[previewAgent(item, t), previewAccount(item), item?.model?.model]
                        .filter(Boolean)
                        .join(', ') || t('flow.review.nobody')}
                    </span>
                    {reasons.map((reason) => (
                      <span key={reason}>{reason}</span>
                    ))}
                  </div>
                  <Badge tone={item?.ready ? 'success' : 'warning'}>
                    {t(item?.ready ? 'flow.review.ready' : 'flow.review.notReady')}
                  </Badge>
                </li>
              );
            })}
          </ol>
        ) : null}
        {previewWarnings(preview, t).map((warning) => (
          <InlineAlert key={warning} tone="warning">
            {warning}
          </InlineAlert>
        ))}
        <p>{t('flow.review.cost')}</p>
        {needsCost ? (
          <label>
            <input
              type="checkbox"
              checked={review.costAccepted}
              onChange={(event) => review.setCostAccepted(event.target.checked)}
            />
            {t('flow.review.acceptCost')}
          </label>
        ) : null}
        <div className={styles.buttons}>
          <Button onClick={review.close}>{t('flow.review.back')}</Button>
          <Button
            tone="brand"
            disabled={busy || !preview?.ready || (needsCost && !review.costAccepted)}
            onClick={() => void review.confirm()}
          >
            <Play size={14} aria-hidden="true" />{' '}
            {t(busy ? 'flow.review.starting' : 'flow.review.run')}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
