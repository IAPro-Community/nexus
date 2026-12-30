import React from 'react';
import { useTranslation } from 'react-i18next';
import { TerminalSquare } from 'lucide-react';
import { Button } from '../../design-system';
import type { AiChoice } from './onboardingGuideModel';
import styles from './OnboardingGuide.module.scss';

export const OnboardingOpenStep: React.FC<{
  ready: AiChoice[];
  busy: boolean;
  onOpenAI?: (providerId: string) => void;
}> = ({ ready, busy, onOpenAI }) => {
  const { t } = useTranslation();
  if (ready.length === 0) {
    return <p className={styles.muted}>{t('onboarding.open.none')}</p>;
  }
  return (
    <div className={styles.actions}>
      {ready.map((choice, index) => (
        <Button
          key={choice.id}
          tone={index === 0 ? 'brand' : 'default'}
          disabled={busy || !onOpenAI}
          onClick={() => onOpenAI?.(choice.id)}
        >
          <TerminalSquare size={15} />
          {t('onboarding.open.openWith', { name: choice.name })}
        </Button>
      ))}
    </div>
  );
};
