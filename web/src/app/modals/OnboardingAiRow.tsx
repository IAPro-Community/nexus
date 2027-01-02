import React, { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import type { AiChoice } from './onboardingGuideModel';
import styles from './OnboardingGuide.module.scss';

/** One AI and the single thing left to do before it can be used. */
export const OnboardingAiRow: React.FC<{
  choice: AiChoice;
  busy: boolean;
  onInstall?: (providerId: string) => void;
  onSignIn?: (providerId: string) => void;
}> = ({ choice, busy, onInstall, onSignIn }) => {
  const { t } = useTranslation();
  const nameId = useId();
  const [confirming, setConfirming] = useState(false);
  const { id, name, state, installer, guideUrl } = choice;

  return (
    <li className={styles.providerItem}>
      <div className={styles.providerRow}>
        <span id={nameId} className={styles.providerName}>
          {name}
        </span>
        <Badge tone={state === 'ready' ? 'success' : 'warning'}>
          {t(`onboarding.ai.state.${state}`)}
        </Badge>
        {state === 'signIn' && onSignIn && (
          <Button size="sm" aria-describedby={nameId} disabled={busy} onClick={() => onSignIn(id)}>
            {t('onboarding.ai.signIn')}
          </Button>
        )}
        {state === 'install' && !confirming && (
          <Button size="sm" aria-describedby={nameId} onClick={() => setConfirming(true)}>
            {t('onboarding.ai.install')}
          </Button>
        )}
        {state === 'manual' && guideUrl && (
          <a
            className={styles.link}
            href={guideUrl}
            target="_blank"
            rel="noopener noreferrer"
            aria-describedby={nameId}
          >
            {t('onboarding.ai.howTo')}
          </a>
        )}
      </div>
      {confirming && state === 'install' && installer && (
        <div className={styles.confirm} role="group" aria-labelledby={`${nameId}-confirm`}>
          <strong id={`${nameId}-confirm`}>{t('onboarding.ai.confirmTitle', { name })}</strong>
          <p className={styles.text}>{t('onboarding.ai.confirmBody')}</p>
          <code className={styles.command}>{installer.command}</code>
          <a
            className={styles.link}
            href={installer.source_url}
            target="_blank"
            rel="noopener noreferrer"
          >
            {t('onboarding.ai.source')}
          </a>
          <div className={styles.actions}>
            <Button tone="brand" size="sm" disabled={busy} onClick={() => onInstall?.(id)}>
              {t('onboarding.ai.confirm')}
            </Button>
            <Button size="sm" onClick={() => setConfirming(false)}>
              {t('onboarding.ai.cancel')}
            </Button>
          </div>
        </div>
      )}
    </li>
  );
};
