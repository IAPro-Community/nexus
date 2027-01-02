// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerProviderResource } from '../../typeDefs/usage';

const mocks = vi.hoisted(() => ({ assignments: vi.fn(), metrics: vi.fn(), usage: vi.fn() }));
vi.mock('../../nexus/api', () => ({
  nexus: {
    listManagerAssignments: mocks.assignments,
    listManagerMetrics: mocks.metrics,
    getManagerUsage: mocks.usage,
  },
}));

import { ManagerAccountsPanel } from './ManagerAccountsPanel';

const now = new Date(2026, 11, 30, 15, 0).getTime();
const HOUR = 3_600_000;
const at = (hours: number) => new Date(now + hours * HOUR).toISOString();

const account = (
  name: string,
  provider: string,
  used: number,
  elapsed: number,
  resetIn: number,
  state = 'ready',
) =>
  ({
    id: name,
    provider,
    profile: name,
    display_name: name,
    authenticated: true,
    rate_limited: false,
    identity_verified: true,
    account_scope: {
      provider_id: provider,
      profile_id: name,
      account_id: name,
      identity_version: '1',
    },
    quota_view: {
      status: 'LIVE',
      fetched_at: at(-0.02),
      model_groups: [
        {
          key: '',
          name: '',
          windows: [
            { kind: '5h', remaining: 90, reset_time: at(2) },
            { kind: 'weekly', remaining: 100 - used, reset_time: at(resetIn) },
          ],
        },
      ],
    },
    insight: {
      state,
      next_action: 'use',
      windows: [
        {
          kind: '5h',
          state: 'measured',
          remaining: 90,
          pace: -50,
          reset_at: at(2),
          forecast: { status: 'lasts' },
        },
        {
          kind: 'weekly',
          state: 'measured',
          remaining: 100 - used,
          pace: used - elapsed,
          reset_at: at(resetIn),
          forecast: { status: 'lasts' },
        },
      ],
    },
  }) as unknown as ManagerProviderResource;

const accounts = [
  account('ia1', 'claude', 17, 30, 100),
  account('ia2', 'claude', 37, 97, 4),
  account('ia9', 'claude', 60, 47, 88),
  account('cx', 'codex', 5, 50, 90, 'stale'),
];

let container: HTMLElement;
let root: Root;
const render = async () => {
  await act(async () => {
    root.render(<ManagerAccountsPanel portal showCosts={false} accounts={accounts} now={now} />);
  });
};
const rows = () => [
  ...container.querySelectorAll<HTMLElement>('tbody tr:not([data-group], [data-empty])'),
];
const names = () => rows().map((row) => row.querySelector('strong')?.textContent);
const click = (target: Element | null | undefined) =>
  act(async () => {
    if (!(target instanceof HTMLElement)) throw new Error('missing target');
    target.click();
  });
