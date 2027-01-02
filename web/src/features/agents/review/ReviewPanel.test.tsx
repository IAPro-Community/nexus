// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../../i18n';
import { nexus } from '../../../nexus/api';
import type { Agent, GitDiffResult, Project } from '../../../types';
import { ReviewPanel } from './ReviewPanel';

const session = vi.hoisted(() => ({ role: 'controller' as string }));
vi.mock('../../../shared/useSessionRole', () => ({ useSessionRole: () => session.role }));
vi.mock('../../../nexus/api', () => ({
  nexus: {
    getProjectBranches: vi.fn(),
    getProjectGitDiff: vi.fn(),
    gitIndex: vi.fn(),
    getRun: vi.fn(),
    getRunEvidenceBundle: vi.fn(),
    askAgent: vi.fn(),
  },
}));

const runtimes = vi.hoisted(() => ({ getRuntimes: vi.fn() }));
vi.mock('../../../api', () => ({ api: runtimes }));

const diff = {
  project_id: 'p',
  dir: '/repo',
  branch: 'minha-branch',
  index_head: 'abc',
  index_fingerprint: 'fp',
  diff_text: 'x',
  truncated: false,
  is_clean: false,
  files: [
    { path: 'a.ts', status: 'modified', additions: 1, deletions: 1, index_status: 'M' },
    { path: 'novo.png', status: 'untracked', additions: 0, deletions: 0, index_status: '?' },
  ],
  file_patches: [{ path: 'a.ts', patch: '@@ -1 +1 @@\n-antes\n+depois' }],
  verification: {
    status: 'failed',
    run_id: 'run-1',
    passed_count: 1,
    failed_count: 1,
    command: 'make lint',
    results: [
      { command: 'make test', passed: true, exit_code: 0 },
      { command: 'make lint', passed: false, exit_code: 2, output_snippet: 'main.go:3 unused' },
    ],
  },
} as unknown as GitDiffResult;

let host: HTMLDivElement;
let root: Root;
const render = async () => {
  await act(async () =>
    root.render(
      <ReviewPanel
        project={{ id: 'p', name: 'P', canonical_path: '/repo' } as Project}
        agents={[{ id: 'ag', name: 'Codex' } as Agent, { id: 'autor', name: 'Claude' } as Agent]}
      />,
    ),
  );
};
const button = (name: string) =>
  [...host.querySelectorAll('button')].find((item) =>
    (item.getAttribute('aria-label') || item.textContent || '').trim().startsWith(name),
  );
const press = (name: string) =>
  act(async () => {
    expect(button(name), name).toBeDefined();
    button(name)!.click();
  });

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  vi.clearAllMocks();
  session.role = 'controller';
  runtimes.getRuntimes.mockResolvedValue([]);
  vi.mocked(nexus.getProjectBranches).mockResolvedValue({ worktrees: null } as never);
  vi.mocked(nexus.getProjectGitDiff).mockResolvedValue(diff);
  vi.mocked(nexus.gitIndex).mockResolvedValue({} as never);
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
});

