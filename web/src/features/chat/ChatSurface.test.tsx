// @vitest-environment jsdom
import React from 'react';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { beforeAll, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { ChatSurface } from './ChatSurface';
import { isTeamRequest } from './chatTurns';
import { nexus } from '../../nexus/api';
import { applyOptionalFeatureSnapshot } from '../../app/composerFlowFlag';

beforeAll(() => {
  // jsdom lacks Element.scrollTo used by the conversation viewport autoscroll.
  if (!Element.prototype.scrollTo) {
    Element.prototype.scrollTo =
      function scrollTo() {} as unknown as typeof Element.prototype.scrollTo;
  }
});

describe('ChatSurface first-use contract', () => {
  it('renders the chat surface with a focused composer and mode-controls', async () => {
    // jsdom lacks browser layout APIs used by assistant-ui/radix.
    Object.defineProperty(window, 'ResizeObserver', {
      writable: true,
      value: class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    });
    // jsdom lacks matchMedia: the surface queries a compact-viewport media query.
    Object.defineProperty(window, 'matchMedia', {
      writable: true,
      value: (query: string) => ({
        matches: false,
        media: query,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
      }),
    });
    // Empty thread list: the surface is ready and must focus the composer.
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([]);
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
    const host = document.createElement('div');
    document.body.appendChild(host);
    const root = createRoot(host);
    await act(async () => {
      root.render(React.createElement(ChatSurface, { projectId: 'prj_test' }));
    });
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(host.innerHTML).toContain('data-workspace-chat="v1"');
    // The execution-mode selector is a native <select>: its option label is
    // text content, the accessible name is the aria-label.
    const selects = [...host.querySelectorAll('select')];
    const modeSelect = selects.find(
      (select) => select.getAttribute('aria-label') === 'Modo de execução',
    );
    expect(modeSelect).toBeDefined();
    const options = [...(modeSelect?.querySelectorAll('option') || [])].map(
      (option) => option.textContent,
    );
    expect(options).toContain('Seguro: só lê, não altera arquivos');
    expect(options).toContain('Autônomo: altera arquivos sem perguntar');
    // First-use: the message field owns focus as soon as the surface is ready.
    const composer = host.querySelector('textarea, [contenteditable="true"]') as HTMLElement | null;
    expect(composer).not.toBeNull();
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 10));
    });
    expect(document.activeElement).toBe(composer);
    root.unmount();
    host.remove();
    applyOptionalFeatureSnapshot(null);
  });

  it('keeps questions in the direct chat and offers no team proposal when missions are disabled', async () => {
    applyOptionalFeatureSnapshot(null);
    Object.defineProperty(window, 'ResizeObserver', {
      writable: true,
      value: class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    });
    Object.defineProperty(window, 'matchMedia', {
      writable: true,
      value: (query: string) => ({
        matches: false,
        media: query,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
      }),
    });
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([]);
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
    vi.spyOn(nexus, 'createWorkspaceChatSession').mockResolvedValue({
      id: 'wchat_direct',
      project_id: 'prj_test',
      title: '',
      provider: '',
      status: 'READY',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    });
    vi.spyOn(nexus, 'appendWorkspaceChatTurn').mockResolvedValue({
      id: 'turn_d1',
      session_id: 'wchat_direct',
      sequence: 1,
      role: 'USER',
      content: 'Peça a alguém para analisar os testes e a outro para revisar a análise.',
      created_at: new Date().toISOString(),
    });
    const now = new Date().toISOString();
    const startSpy = vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue({
      id: 'wrun_direct',
      session_id: 'wchat_direct',
      user_turn_id: 'turn_d1',
      seq: 1,
      status: 'QUEUED',
      created_at: now,
      updated_at: now,
    });
    const proposeSpy = vi.spyOn(nexus, 'proposeWorkspaceChatTeam');
    const host = document.createElement('div');
    document.body.appendChild(host);
    const root = createRoot(host);
    await act(async () => {
      root.render(React.createElement(ChatSurface, { projectId: 'prj_test' }));
    });
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    const textarea = host.querySelector('textarea') as HTMLTextAreaElement;
    const setter = Object.getOwnPropertyDescriptor(
      window.HTMLTextAreaElement.prototype,
      'value',
    )?.set;
    await act(async () => {
      setter?.call(
        textarea,
        'Peça a alguém para analisar os testes e a outro para revisar a análise.',
      );
      textarea.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => {
      textarea.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }),
      );
      await new Promise((resolve) => setTimeout(resolve, 20));
    });
    expect(host.querySelector('[data-tour="chat-team-proposal"]')).toBeNull();
    expect(proposeSpy).not.toHaveBeenCalled();
    expect(startSpy).toHaveBeenCalled();
    root.unmount();
    host.remove();
  });
});

