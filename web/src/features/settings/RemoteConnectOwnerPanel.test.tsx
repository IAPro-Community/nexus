// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';

const request = vi.hoisted(() => vi.fn());
vi.mock('../../nexus/api', () => ({ nexus: { remoteOwnerRequest: request } }));

import { RemoteConnectOwnerPanel } from './RemoteConnectOwnerPanel';

const origin = 'https://connect.example.test';
const id = 'a'.repeat(43);
const link = `${origin}/#rc1=${'b'.repeat(80)}`;
let pending: unknown[] = [];
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const button = (text: string) =>
  [...container.querySelectorAll('button')].find((item) => item.textContent?.includes(text));

beforeEach(async () => {
  vi.useFakeTimers();
  pending = [];
  request.mockImplementation(async (path: string) => {
    if (path.endsWith('state')) return { pairable: true, devices: [], pending };
    return { id, launcher_url: link, expires_at: Math.floor(Date.now() / 1000) + 120 };
  });
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
  await act(async () => root.render(<RemoteConnectOwnerPanel origin={origin} />));
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it('copies the invitation and hides it once a device uses it', async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  vi.stubGlobal('navigator', { clipboard: { writeText } });
  expect(button('Copiar link')).toBeUndefined();
  await act(async () => button('Conectar Dispositivo')!.click());
  await act(async () => button('Copiar link')!.click());
  expect(writeText).toHaveBeenCalledWith(link);
  expect(container.textContent).toContain('Link copiado');
  expect(container.innerHTML).not.toContain(link);

  pending = [
    {
      id,
      device_id: 'c'.repeat(43),
      requested_scope: 'viewer',
      verification_code: '123456',
      expires_at: Math.floor(Date.now() / 1000) + 120,
    },
  ];
  await act(async () => vi.advanceTimersByTimeAsync(2000));
  expect(button('Copiar link')).toBeUndefined();
  // The approval must not fall back to the English defaults of the SDK.
  expect(button('Recusar dispositivo')).toBeDefined();
  expect(button('Cancelar pareamento')).toBeDefined();
  expect(container.textContent).toContain('Dispositivo desconhecido · Acesso solicitado');
  expect(container.textContent).toContain('Nenhum dispositivo autorizado');
  expect(container.textContent).not.toMatch(/device|pairing|authorized/i);
});

it('hides an expired invitation and reports a refused copy', async () => {
  vi.stubGlobal('navigator', {
    clipboard: { writeText: vi.fn().mockRejectedValue(new Error('denied')) },
  });
  await act(async () => button('Conectar Dispositivo')!.click());
  await act(async () => button('Copiar link')!.click());
  expect(container.textContent).toContain('Não foi possível copiar o link');
  await act(async () => vi.advanceTimersByTimeAsync(125000));
  expect(button('Copiar link')).toBeUndefined();
});