describe('ReviewPanel', () => {
  it('opens read only and offers staging and commit only after the release', async () => {
    await render();
    expect(host.textContent).toContain('Só leitura');
    expect(host.querySelector('[data-review-commit]')).toBeNull();
    expect(button('Adicionar')).toBeUndefined();
    expect(button('Remover')).toBeUndefined();

    await press('Liberar alterações');
    expect(host.querySelector('[data-review-commit]')).not.toBeNull();
    await press('Adicionar novo.png');
    expect(nexus.gitIndex).toHaveBeenCalledTimes(1);

    await press('Voltar a só leitura');
    expect(host.querySelector('[data-review-commit]')).toBeNull();
    expect(button('Adicionar')).toBeUndefined();
  });

  it('gives a view-only session no way to release changes or write to an agent', async () => {
    session.role = 'viewer';
    await render();
    expect(host.textContent).toContain('Só leitura');
    expect(button('Liberar alterações')).toBeUndefined();
    expect(host.querySelector('textarea')).toBeNull();
  });

  it('lists the commands that ran, with the failure and its output', async () => {
    await render();
    await press('Testes 1/2');
    const states = [...host.querySelectorAll('[data-check-state]')].map((item) =>
      item.getAttribute('data-check-state'),
    );
    expect(states).toEqual(['failed', 'passed']);
    expect(host.textContent).toContain('main.go:3 unused');
    expect(host.textContent).toContain('Código de saída 2');
  });

  it('says that nothing was recorded instead of implying success', async () => {
    vi.mocked(nexus.getProjectGitDiff).mockResolvedValue({
      ...diff,
      verification: { status: 'missing' },
    });
    await render();
    await press('Testes');
    expect(host.textContent).toContain('Nenhum teste registrado');
    await press('Provas');
    expect(host.textContent).toContain('Nenhuma prova registrada');
    expect(nexus.getRun).not.toHaveBeenCalled();
  });

  it('does not show the patch of another file for one that has none', async () => {
    await render();
    await press('novo.png');
    expect(host.textContent).toContain('Este arquivo não tem diff para mostrar');
    expect(host.textContent).not.toContain('depois');
  });

  it('drops changes it could not read again', async () => {
    await render();
    vi.mocked(nexus.getProjectGitDiff).mockRejectedValue(new Error('git indisponível'));
    await press('Atualizar');
    expect(host.textContent).toContain('git indisponível');
    expect(host.textContent).not.toContain('a.ts');
  });

  it('suggests the agent that last ran in the reviewed folder', async () => {
    runtimes.getRuntimes.mockResolvedValue([
      { agent_id: 'autor', workspace: '/repo', started_at: '2026-01-01T00:00:00Z' },
    ]);
    await render();
    const picker = [...host.querySelectorAll('select')].find((item) =>
      [...item.options].some((option) => option.value === 'autor'),
    );
    expect(picker?.value).toBe('autor');
  });

  describe('when the folder changes', () => {
    const other = {
      ...diff,
      branch: 'outra',
      files: [{ path: 'b.ts', status: 'modified', additions: 1, deletions: 0, index_status: ' ' }],
      file_patches: [{ path: 'b.ts', patch: '@@ -1 +1 @@\n+na-pasta-b' }],
    } as unknown as GitDiffResult;
    const folderSelect = () =>
      [...host.querySelectorAll('select')].find((item) =>
        [...item.options].some((option) => option.value === '/repo-b'),
      )!;
    const choose = (element: HTMLSelectElement | HTMLTextAreaElement, value: string) =>
      act(async () => {
        const type = Object.getPrototypeOf(element);
        Object.getOwnPropertyDescriptor(type, 'value')!.set!.call(element, value);
        element.dispatchEvent(new Event('input', { bubbles: true }));
        element.dispatchEvent(new Event('change', { bubbles: true }));
      });
    beforeEach(() => {
      vi.mocked(nexus.getProjectBranches).mockResolvedValue({
        worktrees: [{ path: '/repo-b', branch: 'outra' }],
      } as never);
      vi.mocked(nexus.getProjectGitDiff).mockImplementation(async (_id, folder) =>
        folder === '/repo-b' ? other : diff,
      );
    });

    it('never shows the old folder because an action there finished late', async () => {
      let finish = () => {};
      vi.mocked(nexus.gitIndex).mockReturnValue(
        new Promise((resolve) => {
          finish = () => resolve({} as never);
        }),
      );
      await render();
      await press('Liberar alterações');
      await press('Adicionar todos');
      await choose(folderSelect(), '/repo-b');
      await act(async () => finish());

      expect(host.textContent).toContain('na-pasta-b');
      expect(host.textContent).not.toContain('depois');
    });

    it('locks changes again and forgets the request written about the other one', async () => {
      await render();
      await press('Liberar alterações');
      await choose(host.querySelector('textarea')!, 'ajuste isto');
      await choose(folderSelect(), '/repo-b');

      expect(button('Liberar alterações')).toBeDefined();
      expect(button('Adicionar todos')).toBeUndefined();
      expect(host.querySelector('textarea')!.value).toBe('');
    });
  });

  it('shows the file cited in a terminal, in its folder, without releasing changes', async () => {
    const element = (at: string, file: string, workspace: string) => (
      <ReviewPanel
        project={{ id: 'p', name: 'P', canonical_path: '/repo' } as Project}
        agents={[]}
        focus={{ at, file, workspace }}
      />
    );
    await act(async () => root.render(element('1', 'novo.png', '/repo')));
    const current = () => host.querySelector('[aria-current="true"]')?.textContent;
    expect(current()).toContain('novo.png');
    expect(nexus.getProjectGitDiff).toHaveBeenLastCalledWith('p', undefined, 'all');
    await press('a.ts');
    // The same mention clicked again brings the file back.
    await act(async () => root.render(element('2', 'novo.png', '/repo-wt')));
    expect(current()).toContain('novo.png');
    expect(nexus.getProjectGitDiff).toHaveBeenLastCalledWith('p', '/repo-wt', 'all');
    expect(host.textContent).toContain('Só leitura');
  });

  it('falls back to the first file when the selected one is gone', async () => {
    await render();
    await press('novo.png');
    vi.mocked(nexus.getProjectGitDiff).mockResolvedValue({
      ...diff,
      files: diff.files!.slice(0, 1),
    });
    await press('Atualizar');
    expect(host.textContent).toContain('depois');
  });
});

describe('notes in the review', () => {
  const pick = () => button('Comentar a linha 1');
  const write = (value: string) =>
    act(async () => {
      const field = host.querySelector('textarea')!;
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!.call(
        field,
        value,
      );
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });

  it('offers no line to comment when nothing can be written', async () => {
    session.role = 'viewer';
    await render();
    expect(pick()).toBeUndefined();
  });

  it('keeps the notes while the scope of the diff changes', async () => {
    await render();
    await write('confira o total');
    await press('Juntar nota');
    await act(async () => {
      const scope = [...host.querySelectorAll('select')].find((item) =>
        [...item.options].some((option) => option.value === 'staged'),
      )!;
      Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')!.set!.call(
        scope,
        'staged',
      );
      scope.dispatchEvent(new Event('change', { bubbles: true }));
    });
    expect(vi.mocked(nexus.getProjectGitDiff).mock.calls.length).toBeGreaterThan(1);
    expect(host.textContent).toContain('confira o total');
  });
});
