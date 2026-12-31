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
  listeners: new Map<string, () => void>(),
}));

vi.mock('../platform/wailsHost', () => ({ isDesktopApp: () => true }));
vi.mock('./nexTransport', () => ({
  callController: async (method: string) => {
    if (method === 'GetPresenceState') return shell.state;
    if (method === 'GetCapabilities') return defaultPlatformCapabilities();
    if (method === 'GetPanelOpen') return shell.panelOpen;
    if (method === 'GetSettingsOpen') return false;
    return null;
  },
  authedFetch: async () => new Response('{}', { status: 200 }),
  ensureNexCoreConnection: async () => ({ ok: true }),
}));
vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: (name: string, listener: () => void) => {
      shell.listeners.set(name, listener);
      return () => shell.listeners.delete(name);
    },
  },
}));
vi.mock('./motion/nexRigCanvas', () => ({
  NexRigCanvas: class {
    async load() {}
    resize() {}
    updatePresentation() {}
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
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  shell.state = defaultPresenceState();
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

  await vi.waitFor(() => expect(host.querySelector('[data-nex-quick-settings]')).toBeNull());
});
