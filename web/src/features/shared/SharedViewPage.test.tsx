// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { SharedViewPage } from './SharedViewPage';

const view = {
  project_id: 'p',
  project_name: 'Loja',
  role: 'viewer',
  agents: [{ id: 'a1', name: 'Backend', role: 'developer', state: 'blocked' }],
  observations: [
    { id: 'c1', agent_id: 'a1', cost_kind: 'provider', cost_microusd: 1_500_000, duration_ms: 1 },
    { id: 'c2', agent_id: 'a1', cost_kind: 'unknown', duration_ms: 1 },
  ],
};

describe('SharedViewPage', () => {
  let root: Root;
  let host: HTMLDivElement;
  const fetchMock = vi.fn();
  const render = () => act(async () => root.render(<SharedViewPage />));

  beforeEach(async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.stubGlobal('fetch', fetchMock);
    await i18n.changeLanguage('pt-BR');
    window.location.hash = '#grant=abc&agent=a1';
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it('shows the agents and the known cost, saying what has no price', async () => {
    fetchMock.mockResolvedValue({ ok: true, status: 200, json: async () => view });
    await render();
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/shared/observations?grant=abc&agent_id=a1');
    expect(host.textContent).toContain('Loja');
    expect(host.textContent).toContain('Backend');
    expect(host.textContent).toContain('Espera uma pessoa');
    expect(host.textContent).toContain('1,50');
    expect(host.textContent).toContain('1 registro sem preço');
    expect(host.textContent).toContain('Desenvolvimento');
    expect(host.textContent).not.toContain('é parte do total');
  });

  it('does not present a cut ledger as the total', async () => {
    fetchMock.mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ ...view, truncated: true }),
    });
    await render();
    expect(host.textContent).toContain('é parte do total');
  });

  it('says that a revoked or expired link no longer works', async () => {
    fetchMock.mockResolvedValue({ ok: false, status: 403, json: async () => ({}) });
    await render();
    expect(host.querySelector('[role="alert"]')!.textContent).toContain('não vale mais');
  });
});
