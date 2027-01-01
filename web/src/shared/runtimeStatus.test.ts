import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../types';
import { folderName, runtimeStatus, waitsForAnswer } from './runtimeStatus';

const runtime = (extra: Partial<RuntimeSession>) =>
  ({ state: 'RUNNING', ...extra }) as RuntimeSession;

describe('runtimeStatus', () => {
  it('only says working with evidence of work', () => {
    expect(runtimeStatus(runtime({}))).toBe('ACTIVE');
    const reported = { attention_source: 'SIGNALLED' as const };
    expect(runtimeStatus(runtime({ ...reported, attention_kind: 'working' }))).toBe('WORKING');
    expect(runtimeStatus(runtime({ state: 'STOPPING' }))).toBe('STOPPING');
  });

  it('does not take a state from what was only read on the screen', () => {
    for (const kind of ['working', 'completed', 'error', 'idle'] as const) {
      expect(runtimeStatus(runtime({ attention_kind: kind, attention_source: 'INFERRED' }))).toBe(
        'ACTIVE',
      );
      expect(runtimeStatus(runtime({ attention_kind: kind }))).toBe('ACTIVE');
    }
    expect(
      runtimeStatus(runtime({ attention_kind: 'completed', attention_source: 'AUTHORITATIVE' })),
    ).toBe('COMPLETED');
  });

  it('stops waiting once the current question was answered', () => {
    const asking = runtime({
      attention_kind: 'needs_user',
      attention_context: 'Continue?',
      prompt_kind: 'yn',
      attention_revision: 3,
    });
    expect(waitsForAnswer(asking)).toBe(true);
    expect(waitsForAnswer({ ...asking, attention_submitted_revision: 3 })).toBe(false);
    expect(waitsForAnswer(runtime({}))).toBe(false);
  });

  it('names a folder from any path style', () => {
    expect(folderName('/w/portal-api/')).toBe('portal-api');
    expect(folderName('C:\\w\\portal')).toBe('portal');
    expect(folderName('')).toBe('');
  });
});
