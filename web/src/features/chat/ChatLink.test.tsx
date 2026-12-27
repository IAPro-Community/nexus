// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import { ChatSurface } from './ChatSurface';

const session = (id: string) => ({ id, project_id: 'prj', title: id }) as never;

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  Element.prototype.scrollTo ??= () => undefined;
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
  vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('recent')]);
  vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
  vi.spyOn(nexus, 'listResources').mockResolvedValue({ accounts: [] } as never);
  vi.spyOn(nexus, 'resolveWorkspaceChatResource').mockResolvedValue(null as never);
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

const open = async (id: string) => {
  const turns = vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  await act(async () => root.render(<ChatSurface projectId="prj" sessionId={id} />));
  await act(async () => new Promise((resolve) => setTimeout(resolve, 20)));
  const opened = turns.mock.calls.map((call) => call[1]);
  act(() => root.unmount());
  host.remove();
  return opened;
};

it('opens a linked conversation older than the list, never another one in its place', async () => {
  vi.spyOn(nexus, 'getWorkspaceChatSession').mockResolvedValue(session('old'));
  expect(new Set(await open('old'))).toEqual(new Set(['old']));
});

it('falls back to the most recent one only when the linked one is gone', async () => {
  vi.spyOn(nexus, 'getWorkspaceChatSession').mockRejectedValue(new Error('404'));
  expect(new Set(await open('gone'))).toEqual(new Set(['recent']));
});
