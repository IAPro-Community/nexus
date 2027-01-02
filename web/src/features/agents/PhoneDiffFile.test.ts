import { describe, expect, it } from 'vitest';
import { patchLines } from './PhoneDiffFile';

describe('patch on a phone', () => {
  it('hides the file header but keeps changed lines that look like one', () => {
    const patch = [
      'diff --git a/x.sql b/x.sql',
      'index 1..2 100644',
      '--- a/x.sql',
      '+++ b/x.sql',
      '@@ -1,2 +1,2 @@',
      ' select 1;',
      '--- old comment',
      '+-- new comment',
      '',
    ].join('\n');
    expect(patchLines(patch)).toEqual([
      { kind: 'hunk', text: '@@ -1,2 +1,2 @@' },
      { kind: 'context', text: ' select 1;' },
      { kind: 'del', text: '--- old comment' },
      { kind: 'add', text: '+-- new comment' },
    ]);
  });
});
