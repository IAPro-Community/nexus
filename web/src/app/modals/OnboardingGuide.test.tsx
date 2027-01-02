// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { deriveFirstRunReadiness } from '../../shared/firstRunReadiness';
import type { ProviderInfo } from '../../types';
import { OnboardingGuide, type OnboardingGuideProps } from './OnboardingGuide';

const installer = {
  command: 'curl -fsSL https://claude.ai/install.sh | bash',
  source_url: 'https://code.claude.com/docs/en/setup',
};
const providers = [
  { id: 'claude', display_name: 'Claude Code', installed: false, installer },
  {
    id: 'codex',
    display_name: 'Codex CLI',
    installed: true,
    registration_state: 'REGISTERED_AUTHENTICATED',
  },
  { id: 'agy', display_name: 'AGY', installed: true, registration_state: 'PENDING_AUTH' },
] as ProviderInfo[];
const project = { name: 'loja', path: '/home/ana/loja' };

let root: Root;
let host: HTMLDivElement;

const render = async (props: Partial<OnboardingGuideProps> = {}) => {
  await act(async () =>
    root.render(
      <OnboardingGuide
        providers={providers}
        readiness={deriveFirstRunReadiness(props.providers ?? providers, 'loaded')}
        onRetry={vi.fn()}
        onClose={vi.fn()}
        {...props}
      />,
    ),
  );
};
const button = (name: string) => {
  const found = [...host.querySelectorAll('button')].find(
    (item) => item.textContent?.trim() === name,
  );
  if (!found) throw new Error(`Missing button: ${name}`);
  return found;
};
const click = (element: Element) =>
  act(async () => element.dispatchEvent(new MouseEvent('click', { bubbles: true })));

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  host = document.createElement('div');
  document.body.append(host);
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

describe('OnboardingGuide', () => {
  it('starts at the folder and waits for one before moving on', async () => {
    const choose = vi.fn();
    await render({ onChooseFolder: choose });
    expect(host.querySelectorAll('ol li')).toHaveLength(3);
    expect(host.querySelector('[aria-current="step"]')?.textContent).toContain('Pasta');
    expect(button('Avançar').disabled).toBe(true);
    expect(button('Voltar').disabled).toBe(true);
    await click(button('Procurar pasta'));
    expect(choose).toHaveBeenCalledOnce();
  });

  it('asks before installing and shows exactly what will run', async () => {
    const install = vi.fn().mockResolvedValue(undefined);
    await render({ project, onInstall: install });
    expect(host.textContent).toContain('Não instalada');
    expect(host.textContent).not.toContain(installer.command);

    await click(button('Instalar'));
    expect(install).not.toHaveBeenCalled();
    expect(host.textContent).toContain(installer.command);
    expect(host.querySelector(`a[href="${installer.source_url}"]`)).not.toBeNull();

    await click(button('Cancelar'));
    expect(host.textContent).not.toContain(installer.command);
    await click(button('Instalar'));
    await click(button('Instalar agora'));
    expect(install).toHaveBeenCalledWith('claude');
  });

  it('offers the official page instead where this screen cannot install', async () => {
    await render({
      project,
      providers: [{ ...providers[0]!, install_guide_url: installer.source_url }],
    });
    expect(host.textContent).not.toContain('Instalar agora');
    expect(host.querySelector('a')?.textContent).toBe('Como instalar');
  });

  it('signs in, then opens the ready AI in the terminal', async () => {
    const signIn = vi.fn().mockResolvedValue(undefined);
    const openAI = vi.fn().mockResolvedValue(undefined);
    await render({ project, onSignIn: signIn, onOpenAI: openAI });
    await click(button('Entrar'));
    expect(signIn).toHaveBeenCalledWith('agy');
    await click(button('Avançar'));
    await click(button('Abrir Codex CLI no terminal'));
    expect(openAI).toHaveBeenCalledWith('codex');
    expect(host.textContent).not.toContain('Continuar sem IA');
  });

  it('cannot reach the last step without a ready AI', async () => {
    await render({ project, providers: [providers[2]!] });
    expect(button('Avançar').disabled).toBe(true);
    expect(button('Continuar sem IA').disabled).toBe(false);
  });

  it('tells loading and failed detection apart from a missing AI', async () => {
    await render({ project, providers: [], readiness: deriveFirstRunReadiness([], 'checking') });
    expect(host.textContent).toContain('Procurando IAs neste computador');
    await render({
      project,
      providers: [],
      readiness: deriveFirstRunReadiness([], 'unavailable'),
    });
    expect(host.textContent).toContain('Não foi possível verificar os provedores');
    expect(button('Verificar novamente')).toBeTruthy();
  });
});
