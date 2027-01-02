import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import i18n from './i18n';
import { NexusRequestError } from './api';
import { en } from './i18n/locales/en';
import { es } from './i18n/locales/es';
import { ptBR } from './i18n/locales/pt-BR';

const said = (status: number, code: string, error: string) =>
  new NexusRequestError(status, { error, code }, error).message;
const NOT_FOUND = 'O item pedido não foi encontrado. Atualize a tela e tente de novo.';

describe('API errors by code', () => {
  let before = '';
  beforeAll(async () => {
    before = i18n.language;
    await i18n.changeLanguage('pt-BR');
  });
  afterAll(async () => {
    await i18n.changeLanguage(before);
  });

  it('says in the person language what a code means', () => {
    expect(said(409, 'STALE_INTERVENTION', 'STALE_INTERVENTION: current is q version 2')).toBe(
      'A pergunta mudou. Atualize a tela antes de responder.',
    );
    expect(said(404, 'PROJECT_NOT_FOUND', 'agent not found in project')).toBe(NOT_FOUND);
    expect(said(401, 'AUTH_REQUIRED', 'authentication required')).toBe(
      'A sessão acabou. Entre de novo.',
    );
    expect(said(403, 'FORBIDDEN', 'read-only session: terminal access is not allowed')).toBe(
      'Este acesso é só de leitura e não permite essa ação.',
    );
  });

  it('keeps the computer words when a code has more than one meaning', () => {
    for (const [status, code, error] of [
      [409, 'CONFLICT', 'the branch already exists'],
      [500, 'NOT_FOUND', 'failed to resolve executable: claude binary not found'],
      [503, 'NOT_FOUND', 'browser not found: install Chromium'],
      [404, 'NOT_FOUND', 'path not found: /work/shop'],
      [401, 'AUTH_REQUIRED', 'invalid or expired pairing code'],
      [403, 'FORBIDDEN', 'manager permission required'],
      [409, 'RATE_LIMITED', 'rate limit until 17:00'],
    ] as const)
      expect(said(status, code, error)).toBe(error);
  });

  it('keeps the raw answer for screens that read it', () => {
    const raw = 'STALE_INTERVENTION: current is q version 2';
    const error = new NexusRequestError(409, { error: raw, code: 'STALE_INTERVENTION' }, raw);
    expect(error.payload.error).toBe(raw);
  });

  it('has every sentence in the three languages', () => {
    const codes = Object.keys(en.apiErrors);
    expect(Object.keys(ptBR.apiErrors)).toEqual(codes);
    expect(Object.keys(es.apiErrors)).toEqual(codes);
  });
});
