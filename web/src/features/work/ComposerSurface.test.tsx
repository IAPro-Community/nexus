// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import type { ComposerSessionView, Project } from '../../types';
import { ComposerReadOnlyHistory } from './ComposerReadOnlyHistory';
import { ComposerSurface } from './ComposerSurface';

const project = { id: 'p1', canonical_path: '/tmp/p1' } as Project;
const saved = (id: string, extra: object = {}, brief: object = {}) =>
  ({
    session: {
      id,
      project_id: 'p1',
      title: `Plano ${id}`,
      state: 'EXPLORING',
      revision: 1,
      ...extra,
    },
    brief: { goal: `Objetivo ${id}`, readiness: { state: 'EXPLORING' }, ...brief },
    turns: null,
    skills: null,
    artifacts: null,
  }) as unknown as ComposerSessionView;
const question = {
  unknowns: [
    {
      id: 'u1',
      question: 'Qual login?',
      status: 'OPEN',
      severity: 'BLOCKING',
      suggested_options: ['OAuth', 'Local'],
    },
  ],
};

let root: Root;
let host: HTMLElement;
const settle = () => act(async () => void (await new Promise((done) => setTimeout(done, 5))));
const render = async (node: React.ReactNode) => {
  await act(async () => root.render(node));
  await settle();
};
const surface = (
  <ComposerSurface
    project={project}
    onTransformFlow={vi.fn()}
    intelligenceLabel="local"
    memoryCount={null}
  />
);
const click = async (name: string | RegExp) => {
  const node = [...document.querySelectorAll('button')].find((item) =>
    typeof name === 'string'
      ? item.textContent?.trim() === name
      : name.test(item.textContent || ''),
  );
  if (!node) throw new Error(`no button ${name}`);
  await act(async () => node.click());
  await settle();
};

