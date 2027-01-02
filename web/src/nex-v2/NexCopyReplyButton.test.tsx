// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import './i18n';
import { NexCopyReplyButton } from './NexCopyReplyButton';

const originalClipboard = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
afterEach(() => {
  if (originalClipboard) Object.defineProperty(navigator, 'clipboard', originalClipboard);
  else Reflect.deleteProperty(navigator, 'clipboard');
  vi.restoreAllMocks();
});

it('copies only the requested response and announces success', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  await act(async () => root.render(<NexCopyReplyButton text="Resposta **selecionada**" />));
  const button = host.querySelector<HTMLButtonElement>('[data-nex-chat-copy]');
  expect(button?.textContent).toContain('Copiar resposta');
  await act(async () => button?.click());
  expect(writeText).toHaveBeenCalledExactlyOnceWith('Resposta **selecionada**');
  expect(host.querySelector('[role="status"]')?.textContent).toBe('Resposta copiada');
  await act(async () => root.unmount());
  host.remove();
});

it.each([undefined, { writeText: vi.fn().mockRejectedValue(new Error('denied')) }])(
  'reports a failed clipboard operation without claiming success',
  async (clipboard) => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: clipboard });
    const host = document.body.appendChild(document.createElement('div'));
    const root = createRoot(host);
    await act(async () => root.render(<NexCopyReplyButton text="Resposta" />));
    await act(async () => host.querySelector<HTMLButtonElement>('[data-nex-chat-copy]')?.click());
    expect(host.querySelector('[role="status"]')?.textContent).toContain('Não foi possível copiar');
    expect(host.textContent).not.toContain('Resposta copiada');
    await act(async () => root.unmount());
    host.remove();
  },
);
