// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { Agent, ProfileInfo, ProviderInfo, RuntimeSession } from '../../types';

const nexusApi = vi.hoisted(() => ({
  getAgent: vi.fn(),
  startAgent: vi.fn(),
  getTelemetryStats: vi.fn(),
  getTelemetryHistory: vi.fn(),
}));
const api = vi.hoisted(() => ({
  accountHandoff: vi.fn(),
  contextContinue: vi.fn(),
  stopRuntime: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus: nexusApi }));
vi.mock('../../api', () => ({ api, request: async () => ({ role: 'controller' }) }));
vi.mock('sonner', () => ({ toast: { info: vi.fn(), success: vi.fn(), error: vi.fn() } }));
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));

import { SessionsSurface } from './SessionsSurface';

const agent = { id: 'a1', name: 'Backend', current_revision_id: 'r1' } as Agent;
const detail = {
  agent,
  generations: [
    {
      id: 'g1',
      runtime_id: 'rt1',
      provider: 'codex',
      profile: 'work',
      provider_session: 'conv-1',
      started_at: '2026-01-01T10:00:00Z',
    },
  ],
  revisions: [{ id: 'r1', config: '{"provider":"codex","profile":"work"}' }],
};
const runtime = (over: Partial<RuntimeSession>) =>
  ({
    runtime_id: 'rt1',
    agent_id: 'a1',
    provider_id: 'codex',
    profile_id: 'work',
    workspace: '/work/shop',
    state: 'RUNNING',
    ...over,
  }) as RuntimeSession;
const profiles = [
  { provider: 'codex', name: 'work' },
  { provider: 'codex', name: 'home', account_email: 'b@example.test' },
  { provider: 'claude', name: 'main' },
] as ProfileInfo[];
const providers = [
  { id: 'codex', installed: true },
  { id: 'claude', installed: true },
] as ProviderInfo[];

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const onRuntimeTerminal = vi.fn();
const refresh = vi.fn(() => Promise.resolve());
const mount = (runtimes: RuntimeSession[]) =>
  act(async () =>
    root.render(
      <SessionsSurface
        projectId="p1"
        agents={[agent]}
        runtimes={runtimes}
        runtimesLoaded
        providers={providers}
        profiles={profiles}
        refresh={refresh}
        onTerminal={vi.fn()}
        onRuntimeTerminal={onRuntimeTerminal}
      />,
    ),
  );
const named = (name: string) =>
  [...document.body.querySelectorAll<HTMLElement>('button, [role="menuitem"]')].find(
    (item) => item.getAttribute('aria-label') === name || item.textContent?.trim() === name,
  );
const click = (name: string) => act(async () => named(name)!.click());
const openMenu = (name: string) =>
  act(async () => {
    named(name)!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  });

beforeEach(() => {
  vi.clearAllMocks();
  nexusApi.getAgent.mockResolvedValue(detail);
  api.accountHandoff.mockResolvedValue({});
  api.contextContinue.mockResolvedValue({});
  api.stopRuntime.mockResolvedValue({});
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  document.body.innerHTML = '';
});

describe('moving a session', () => {
  it('switches the account of a running agent', async () => {
    await mount([runtime({})]);
    await openMenu('Mais ações de Backend');
    await click('Trocar de conta');
    await click('Trocar');
    expect(api.accountHandoff).toHaveBeenCalledWith('rt1', 'codex:home');
    expect(refresh).toHaveBeenCalled();
  });

  it('continues in another AI and says a new session begins', async () => {
    await mount([runtime({ state: 'STOPPED' })]);
    await openMenu('Mais ações de Backend');
    expect(named('Trocar de conta')).toBeUndefined();
    await click('Continuar em outra IA');
    expect(document.body.textContent).toContain('começa uma sessão nova');
    await click('Continuar');
    expect(api.contextContinue).toHaveBeenCalledWith('rt1', 'claude', 'main');
  });

  it('keeps the dialog open with the reason when the change fails', async () => {
    api.accountHandoff.mockRejectedValue(new Error('conta sem limite'));
    await mount([runtime({})]);
    await openMenu('Mais ações de Backend');
    await click('Trocar de conta');
    await click('Trocar');
    expect(document.body.querySelector('[role="alert"]')?.textContent).toContain(
      'conta sem limite',
    );
  });

  it('lists what runs outside an agent, with its terminal and a stop', async () => {
    const loose = runtime({ runtime_id: 'rt9', agent_id: undefined, title: 'nx codex' });
    const shell = runtime({ runtime_id: 'sh', agent_id: undefined, provider_id: 'shell' });
    await mount([loose, shell]);
    expect(container.textContent).toContain('Abertas fora de um agente');
    expect(container.textContent).not.toContain('shell');
    await click('Abrir o terminal de nx codex');
    expect(onRuntimeTerminal).toHaveBeenCalledWith(loose);
    await openMenu('Mais ações de nx codex');
    await click('Parar');
    expect(api.stopRuntime).not.toHaveBeenCalled();
    await click('Parar processo');
    expect(api.stopRuntime).toHaveBeenCalledWith('rt9');
  });
});
