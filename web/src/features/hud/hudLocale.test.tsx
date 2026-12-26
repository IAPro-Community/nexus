import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, describe, expect, it } from 'vitest';
import i18n from '../../i18n';
import { HudCapacityCard } from './HudCapacityCard';
import { HudSettings } from './HudSettings';
import { NexProactivityControls } from './NexProactivityControls';

// Portuguese words that must never appear when the interface language is not
// Portuguese. The HUD was the last surface hardcoded in pt-BR, so this guards
// against a regression that would silently show Portuguese to en/es users.
const PORTUGUESE_ONLY =
  /\b(Aguardando|Conta em execução|Recurso em destaque|Outras contas|Capacidade não confirmada|Iniciativa do Nex|Exibir HUD|Salvar preferências|Silêncio|Fuso IANA|Privacidade|Personalizado|Nenhuma|projeto|conta|contas|agente[s]?|Conta ativa|Janela)\b/;

const render = (element: React.ReactElement) => renderToStaticMarkup(element);

const focus = {
  active: true,
  provider: {
    provider: 'codex',
    profile: 'work',
    display_name: 'Codex',
    health: 'ok',
    availability: 'available',
    capacity_state: 'ok',
    source: 'OBSERVATION',
    freshness: 'LIVE',
    rate_limited: false,
    last_updated: '2026-01-01T00:00:00Z',
    limiting_window: {
      kind: 'session',
      label: 'Session',
      remaining_percent: 42,
      reset_description: 'in 2h',
      reset_at: '2999-01-01T00:00:00Z',
      status: 'OK',
    },
    windows: [],
  },
  remaining: 42,
  tone: 'normal',
} as never;

describe('HUD localization', () => {
  afterEach(async () => {
    await i18n.changeLanguage('pt-BR');
  });

  it('renders the capacity card in English without Portuguese leftovers', async () => {
    await i18n.changeLanguage('en');
    const html = render(
      React.createElement(HudCapacityCard, {
        focus,
        offline: false,
        evidenceCopy: i18n.t('hud.shell.evidenceLive'),
        tone: 'ok',
        quotaEvidence: 'live',
        displayName: 'Codex',
        privacyMode: false,
        otherAccounts: [],
        showDetails: () => true,
      }),
    );
    expect(html).toContain('Account running');
    expect(html).toContain('Session');
    expect(html).not.toMatch(PORTUGUESE_ONLY);
  });

  it('renders the capacity card in Spanish without Portuguese leftovers', async () => {
    await i18n.changeLanguage('es');
    const html = render(
      React.createElement(HudCapacityCard, {
        focus,
        offline: false,
        evidenceCopy: i18n.t('hud.shell.evidenceLive'),
        tone: 'ok',
        quotaEvidence: 'live',
        displayName: 'Codex',
        privacyMode: false,
        otherAccounts: [],
        showDetails: () => true,
      }),
    );
    expect(html).toContain('Cuenta en ejecución');
    expect(html).not.toMatch(PORTUGUESE_ONLY);
  });

  it('renders the HUD settings in English without Portuguese leftovers', async () => {
    await i18n.changeLanguage('en');
    const html = render(React.createElement(HudSettings));
    expect(html).toContain('Show HUD');
    expect(html).not.toMatch(PORTUGUESE_ONLY);
  });

  it('renders the proactivity controls in English without Portuguese leftovers', async () => {
    await i18n.changeLanguage('en');
    const html = render(
      React.createElement(NexProactivityControls, { active: true, privacyMode: false }),
    );
    expect(html).toContain('Nex initiative');
    expect(html).not.toMatch(PORTUGUESE_ONLY);
  });

  it('keeps Portuguese copy for the default locale', async () => {
    await i18n.changeLanguage('pt-BR');
    const html = render(React.createElement(HudSettings));
    expect(html).toContain('Exibir HUD');
  });
});