const chip = (id: string) => container.querySelector<HTMLElement>(`[data-filter="${id}"]`);
const choose = (label: string, value: string) =>
  act(async () => {
    const select = container.querySelector<HTMLSelectElement>(`select[aria-label="${label}"]`)!;
    select.value = value;
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
const hints = (row: number) =>
  [...rows()[row].querySelectorAll('button')].filter((item) => /Limite/.test(item.textContent!));
const tooltip = () => document.querySelector('[role="tooltip"]');

describe('accounts of the Manager page', () => {
  beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    globalThis.ResizeObserver ??= class {
      observe() {}
      unobserve() {}
      disconnect() {}
    };
    window.localStorage.clear();
    mocks.assignments.mockResolvedValue([
      { scope_key: 'claude/ia1/1', assigned_to: 'Ana', team: 'Suporte', revision: 1 },
      { scope_key: 'claude/ia9/1', assigned_to: 'Bia', team: 'Vendas', revision: 1 },
    ]);
    mocks.metrics.mockResolvedValue([]);
    mocks.usage.mockResolvedValue({ series: [] });
    container = document.body.appendChild(document.createElement('div'));
    root = createRoot(container);
  });
  afterEach(() => {
    act(() => root.unmount());
    document.body.replaceChildren();
  });

  it('says what to do with each account', async () => {
    await render();
    const [, , ia2, ia9] = rows().map((row) => row.textContent);
    expect(names()).toEqual(['cx', 'ia1', 'ia2', 'ia9']);
    expect(rows()[1].textContent).toContain('Pode usar normalmente');
    expect(ia2).toMatch(/Aproveite: 63% livre até hoje, 19:00/);
    expect(ia2).toContain('em 4 horas');
    expect(ia9).toContain('Reduza o uso');
    expect(ia9).toContain('Previsão de acabar');
    expect(rows()[0].textContent).toContain('Aguarde a próxima leitura');
  });

  it('counts in each button exactly what the list shows', async () => {
    await render();
    for (const id of ['ok', 'risk', 'unassigned', 'unknown', 'all']) {
      await click(chip(id));
      expect(chip(id)!.getAttribute('aria-pressed')).toBe('true');
      expect(chip(id)!.querySelector('b')!.textContent).toBe(String(rows().length));
    }
    await choose('Provedor', 'codex');
    expect(names()).toEqual(['cx']);
    expect(chip('ok')!.querySelector('b')!.textContent).toBe('0');
    await click(chip('ok'));
    expect(rows()).toHaveLength(0);
    await click(
      [...container.querySelectorAll('button')].find((b) => b.textContent === 'Limpar filtros'),
    );
    expect(rows()).toHaveLength(4);
  });

  it('sorts by the column title, groups, and remembers both', async () => {
    await render();
    const title = (text: string) =>
      [...container.querySelectorAll('thead button')].find((b) => b.textContent!.includes(text));
    await click(title('Uso da cota'));
    expect(names()[0]).toBe('ia9');
    expect(title('Uso da cota')!.closest('th')!.getAttribute('aria-sort')).toBe('descending');
    await click(title('Uso da cota'));
    expect(names()).toEqual(['ia1', 'ia2', 'ia9', 'cx']);
    expect(rows()[3].textContent).toContain('Sem dados agora');
    expect(rows()[3].textContent).not.toContain('5% usado');
    await choose('Agrupar por', 'team');
    const groups = [...container.querySelectorAll('[data-group]')].map((row) => row.textContent);
    expect(groups).toHaveLength(3);
    expect(groups[0]).toContain('Suporte1 conta · uso médio 17%');
    expect(groups[1]).toContain('1 em atenção');
    expect(groups[2]).toContain('Sem equipe2 contas');

    act(() => root.unmount());
    root = createRoot(container);
    await render();
    expect(container.querySelectorAll('[data-group]')).toHaveLength(3);
    expect(title('Uso da cota')!.closest('th')!.getAttribute('aria-sort')).toBe('ascending');
  });

  it('explains a limit by touch without opening the editor', async () => {
    await render();
    const [short, week] = hints(2);
    await click(week);
    expect(tooltip()?.textContent).toContain('Total que a conta pode usar em 7 dias');
    expect(tooltip()?.textContent).toContain('Já usou 37% da cota. Restam 63%');
    expect(tooltip()?.textContent).toContain('Já passaram 97% do período');
    expect(tooltip()?.textContent).toContain('hoje, 19:00 (em 4 horas)');
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    await act(async () => {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    });
    expect(tooltip()).toBeNull();
    await act(async () => short.focus());
    expect(tooltip()?.textContent).toContain('Limite curto, para picos de uso');
  });

  it('keeps the bar and the number on the used side in the editor', async () => {
    await render();
    await click(rows()[2]);
    const dialog = document.querySelector('[role="dialog"]')!;
    expect(dialog.textContent).toContain('37% usado');
    expect(dialog.textContent).toContain('Restam 63%. Já passaram 97% do período.');
    expect(document.body.textContent).not.toMatch(/reset/i);
  });

  it('hides the provider code of a limit unless it tells two apart', async () => {
    const coded = structuredClone(accounts[1]);
    for (const window of coded.insight!.windows!) window.group = 'claude_gpt';
    for (const group of coded.quota_view!.model_groups!) {
      group.key = 'claude_gpt';
      group.name = 'claude_gpt';
    }
    const mixed = structuredClone(coded);
    Object.assign(mixed, { id: 'mixed', profile: 'mixed', display_name: 'mixed' });
    Object.assign(mixed.account_scope!, { profile_id: 'mixed', account_id: 'mixed' });
    mixed.insight!.windows![0].group = 'gemini';
    await act(async () => {
      root.render(<ManagerAccountsPanel portal accounts={[coded, mixed]} now={now} />);
    });
    expect(rows()[0].textContent).toContain('Limite semanal');
    expect(rows()[0].textContent).not.toContain('claude_gpt');
    expect(rows()[1].textContent).toContain('claude_gpt · Limite semanal');
    await click(rows()[0]);
    const dialog = document.querySelector('[role="dialog"]')!;
    expect(dialog.textContent).toContain('Limite semanal');
    expect(dialog.textContent).not.toContain('claude_gpt');
  });
});
