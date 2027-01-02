// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import './i18n';
import { NexPresenceApp } from './NexPresenceApp';
import { defaultPlatformCapabilities, defaultPresenceState } from './nexV2Client';

// The native shell (tray menu) changes Go state and resizes the window on its
// own. The page has to follow, or it draws the avatar inside a bar-sized window.
const shell = vi.hoisted(() => ({
  state: null as unknown,
  panelOpen: false,
  calls: [] as [string, ...unknown[]][],
  requests: [] as { path: string; body: unknown }[],
  hud: {} as object,
  desktopOpen: true,
  listeners: new Map<string, (event?: { data?: unknown }) => void>(),
}));

const rig = vi.hoisted(() => ({
  acts: [] as string[],
  situations: [] as Record<string, unknown>[],
}));

vi.mock('../platform/wailsHost', () => ({ isDesktopApp: () => true }));
vi.mock('./nexTransport', () => ({
  callController: async (method: string, ...args: unknown[]) => {
    shell.calls.push([method, ...args]);
    if (method === 'GetPresenceState') return shell.state;
    if (method === 'GetCapabilities') return defaultPlatformCapabilities();
    if (method === 'GetPanelOpen') return shell.panelOpen;
    if (method === 'GetSettingsOpen') return false;
    if (['Hush', 'SetDisplayMode', 'SetDoNotDisturb'].includes(method)) return shell.state;
    return null;
  },
  authedFetch: async (path: string, init?: { body?: string }) => {
    if (init?.body) shell.requests.push({ path, body: JSON.parse(init.body) });
    if (path === '/api/v1/desktop/commands')
      return new Response('{}', { status: shell.desktopOpen ? 200 : 409 });
    if (path === '/api/v1/hud') return Response.json({ enabled: true, state: shell.hud });
    return new Response('{}', { status: 200 });
  },
  ensureNexCoreConnection: async () => ({ ok: true }),
}));
vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: (name: string, listener: (event?: { data?: unknown }) => void) => {
      shell.listeners.set(name, listener);
      return () => shell.listeners.delete(name);
    },
  },
}));
vi.mock('./motion/nexRigCanvas', () => ({
  NexRigCanvas: class {
    now = 0;
    brain = {
      react: (act: string) => rig.acts.push(act),
      look() {},
      leave() {},
      poke() {},
      stroke() {},
      grab() {},
      drop() {},
    };
    constructor(_: HTMLCanvasElement, options: { onReady?: () => void }) {
      this.ready = options.onReady;
    }
    ready?: () => void;
    async load() {
      this.ready?.();
    }
    resize() {}
    sway() {}
    setSituation(situation: object, animated: boolean) {
      rig.situations.push({ ...situation, animated });
    }
    getMetrics() {
      return null;
    }
    destroy() {}
  },
}));

let root: Root;
let host: HTMLDivElement;
const avatar = () => host.querySelector('[data-nex-behavior]');

beforeEach(() => {
  window.localStorage.clear();
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  // No quiet hours: the result must not depend on when the tests run.
  shell.state = { ...defaultPresenceState(), quietStart: '00:00', quietEnd: '00:00' };
  shell.hud = {};
  shell.desktopOpen = true;
  shell.calls.length = 0;
  shell.requests.length = 0;
  rig.acts.length = 0;
  rig.situations.length = 0;
  shell.panelOpen = false;
  shell.listeners.clear();
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
});

it('drops the avatar when the tray switches the open window to bar only', async () => {
  await act(async () => root.render(<NexPresenceApp />));
  await vi.waitFor(() => expect(shell.listeners.has('nexus:nex-shell-changed')).toBe(true));
  expect(avatar()).not.toBeNull();

  shell.state = { ...defaultPresenceState(), showAvatar: false, compactBar: true };
  await act(async () => shell.listeners.get('nexus:nex-shell-changed')!());

  await vi.waitFor(() => expect(avatar()).toBeNull());
});

it('opens the panel when the tray asked for it before the window existed', async () => {
  shell.panelOpen = true;
  await act(async () => root.render(<NexPresenceApp />));

  await vi.waitFor(() => expect(host.querySelector('[aria-expanded="true"]')).not.toBeNull());
});

const waitingSession = (fingerprint = 'q1', reason = 'QUESTION') => ({
  runtime_id: '01RUNTIME',
  provider: 'claude',
  project_id: 'p1',
  project_name: 'loja',
  reason,
  prompt_kind: 'input',
  fingerprint,
  updated_at: '',
});
const press = (selector: string, type = 'click') =>
  act(async () => {
    const target = host.querySelector(selector);
    if (!target) throw new Error(`missing ${selector}`);
    target.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true }));
  });
const nexButton = '[aria-expanded]';
const desktopRequests = () =>
  shell.requests.filter((r) => r.path === '/api/v1/desktop/commands').map((r) => r.body);
