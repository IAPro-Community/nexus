import { describe, expect, it } from 'vitest';
import i18n from './i18n';
import './nexPanelMessages';

const keys = (language: string) =>
  Object.keys(i18n.getResource(language, 'translation', 'nexV2') as Record<string, unknown>).sort();

describe('Nex translations', () => {
  it.each(['pt-BR', 'es'])('has every message in %s', (language) => {
    expect(keys(language)).toEqual(keys('en'));
  });
});
