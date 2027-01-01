// @vitest-environment jsdom
import React from 'react';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { toast } from 'sonner';
import '../../i18n';
import {
  nexus,
  NexusAPIError,
  type WorkspaceChatRunView,
  type WorkspaceChatSession,
} from '../../nexus/api';
import { ChatSurface } from './ChatSurface';
import { titleFrom } from './chatTurns';

const role = vi.hoisted(() => ({ current: 'controller' }));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => role.current }));

const NOW = '2026-01-01T10:00:00Z';
const session = (id: string, title: string, run?: WorkspaceChatRunView): WorkspaceChatSession => ({
  id,
  project_id: 'p',
  title,
  provider: '',
  status: 'READY',
  created_at: NOW,
  updated_at: NOW,
  ...(run ? { active_run: run } : {}),
});
const run = (sessionId: string, status = 'RUNNING', runtime = ''): WorkspaceChatRunView => ({
  id: `run_${sessionId}`,
  session_id: sessionId,
  user_turn_id: '',
  seq: 1,
  status,
  provider: 'codex',
  runtime_id: runtime,
  created_at: NOW,
  updated_at: NOW,
});
const turn = (sessionId: string, content: string) => ({
  id: `turn_${content}`,
  session_id: sessionId,
  sequence: 1,
  role: 'ASSISTANT' as const,
  content,
  created_at: NOW,
});

class FakeSocket {
  static last: FakeSocket | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  closed = false;
  constructor(readonly url: string) {
    FakeSocket.last = this;
  }
  close() {
    this.closed = true;
  }
}

let host: HTMLDivElement;
let root: Root;
const tick = (ms = 0) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
const button = (name: string) => {
  const found = [...host.querySelectorAll('button')].find(
    (item) => item.textContent?.includes(name) || item.getAttribute('aria-label') === name,
  );
  if (!found) throw new Error(`no button "${name}"`);
  return found;
};
const deleteFirst = async () => {
  const menu = host.querySelector('button[aria-haspopup="menu"]') as HTMLButtonElement;
  await act(async () => {
    menu.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  });
  const item = [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')].at(-1);
  await act(async () => item?.click());
  await tick(5);
  const confirm = [
    ...document.querySelectorAll('[role="alertdialog"] button, [role="dialog"] button'),
  ];
  const accept = confirm.find((node) => node.textContent?.includes('Excluir conversa'));
  await act(async () => (accept as HTMLButtonElement | undefined)?.click());
  await tick(5);
};
const thread = () => host.querySelector('[data-tour="chat-composer"]')?.textContent ?? '';
const render = async () => {
  await act(async () => root.render(<ChatSurface projectId="p" />));
  await tick(5);
};
const send = async (text: string) => {
  const field = host.querySelector('textarea') as HTMLTextAreaElement;
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(field, text);
    field.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => {
    field.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }),
    );
  });
  await tick(5);
};

