import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { ArrowLeft, ArrowRight, CheckCircle2 } from 'lucide-react';
import { Button } from '../../design-system';
import type { FirstRunReadiness } from '../../shared/firstRunReadiness';
import type { ProviderInfo } from '../../types';
import { OnboardingAiStep } from './OnboardingAiStep';
import { OnboardingFolderStep } from './OnboardingFolderStep';
import { OnboardingOpenStep } from './OnboardingOpenStep';
import {
  ONBOARDING_STEPS,
  aiChoices,
  nextStep,
  previousStep,
  stepIndex,
  type OnboardingStep,
} from './onboardingGuideModel';
import styles from './OnboardingGuide.module.scss';

export type OnboardingActions = {
  /** Picks a folder and turns it into a project. */
  onChooseFolder?: () => void;
  onInstall?: (providerId: string) => Promise<void>;
  onSignIn?: (providerId: string) => Promise<void>;
  onOpenAI?: (providerId: string) => Promise<void>;
  onOpenAccounts?: () => void;
};

export type OnboardingGuideProps = OnboardingActions & {
  providers: ProviderInfo[];
  readiness: FirstRunReadiness;
  onRetry: () => void;
  onClose: () => void;
  onContinueLocal?: () => void;
  project?: { name: string; path: string } | null;
  initialStep?: OnboardingStep;
};

/**
 * Guided start in three steps: a folder, an AI, a terminal with it. It runs
 * nothing by itself; installing, signing in and opening are explicit buttons.
 */
export const OnboardingGuide: React.FC<OnboardingGuideProps> = ({
  providers,
  readiness,
  onRetry,
  onClose,
  onContinueLocal,
  project,
  initialStep,
  onChooseFolder,
  onInstall,
  onSignIn,
  onOpenAI,
  onOpenAccounts,
}) => {
  const { t } = useTranslation();
  const [step, setStep] = useState<OnboardingStep>(initialStep ?? (project ? 'ai' : 'folder'));
  const [busy, setBusy] = useState(false);
  const choices = aiChoices(providers, Boolean(onInstall));
  const ready = choices.filter((choice) => choice.state === 'ready');
  const blocked = (step === 'folder' && !project) || (step === 'ai' && ready.length === 0);
  const title = t(`onboarding.${step}.title`);

  const run = async (action: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    try {
      await action();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className={styles.guide} data-tour="onboarding-guide" data-feature-tour-scope="onboarding">
      <ol className={styles.progress} aria-label={t('onboarding.progressLabel')}>
        {ONBOARDING_STEPS.map((id, index) => (
          <li
            key={id}
            className={styles.progressItem}
            data-state={
              index < stepIndex(step) ? 'done' : index === stepIndex(step) ? 'current' : 'todo'
            }
            aria-current={id === step ? 'step' : undefined}
          >
            <span className={styles.progressIcon} aria-hidden="true">
              {index < stepIndex(step) ? (
                <CheckCircle2 size={14} />
              ) : (
                <span className={styles.progressNumber}>{index + 1}</span>
              )}
            </span>
            <span>{t(`onboarding.steps.${id}`)}</span>
          </li>
        ))}
      </ol>

      <div className={styles.body} role="region" aria-label={title} aria-live="polite">
        <h3 className={styles.heading}>{title}</h3>
        <p className={styles.text}>{t(`onboarding.${step}.body`)}</p>

        {step === 'folder' && (
          <OnboardingFolderStep project={project} onChooseFolder={onChooseFolder} />
        )}
        {step === 'ai' && (
          <OnboardingAiStep
            choices={choices}
            readiness={readiness}
            busy={busy}
            onRetry={onRetry}
            onInstall={onInstall && ((id) => void run(() => onInstall(id)))}
            onSignIn={onSignIn && ((id) => void run(() => onSignIn(id)))}
            onOpenAccounts={
              onOpenAccounts &&
              (() => {
                onClose();
                onOpenAccounts();
              })
            }
          />
        )}
        {step === 'open' && (
          <OnboardingOpenStep
            ready={ready}
            busy={busy}
            onOpenAI={onOpenAI && ((id) => void run(() => onOpenAI(id)))}
          />
        )}
      </div>

      <div className={styles.nav}>
        <Button
          size="sm"
          tone="ghost"
          disabled={step === ONBOARDING_STEPS[0]}
          onClick={() => setStep(previousStep(step))}
        >
          <ArrowLeft size={13} />
          {t('onboarding.back')}
        </Button>
        {step !== 'open' && (
          <div className={styles.actions}>
            <Button
              size="sm"
              tone="ghost"
              data-tour="onboarding-local"
              onClick={onContinueLocal ?? onClose}
            >
              {t('onboarding.continueWithoutAi')}
            </Button>
            <Button
              size="sm"
              tone="brand"
              disabled={blocked}
              onClick={() => setStep(nextStep(step))}
            >
              {t('onboarding.next')}
              <ArrowRight size={13} />
            </Button>
          </div>
        )}
      </div>
    </div>
  );
};
