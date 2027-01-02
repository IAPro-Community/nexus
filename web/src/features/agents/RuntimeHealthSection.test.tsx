// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { nexus } from '../../nexus/api';
import { RuntimeHealthSection } from './RuntimeHealthSection';

vi.mock('../../nexus/api', () => ({ nexus: { getRuntimeHealth: vi.fn() } }));

const signal = (status: 'OK' | 'UNKNOWN' | 'ERROR', detail: string) => ({ status, detail });

describe('RuntimeHealthSection', () => {
  let root: Root;
  let host: HTMLDivElement;
  const render = () => act(async () => root.render(<RuntimeHealthSection runtimeId="r1" />));

  beforeEach(async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    await i18n.changeLanguage('pt-BR');
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.clearAllMocks();
  });

  it('explains each signal in the language of the person and keeps unknown as unknown', async () => {
    vi.mocked(nexus.getRuntimeHealth).mockResolvedValue({
      runtime_id: 'r1',
      lease: signal('UNKNOWN', 'no continuity lease recorded'),
      pty: signal('OK', 'terminal reported ready'),
      heartbeat: signal('OK', 'registry row updated 2s ago'),
      pid: signal('ERROR', 'provider pid 9 is gone'),
      provider_capability: signal('UNKNOWN', 'identity not recorded'),
    });
    await render();
    expect(nexus.getRuntimeHealth).toHaveBeenCalledWith('r1');
    const rows = [...host.querySelectorAll('li')].map((row) => row.textContent);
    expect(rows).toHaveLength(5);
    expect(rows[0]).toContain('Desconhecido');
    expect(rows[3]).toContain('Erro');
    expect(rows[3]).toContain(i18n.t('director.health.explain.pid.ERROR'));
    // What the server writes for its logs is not text for the screen.
    expect(host.textContent).not.toContain('provider pid 9 is gone');
  });

  it('says the diagnosis is unavailable instead of claiming health', async () => {
    vi.mocked(nexus.getRuntimeHealth).mockRejectedValue(new Error('runtime not found'));
    await render();
    expect(host.querySelectorAll('li')).toHaveLength(0);
    expect(host.textContent).toContain(i18n.t('director.health.unavailable'));
  });
});
