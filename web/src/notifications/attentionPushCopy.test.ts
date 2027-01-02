import { describe, expect, it } from 'vitest';
import { en } from '../i18n/locales/en';
import { es } from '../i18n/locales/es';
import { ptBR } from '../i18n/locales/pt-BR';
import {
  attentionPushContext,
  formatAttentionPushBody,
  shouldSendBrowserAttentionPush,
} from './attentionPushCopy';

function localeTranslate(locale: object) {
  return (key: string, options?: Record<string, string>): string => {
    let value: unknown = locale;
    for (const segment of key.split('.')) {
      value = (value as Record<string, unknown>)[segment];
    }
    if (typeof value !== 'string') throw new Error(`Missing translation: ${key}`);
    return value.replace(/\{\{(\w+)\}\}/g, (_, name: string) => options?.[name] || '');
  };
}

const translatePt = localeTranslate(ptBR);

describe('attention push copy', () => {
  it('frames yn waits with agent and action', () => {
    expect(
      formatAttentionPushBody({
        reason: 'QUESTION',
        promptKind: 'yn',
        agentName: 'Codex · revise o projeto',
        context: 'Continue anyway? [y/N]:',
        translate: translatePt,
      }),
    ).toBe(
      'Codex · revise o projeto pede confirmação (Sim/Não): Continue anyway? [y/N]: — Abra o Nexus e responda no terminal.',
    );
  });

  it('skips browser push while the Nexus tab is visible', () => {
    expect(
      shouldSendBrowserAttentionPush({
        permission: 'granted',
        documentHidden: false,
        reason: 'QUESTION',
        promptKind: 'yn',
        context: 'Continue anyway? [y/N]:',
      }),
    ).toBe(false);
  });

  it('allows browser push when the tab is hidden', () => {
    expect(
      shouldSendBrowserAttentionPush({
        permission: 'granted',
        documentHidden: true,
        reason: 'QUESTION',
        promptKind: 'yn',
        context: 'Continue anyway? [y/N]:',
      }),
    ).toBe(true);
  });

  it('sends a completion notice without prompt text', () => {
    expect(
      shouldSendBrowserAttentionPush({
        permission: 'granted',
        documentHidden: true,
        reason: 'TASK_COMPLETED',
        promptKind: 'none',
        context: '',
      }),
    ).toBe(true);
    expect(
      formatAttentionPushBody({
        reason: 'TASK_COMPLETED',
        promptKind: 'none',
        context: '',
        agentName: 'Codex',
        translate: translatePt,
      }),
    ).toContain('Codex concluiu uma tarefa.');
  });

  it('does not feed already formatted completion copy back into the formatter', () => {
    expect(
      attentionPushContext(
        'TASK_COMPLETED',
        '',
        'build passed',
        'Codex concluiu uma tarefa: build passed',
      ),
    ).toBe('');
    expect(attentionPushContext('QUESTION', 'Continue?', '', '')).toBe('Continue?');
  });

  it('describes authentication and permission requests as urgent attention', () => {
    expect(
      formatAttentionPushBody({
        reason: 'AUTH',
        context: 'Sign in to continue',
        translate: translatePt,
      }),
    ).toContain('aguarda autenticação ou permissão');
    expect(
      shouldSendBrowserAttentionPush({
        permission: 'granted',
        documentHidden: true,
        reason: 'AUTH',
        context: 'Sign in to continue',
      }),
    ).toBe(true);
  });

  it('formats visible push copy in the active locale', () => {
    const output = [
      formatAttentionPushBody({
        reason: 'TASK_COMPLETED',
        context: '',
        agentName: 'Codex',
        translate: localeTranslate(en),
      }),
      formatAttentionPushBody({
        reason: 'APPROVAL',
        context: 'Allow this change?',
        agentName: 'Codex',
        translate: localeTranslate(es),
      }),
    ];
    expect(output[0]).toContain('Codex completed a task.');
    expect(output[1]).toContain('Codex solicita aprobación');
    expect(output.join(' ')).not.toContain('Abra o Nexus');
  });
});
