// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { it, expect, vi } from 'vitest';
import '../../../i18n';
import { ExtensionSettings } from './ExtensionSettings';
import { libraryRequest, participating, toggle } from './library';

const api = vi.hoisted(() => vi.fn());
vi.mock('../../../api', () => ({ request: api, NexusRequestError: class extends Error {} }));

const target = { id: 'claude:a', provider: 'claude', name: 'A' };
const policy = { automatic: false, providers: ['claude'], excluded: [], items: {} };
const response = {
  policy,
  targets: [target],
  items: [
    {
      id: 'skill:review',
      kind: 'skill',
      name: 'review',
      variants: [{ digest: 'abc', sources: ['local'] }],
    },
  ],
  actions: null,
  history: null,
  warnings: null,
  revision: 0,
};

it('normalizes nullable responses and respects profile exclusions', async () => {
  api.mockResolvedValueOnce({ ...response, targets: null, items: null });
  const v = await libraryRequest();
  expect(v.targets).toEqual([]);
  expect(v.history).toEqual([]);
  expect(v.warnings).toEqual([]);
  expect(v.items).toEqual([]);
  expect(participating(policy, target)).toBe(true);
  expect(participating({ ...policy, excluded: toggle([], target.id) }, target)).toBe(false);
});
it('requests a preview before applying a selected package', async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  api.mockClear();
  api
    .mockResolvedValueOnce(response)
    .mockResolvedValueOnce({ ...response, token: 'reviewed' })
    .mockResolvedValueOnce({ ...response, revision: 1 });
  const element = document.createElement('div');
  const root = createRoot(element);
  try {
    await act(async () => root.render(<ExtensionSettings />));
    const click = async (selector: string) => {
      const button = element.querySelector<HTMLElement>(selector);
      expect(button).toBeTruthy();
      await act(async () => button?.click());
    };
    expect(api).toHaveBeenCalledTimes(1);
    expect(element.querySelector('[data-tour="extension-library"]')).toBeTruthy();
    await click('article input');
    expect(api).toHaveBeenCalledTimes(1);
    await click('button[data-tone="brand"]');
    const preview = JSON.parse(api.mock.calls[1][1].body);
    expect(preview.token).toBeUndefined();
    expect(preview.policy.items).toEqual({ 'skill:review': { digest: 'abc' } });
    await click('button[data-tone="brand"]');
    expect(JSON.parse(api.mock.calls[2][1].body)).toEqual({ ...preview, token: 'reviewed' });
  } finally {
    await act(async () => root.unmount());
    vi.unstubAllGlobals();
  }
});