beforeEach(() => {
  vi.useFakeTimers();
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  vi.stubGlobal('matchMedia', (media: string) => ({
    matches: false,
    media,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
  vi.stubGlobal('WebSocket', FakeSocket);
  Element.prototype.scrollTo = (() => undefined) as typeof Element.prototype.scrollTo;
  vi.spyOn(nexus, 'listProviderInstallations').mockResolvedValue([]);
  vi.spyOn(nexus, 'listWorkspaceChatTurns').mockImplementation(async (_project, id) => [
    turn(id, `resposta de ${id}`),
  ]);
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});

afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('Chat conversations', () => {
  it('says the list failed instead of showing an empty project, and recovers', async () => {
    const list = vi
      .spyOn(nexus, 'listWorkspaceChatSessions')
      .mockRejectedValueOnce(new Error('sem rede'));
    await render();
    expect(host.textContent).toContain('sem rede');
    expect(host.querySelector('textarea')).toBeNull();

    list.mockResolvedValue(null as unknown as WorkspaceChatSession[]);
    await act(async () => button('Tentar novamente').click());
    await tick(5);
    expect(host.querySelector('textarea')).not.toBeNull();
  });

  it('says why an answer ended, without blaming the person for a restart', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'Primeira')]);
    const note = (kind: string, content: string) => ({
      ...turn('a', content),
      role: 'SYSTEM' as const,
      kind,
    });
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([
      note('cancelled', 'turn interrupted: Nexus was closed or restarted'),
      note('error', 'the agent did not confirm that it stopped'),
    ]);
    await render();
    expect(thread()).toContain('o Nexus foi fechado ou reiniciado');
    expect(thread()).toContain('Não foi possível confirmar que o agente parou');
    expect(thread()).not.toContain('Você parou esta resposta');
  });

  it('keeps a conversation whose agent did not confirm its stop', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'Primeira')]);
    const error = vi.spyOn(toast, 'error').mockReturnValue('');
    const remove = vi
      .spyOn(nexus, 'deleteWorkspaceChatSession')
      .mockRejectedValue(new NexusAPIError(409, { error: 'x' }, 'x'));
    await render();
    await deleteFirst();
    expect(remove).toHaveBeenCalledOnce();
    expect(error).toHaveBeenCalledWith(expect.stringContaining('a conversa não foi excluída'));
    expect(thread()).toContain('resposta de a');
  });

  it('keeps the progress of a conversation out of the others', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      session('a', 'Primeira'),
      session('b', 'Segunda', run('b')),
    ]);
    const poll = vi.spyOn(nexus, 'getWorkspaceChatRun').mockResolvedValue(run('b'));
    await render();
    // Opens on the one being answered.
    expect(thread()).toContain('resposta de b');
    expect(thread()).toContain('codex está respondendo');

    await act(async () => button('Primeira').click());
    await tick(5);
    expect(thread()).toContain('resposta de a');
    expect(thread()).not.toContain('está respondendo');

    // The other one finishes: this conversation does not change.
    poll.mockResolvedValue(run('b', 'COMPLETED'));
    await tick(4000);
    expect(thread()).toContain('resposta de a');
    expect(thread()).not.toContain('resposta de b');
  });

  it('keeps following the answer when the connection drops', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'A', run('a'))]);
    const poll = vi.spyOn(nexus, 'getWorkspaceChatRun').mockRejectedValue(new Error('offline'));
    await render();
    await tick(1600);
    expect(thread()).toContain('Sem contato com o Nexus');
    expect(thread()).not.toContain('ficou sem resposta');
    poll.mockResolvedValue(run('a', 'COMPLETED'));
    await tick(1600);
    expect(thread()).not.toContain('Sem contato');
  });

  it('shows the output the server sends, never its control frames', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      session('a', 'A', run('a', 'RUNNING', 'rt 1')),
    ]);
    vi.spyOn(nexus, 'getWorkspaceChatRun').mockResolvedValue(run('a', 'RUNNING', 'rt 1'));
    await render();
    expect(FakeSocket.last?.url).toContain('/runtimes/rt%201/terminal');
    await act(async () => {
      FakeSocket.last?.onmessage?.({ data: '{"type":"lease","holder":"segredo"}' });
      FakeSocket.last?.onmessage?.({
        data: '{"type":"output","data":"\\u001b[32mlendo\\u001b[0m"}',
      });
    });
    expect(host.querySelector('details pre')?.textContent).toBe('lendo');
  });

  it('shows what a safe-mode answer printed so far, as polling brings it', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'A', run('a'))]);
    vi.spyOn(nexus, 'getWorkspaceChatRun').mockResolvedValue({
      ...run('a'),
      progress: '· Read notes.txt\nO valor é',
    });
    await render();
    await tick(1600);
    expect(host.querySelector('details pre')?.textContent).toBe('· Read notes.txt\nO valor é');
  });

  it('finds words inside messages and brings older conversations', async () => {
    const page = Array.from({ length: 50 }, (_, i) => session(`s${i}`, `Conversa ${i}`));
    const list = vi
      .spyOn(nexus, 'listWorkspaceChatSessions')
      .mockImplementation(async (_project, options) =>
        options?.q
          ? [{ ...session('old', 'Deploy antigo'), snippet: '…o certificado venceu…' }]
          : options?.limit === 100
            ? [...page, session('s50', 'Conversa 50')]
            : page,
      );
    await render();
    const button = () =>
      [...host.querySelectorAll('button')].find((b) =>
        b.textContent?.includes('Mostrar conversas mais antigas'),
      );
    await act(async () => button()?.click());
    await tick(50);
    expect(host.textContent).toContain('Conversa 50');
    expect(button()).toBeUndefined();

    const field = host.querySelector('[data-tour="chat-search"] input') as HTMLInputElement;
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(
        field,
        'certificado',
      );
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await tick(500);
    expect(list).toHaveBeenLastCalledWith(expect.anything(), { q: 'certificado' });
    expect(host.textContent).toContain('Deploy antigo');
    expect(host.textContent).toContain('o certificado venceu');
    expect(host.textContent).not.toContain('Nenhuma conversa com esse nome');
  });

  it('takes a deleted conversation out of the search that found it', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockImplementation(async (_project, options) =>
      options?.q ? [{ ...session('old', 'Deploy antigo'), snippet: 'certificado' }] : [],
    );
    const remove = vi.spyOn(nexus, 'deleteWorkspaceChatSession').mockResolvedValue(null as never);
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockImplementation(async (_project, options) =>
      options?.q
        ? [{ ...session('old', 'Deploy antigo'), snippet: 'certificado' }]
        : [session('a', 'Primeira')],
    );
    await render();
    const field = host.querySelector('[data-tour="chat-search"] input') as HTMLInputElement;
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(
        field,
        'certificado',
      );
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await tick(500);
    expect(host.textContent).toContain('Deploy antigo');
    await deleteFirst();
    expect(remove).toHaveBeenCalledWith('p', 'old');
    expect(host.querySelector('aside')?.textContent).not.toContain('Deploy antigo');
  });

  it('names a new conversation, keeps the text of a failed send and never runs it twice', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([]);
    const create = vi
      .spyOn(nexus, 'createWorkspaceChatSession')
      .mockResolvedValue(session('n', 'Por que falha?'));
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
    const start = vi
      .spyOn(nexus, 'startWorkspaceChatRun')
      .mockRejectedValue(new Error('caiu a rede'));
    await render();
    await send('Por que falha?');
    expect(create).toHaveBeenCalledWith('p', 'Por que falha?', '', {
      execution_mode: 'SAFE',
      model: '',
      profile: '',
    });
    expect(thread()).toContain('Por que falha?');
    expect(thread()).toContain('caiu a rede');

    await act(async () => button('Enviar de novo').click());
    await tick(5);
    expect(create).toHaveBeenCalledTimes(1);
    expect(start.mock.calls[1][3]).toBe(start.mock.calls[0][3]);
    await send('Outra pergunta');
    expect(start.mock.calls[2][3]).not.toBe(start.mock.calls[0][3]);
  });

  it('finds a conversation by name and puts no button inside another', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      session('a', 'Testes'),
      session('b', ''),
    ]);
    await render();
    expect(host.querySelector('button button')).toBeNull();
    expect(host.querySelectorAll('aside li')).toHaveLength(2);
    const search = host.querySelector('aside input') as HTMLInputElement;
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(
        search,
        'sem tí',
      );
      search.dispatchEvent(new Event('input', { bubbles: true }));
    });
    expect(host.querySelector('aside ul')?.textContent).toContain('Sem título');
    expect(host.querySelectorAll('aside li')).toHaveLength(1);
  });

  it('takes the name from the first line, without cutting a character in half', () => {
    expect(titleFrom('  Olá\nmundo')).toBe('Olá');
    const long = titleFrom('😀'.repeat(80));
    expect([...long]).toHaveLength(60);
    expect(long.endsWith('…')).toBe(true);
  });

  it('keeps what was typed and not sent in each conversation', async () => {
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      session('a', 'Primeira'),
      session('b', 'Segunda'),
    ]);
    const field = () => host.querySelector('textarea') as HTMLTextAreaElement;
    const type = (text: string) =>
      act(async () => {
        Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
          field(),
          text,
        );
        field().dispatchEvent(new Event('input', { bubbles: true }));
      });
    const go = async (title: string) => {
      await act(async () => button(title).click());
      await tick(5);
    };
    await render();
    await go('Primeira');
    await type('meio escrito');
    await go('Segunda');
    expect(field().value).toBe('');
    await go('Primeira');
    expect(field().value).toBe('meio escrito');
    window.dispatchEvent(new CustomEvent('nexus:session-expired'));
    await go('Segunda');
    await go('Primeira');
    expect(field().value).toBe('');
  });

  it('reopens on the conversation that was on screen last', async () => {
    window.localStorage.clear();
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      session('a', 'Primeira'),
      session('b', 'Segunda'),
    ]);
    await render();
    await act(async () => button('Segunda').click());
    await tick(5);

    // Another tab and back: the surface is mounted again.
    await act(async () => root.unmount());
    root = createRoot(host);
    await render();
    expect(thread()).toContain('resposta de b');
  });

  it('shows a read-only device what was said, without ways to write', async () => {
    window.localStorage.clear();
    role.current = 'viewer';
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'Primeira')]);
    await render();
    expect(thread()).toContain('resposta de a');
    expect(host.querySelector('textarea')?.disabled ?? true).toBe(true);
    expect(host.textContent).toContain('somente leitura');
    expect(host.textContent).not.toContain('Nova conversa');
    expect(host.querySelector('button[aria-haspopup="menu"]')).toBeNull();
    role.current = 'controller';
  });

  it('does not offer a read-only device to cancel a turn in progress', async () => {
    window.localStorage.clear();
    role.current = 'viewer';
    const run = {
      id: 'r',
      session_id: 'a',
      status: 'RUNNING',
      provider: 'codex',
      created_at: NOW,
    } as never;
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([
      { ...session('a', 'Primeira'), active_run: run },
    ]);
    vi.spyOn(nexus, 'getWorkspaceChatRun').mockResolvedValue(run);
    await render();
    expect(thread()).toContain('resposta de a');
    expect(host.textContent).not.toContain('Parar resposta');
    role.current = 'controller';
  });

  it('shows what another device wrote in the open conversation', async () => {
    window.localStorage.clear();
    let listed = session('a', 'Primeira');
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockImplementation(async () => [listed]);
    await render();
    expect(thread()).toContain('resposta de a');

    vi.mocked(nexus.listWorkspaceChatTurns).mockResolvedValue([
      turn('a', 'resposta de a'),
      { ...turn('a', 'escrito no celular'), sequence: 2 },
    ]);
    listed = { ...listed, updated_at: '2026-01-01T10:05:00Z' };
    await tick(5100);
    expect(thread()).toContain('escrito no celular');
  });

  it('keeps an old conversation, opened by a link, through the list refreshes', async () => {
    window.localStorage.clear();
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'Recente')]);
    const get = vi
      .spyOn(nexus, 'getWorkspaceChatSession')
      .mockResolvedValue(session('old', 'Antiga'));
    await act(async () => root.render(<ChatSurface projectId="p" sessionId="old" />));
    await tick(5);
    expect(thread()).toContain('resposta de old');
    for (let poll = 0; poll < 3; poll += 1) await tick(5100);
    expect(host.textContent).toContain('Antiga');

    // Deleted on another device: only asking for it by name can tell.
    get.mockRejectedValue(new NexusAPIError(404, { error: 'x' }, 'x'));
    await tick(5100);
    await tick(5100);
    expect(host.querySelector('aside')?.textContent).not.toContain('Antiga');
  });

  it('follows an answer another device started while the conversation was open', async () => {
    window.localStorage.clear();
    let listed = session('a', 'Primeira');
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockImplementation(async () => [listed]);
    vi.spyOn(nexus, 'getWorkspaceChatRun').mockResolvedValue(run('a'));
    await render();
    expect(host.textContent).not.toContain('Parar resposta');

    listed = session('a', 'Primeira', run('a'));
    await tick(5100);
    expect(host.textContent).toContain('Parar resposta');
  });

  it('asks again which account runs when the message names a provider, and after an answer', async () => {
    window.localStorage.clear();
    vi.mocked(nexus.listProviderInstallations).mockResolvedValue([
      { id: 'codex', display_name: 'Codex', installed: true } as never,
    ]);
    vi.spyOn(nexus, 'listWorkspaceChatSessions').mockResolvedValue([session('a', 'Primeira')]);
    const resolve = vi
      .spyOn(nexus, 'resolveWorkspaceChatResource')
      .mockResolvedValue(null as never);
    await render();
    await tick(200);
    const sent = () => resolve.mock.calls.map(([, , controls]) => controls.content ?? '');
    expect(sent().join('')).toBe('');

    const field = host.querySelector('textarea') as HTMLTextAreaElement;
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
        field,
        'pergunte ao codex o que mudou',
      );
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await tick(800);
    expect(sent().at(-1)).toBe('pergunte ao codex o que mudou');

    const before = resolve.mock.calls.length;
    vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue(run('a', 'COMPLETED'));
    await send('oi');
    await tick(200);
    expect(resolve.mock.calls.length).toBeGreaterThan(before);
  });
});
