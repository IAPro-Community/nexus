// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  announcementStorageKey,
  featureAnnouncements,
} from '../features/work/featureAnnouncements';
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

  it('starts a new installation with no news, and keeps later news for returning people', () => {
    screen(false);
    const first = featureAnnouncements[0]!;
    rememberWelcomeSeen();
    expect(localStorage.getItem(announcementStorageKey(first.id))).toBe(String(first.revision));

    localStorage.removeItem(announcementStorageKey(first.id));
    rememberWelcomeSeen();
    expect(localStorage.getItem(announcementStorageKey(first.id))).toBeNull();
  });

  it('never covers a phone, even at an address it has not seen', () => {
    screen(true);
    expect(opensWelcomeByItself()).toBe(false);
  });
});