beforeEach(() => {
  Element.prototype.scrollTo = (() => undefined) as typeof Element.prototype.scrollTo;
  Element.prototype.scrollIntoView = () => undefined;
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: query.includes('min-width: 768px'),
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
  vi.spyOn(nexus, 'listAgents').mockResolvedValue([]);
  vi.spyOn(nexus, 'listComposerSkillCatalog').mockResolvedValue([]);
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(() => {
  window.sessionStorage.clear();
  act(() => root.unmount());
  document.body.innerHTML = '';
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('ComposerSurface', () => {
  it('says the saved plans could not be read instead of showing none', async () => {
    const list = vi.spyOn(nexus, 'listComposerSessions').mockRejectedValue(new Error('offline'));
    await render(surface);
    expect(host.textContent).toContain('Não foi possível ler os planejamentos salvos.');
    list.mockResolvedValue([saved('a').session]);
    await click('Tentar de novo');
    expect(host.textContent).toContain('Plano a');
    expect(host.textContent).not.toContain('Não foi possível ler');
  });

  it('answers the pending decision for the plan on screen', async () => {
    vi.spyOn(nexus, 'listComposerSessions').mockResolvedValue([saved('a').session]);
    vi.spyOn(nexus, 'getComposerSession').mockResolvedValue(saved('a', {}, question));
    const resolve = vi
      .spyOn(nexus, 'resolveComposerUnknown')
      .mockResolvedValue(saved('a', { revision: 2 }, { decisions: ['OAuth'] }));
    await render(surface);
    expect(host.textContent).toContain('Falta uma decisão sua');
    expect(host.textContent).toContain('Falta 1 decisão sua.');
    await click('OAuth');
    expect(resolve).toHaveBeenCalledWith('a', 'u1', 'OAuth', 'ANSWERED', 1);
    expect(host.textContent).not.toContain('Falta uma decisão sua');
    expect(host.textContent).toContain('Decisões tomadas');
  });

  it('keeps a late answer away from the plan opened afterwards', async () => {
    vi.spyOn(nexus, 'listComposerSessions').mockResolvedValue([saved('a').session]);
    vi.spyOn(nexus, 'getComposerSession').mockResolvedValue(saved('a', {}, question));
    let finish: (value: ComposerSessionView) => void = () => undefined;
    vi.spyOn(nexus, 'resolveComposerUnknown').mockReturnValue(
      new Promise((done) => (finish = done)),
    );
    await render(surface);
    await click('OAuth');
    vi.mocked(nexus.getComposerSession).mockResolvedValue(saved('b'));
    await act(async () => {
      window.dispatchEvent(
        new CustomEvent('nexus:composer:focus', { detail: { projectId: 'p1', sessionId: 'b' } }),
      );
    });
    await settle();
    await act(async () => finish(saved('a', { revision: 2 })));
    await settle();
    expect(host.textContent).toContain('Objetivo b');
    expect(host.textContent).not.toContain('Objetivo a');
  });

  it('brings unsent text back after the screen is opened again', async () => {
    const type = async (text: string) => {
      const field = host.querySelector('textarea') as HTMLTextAreaElement;
      await act(async () => {
        Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
          field,
          text,
        );
        field.dispatchEvent(new Event('input', { bubbles: true }));
      });
      await settle();
    };
    const reopen = async () => {
      await act(async () => root.unmount());
      root = createRoot(host);
      await render(surface);
    };
    const list = vi.spyOn(nexus, 'listComposerSessions').mockResolvedValue([]);
    await render(surface);
    await type('Objetivo ainda não enviado');
    await reopen();
    expect(host.querySelector('textarea')?.value).toBe('Objetivo ainda não enviado');

    list.mockResolvedValue([saved('a').session]);
    vi.spyOn(nexus, 'getComposerSession').mockResolvedValue(saved('a'));
    await reopen();
    await type('Mensagem ainda não enviada');
    await reopen();
    expect(host.querySelector('textarea')?.value).toBe('Mensagem ainda não enviada');
  });

  it('asks for confirmation before finishing with open questions', async () => {
    vi.spyOn(nexus, 'listComposerSessions').mockResolvedValue([saved('a').session]);
    vi.spyOn(nexus, 'getComposerSession').mockResolvedValue(saved('a', {}, question));
    const finalize = vi.spyOn(nexus, 'finalizeComposerSession');
    await render(surface);
    await click('Revisar e finalizar');
    expect(finalize).not.toHaveBeenCalled();
    expect(host.textContent).toContain('Concluir com lacunas em aberto');
  });

  it('offers no editing on a finished plan', async () => {
    const done = saved('a', { state: 'FINALIZED' });
    done.artifacts = [{ id: 'x', version: 1, content: 'Faça', hash: 'h' }] as never;
    vi.spyOn(nexus, 'listComposerSessions').mockResolvedValue([done.session]);
    vi.spyOn(nexus, 'getComposerSession').mockResolvedValue(done);
    vi.spyOn(nexus, 'refineComposerArtifact').mockRejectedValue(new Error('IA fora'));
    window.sessionStorage.setItem('nexus:composer:focus:p1', 'a');
    await render(surface);
    expect(host.querySelector('textarea')).toBeNull();
    expect(host.textContent).toContain('Transformar em Flow');
    expect(host.textContent).toContain('Salvar versão 2');
  });
});

describe('ComposerReadOnlyHistory', () => {
  it('separates a failed read from an empty project', async () => {
    const list = vi.spyOn(nexus, 'listComposerSessions').mockRejectedValue(new Error('sem rede'));
    await render(<ComposerReadOnlyHistory projectId="p1" onRetry={vi.fn()} />);
    expect(host.textContent).toContain('sem rede');
    expect(host.textContent).not.toContain('Nenhum planejamento salvo');
    list.mockResolvedValue([]);
    await click('Tentar de novo');
    expect(host.textContent).toContain('Nenhum planejamento salvo');
  });
});
