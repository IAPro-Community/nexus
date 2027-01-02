// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../../i18n';
import type { ToolConversation, ToolPreview, ToolSource } from '../../../types';

const nexus = vi.hoisted(() => ({
  toolImport: vi.fn(),
  toolImportConversations: vi.fn(),
  bringFromTool: vi.fn(),
  listProjects: vi.fn(),
}));
const role = vi.hoisted(() => ({ value: 'controller' as string | null }));
vi.mock('../../../nexus/api', () => ({ nexus }));
vi.mock('../../../shared/useSessionRole', () => ({ useSessionRole: () => role.value }));

import { ToolImportButton } from './ToolImportButton';

const talk = (id: string, over: Partial<ToolConversation> = {}): ToolConversation => ({
  provider: 'claude',
  id,
  title: `Conversa ${id}`,
  updated_at: '2027-01-01T00:00:00Z',
  accounts: [{ profile_id: 'ia1', suggested: true, same_as_computer: false, command: '' }],
  ...over,
});
const herdr = (over: Partial<ToolSource> = {}): ToolSource => ({
  id: 'herdr',
  status: 'ready',
  folders: [
    { name: 'loja', path: '/p/loja', kind: 'repo', suggested: true },
    { name: 'api', path: '/p/api', kind: 'repo', suggested: false, project_id: 'p1' },
    {
      name: 'velha',
      path: '/p/velha',
      kind: 'folder',
      suggested: false,
      blocked: 'FOLDER_MISSING',
    },
  ],
  ...over,
});
const preview = (...tools: ToolSource[]): ToolPreview => ({ tools, conversations: true });
const project = { id: 'p2', name: 'loja', canonical_path: '/p/loja' };

let host: HTMLDivElement;
let root: Root;
const onDone = vi.fn();
const text = () => document.body.textContent ?? '';
const button = (name: string) =>
  [...document.querySelectorAll('button')].find((item) => item.textContent?.trim() === name);
const box = (name: string) =>
  [...document.querySelectorAll<HTMLInputElement>('input[type=checkbox]')].find((item) =>
    item.closest('label')?.textContent?.includes(name),
  );
const click = (item: HTMLElement | undefined) =>
  act(async () => {
    expect(item).toBeTruthy();
    item?.click();
  });
const render = (explainRemote = false) =>
  act(async () => root.render(<ToolImportButton onDone={onDone} explainRemote={explainRemote} />));
const show = async () => {
  await render();
  await click(button(i18n.t('toolImport.open')));
};

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  await i18n.changeLanguage('pt-BR');
  vi.resetAllMocks();
  role.value = 'controller';
  nexus.toolImport.mockResolvedValue(preview(herdr()));
  nexus.toolImportConversations.mockResolvedValue({ conversations: [] });
  nexus.listProjects.mockResolvedValue([project]);
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

