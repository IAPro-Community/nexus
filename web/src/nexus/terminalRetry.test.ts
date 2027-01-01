import { describe, expect, it } from 'vitest';
import { TERMINAL_SLOW_RETRY_MS, terminalRetryDelay } from './terminalRetry';

describe('terminalRetryDelay', () => {
  it('backs off quickly, then never abandons a terminal that was live', () => {
    expect(terminalRetryDelay(0, false)).toBe(250);
    expect(terminalRetryDelay(4, false)).toBe(3000);
    expect(terminalRetryDelay(5, false)).toBeNull();
    expect(terminalRetryDelay(5, true)).toBe(TERMINAL_SLOW_RETRY_MS);
    expect(terminalRetryDelay(500, true)).toBe(TERMINAL_SLOW_RETRY_MS);
  });
});