describe('team collaboration in the chat', () => {
  it('detects an explicit team request and keeps simple questions direct', () => {
    // The task from the plan: request collaboration by the chat.
    expect(
      isTeamRequest('Peça a alguém para analisar os testes e a outro para revisar a análise.'),
    ).toBe(true);
    expect(isTeamRequest('Quero uma equipe para revisar os testes')).toBe(true);
    // A simple question must stay in the direct chat (no proposal noise).
    expect(isTeamRequest('Explique o que é um teste unitário.')).toBe(false);
    expect(isTeamRequest('Resuma este projeto e diga como testar.')).toBe(false);
  });

  it('renders the editable team proposal with roles, limits and cost before approval', async () => {
    applyOptionalFeatureSnapshot({
      global: true,
      features: { COMPOSER: true, FLOW: true, MISSIONS: true },
    });
    Object.defineProperty(window, 'ResizeObserver', {
      writable: true,
      value: class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    });
    Object.defineProperty(window, 'matchMedia', {
      writable: true,
      value: (query: string) => ({
        matches: false,
        media: query,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
      }),
    });
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([]);
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
    vi.spyOn(nexus, 'createWorkspaceChatSession').mockResolvedValue({
      id: 'wchat_team',
      project_id: 'prj_test',
      title: '',
      provider: '',
      status: 'READY',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    });
    vi.spyOn(nexus, 'appendWorkspaceChatTurn').mockResolvedValue({
      id: 'turn_1',
      session_id: 'wchat_team',
      sequence: 1,
      role: 'USER',
      content: 'Peça a alguém para analisar os testes e a outro para revisar a análise.',
      created_at: new Date().toISOString(),
    });
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
    vi.spyOn(nexus, 'proposeWorkspaceChatTeam').mockResolvedValue({
      promotion: {
        id: 'wprom_1',
        session_id: 'wchat_team',
        project_id: 'prj_test',
        goal: 'Peça a alguém para analisar os testes e a outro para revisar a análise.',
        status: 'PREPARED',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
      proposal: {
        title: 'Team task',
        description: 'desc',
        steps: [
          { id: 's1', title: 'Analisar testes', goal: 'identificar lacunas', role: 'reviewer' },
          {
            id: 's2',
            title: 'Revisar análise',
            goal: 'verificar conclusões',
            role: 'reviewer',
            dependencies: ['s1'],
          },
        ],
        limits: { governance: 'consentimento explícito' },
        cost: { known: false, note: 'custo medido após executar' },
      },
    });
    const host = document.createElement('div');
    document.body.appendChild(host);
    const root = createRoot(host);
    await act(async () => {
      root.render(React.createElement(ChatSurface, { projectId: 'prj_test' }));
    });
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    const composer = host.querySelector('textarea, [contenteditable="true"]') as HTMLElement | null;
    expect(composer).not.toBeNull();
    // Drive the runtime through the DOM: type the team request and send.
    const textarea = host.querySelector('textarea') as HTMLTextAreaElement;
    await act(async () => {
      textarea.focus();
      const setter = Object.getOwnPropertyDescriptor(
        window.HTMLTextAreaElement.prototype,
        'value',
      )?.set;
      setter?.call(
        textarea,
        'Peça a alguém para analisar os testes e a outro para revisar a análise.',
      );
      textarea.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => {
      textarea.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }),
      );
      await new Promise((resolve) => setTimeout(resolve, 20));
    });
    expect(host.querySelector('[data-tour="chat-team-proposal"]')).not.toBeNull();
    expect(host.textContent).toContain('Aprovar e iniciar');
    expect(host.textContent).toContain('Recusar');
    expect(host.textContent).toContain('Revisar análise');
    root.unmount();
    host.remove();
  });

  it('opens a new conversation in one tap from the narrow phoneBar button', async () => {
    Object.defineProperty(window, 'ResizeObserver', {
      writable: true,
      value: class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    });
    Object.defineProperty(window, 'matchMedia', {
      writable: true,
      value: (query: string) => ({
        matches: query.includes('max-width'),
        media: query,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
      }),
    });
    const now = new Date().toISOString();
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      {
        id: 'wchat_existing',
        project_id: 'prj_test',
        title: 'Conversa antiga',
        provider: '',
        status: 'READY',
        created_at: now,
        updated_at: now,
      },
    ]);
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
    vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
    const onSession = vi.fn();
    const host = document.createElement('div');
    document.body.appendChild(host);
    const root = createRoot(host);
    await act(async () => {
      root.render(React.createElement(ChatSurface, { projectId: 'prj_test', onSession }));
    });
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    const newBtn = host.querySelector<HTMLButtonElement>('[data-tour="chat-phone-new"]');
    expect(newBtn).not.toBeNull();
    await act(async () => {
      newBtn!.click();
    });
    expect(onSession).toHaveBeenCalledWith('');
    expect(host.querySelector('[data-tour="chat-phone-new"]')).toBeNull();
    root.unmount();
    host.remove();
  });
});