describe('bringing from another tool', () => {
  it('shows folders while conversations are still being read, and brings folders alone', async () => {
    nexus.toolImportConversations.mockReturnValue(new Promise(() => undefined));
    nexus.bringFromTool.mockResolvedValue({
      items: [{ path: '/p/loja', result: 'added', project_id: 'p2' }],
    });
    await show();
    expect(text()).toContain(i18n.t('toolImport.reading'));
    expect(box('loja')?.checked).toBe(true);
    expect(text()).toContain(i18n.t('apiErrors.FOLDER_MISSING'));
    await click(button(i18n.t('toolImport.bring')));
    expect(nexus.bringFromTool.mock.calls[0][0]).toEqual([{ path: '/p/loja' }]);
    expect(text()).toContain(i18n.t('toolImport.added'));
    expect(document.activeElement?.textContent).toContain(i18n.t('toolImport.resultTitle'));
    await click(button(i18n.t('toolImport.openProject', { name: 'loja' })));
    expect(onDone).toHaveBeenCalledWith([project], project);
  });

  it('asks for the list of projects again, whatever the person opens next', async () => {
    const changed = vi.fn();
    window.addEventListener('nexus:projects-changed', changed);
    nexus.bringFromTool.mockResolvedValue({
      items: [{ path: '/p/loja', result: 'added', project_id: 'p2' }],
    });
    await show();
    await click(button(i18n.t('toolImport.bring')));
    expect(changed).toHaveBeenCalledTimes(1);
    window.removeEventListener('nexus:projects-changed', changed);
  });

  it('marks no conversation and explains the ones that are open', async () => {
    nexus.toolImportConversations.mockResolvedValue({
      conversations: [talk('a'), talk('b', { blocked: 'OPEN_ELSEWHERE' })],
    });
    await show();
    const free = box('Conversa a');
    const busy = box('Conversa b');
    expect(free?.checked).toBe(false);
    expect(busy?.disabled).toBe(true);
    const reason = document.getElementById(busy?.getAttribute('aria-describedby') ?? '');
    expect(reason?.textContent).toBe(i18n.t('apiErrors.OPEN_ELSEWHERE'));
  });

  it('shows ten conversations of a folder and then the others', async () => {
    nexus.toolImport.mockResolvedValue(
      preview(
        herdr({ folders: [{ name: 'loja', path: '/p/loja', kind: 'repo', suggested: false }] }),
      ),
    );
    nexus.toolImportConversations.mockResolvedValue({
      conversations: Array.from({ length: 13 }, (_, at) => talk(`n${at}`)),
    });
    await show();
    expect(document.querySelectorAll('[data-conversation]')).toHaveLength(10);
    await click(button(i18n.t('toolImport.more', { count: 3 })));
    expect(document.querySelectorAll('[data-conversation]')).toHaveLength(13);
  });

  it('tells each result and sends only once', async () => {
    nexus.toolImport.mockResolvedValue(
      preview(
        herdr({ folders: [{ name: 'loja', path: '/p/loja', kind: 'repo', suggested: false }] }),
      ),
    );
    nexus.toolImportConversations.mockResolvedValue({ conversations: [talk('a'), talk('b')] });
    let finish: (value: unknown) => void = () => undefined;
    nexus.bringFromTool.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    await show();
    await click(box('Conversa a'));
    await click(box('Conversa b'));
    expect(text()).toContain('1 pasta · 2 conversas');
    await click(button(i18n.t('toolImport.bring')));
    const busy = button(i18n.t('toolImport.bringing')) as HTMLButtonElement;
    expect(busy.disabled).toBe(true);
    await click(busy);
    expect(nexus.bringFromTool).toHaveBeenCalledTimes(1);
    await act(async () =>
      finish({
        items: [
          { path: '/p/loja', conversation_id: 'a', result: 'opened', project_id: 'p2' },
          { path: '/p/loja', conversation_id: 'b', result: 'refused', code: 'OPEN_ELSEWHERE' },
        ],
      }),
    );
    expect(text()).toContain('Conversa a');
    expect(text()).toContain(i18n.t('toolImport.opened'));
    expect(text()).toContain(i18n.t('apiErrors.OPEN_ELSEWHERE'));
  });

  it('stops what has not started when it is closed', async () => {
    nexus.bringFromTool.mockReturnValue(new Promise(() => undefined));
    await show();
    await click(button(i18n.t('toolImport.bring')));
    const signal = nexus.bringFromTool.mock.calls[0][1] as AbortSignal;
    await click(button(i18n.t('common.cancel')));
    expect(signal.aborted).toBe(true);
    expect(onDone).toHaveBeenCalledWith([], null);
  });

  it('says when a tool cannot be read, and survives missing lists', async () => {
    nexus.toolImport.mockResolvedValue(
      preview(
        herdr({ status: 'unsupported', folders: null }),
        herdr({ id: 'orca', status: 'open_once', folders: null }),
      ),
    );
    await show();
    expect(text()).toContain(i18n.t('toolImport.unsupported', { tool: 'Herdr' }));
    await click(button('Orca') ?? (document.querySelector('[data-tool=orca]') as HTMLElement));
    expect(text()).toContain(i18n.t('toolImport.openOnce', { tool: 'Orca' }));
  });

  it('offers folders only where open conversations cannot be told', async () => {
    nexus.toolImport.mockResolvedValue({ ...preview(herdr()), conversations: false });
    await show();
    expect(nexus.toolImportConversations).not.toHaveBeenCalled();
    expect(text()).toContain(i18n.t('toolImport.foldersOnly'));
  });

  it('stays hidden without tools, for who only watches and, unless asked, far away', async () => {
    const hidden = () => expect(button(i18n.t('toolImport.open'))).toBeUndefined();
    nexus.toolImport.mockResolvedValue({ tools: null, conversations: true });
    await render();
    hidden();
    await act(async () => root.render(null));
    role.value = 'viewer';
    nexus.toolImport.mockClear();
    await render();
    hidden();
    expect(nexus.toolImport).not.toHaveBeenCalled();
    await act(async () => root.render(null));
    role.value = 'controller';
    nexus.toolImport.mockRejectedValue(Object.assign(new Error('no'), { code: 'LOCAL_ONLY' }));
    await render();
    hidden();
    expect(text()).not.toContain(i18n.t('apiErrors.LOCAL_ONLY'));
    await act(async () => root.render(null));
    await render(true);
    expect(text()).toContain(i18n.t('apiErrors.LOCAL_ONLY'));
  });
});
