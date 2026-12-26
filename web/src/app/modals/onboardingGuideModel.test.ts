import { describe, expect, it } from 'vitest';
import {
  ONBOARDING_MODE_STORAGE_KEY,
  nextStep,
  previousStep,
  readOnboardingMode,
  stepIndex,
  writeOnboardingMode,
} from './onboardingGuideModel';

describe('onboarding guide steps', () => {
  it('walks forward and back without leaving the ends', () => {
    expect(nextStep('providers')).toBe('accounts');
    expect(nextStep('balancing')).toBe('done');
    expect(nextStep('done')).toBe('done');
    expect(previousStep('done')).toBe('balancing');
    expect(previousStep('providers')).toBe('providers');
    expect(stepIndex('mode')).toBe(2);
  });
});

describe('onboarding mode preference', () => {
  it('round-trips a valid mode', () => {
    const store = new Map<string, string>();
    const storage = {
      getItem: (key: string) => store.get(key) ?? null,
      setItem: (key: string, value: string) => void store.set(key, value),
    };
    expect(readOnboardingMode(storage)).toBeNull();
    writeOnboardingMode('terminal', storage);
    expect(store.get(ONBOARDING_MODE_STORAGE_KEY)).toBe('terminal');
    expect(readOnboardingMode(storage)).toBe('terminal');
  });

  it('ignores unknown values and blocked storage', () => {
    expect(readOnboardingMode({ getItem: () => 'something-else' })).toBeNull();
    expect(
      readOnboardingMode({
        getItem: () => {
          throw new Error('blocked');
        },
      }),
    ).toBeNull();
    expect(() =>
      writeOnboardingMode('projects', {
        setItem: () => {
          throw new Error('blocked');
        },
      }),
    ).not.toThrow();
    expect(readOnboardingMode(null)).toBeNull();
  });
});
