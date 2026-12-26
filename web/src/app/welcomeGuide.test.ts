// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { opensWelcomeByItself, rememberWelcomeSeen } from './welcomeGuide';

const screen = (phone: boolean) =>
  vi.stubGlobal('matchMedia', () => ({ matches: phone }) as MediaQueryList);

describe('welcome guide', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => vi.unstubAllGlobals());

  it('opens once on a computer', () => {
    screen(false);
    expect(opensWelcomeByItself()).toBe(true);
    rememberWelcomeSeen();
    expect(opensWelcomeByItself()).toBe(false);
  });

  it('never covers a phone, even at an address it has not seen', () => {
    screen(true);
    expect(opensWelcomeByItself()).toBe(false);
  });
});
