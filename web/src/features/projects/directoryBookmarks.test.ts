import { describe, expect, it } from 'vitest';
import { en, es, ptBR } from '../../i18n/resources';
import { bookmarkLabelKey } from './directoryBookmarks';

const lookup = (catalog: unknown, key: string): unknown =>
  key
    .split('.')
    .reduce<unknown>(
      (node, part) => (node as Record<string, unknown> | undefined)?.[part],
      catalog,
    );

describe('bookmarkLabelKey', () => {
  it('translates well-known places in every catalog', () => {
    for (const icon of ['home', 'desktop', 'documents', 'root']) {
      const key = bookmarkLabelKey(icon);
      expect(key).not.toBeNull();
      for (const catalog of [en, ptBR, es]) {
        expect(typeof lookup(catalog, key as string)).toBe('string');
      }
    }
  });

  it('keeps host labels for drives and folders', () => {
    expect(bookmarkLabelKey('drive')).toBeNull();
    expect(bookmarkLabelKey('folder')).toBeNull();
  });
});
