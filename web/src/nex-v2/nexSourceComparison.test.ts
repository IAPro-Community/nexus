import { expect, it } from 'vitest';
import {
  matchingEntries,
  compareSources,
  comparisonIndex,
  sourceExcerpt,
} from './nexSourceComparison';

const row = (text: string, ref = 'L1') => ({ ref, text, unreadable: false });
it('distinguishes absent, changed and identical excerpts without normalizing their values', () => {
  const a = [row('Proposta'), row('Prazo 45 dias', 'L2')];
  const b = [a[0], row('Prazo 30 dias', 'L2')];
  expect(compareSources(a, b)).toBe('different');
  expect(comparisonIndex(a, b)).toBe(1);
  expect(compareSources(a, a)).toBe('same');
  expect(comparisonIndex(a, [a[0]])).toBe(1);
  expect(comparisonIndex([a[0]], a)).toBe(1);
  expect(compareSources(a, [])).toBe('gap');
  expect(matchingEntries([...a, { ...a[1], unreadable: true }], ' PRAZO ')).toEqual([a[1]]);
});
it('finds links as literal text and retains the matching part of long sources', () => {
  const url = 'https://example.invalid/a?b=10';
  const text = 'x'.repeat(200) + url + 'y'.repeat(200);
  expect(matchingEntries([row(text)], url)).toHaveLength(1);
  expect(sourceExcerpt(text, url)).toContain(url);
  expect(sourceExcerpt(text, url).length).toBeLessThan(150);
});
