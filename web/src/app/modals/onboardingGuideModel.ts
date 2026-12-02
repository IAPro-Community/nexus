// Steps of the opt-in first-run guide. The guide never runs commands, spends
// quota or changes the plan; each action is a button the person presses.
export const ONBOARDING_STEPS = ['providers', 'accounts', 'mode', 'balancing', 'done'] as const;
export type OnboardingStep = (typeof ONBOARDING_STEPS)[number];

// How the person intends to use Nexus. It only decides the call to action on
// the last step; nothing is enabled or disabled because of it.
export type OnboardingMode = 'terminal' | 'projects';
export const ONBOARDING_MODE_STORAGE_KEY = 'nexus.onboarding.mode';

export const stepIndex = (step: OnboardingStep): number => ONBOARDING_STEPS.indexOf(step);

export const nextStep = (step: OnboardingStep): OnboardingStep =>
  ONBOARDING_STEPS[Math.min(stepIndex(step) + 1, ONBOARDING_STEPS.length - 1)];

export const previousStep = (step: OnboardingStep): OnboardingStep =>
  ONBOARDING_STEPS[Math.max(stepIndex(step) - 1, 0)];

type ReadableStorage = Pick<Storage, 'getItem'>;
type WritableStorage = Pick<Storage, 'setItem'>;

const defaultStorage = (): Storage | null => {
  try {
    return typeof window === 'undefined' ? null : window.localStorage;
  } catch {
    return null;
  }
};

const isMode = (value: string | null): value is OnboardingMode =>
  value === 'terminal' || value === 'projects';

/** Remembered preference; storage can be blocked or empty, so every read is guarded. */
export function readOnboardingMode(
  storage: ReadableStorage | null = defaultStorage(),
): OnboardingMode | null {
  try {
    const value = storage?.getItem(ONBOARDING_MODE_STORAGE_KEY) ?? null;
    return isMode(value) ? value : null;
  } catch {
    return null;
  }
}

export function writeOnboardingMode(
  mode: OnboardingMode,
  storage: WritableStorage | null = defaultStorage(),
): void {
  try {
    storage?.setItem(ONBOARDING_MODE_STORAGE_KEY, mode);
  } catch {
    // The choice still applies for this session; it is just not remembered.
  }
}
