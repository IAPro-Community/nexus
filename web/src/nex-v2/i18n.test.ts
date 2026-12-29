import { describe, expect, it } from 'vitest';
import { en, es, ptBR } from '../i18n/resources';
import i18n from './i18n';

describe('NEX HUD translations', () => {
  it.each([
    ['pt-BR', ptBR.nexV2],
    ['en', en.nexV2],
    ['es', es.nexV2],
  ] as const)('keeps standalone and shared %s messages in sync', (language, shared) => {
    const hud = i18n.getResource(language, 'translation', 'nexV2');
    expect(hud).toEqual(shared);
  });
});
