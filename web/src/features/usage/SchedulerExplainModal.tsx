import React from 'react';
import { useTranslation } from 'react-i18next';
import { Activity, Gauge, History, Scale, Shuffle } from 'lucide-react';
import { Badge, Button, Dialog } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { RecommendationResult, ResourceCandidate } from '../../types';
import { accountLabel } from './accountRowModel';
import styles from './SchedulerExplainModal.module.scss';

const FACTORS = [
  ['factorFallbackPriority', Scale],
  ['factorQuotaRemaining', Gauge],
  ['factorHealth', Activity],
  ['factorSwitchCost', Shuffle],
  ['factorContinuity', History],
] as const;

export interface SchedulerExplainModalProps {
  isOpen: boolean;
  onClose: () => void;
  result: RecommendationResult | null;
  policy: string;
}

export const SchedulerExplainModal: React.FC<SchedulerExplainModalProps> = ({
  isOpen,
  onClose,
  result,
  policy,
}) => {
  const { t } = useTranslation();

  if (!isOpen) return null;
  const recommended = result?.recommended;
  const reasons = [
    ...asArray<string>(recommended?.pros).slice(0, 3),
    ...asArray<string>(recommended?.cons).slice(0, 2),
  ];
  const candidates = asArray<ResourceCandidate>(result?.candidates)
    .filter((item) => item.account.id !== recommended?.account.id)
    .slice(0, 5);

  return (
    <Dialog open={isOpen} onClose={onClose} title={t('usage.schedulerExplainTitle')}>
      <div className={styles.root}>
        <p className={styles.intro}>{t('usage.schedulerExplainSubtitle')}</p>

        {result?.explanation ? (
          <div className={styles.policyCard}>
            <div className={styles.policyHeader}>
              <strong>{t('usage.recommendTitle')}</strong>
            </div>
            <p>{result.explanation}</p>
            {reasons.length > 0 ? (
              <ul>
                {reasons.map((reason) => (
                  <li key={reason}>{reason}</li>
                ))}
              </ul>
            ) : null}
          </div>
        ) : null}

        {candidates.length > 0 ? (
          <div className={styles.policyCard}>
            <strong>{t('usage.otherCandidates')}</strong>
            <ul className={styles.candidates}>
              {candidates.map((item) => (
                <li key={item.account.id}>
                  <span>{item.account.display_name || accountLabel(item.account)}</span>
                  <Badge tone={item.eligible ? 'success' : 'default'}>
                    {item.eligible
                      ? t('usage.eligible')
                      : item.rejection_reason || t('usage.ineligible')}
                  </Badge>
                </li>
              ))}
            </ul>
          </div>
        ) : null}

        <div className={styles.factorsList}>
          {FACTORS.map(([key, Icon]) => (
            <div key={key} className={styles.factorItem}>
              <Icon size={18} className={styles.factorIcon} aria-hidden="true" />
              <div className={styles.factorCopy}>
                <strong>{t(`usage.${key}`)}</strong>
                <span>{t(`usage.${key}Hint`)}</span>
              </div>
            </div>
          ))}
        </div>

        <div className={styles.policyCard}>
          <div className={styles.policyHeader}>
            <strong>{t('usage.activePolicy')}</strong>
            <Badge tone="brand">{policy || 'BALANCED'}</Badge>
          </div>
          <p>{t('surfaces.allocationBody')}</p>
        </div>

        <div className={styles.footerActions}>
          <Button tone="brand" onClick={onClose}>
            {t('common.close')}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