const factsChanged = (hud: object) =>
  act(async () => {
    shell.hud = hud;
    shell.listeners.get('nexus:nex-facts-changed')!();
  });
const start = async (hud: object = {}) => {
  shell.hud = hud;
  await act(async () => root.render(<NexPresenceApp />));
  await vi.waitFor(() => expect(shell.listeners.has('nexus:nex-facts-changed')).toBe(true));
};

it('opens the quick card on click, sends the question to the chat and closes with Escape', async () => {
  await start();
  await press(nexButton);
  await vi.waitFor(() => expect(host.querySelector('[data-nex-card]')).not.toBeNull());
  expect(shell.calls).toContainEqual(['SetCardOpen', true]);
  expect(document.activeElement).toBe(host.querySelector('[data-nex-card-input]'));
  expect(rig.situations.at(-1)).toMatchObject({ listening: true });

  await act(async () => {
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }));
  });
  expect(host.querySelector('[data-nex-card]')).toBeNull();
  expect(shell.calls).toContainEqual(['SetCardOpen', false]);
  await vi.waitFor(() => expect(document.activeElement).toBe(host.querySelector(nexButton)));
});

it('opens the session that waits, straight from the bubble', async () => {
  await start({ runtime_attention: [waitingSession()] });
  await vi.waitFor(() => expect(host.querySelector('[data-nex-bubble-open]')).not.toBeNull());
  await press('[data-nex-bubble-open]');
  expect(desktopRequests()).toEqual([{ action: 'open-runtime', runtime_id: '01RUNTIME' }]);
  await vi.waitFor(() => expect(host.querySelector('[data-nex-bubble-open]')).toBeNull());
});

it('says so when the Desktop window is closed', async () => {
  shell.desktopOpen = false;
  await start({ runtime_attention: [waitingSession()] });
  await vi.waitFor(() => expect(host.querySelector('[data-nex-bubble-open]')).not.toBeNull());
  await press('[data-nex-bubble-open]');
  await vi.waitFor(() =>
    expect(host.querySelector('[data-nex-speech="notice"]')?.textContent).toContain(
      'Abra o Nexus Desktop',
    ),
  );
});

it('reacts once to a finished turn, and not to what was there before it arrived', async () => {
  const before = waitingSession('old', 'TASK_COMPLETED');
  await start({ runtime_finished: [before] });
  await vi.waitFor(() => expect(host.querySelector('[data-nex-bubble-open]')).not.toBeNull());
  expect(rig.acts).toEqual([]);
  const now = { runtime_finished: [before, waitingSession('new', 'TASK_COMPLETED')] };
  await factsChanged(now);
  await vi.waitFor(() => expect(rig.acts).toEqual(['finish']));
  await factsChanged(now);
  await factsChanged({ ...now });
  expect(rig.acts).toEqual(['finish']);
});

it('shows no bubble in quiet hours but keeps the count on Nex', async () => {
  shell.state = { ...defaultPresenceState(), hushUntil: Date.now() + 60_000 };
  await start({ runtime_attention: [waitingSession()] });
  await vi.waitFor(() => expect(host.querySelector('[data-nex-avatar-badge]')).not.toBeNull());
  expect(host.querySelector('[data-nex-bubble-open]')).toBeNull();
  expect(shell.requests).toContainEqual({
    path: '/api/v1/nex/hub-status',
    body: { can_notify: true, do_not_disturb: true, reason: 'nex_dnd' },
  });
});

it('hushes for an hour from the context menu', async () => {
  await start();
  await press(nexButton, 'contextmenu');
  await vi.waitFor(() => expect(host.querySelector('[data-nex-menu]')).not.toBeNull());
  await press('[data-nex-menu-hush]');
  expect(shell.calls).toContainEqual(['Hush', 60]);
  expect(host.querySelector('[data-nex-menu]')).toBeNull();
});

it('walks in the direction the native window reports and waits for the mouse', async () => {
  await start();
  await act(async () => shell.listeners.get('nexus:nex-stroll')!({ data: -1 }));
  expect(rig.situations.at(-1)).toMatchObject({ strolling: -1 });
  await act(async () => shell.listeners.get('nexus:nex-stroll')!({ data: 0 }));
  expect(rig.situations.at(-1)).toMatchObject({ strolling: 0 });
});

it('tells the window once that it was drawn at the new size', async () => {
  await start({});
  const painted = () => shell.calls.filter(([method]) => method === 'SurfacePainted').length;
  expect(painted()).toBe(0);
  window.dispatchEvent(new Event('resize'));
  window.dispatchEvent(new Event('resize'));
  await vi.waitFor(() => expect(painted()).toBe(1));
  await new Promise((done) => window.setTimeout(done, 60));
  expect(painted()).toBe(1);
});
