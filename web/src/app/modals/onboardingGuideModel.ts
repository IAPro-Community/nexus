// The three steps of the first-run guide: a folder, an AI, a terminal with it.
// Nothing here runs a command; every action is a button the person presses.
import type { ProviderInfo } from '../../types';

export const ONBOARDING_STEPS = ['folder', 'ai', 'open'] as const;
export type OnboardingStep = (typeof ONBOARDING_STEPS)[number];

export const stepIndex = (step: OnboardingStep): number => ONBOARDING_STEPS.indexOf(step);

export const nextStep = (step: OnboardingStep): OnboardingStep =>
  ONBOARDING_STEPS[Math.min(stepIndex(step) + 1, ONBOARDING_STEPS.length - 1)];

export const previousStep = (step: OnboardingStep): OnboardingStep =>
  ONBOARDING_STEPS[Math.max(stepIndex(step) - 1, 0)];

const STATE_ORDER = ['ready', 'signIn', 'install', 'manual'] as const;
export type AiState = (typeof STATE_ORDER)[number];

export interface AiChoice {
  id: string;
  name: string;
  state: AiState;
  installer?: ProviderInfo['installer'];
  guideUrl?: string;
}

// Offered even when missing: the tools a new person is most likely to want.
const SUGGESTED = ['claude', 'codex', 'opencode'];

export function aiChoices(providers: ProviderInfo[], canInstall: boolean): AiChoice[] {
  return providers
    .filter((provider) => provider.installed || SUGGESTED.includes(provider.id))
    .map((provider): AiChoice => {
      const base = { id: provider.id, name: provider.display_name || provider.id };
      if (provider.installed) {
        const ready = provider.registration_state === 'REGISTERED_AUTHENTICATED';
        return { ...base, state: ready ? 'ready' : 'signIn' };
      }
      return {
        ...base,
        state: canInstall && provider.installer ? 'install' : 'manual',
        installer: provider.installer,
        guideUrl: provider.install_guide_url,
      };
    })
    .sort((a, b) => STATE_ORDER.indexOf(a.state) - STATE_ORDER.indexOf(b.state));
}

// Choosing a folder on the start screen opens the workspace, which is another
// screen: this note asks it to bring the guide back.
const RESUME_KEY = 'nexus.onboarding.resume';

export function rememberGuideResume(): void {
  try {
    window.sessionStorage.setItem(RESUME_KEY, '1');
  } catch {
    // Storage blocked: the guide is still one click away on the Home screen.
  }
}

export function takeGuideResume(): boolean {
  try {
    const wanted = window.sessionStorage.getItem(RESUME_KEY) === '1';
    window.sessionStorage.removeItem(RESUME_KEY);
    return wanted;
  } catch {
    return false;
  }
}
