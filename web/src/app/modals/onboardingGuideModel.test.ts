// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest';
import type { ProviderInfo } from '../../types';
import {
  ONBOARDING_STEPS,
  aiChoices,
  nextStep,
  previousStep,
  rememberGuideResume,
  takeGuideResume,
} from './onboardingGuideModel';

const provider = (id: string, extra: Partial<ProviderInfo> = {}) =>
  ({ id, installed: false, ...extra }) as ProviderInfo;
const installer = { command: 'curl … | bash', source_url: 'https://example.test' };

describe('onboarding guide steps', () => {
  it('has three steps and never leaves the ends', () => {
    expect(ONBOARDING_STEPS).toEqual(['folder', 'ai', 'open']);
    expect(nextStep('folder')).toBe('ai');
    expect(nextStep('open')).toBe('open');
    expect(previousStep('open')).toBe('ai');
    expect(previousStep('folder')).toBe('folder');
  });
});

describe('AI choices', () => {
  const providers = [
    provider('opencode', { install_guide_url: 'https://opencode.ai/docs/' }),
    provider('cursor'),
    provider('claude', { installer }),
    provider('agy', { installed: true, registration_state: 'PENDING_AUTH' }),
    provider('codex', { installed: true, registration_state: 'REGISTERED_AUTHENTICATED' }),
  ];

  it('puts what is ready first and hides unknown tools that are not installed', () => {
    expect(aiChoices(providers, true).map((c) => [c.id, c.state])).toEqual([
      ['codex', 'ready'],
      ['agy', 'signIn'],
      ['claude', 'install'],
      ['opencode', 'manual'],
    ]);
  });

  it('offers only the official page when this screen cannot install', () => {
    expect(aiChoices(providers, false).find((c) => c.id === 'claude')?.state).toBe('manual');
  });
});

describe('resuming the guide', () => {
  beforeEach(() => window.sessionStorage.clear());

  it('is asked for once', () => {
    expect(takeGuideResume()).toBe(false);
    rememberGuideResume();
    expect(takeGuideResume()).toBe(true);
    expect(takeGuideResume()).toBe(false);
  });
});
