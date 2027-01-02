import { describe, expect, it } from 'vitest';
import { applyTerminalPaneLease } from './terminalPaneLease';

describe('TerminalPane lease input', () => {
  it('re-enables typing when a later lease message restores control', () => {
    const terminal = { options: { disableStdin: true } };

    expect(applyTerminalPaneLease(terminal, 'CONTROL')).toBe(true);
    expect(terminal.options.disableStdin).toBe(false);
  });

  it('keeps typing disabled when control is not granted', () => {
    const terminal = { options: { disableStdin: false } };

    expect(applyTerminalPaneLease(terminal, 'VIEW_ONLY')).toBe(false);
    expect(terminal.options.disableStdin).toBe(true);
  });
});
