import { describe, expect, it } from 'vitest';
import { localTimeOfUTC } from './localTimeOfUTC';

describe('localTimeOfUTC', () => {
  it('converts with the offset of this computer', () => {
    const now = new Date('2026-06-15T12:00:00Z');
    const expected = new Date('2026-06-15T22:30:00Z');
    const pad = (value: number) => String(value).padStart(2, '0');
    expect(localTimeOfUTC('22:30', now)).toBe(
      `${pad(expected.getHours())}:${pad(expected.getMinutes())}`,
    );
  });

  it('shows nothing for a value that is not a time', () => {
    for (const value of ['', '24:00', '9', '10:75', 'noite'])
      expect(localTimeOfUTC(value)).toBe('');
  });
});
