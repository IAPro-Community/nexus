import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import type { FirstRunReadiness } from '../../shared/firstRunReadiness';
import { OnboardingAiRow } from './OnboardingAiRow';
import type { AiChoice } from './onboardingGuideModel';
import styles from './OnboardingGuide.module.scss';

export const OnboardingAiStep: React.FC<{
  choices: AiChoice[];
  readiness: FirstRunReadiness;
  busy: boolean;
  onRetry: () => void;
  onInstall?: (providerId: string) => void;
  onSignIn?: (providerId: string) => void;
  onOpenAccounts?: () => void;
}> = ({ choices, readiness, busy, onRetry, onInstall, onSignIn, onOpenAccounts }) => {
  const { t } = useTranslation();
  if (readiness.status === 'checking') {
    return <p className={styles.muted}>{t('onboarding.ai.checking')}</p>;
  }
  return (
    <>
      {readiness.status === 'unavailable' && (
        <p className={styles.muted}>{t(readiness.titleKey)}</p>
      )}
      <ul className={styles.providerList}>
        {choices.map((choice) => (
          <OnboardingAiRow
            key={choice.id}
            choice={choice}
            busy={busy}
            onInstall={onInstall}
            onSignIn={onSignIn}
          />
        ))}
      </ul>
      <div className={styles.actions}>
        <Button size="sm" tone="ghost" onClick={onRetry}>
          {t('onboarding.recheck')}
        </Button>
        {onOpenAccounts && (
          <Button size="sm" tone="ghost" onClick={onOpenAccounts}>
            {t('onboarding.ai.moreAccounts')}
          </Button>
        )}
      </div>
    </>
  );
};
