// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { ProviderAccount, RecommendationResult } from '../../types';

const nexus = vi.hoisted(() => ({
  listResources: vi.fn(),
  refreshResources: vi.fn(),
  recommendResources: vi.fn(),
  listProviderInstallations: vi.fn(),
  getCostSummary: vi.fn(),
  getCapacityStatus: vi.fn(),
  getAllRuntimes: vi.fn(),
  getAccountPreferences: vi.fn(),
  importHostSessions: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus }));
vi.mock('../work', () => ({ FeatureTour: () => null }));

import { UsageSurface } from './UsageSurface';

const account = (provider: string, remaining: number, extra: Partial<ProviderAccount> = {}) =>
  ({
    id: provider,
    provider,
    profile: 'trabalho',
    authenticated: true,
    available: true,
    health: 'healthy',
    quota_view: {
      status: 'LIVE',
      fetched_at: new Date().toISOString(),
      model_groups: [{ windows: [{ kind: '5h', remaining }] }],
    },
    ...extra,
  }) as ProviderAccount;
const codex = account('codex', 62);
const claude = account('claude', 18);

describe('Accounts limits area', () => {
  let root: Root;
  let host: HTMLDivElement;
  const render = () => act(async () => root.render(<UsageSurface projectId="p1" />));
  const button = (text: string) =>
    [...host.querySelectorAll('button')].find((item) => item.textContent?.trim() === text)!;
  const click = (element: Element) =>
    act(async () => element.dispatchEvent(new MouseEvent('click', { bubbles: true })));

  beforeEach(async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.clearAllMocks();
    window.sessionStorage.clear();
    await i18n.changeLanguage('pt-BR');
    nexus.listResources.mockResolvedValue({ accounts: [claude, codex], policy: 'BALANCED' });
    nexus.recommendResources.mockResolvedValue({
      policy: 'BALANCED',
      explanation: '',
      recommended: { account: codex },
      candidates: null,
    } as unknown as RecommendationResult);
    nexus.listProviderInstallations.mockResolvedValue([{ id: 'codex', installed: true }]);
    nexus.getCostSummary.mockResolvedValue(null);
    nexus.getCapacityStatus.mockResolvedValue({ resources: null });
    nexus.getAllRuntimes.mockResolvedValue([
      { runtime_id: 'r', state: 'RUNNING', provider_id: 'codex', profile_id: 'trabalho' },
    ]);
    nexus.getAccountPreferences.mockRejectedValue(new Error('offline'));
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('says the best choice first and what is left in every account', async () => {
    await render();
    expect(host.querySelector('h2')?.textContent).toBe('Melhor escolha agora: codex, trabalho');
    const [first, second] = host.querySelectorAll('article');
    expect(first.textContent).toContain('62% livre');
    expect(first.textContent).toContain('1 sessão ativa');
    expect(second.textContent).toContain('Perto do limite');
    expect(second.querySelector('[role="progressbar"]')?.getAttribute('aria-valuenow')).toBe('18');
  });

  it('offers the login instead of a limit when the account is signed out', async () => {
    nexus.listResources.mockResolvedValue({
      accounts: [account('gemini', 90, { authenticated: false })],
    });
    await render();
    expect(host.querySelector('article')?.textContent).toContain('Precisa de login');
    expect(host.querySelector('article [role="progressbar"]')).toBeNull();
    expect(button('Entrar')).toBeDefined();
  });

  it('does not present a failed read as an empty list', async () => {
    nexus.listResources.mockRejectedValue(new Error('serviço parado'));
    await render();
    expect(host.querySelector('[role="alert"]')?.textContent).toContain('serviço parado');
    expect(host.textContent).not.toContain('Nenhuma conta de provedor');
  });

  it('keeps the import result on screen while the list reloads', async () => {
    nexus.importHostSessions.mockResolvedValue({ results: [] });
    await render();
    await click(button('Importar logins'));
    expect(nexus.listResources).toHaveBeenCalledTimes(2);
    expect(host.textContent).toContain('Importação concluída');
  });
  it('asks for the order again when the accounts are reloaded in the background', async () => {
    await render();
    const before = nexus.recommendResources.mock.calls.length;
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(nexus.recommendResources.mock.calls.length).toBe(before + 1);
  });
});
