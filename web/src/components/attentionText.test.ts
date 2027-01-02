import { describe, expect, it } from 'vitest';
import i18n from '../i18n';
import { sanitizeAttentionText } from './attentionText';

describe('sanitizeAttentionText', () => {
  it('removes invalid replacement characters and preserves readable context', () => {
    expect(sanitizeAttentionText('�� Qual é o próximo passo?', 'fallback')).toBe(
      'Qual é o próximo passo?',
    );
  });

  it('uses the fallback when the provider only emits transport noise', () => {
    expect(sanitizeAttentionText('\u0000\uFFFD\u0007', 'Atenção necessária')).toBe(
      'Atenção necessária',
    );
  });

  it('translates what the host writes when the program sends no message', async () => {
    await i18n.changeLanguage('pt-BR');
    expect(sanitizeAttentionText('Agent requires your attention in the terminal', '')).toBe(
      'O agente precisa de você no terminal',
    );
  });
});
