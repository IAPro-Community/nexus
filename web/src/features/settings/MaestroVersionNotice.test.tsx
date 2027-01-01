// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';

const api = vi.hoisted(() => ({ getSystemUpdates: vi.fn(), performSystemUpdate: vi.fn() }));
vi.mock('../../nexus/api', () => ({ nexus: api }));

import { MaestroVersionNotice } from './MaestroVersionNotice';

const info = (over: object) => ({
  nexus_version: '1.1.0',
  maestro_available: true,
  maestro_installable: true,
  maestro_version: '1.1.1',
  maestro_version_status: 'detected',
  maestro_latest_version: '1.1.1',
  maestro_minimum_version: '1.1.0',
  update_available: false,
  ...over,
});
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const mount = () => act(async () => root.render(<MaestroVersionNotice />));
const button = (name: string) =>
  [...document.querySelectorAll('button')].find((item) => item.textContent?.trim() === name);

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
});
afterEach(() => {
  act(() => root.unmount());
  document.body.innerHTML = '';
  vi.unstubAllGlobals();
});

describe('MaestroVersionNotice', () => {
  it('stays out of the way when Maestro is current', async () => {
    api.getSystemUpdates.mockResolvedValue(info({}));
    await mount();
    expect(container.textContent).toBe('');
  });

  it('offers to install a missing Maestro', async () => {
    api.getSystemUpdates.mockResolvedValue(
      info({ maestro_available: false, maestro_version_status: 'missing' }),
    );
    await mount();
    expect(button('Instalar Maestro')).toBeDefined();
  });

  it('updates and says what happened', async () => {
    api.getSystemUpdates.mockResolvedValue(
      info({ update_available: true, maestro_latest_version: '1.2.0' }),
    );
    api.performSystemUpdate.mockResolvedValue({
      maestro_updated: true,
      maestro_version: '1.2.0',
      nexus_version: '1.1.0',
    });
    await mount();
    expect(container.textContent).toContain('1.2.0');
    await act(async () => button('Atualizar Maestro')!.click());
    expect(api.performSystemUpdate).toHaveBeenCalled();
    expect(container.textContent).toContain('Maestro v1.2.0 instalado.');
  });

  it('does not call a failed reading a failed installation', async () => {
    api.getSystemUpdates.mockRejectedValue(new Error('sem rede'));
    await mount();
    expect(container.textContent).toContain('Não foi possível verificar se há versão nova');
    expect(container.textContent).not.toContain('não foi instalado');
  });
});
