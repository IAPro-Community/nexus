// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { nexus, type WorkspaceChatSession } from '../../nexus/api';
import { ChatSurface } from './ChatSurface';

const NOW = '2026-12-26T20:00:00Z';

const makeSession = (
  id: string,
  title: string,
  patch?: Partial<WorkspaceChatSession>,
): WorkspaceChatSession => ({
  id,
  project_id: 'prj_ctrl',
  title,
  provider: '',
  status: 'READY',
  created_at: NOW,
  updated_at: NOW,
  ...patch,
});

let host: HTMLDivElement;
let root: Root;

const flush = async () => {
  await act(async () => {
    for (let i = 0; i < 6; i += 1) await Promise.resolve();
    await new Promise((resolve) => setTimeout(resolve, 10));
  });
};

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: false,
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
  Element.prototype.scrollTo = (() => undefined) as typeof Element.prototype.scrollTo;
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});

afterEach(async () => {
  await act(async () => {
    root.unmount();
  });
  host.remove();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('Chat per-conversation controls', () => {
  it('keeps provider, account, model and mode isolated per conversation when switching threads', async () => {
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([
      { id: 'codex', display_name: 'Codex', installed: true },
      { id: 'claude', display_name: 'Claude', installed: true },
    ] as never);
    vi.spyOn(nexus, 'listResources').mockResolvedValue({
      accounts: [
        {
          provider: 'codex',
          profile: 'work',
          display_name: 'Codex work',
          availability: 'AVAILABLE',
        },
        {
          provider: 'claude',
          profile: 'personal',
          display_name: 'Claude personal',
          availability: 'AVAILABLE',
        },
      ],
      policy: 'BALANCED',
    } as never);
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      makeSession('s_a', 'Conversa A', {
        provider: 'codex',
        profile: 'work',
        model: 'gpt-5-codex',
        execution_mode: 'YOLO',
      } as Partial<WorkspaceChatSession>),
      makeSession('s_b', 'Conversa B', {
        provider: 'claude',
        profile: 'personal',
        model: 'claude-sonnet-4-6',
        execution_mode: 'SAFE',
      } as Partial<WorkspaceChatSession>),
    ]);
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);

    await act(async () => {
      root.render(<ChatSurface projectId="prj_ctrl" />);
    });
    await flush();

    const getSelect = (label: string) =>
      [...host.querySelectorAll('select')].find((el) => el.getAttribute('aria-label') === label) as
        HTMLSelectElement | undefined;

    expect(getSelect('Agente da próxima mensagem')?.value).toBe('codex');
    expect(getSelect('Conta desta conversa')?.value).toBe('work');
    expect(getSelect('Modo de execução')?.value).toBe('YOLO');

    // Switch to Conversa B — none of A's controls may leak into B.
    const btnB = [...host.querySelectorAll('button')].find((b) =>
      b.textContent?.includes('Conversa B'),
    );
    expect(btnB).toBeDefined();
    await act(async () => {
      btnB!.click();
    });
    await flush();

    expect(getSelect('Agente da próxima mensagem')?.value).toBe('claude');
    expect(getSelect('Conta desta conversa')?.value).toBe('personal');
    expect(getSelect('Modo de execução')?.value).toBe('SAFE');
  });

  it('shows the resolved account before sending and plain-language consequences for SAFE/YOLO', async () => {
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([
      { id: 'codex', display_name: 'Codex', installed: true },
    ] as never);
    vi.spyOn(nexus, 'listResources').mockResolvedValue({
      accounts: [
        {
          provider: 'codex',
          profile: 'work',
          display_name: 'Codex work',
          availability: 'AVAILABLE',
        },
      ],
      policy: 'BALANCED',
    } as never);
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      makeSession('s_a', 'Conversa A', {
        provider: 'codex',
        profile: 'work',
        execution_mode: 'SAFE',
      } as Partial<WorkspaceChatSession>),
    ]);
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);

    await act(async () => {
      root.render(<ChatSurface projectId="prj_ctrl" />);
    });
    await flush();

    const resolved = host.querySelector('[data-chat-resolved-account]');
    expect(resolved).not.toBeNull();
    expect(resolved?.textContent).toContain('codex');
    expect(resolved?.textContent).toContain('work');

    const consequence = host.querySelector('[data-chat-mode-consequence]');
    expect(consequence).not.toBeNull();
    expect(consequence?.textContent).toMatch(/somente leitura|não altera arquivos/i);
  });

  const twins = async (session: Partial<WorkspaceChatSession>) => {
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([
      { id: 'codex', display_name: 'Codex', installed: true },
      { id: 'claude', display_name: 'Claude', installed: true },
    ] as never);
    vi.spyOn(nexus, 'listResources').mockResolvedValue({
      accounts: ['claude', 'codex'].map((provider) => ({ provider, profile: 'ia2' })),
    } as never);
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      makeSession('s_a', 'Conversa A', session),
    ]);
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
    vi.spyOn(nexus, 'resolveWorkspaceChatResource').mockResolvedValue(null as never);
    const save = vi
      .spyOn(nexus, 'updateWorkspaceChatSessionControls')
      .mockResolvedValue(makeSession('s_a', 'Conversa A', session));
    await act(async () => {
      root.render(<ChatSurface projectId="prj_ctrl" />);
    });
    await flush();
    return save;
  };
  const control = (label: string) =>
    host.querySelector<HTMLSelectElement & HTMLInputElement>(`[aria-label="${label}"]`)!;
  const change = async (label: string, value: string) => {
    const field = control(label);
    await act(async () => {
      Object.getOwnPropertyDescriptor(Object.getPrototypeOf(field), 'value')!.set!.call(
        field,
        value,
      );
      field.dispatchEvent(
        new Event(field.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }),
      );
    });
    await flush();
  };

  it('picks the right agent when two of them have an account with the same name', async () => {
    const save = await twins({});
    const values = [...control('Conta desta conversa').options].map((option) => option.value);
    expect(new Set(values).size).toBe(3);
    await change('Conta desta conversa', 'codex/ia2');
    expect(control('Agente da próxima mensagem').value).toBe('codex');
    expect(save).toHaveBeenLastCalledWith(
      'prj_ctrl',
      's_a',
      expect.objectContaining({ provider: 'codex', profile: 'ia2' }),
    );
    await change('Agente da próxima mensagem', '');
    expect(control('Conta desta conversa').value).toBe('');
  });

  it('saves the model once, when typing ends', async () => {
    const save = await twins({ provider: 'codex' });
    await change('Modelo desta conversa', 'gpt');
    await change('Modelo desta conversa', 'gpt-5-codex');
    expect(save).not.toHaveBeenCalled();
    await act(async () => {
      control('Modelo desta conversa').dispatchEvent(new FocusEvent('focusout', { bubbles: true }));
    });
    await flush();
    expect(save).toHaveBeenCalledTimes(1);
    expect(save.mock.calls[0]?.[2]).toMatchObject({ model: 'gpt-5-codex' });
  });

  it('tells the server that the choice is automatic instead of leaving it out', async () => {
    const fetchSpy = vi.fn().mockImplementation(async () => new Response('{}', { status: 200 }));
    vi.stubGlobal('fetch', fetchSpy);
    await nexus
      .startWorkspaceChatRun('p', 's', 'oi', 'k', '', undefined, 'SAFE', {
        preferProfile: '',
        preferModel: '',
      })
      .catch(() => undefined);
    const sent = fetchSpy.mock.calls.find(([url]) => String(url).endsWith('/run'));
    expect(JSON.parse(String(sent?.[1]?.body))).toMatchObject({
      prefer_provider: '',
      prefer_profile: '',
      prefer_model: '',
    });
  });

  it('says why a CLI cannot answer a question before it is sent', async () => {
    const save = await twins({ provider: 'agy', profile: 'a' });
    vi.mocked(nexus.resolveWorkspaceChatResource).mockResolvedValue({
      provider: 'agy',
      profile: 'a',
      source: 'explicit_profile',
      eligible: false,
      execution_mode: 'SAFE',
      reason: 'agy does not answer in safe mode yet: its protected run has no network.',
    } as never);
    await change('Modo de execução', 'YOLO');
    await change('Modo de execução', 'SAFE');
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 250));
    });
    expect(host.querySelector('[data-chat-reason]')?.textContent).toContain('ainda não responde');
    expect(save).toHaveBeenCalled();
  });

  it('says why a CLI cannot change files from the chat before it is sent', async () => {
    await twins({ provider: 'claude', profile: 'a' });
    vi.mocked(nexus.resolveWorkspaceChatResource).mockResolvedValue({
      provider: 'claude',
      profile: 'a',
      source: 'explicit_profile',
      eligible: false,
      execution_mode: 'YOLO',
      reason: 'claude cannot change files from the chat yet: Nexus cannot confine its writes.',
    } as never);
    await change('Modo de execução', 'YOLO');
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 250));
    });
    expect(host.querySelector('[data-chat-reason]')?.textContent).toContain(
      'ainda não altera arquivos',
    );
  });

  it('suggests the models the account lists, without limiting the field', async () => {
    await twins({ provider: 'codex', profile: 'ia2' });
    vi.mocked(nexus.resolveWorkspaceChatResource).mockResolvedValue({
      provider: 'codex',
      profile: 'ia2',
      source: 'explicit_profile',
      eligible: true,
      execution_mode: 'SAFE',
      models: ['gpt-a', 'gpt-b'],
    } as never);
    await change('Modo de execução', 'YOLO');
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 250));
    });
    const field = control('Modelo desta conversa') as unknown as HTMLInputElement;
    const list = host.querySelector(`datalist[id="${field.getAttribute('list')}"]`);
    expect([...(list?.querySelectorAll('option') ?? [])].map((o) => o.value)).toEqual([
      'gpt-a',
      'gpt-b',
    ]);
  });
});
