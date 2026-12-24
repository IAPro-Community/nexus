import { describe, expect, it } from 'vitest';
import { READABLE_SCALE, clampScale, fitScale, initialScale } from './phoneTerminalViewport';

describe('terminal drawn on a phone', () => {
  it('fits narrow terminals and keeps wide ones readable', () => {
    expect(initialScale(390, 500)).toBeCloseTo(0.78);
    expect(initialScale(390, 1500)).toBe(READABLE_SCALE);
    expect(initialScale(390, 300)).toBe(1);
  });
  it('zooms from the whole width up to a limit', () => {
    const fit = fitScale(390, 1500);
    expect(clampScale(0, fit)).toBe(fit);
    expect(clampScale(9, fit)).toBe(2);
  });
});
