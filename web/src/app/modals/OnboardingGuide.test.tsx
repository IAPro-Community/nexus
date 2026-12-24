import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import '../../i18n';
import { deriveFirstRunReadiness } from '../../features/projects/firstRunReadiness';
import type { ProviderInfo } from '../../types';
import { OnboardingGuide } from './OnboardingGuide';
import { ONBOARDING_STEPS, type OnboardingStep } from './onboardingGuideModel';

const providers = [
  {
    id: 'codex',
    display_name: 'Codex',
    installed: true,
    registration_state: 'REGISTERED_AUTHENTICATED',
  },
  { id: 'agy', display_name: 'AGY', installed: true, registration_state: 'PENDING_AUTH' },
] as ProviderInfo[];

const render = (
  initialStep: OnboardingStep,
  list: ProviderInfo[] = providers,
  state: 'loaded' | 'checking' | 'unavailable' = 'loaded',
) =>
  renderToStaticMarkup(
    React.createElement(OnboardingGuide, {
      providers: list,
      readiness: deriveFirstRunReadiness(list, state),
      onRetry: () => undefined,
      onOpenAccounts: () => undefined,
      onStartTour: () => undefined,
      onClose: () => undefined,
      initialStep,
    }),
  );

describe('OnboardingGuide', () => {
  it('shows the five steps and marks the current one for assistive tech', () => {
    const html = render('mode');
    expect(html).toContain('data-tour="onboarding-guide"');
    expect(html).toContain('data-feature-tour-scope="onboarding"');
    expect(html.match(/aria-current="step"/g)).toHaveLength(1);
    expect(html).toContain('Etapa 3 de 5');
    expect(ONBOARDING_STEPS).toHaveLength(5);
    expect(html.match(/<li/g)?.length).toBeGreaterThanOrEqual(5);
  });

  it('lists installed providers with their sign-in state and explains the gap', () => {
    const html = render('providers');
    expect(html).toContain('Codex');
    expect(html).toContain('AGY');
    expect(html).toContain('logado');
    expect(html).toContain('precisa de login');
  });

  it('guides installation when no provider CLI is present', () => {
    const html = render('providers', []);
    // Portuguese term: "provider" in English was a leak in a pt-BR wizard.
    expect(html).toContain('Nenhuma CLI de provedor encontrada');
    expect(html).toContain('https://github.com/openai/codex');
    expect(html).toContain('Verificar novamente');
    expect(html).toContain('Continuar localmente');
    expect(html).toContain('Terminal do Projeto');
    expect(html).not.toContain('Avançar');
    expect(html).not.toContain('Balanceamento');
  });

  it('distinguishes missing providers from loading and failed detection', () => {
    const pending = render('providers', [], 'checking');
    expect(pending).toContain('Verificando provedores');
    expect(pending).toContain('Continuar localmente');
    const unavailable = render('providers', [], 'unavailable');
    expect(unavailable).toContain('Não foi possível verificar os provedores');
    expect(unavailable).toContain('Verificar novamente');
    expect(unavailable).not.toContain('Nenhuma CLI');
    expect(unavailable).not.toContain('https://github.com/openai/codex');
  });

  it('offers import and account management without running anything by itself', () => {
    const html = render('accounts');
    expect(html).toContain('Importar logins existentes');
    expect(html).toContain('Abrir Contas');
  });

  it('presents the usage choice as an accessible radio group', () => {
    const html = render('mode');
    expect(html).toContain('role="radiogroup"');
    expect(html.match(/role="radio"/g)).toHaveLength(2);
    expect(html).toContain('Pelo terminal');
    expect(html).toContain('Com projetos');
    expect(html).toContain('nexus codex');
  });

  it('ends with the terminal commands and a close action', () => {
    const html = render('done');
    expect(html).toContain('nexus accounts');
    expect(html).toContain('nexus explain codex');
    expect(html).toContain('Fechar');
  });

  it('disables going back on the first step', () => {
    expect(render('providers')).toMatch(/<button[^>]*disabled[^>]*>.*Voltar/s);
  });
});
