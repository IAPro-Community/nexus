import React, { useCallback, useState } from 'react';
import { isLoopbackHostname } from '../../lib/networkHost';
import { WelcomeModal } from './WelcomeModal';
import type { OnboardingStep } from './onboardingGuideModel';
import { useOnboardingActions, type OnboardingHost } from './useOnboardingActions';

// Installing programs is refused to phones and other computers; do not offer it.
const onThisComputer = () =>
  isLoopbackHostname(window.location.hostname) || window.location.hostname === 'wails.localhost';

/**
 * The first-run guide inside a project. It stays mounted while closed so it can
 * come back after an install or a sign-in running in a terminal.
 */
export const WorkspaceWelcome: React.FC<
  Omit<OnboardingHost, 'onClose' | 'onResume'> & {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onStartTour: () => void;
    onOpenAccounts: () => void;
  }
> = ({ open, onOpenChange, onStartTour, onOpenAccounts, ...host }) => {
  const [step, setStep] = useState<OnboardingStep>('ai');
  const close = useCallback(() => {
    setStep('ai');
    onOpenChange(false);
  }, [onOpenChange]);
  const resume = useCallback(
    (next: OnboardingStep) => {
      setStep(next);
      onOpenChange(true);
    },
    [onOpenChange],
  );
  const actions = useOnboardingActions({ ...host, onClose: close, onResume: resume });

  if (!open) return null;
  return (
    <WelcomeModal
      key={step}
      open
      initialStep={step}
      project={{ name: host.project.name, path: host.project.canonical_path }}
      onClose={close}
      onStartTour={() => {
        close();
        onStartTour();
      }}
      onOpenAccounts={onOpenAccounts}
      onInstall={onThisComputer() ? actions.install : undefined}
      onSignIn={actions.signIn}
      onOpenAI={actions.openAI}
    />
  );
};
