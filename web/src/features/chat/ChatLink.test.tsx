// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import { ChatProjectChoice } from './ChatProjectChoice';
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

it('starts an empty conversation when the address asks for one, with the text already written', async () => {
  const onSession = vi.fn();
  const elsewhere = vi.fn();
  const turns = vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const render = (props: object) =>
    act(async () =>
      root.render(
        <ChatSurface
          projectId="prj"
          onSession={onSession}
          onOpenElsewhere={elsewhere}
          projects={[
            { id: 'prj', name: 'Loja' },
            { id: 'api', name: 'API' },
          ]}
          {...props}
        />,
      ),
    );
  await render({ sessionId: 'new', draft: 'Resuma os pedidos' });
  await act(async () => new Promise((resolve) => setTimeout(resolve, 20)));
  // The address goes back to the plain chat; what was written stays.
  expect(onSession).toHaveBeenCalledExactlyOnceWith('');
  await render({ sessionId: undefined, draft: undefined });
  expect(turns).not.toHaveBeenCalled();
  expect(host.querySelector('textarea')?.value).toBe('Resuma os pedidos');

  const project = host.querySelector<HTMLSelectElement>('[data-chat-project] select');
  expect(project?.value).toBe('prj');
  act(() => {
    if (project) project.value = 'api';
    project?.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(elsewhere).toHaveBeenCalledWith('api', 'new', 'Resuma os pedidos');
  act(() => root.unmount());
  host.remove();
});

it('takes a message that could not be sent along to the other project', async () => {
  vi.spyOn(nexus, 'createWorkspaceChatSession').mockRejectedValue(new Error('offline'));
  vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
  const elsewhere = vi.fn();
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  await act(async () =>
    root.render(
      <ChatSurface
        projectId="prj"
        sessionId="new"
        draft="Resuma os pedidos"
        onOpenElsewhere={elsewhere}
        projects={[
          { id: 'prj', name: 'Loja' },
          { id: 'api', name: 'API' },
        ]}
      />,
    ),
  );
  await act(async () => new Promise((resolve) => setTimeout(resolve, 20)));
  await act(async () => host.querySelector<HTMLButtonElement>('[aria-label="Enviar"]')?.click());
  await act(async () => new Promise((resolve) => setTimeout(resolve, 20)));
  expect(host.querySelector('textarea')?.value).toBe('');
  const project = host.querySelector<HTMLSelectElement>('[data-chat-project] select')!;
  act(() => {
    project.value = 'api';
    project.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(elsewhere).toHaveBeenCalledWith('api', 'new', 'Resuma os pedidos');
  act(() => root.unmount());
  host.remove();
});

it('goes through the projects with the arrow keys and opens the one chosen', () => {
  const onProject = vi.fn();
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const projects = ['a', 'b', 'c'].map((id) => ({ id, name: id }));
  act(() =>
    root.render(
      <ChatProjectChoice projectId="a" projects={projects} locked={false} onProject={onProject} />,
    ),
  );
  const select = host.querySelector('select')!;
  for (const next of ['b', 'c'])
    act(() => {
      select.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }));
      select.value = next;
      select.dispatchEvent(new Event('change', { bubbles: true }));
    });
  expect(onProject).not.toHaveBeenCalled();
  act(() => {
    select.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  });
  expect(onProject).toHaveBeenCalledExactlyOnceWith('c');
  act(() => root.unmount());
  host.remove();
});
