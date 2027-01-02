// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import { WelcomeModal } from './WelcomeModal';
import { ProjectHub } from '../../features/projects/ProjectHub';
import { DirectSessionLauncher } from '../../features/work/DirectSessionLauncher';
import { setPlatformBridge, WebBridge } from '../../platform';
import { setWailsV3InvokerForTests } from '../../platform/wailsV3';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const originalClipboard = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
const button = (label: string) => {
  const match = Array.from(document.querySelectorAll('button')).find(
    (element) => element.textContent?.trim() === label,
  );
  if (!match) throw new Error(`Missing button: ${label}`);
  return match;
};

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  vi.spyOn(nexus, 'getSystemUpdates').mockImplementation(() => new Promise(() => {}));
  vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
});

afterEach(async () => {
  await act(async () => root.unmount());
  container.remove();
  window.localStorage.clear();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  if (originalClipboard) {
    Object.defineProperty(navigator, 'clipboard', originalClipboard);
  } else {
    Reflect.deleteProperty(navigator, 'clipboard');
  }
});

describe('local first run', () => {
  it('leads with the three-step guide and can be left without an AI', async () => {
    const close = vi.fn();
    const chooseFolder = vi.fn();
    const importSessions = vi.spyOn(nexus, 'importHostSessions');
    await act(async () =>
      root.render(<WelcomeModal open onClose={close} onChooseFolder={chooseFolder} />),
    );
    expect(document.querySelectorAll('[role="tab"]')).toHaveLength(0);
    expect(document.body.textContent).not.toContain('Iniciar Tour Interativo');
    expect(button('Avançar').disabled).toBe(true);
    await act(async () => button('Procurar pasta').click());
    expect(chooseFolder).toHaveBeenCalledOnce();
    await act(async () => button('Continuar sem IA').click());
    expect(close).toHaveBeenCalledOnce();
    expect(importSessions).not.toHaveBeenCalled();
  });

  it('offers the workspace tour only when a project supports it', async () => {
    const tour = vi.fn();
    await act(async () => root.render(<WelcomeModal open onClose={vi.fn()} onStartTour={tour} />));
    await act(async () => button('Iniciar Tour Interativo').click());
    expect(tour).toHaveBeenCalledOnce();
  });

  it('shows the friendly local address and lets Desktop opt into login startup', async () => {
    const calls: Array<{ method: string; args: unknown[] }> = [];
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    });
    setWailsV3InvokerForTests(async (method, ...args) => {
      calls.push({ method, args });
      if (method.endsWith('.App.GetBootstrapInfo')) {
        return { serverUrl: 'http://127.0.0.1:13000', sessionToken: 'session', csrfToken: 'csrf' };
      }
      if (method.endsWith('.App.GetCapabilities')) return { autoStart: true };
      if (method.endsWith('.App.GetDesktopAutoStartEnabled')) return false;
      return undefined;
    });

    await act(async () => root.render(<WelcomeModal open onClose={vi.fn()} />));
    expect(
      document.querySelector<HTMLAnchorElement>('[data-tour="welcome-local-address"] a')?.href,
    ).toBe('http://nexus.localhost:13000/');
    expect(document.querySelector('[data-tour="welcome-local-setup"]')).not.toBeNull();
    await act(async () => button('Copiar').click());
    expect(writeText).toHaveBeenCalledWith('http://nexus.localhost:13000');
    expect(button('Copiado')).toBeTruthy();
    const startup = document.querySelector<HTMLButtonElement>('[role="switch"]');
    expect(startup).not.toBeNull();
    await act(async () => startup?.click());
    expect(calls.some((call) => call.method.endsWith('.App.SetDesktopAutoStartEnabled'))).toBe(
      true,
    );
  });

  it('keeps the local address available when clipboard access is denied', async () => {
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText: vi.fn().mockRejectedValue(new Error('denied')) },
    });
    setWailsV3InvokerForTests(async (method) => {
      if (method.endsWith('.App.GetBootstrapInfo')) {
        return { serverUrl: 'http://127.0.0.1:13000', sessionToken: 'session', csrfToken: 'csrf' };
      }
      if (method.endsWith('.App.GetCapabilities')) return { autoStart: false };
      return undefined;
    });

    await act(async () => root.render(<WelcomeModal open onClose={vi.fn()} />));
    await act(async () => button('Copiar').click());

    expect(document.body.textContent).toContain('nexus.localhost:13000');
    expect(document.body.querySelector('[role="alert"]')?.textContent).toContain(
      'Não foi possível copiar o endereço',
    );
  });

  it('shares a single detection and propagates guide retries to the Hub independently of doctor', async () => {
    vi.spyOn(nexus, 'getSystemDoctor').mockImplementation(() => new Promise(() => {}));
    vi.mocked(nexus.listProviderInstallations).mockRejectedValueOnce(new Error('offline'));
    await act(async () =>
      root.render(
        <ProjectHub onCreated={vi.fn()}>
          <WelcomeModal open onClose={vi.fn()} project={{ name: 'Demo', path: '/demo' }} />
        </ProjectHub>,
      ),
    );
    const hub = container.querySelector('[data-testid="project-hub-readiness"]');
    expect(nexus.listProviderInstallations).toHaveBeenCalledOnce();
    expect(hub?.textContent).toContain('Não foi possível verificar os provedores');
    const retry = Array.from(
      document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button'),
    ).find((node) => node.textContent?.includes('Verificar novamente'));
    if (!retry) throw new Error('Guide retry missing');
    await act(async () => retry.click());
    expect(nexus.listProviderInstallations).toHaveBeenCalledTimes(2);
    expect(hub?.textContent).toContain('Nenhum provedor de IA detectado');
    expect(nexus.getSystemDoctor).toHaveBeenCalledOnce();
  });

  it('opens the folder picked from the guide as a project right away', async () => {
    vi.spyOn(nexus, 'getSystemDoctor').mockRejectedValue(new Error('offline'));
    const create = vi
      .spyOn(nexus, 'createProject')
      .mockResolvedValue({ id: 'p1' } as Awaited<ReturnType<typeof nexus.createProject>>);
    const bridge = new WebBridge();
    const picker = new WebBridge();
    picker.getCapabilities = () => ({ ...bridge.getCapabilities(), folderPicker: true });
    picker.selectDirectory = async () => '/home/ana/loja';
    setPlatformBridge(picker);
    onTestFinished(() => setPlatformBridge(bridge));
    const created = vi.fn();
    await act(async () => root.render(<ProjectHub onCreated={created} />));
    await act(async () => {
      window.dispatchEvent(new CustomEvent('nexus:choose-project-folder'));
    });
    expect(create).toHaveBeenCalledWith('/home/ana/loja', 'loja');
    expect(created).toHaveBeenCalledOnce();
  });

  it('retains the invalid folder, announces a localised correction, and lets the user edit', async () => {
    vi.spyOn(nexus, 'getSystemDoctor').mockRejectedValue(new Error('offline'));
    vi.spyOn(nexus, 'createProject').mockRejectedValue(new Error('invalid project path: /example'));
    await act(async () => root.render(<ProjectHub onCreated={vi.fn()} />));
    const field = container.querySelector<HTMLInputElement>('main input');
    if (!field) throw new Error('Project path field missing');
    const change = async (value: string) =>
      act(async () => {
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(
          field,
          value,
        );
        field.dispatchEvent(new Event('input', { bubbles: true }));
      });
    await change('/example');
    await act(async () => {
      field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    });
    expect(field.value).toBe('/example');
    expect(field.getAttribute('aria-invalid')).toBe('true');
    expect(container.querySelector('[role="alert"]')?.textContent).toContain(
      'Não foi possível abrir a pasta',
    );
    await change('/other');
    expect(container.querySelector('[role="alert"]')).toBeNull();
    expect(field.hasAttribute('aria-invalid')).toBe(false);
  });

  it('distinguishes unavailable from empty accounts and preserves the prompt while retrying', async () => {
    vi.spyOn(nexus, 'listResources')
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValue({ accounts: [], policy: '' });
    vi.spyOn(nexus, 'recommendResources').mockRejectedValue(new Error('offline'));
    const project = {
      id: 'demo',
      name: 'Demo',
      slug: 'demo',
      canonical_path: '/demo',
      repo_remote: '',
      repo_url: '',
      default_branch: '',
      maestro_mode: 'OFF',
      resource_policy: '',
      default_isolation: '',
      settings: '',
      created_at: '',
      updated_at: '',
    } as const;
    const started = vi.fn();
    await act(async () =>
      root.render(
        <DirectSessionLauncher
          open
          project={project}
          request={{ mode: 'direct', prompt: 'draft' }}
          onClose={vi.fn()}
          onStarted={started}
          refreshAgents={vi.fn()}
        />,
      ),
    );
    const body = document.querySelector('[role="dialog"]');
    expect(body?.textContent).toContain('Não foi possível consultar as contas');
    expect(body?.textContent).not.toContain('Nenhuma conta de IA utilizável');
    await act(async () => button('Verificar novamente').click());
    expect(body?.textContent).toContain('Nenhuma conta de IA utilizável');
    expect(body?.textContent).toContain('Terminal do Projeto');
    expect(body?.textContent).toContain('draft');
    expect(body?.textContent).not.toContain('Escolha uma conta');
    expect(body?.querySelector('input,select')).toBeNull();
    expect(started).not.toHaveBeenCalled();
  });
});
