import { describe, expect, it } from 'vitest';
import cases from '../../../internal/control/registry/testdata/needs_you.json';
import type { RuntimeSession } from '../types';
import { needsYou } from './needsYou';
import { waitsForAnswer } from './runtimeStatus';

// The same table the server runs: no screen may disagree with a notice.
describe('who needs you', () => {
  it.each(cases)('$name', ({ session, want }) => {
    const runtime = session as unknown as RuntimeSession;
    expect(needsYou(runtime)).toBe(want);
    expect(waitsForAnswer(runtime)).toBe(want);
  });

  it('takes the server answer when it came with one', () => {
    const asks = cases[0].session as unknown as RuntimeSession;
    expect(needsYou({ ...asks, needs_you: false })).toBe(false);
  });
});
