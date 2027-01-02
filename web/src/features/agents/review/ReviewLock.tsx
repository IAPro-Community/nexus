import React from 'react';
import { Lock, LockOpen } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../../design-system';

/**
 * Reading is the default. Staging and committing appear only after this
 * explicit release, which lasts until the review is closed.
 */
export const ReviewLock: React.FC<{
  canChange: boolean;
  unlocked: boolean;
  onChange: (unlocked: boolean) => void;
}> = ({ canChange, unlocked, onChange }) => {
  const { t } = useTranslation();
  return (
    <>
      <Badge tone={unlocked ? 'warning' : 'default'}>
        {t(unlocked ? 'review.unlocked' : 'review.readOnly')}
      </Badge>
      {canChange ? (
        <Button size="sm" data-tour="review-lock" onClick={() => onChange(!unlocked)}>
          {unlocked ? (
            <Lock size={14} aria-hidden="true" />
          ) : (
            <LockOpen size={14} aria-hidden="true" />
          )}
          {t(unlocked ? 'review.lock' : 'review.unlock')}
        </Button>
      ) : null}
    </>
  );
};
