import { describe, expect, it } from 'vitest';
import { isKeyboardOpen } from './useVisibleViewport';

describe('on-screen keyboard', () => {
  it('needs both an editable field and a large loss of height', () => {
    expect(isKeyboardOpen(800, 480, true)).toBe(true);
    expect(isKeyboardOpen(800, 480, false)).toBe(false);
    expect(isKeyboardOpen(800, 744, true)).toBe(false);
  });
});
