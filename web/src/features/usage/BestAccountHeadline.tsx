import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { accountCapacity } from './accountCapacityModel';
import type { AccountRow } from './accountRowModel';
import styles from './AccountsArea.module.scss';

/** The scheduler's pick in one sentence. The reasons open on request. */
export const BestAccountHeadline: React.FC<{
  best?: AccountRow;
  loading: boolean;
  error: string;
  now: number;
  onExplain: () => void;
}> = ({ best, loading, error, now, onExplain }) => {
  const { t } = useTranslation();
  const capacity = best ? accountCapacity(best.account, now) : null;
  const title = best
    ? t('usage.best.title', { name: best.name })
    : loading
      ? t('usage.recommendLoading')
      : error
        ? t('usage.best.failed')
        : t('usage.best.none');
  const hint = best
    ? capacity?.remaining !== null && capacity?.remaining !== undefined
      ? t('usage.best.reading', {
          percent: Math.round(capacity.remaining),
          window: t(capacity.windowKey ?? 'usage.window.unknown'),
        })
      : t('usage.best.unread')
    : loading
      ? ''
      : error || t('usage.recommendEmptyHint');

  return (
    <div className={styles.headline} aria-live="polite">
      <h2>{title}</h2>
      <p>
        {hint}{' '}
        {loading ? null : (
          <Button tone="ghost" size="sm" onClick={onExplain}>
            {t('usage.explainSchedulerCta')}
          </Button>
        )}
      </p>
    </div>
  );
};
