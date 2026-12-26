// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../../i18n';

const request = vi.hoisted(() => vi.fn());
vi.mock('../../../nexus/api', () => ({ nexus: { remoteOwnerRequest: request } }));

import { RemoteDevicesCard } from './RemoteDevicesCard';
import { useRemoteOwner } from './useRemoteOwner';

const origin = 'https://connect.example.test';
const id = 'a'.repeat(43);
const deviceId = 'c'.repeat(43);
const link = `${origin}/#rc1=${'b'.repeat(80)}`;
const seconds = () => Math.floor(Date.now() / 1000);
let server: { pairable: boolean; devices: unknown[]; pending: unknown[] };
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

const Subject = () => (
  <RemoteDevicesCard owner={useRemoteOwner(origin)} origin={origin} connected />
);
const button = (text: string) =>
  [...document.querySelectorAll('button')].find((item) => item.textContent?.trim() === text);
const click = (text: string) => act(async () => button(text)!.click());
const wait = (ms: number) => act(async () => vi.advanceTimersByTimeAsync(ms));
const sent = (path: string) =>
  request.mock.calls.filter(([url]) => String(url).endsWith(path)).map(([, init]) => init.body);
const type = (selector: string, value: string) =>
  act(async () => {
    const input = document.querySelector<HTMLInputElement>(selector)!;
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input, value);
    input.dispatchEvent(new Event('input', { bubbles: true }));
  });
const asksToEnter = () => {
  server.pending = [
    {
      id,
      device_id: deviceId,
      requested_scope: 'viewer',
      verification_code: '123456',
      expires_at: seconds() + 120,
    },
  ];
};

beforeEach(async () => {
  vi.useFakeTimers();
  server = { pairable: true, devices: [], pending: [] };
  request.mockImplementation(async (path: string) => {
    if (path.endsWith('state')) return structuredClone(server);
    if (path.endsWith('offer')) return { id, launcher_url: link, expires_at: seconds() + 120 };
    return { accepted: true };
  });
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
  await act(async () => root.render(<Subject />));
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

it('pairs a device from the permission to the confirmation', async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  vi.stubGlobal('navigator', { clipboard: { writeText } });
  await click('Adicionar dispositivo');
  await click('Gerar código');
  await click('Copiar link de pareamento');
  expect(writeText).toHaveBeenCalledWith(link);
  expect(document.body.innerHTML).not.toContain(link);

  asksToEnter();
  await wait(1500);
  // The comparison must be made on the phone, so the number is not given away.
  expect(document.body.textContent).not.toContain('123456');
  await type('input[inputmode="numeric"]', '123455');
  expect(document.body.textContent).toContain('O número é diferente');
  expect(button('Aprovar')!.disabled).toBe(true);
  await type('input[inputmode="numeric"]', '123456');
  server.pending = [];
  await click('Aprovar');
  expect(sent('decision')[0]).toContain('"compared_code":"123456"');

  server.devices = [{ id: deviceId, label: 'Meu celular', scope: 'viewer', created_at: seconds() }];
  await wait(1500);
  expect(document.body.textContent).toContain('Meu celular já pode entrar');
  await click('Concluir');
  expect(container.textContent).toContain('Somente leitura');
});

it('cancels the invitation when the window closes', async () => {
  await click('Adicionar dispositivo');
  await click('Gerar código');
  await act(async () =>
    document.querySelector<HTMLButtonElement>('[role="dialog"] header button')!.click(),
  );
  expect(sent('cancel')).toEqual([JSON.stringify({ id })]);
});

it('explains an expired code and survives one lost poll', async () => {
  await click('Adicionar dispositivo');
  await click('Gerar código');
  request.mockRejectedValueOnce(new Error('network'));
  await wait(1500);
  expect(button('Copiar link de pareamento')).toBeDefined();
  await wait(125000);
  expect(document.body.textContent).toContain('O código expirou');
  expect(button('Gerar código')).toBeDefined();
});

it('calls attention to a waiting device after a page reload', async () => {
  asksToEnter();
  await wait(1500);
  expect(container.textContent).toContain('Um dispositivo quer entrar');
  await click('Conferir');
  await click('Recusar');
  expect(sent('decision')[0]).toContain('"approve":false');
});

it('confirms before removing a device', async () => {
  server.devices = [{ id: deviceId, label: 'Tablet', scope: 'controller', created_at: 1 }];
  await wait(1500);
  await click('Remover');
  expect(sent('revoke')).toHaveLength(0);
  await act(async () =>
    [...document.querySelectorAll<HTMLButtonElement>('[role="alertdialog"] button')]
      .find((item) => item.textContent === 'Remover')!
      .click(),
  );
  expect(sent('revoke')).toEqual([JSON.stringify({ device_id: deviceId })]);
});
