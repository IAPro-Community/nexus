// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { Agent } from '../../types';

const api = vi.hoisted(() => ({ request: vi.fn(), getDesktopAuthToken: vi.fn(() => '') }));
vi.mock('../../api', () => api);
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));

import { OutputsSurface } from './OutputsSurface';

const item = (over: Record<string, unknown>) => ({
  id: String(over.path),
  name: String(over.path).split('/').pop(),
  kind: 'image',
  size: 2048,
  modified: new Date().toISOString(),
  origin: 'filesystem',
  ...over,
});
const list = (items: unknown[] | null, over = {}) => ({
  items,
  total: items?.length ?? 0,
  has_more: false,
  truncated: false,
  ...over,
});
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const mount = () =>
  act(async () =>
    root.render(
      <OutputsSurface projectId="p1" agents={[{ id: 'a1', name: 'Frontend' } as Agent]} />,
    ),
  );
const button = (name: string) =>
  [...document.querySelectorAll('button')].find(
    (entry) =>
      entry.getAttribute('aria-label') === name || entry.textContent?.trim().startsWith(name),
  )!;
const click = (name: string) => act(async () => button(name).click());
const type = (value: string) =>
  act(async () => {
    const input = container.querySelector('input')!;
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input, value);
    input.dispatchEvent(new Event('input', { bubbles: true }));
  });
const lastURL = () => String(api.request.mock.calls.at(-1)?.[0]);

beforeEach(() => {
  vi.clearAllMocks();
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

describe('OutputsSurface', () => {
  it('names an author only for files an agent published', async () => {
    api.request.mockResolvedValue(
      list([
        item({ path: 'img/tela.png', origin: 'agent', agent_id: 'a1' }),
        item({ path: 'solta.png', agent_id: 'a1' }),
        item({ path: 'antiga.png', origin: 'agent', agent_id: 'gone' }),
      ]),
    );
    await mount();
    const cards = [...container.querySelectorAll('li')].map((card) => card.textContent);
    expect(cards[0]).toContain('Imagem, Frontend');
    expect(cards[1]).not.toContain('Frontend');
    expect(cards[2]).toContain('um agente');
  });

  it('says when the search covers only the page on screen', async () => {
    api.request.mockResolvedValue(list([item({ path: 'a.png' })], { total: 90, has_more: true }));
    await mount();
    expect(container.textContent).toContain('1 a 1 de 90');
    expect(container.textContent).not.toContain('desta página');
    await type('zzz');
    expect(container.textContent).toContain('A busca vale só para os arquivos desta página');
    expect(container.textContent).toContain('Nenhum arquivo com esse filtro');
    await click('Mais antigos');
    expect(lastURL()).toContain('offset=48');
  });

  it('goes back to the first page when the kind changes', async () => {
    api.request.mockResolvedValue(list([item({ path: 'a.png' })], { total: 90, has_more: true }));
    await mount();
    await click('Mais antigos');
    await click('Vídeos');
    expect(lastURL()).toContain('offset=0');
    expect(lastURL()).toContain('kind=video');
  });

  it('does not show the answer of a kind that is no longer selected', async () => {
    let late: (value: unknown) => void = () => undefined;
    api.request.mockImplementation((url: string) =>
      url.includes('kind=all')
        ? new Promise((resolve) => (late = resolve))
        : Promise.resolve(list([item({ path: 'filme.mp4', kind: 'video' })])),
    );
    await mount();
    await click('Vídeos');
    await act(async () => late(list([item({ path: 'antiga.png' })])));
    expect(container.textContent).toContain('filme.mp4');
    expect(container.textContent).not.toContain('antiga.png');
  });

  it('does not call a failed read an empty project', async () => {
    api.request.mockRejectedValue(new Error('sem rede'));
    await mount();
    expect(container.textContent).toContain('sem rede');
    expect(container.textContent).not.toContain('Nenhum resultado ainda');
    api.request.mockResolvedValue(list(null));
    await click('Tentar novamente');
    expect(container.textContent).toContain('Nenhum resultado ainda');
  });

  it('walks folders and back through the path', async () => {
    api.request.mockImplementation((url: string) =>
      Promise.resolve(
        url.includes('/outputs')
          ? list([])
          : url.includes('docs%2Fapi')
            ? { entries: null }
            : url.includes('path=docs')
              ? { entries: [{ name: 'api', path: 'docs/api', is_dir: true }] }
              : { entries: [{ name: 'docs', path: 'docs', is_dir: true }] },
      ),
    );
    await mount();
    await click('Ver pastas');
    await click('docs');
    await click('api');
    expect(container.textContent).toContain('Nada para mostrar nesta pasta');
    await click('Projeto');
    expect(lastURL()).toContain('path=.');
    expect(container.querySelector('[aria-current="location"]')?.textContent).toBe('Projeto');
  });

  it('opens a preview, admits when it fails and offers only stored versions', async () => {
    const image = item({ path: 'a.png', revisions: 2 });
    api.request.mockImplementation((url: string) =>
      Promise.resolve(
        url.includes('history')
          ? {
              versions: [
                { number: 2, size: 2048, snapshot: true },
                { number: 1, size: 1024, snapshot: false },
              ],
            }
          : list([image]),
      ),
    );
    await mount();
    await click('a.png');
    const dialog = document.querySelector('[role="dialog"]')!;
    await act(async () => dialog.querySelector('img')!.dispatchEvent(new Event('error')));
    expect(dialog.textContent).toContain('A prévia não abriu');
    expect(button('Versão 2').disabled).toBe(false);
    expect(button('Versão 1').disabled).toBe(true);
    expect(dialog.textContent).toContain('cópia não guardada');
  });

  it('shows text as text and never frames a file the server refuses to frame', async () => {
    api.request.mockResolvedValue(
      list([
        item({ path: 'nota.html', kind: 'text', size: 900_000 }),
        item({ path: 'contrato.pdf', kind: 'document' }),
      ]),
    );
    const fetchMock = vi.fn((_url: string, _init: RequestInit) =>
      Promise.resolve(new Response('<b>oi</b>', { status: 206 })),
    );
    vi.stubGlobal('fetch', fetchMock);
    const dialog = () => document.querySelector('[role="dialog"]')!;
    try {
      await mount();
      button('nota.html').focus();
      await click('nota.html');
      await act(async () => {
        await vi.waitFor(() => expect(dialog().querySelector('pre')).not.toBeNull());
      });
      expect(dialog().querySelector('pre')?.textContent).toBe('<b>oi</b>');
      expect(dialog().textContent).toContain('só o começo');
      expect(new Headers(fetchMock.mock.calls[0][1].headers).get('Range')).toBe('bytes=0-262143');
      await click('Fechar janela');
      await vi.waitFor(() => expect(document.activeElement?.textContent).toContain('nota.html'));
      await click('contrato.pdf');
      expect(dialog().textContent).toContain('não tem prévia');
      expect(document.querySelector('iframe')).toBeNull();
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
