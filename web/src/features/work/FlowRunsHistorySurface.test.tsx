// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { MissionRun, Project, WorkPlan } from '../../types';
import { FlowRunsHistorySurface } from './FlowRunsHistorySurface';

vi.mock('./FlowDraftEditor', () => ({
  FlowDraftEditor: ({ initialPlan }: { initialPlan: WorkPlan }) => (
    <p data-editor={initialPlan.id}>{initialPlan.title}</p>
  ),
}));
vi.mock('./FeatureTour', () => ({ FeatureTour: () => null }));

const project = { id: 'project' } as Project;
const plan = (id: string, status: WorkPlan['status'], extra: Partial<WorkPlan> = {}) =>
  ({ id, title: id, status, phases: null, current_revision: 1, ...extra }) as unknown as WorkPlan;
const run = (id: string, plan_id: string, state: string) =>
  ({ id, plan_id, project_id: 'project', state, package_runs: null }) as unknown as MissionRun;

let node: HTMLElement;
let root: Root;
const plans = () =>
  [...node.querySelectorAll('[data-flow-plan]')].map((row) => row.getAttribute('data-flow-plan'));
const runs = () =>
  [...node.querySelectorAll('[data-flow-run]')].map((row) => row.getAttribute('data-flow-run'));
const show = async (onOpenRun = vi.fn()) => {
  await act(async () =>
    root.render(<FlowRunsHistorySurface project={project} agents={[]} onOpenRun={onOpenRun} />),
  );
};
const click = async (target?: Element | null) => act(async () => (target as HTMLElement).click());
const radio = (text: string) =>
  [...node.querySelectorAll('[role="radio"]')].find((item) => item.textContent === text);

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  window.sessionStorage.clear();
  node = document.createElement('div');
  document.body.append(node);
  root = createRoot(node);
});
afterEach(async () => {
  await act(async () => root.unmount());
  node.remove();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('lists plans that still wait and leaves out used and comparison plans', async () => {
  vi.spyOn(nexusApi, 'getPlans').mockResolvedValue([
    plan('draft', 'DRAFT'),
    plan('approved', 'READY'),
    plan('used', 'READY'),
    plan('campaign', 'DRAFT', { structured_facts: { 'nexus.comparison_campaign.id': 'c' } }),
  ]);
  vi.spyOn(nexusApi, 'getRuns').mockResolvedValue([run('run-1', 'used', 'EXECUTING')]);
  await show();
  expect(plans()).toEqual(['draft', 'approved']);
});

it('does not call an approved plan unused when the runs could not be read', async () => {
  vi.spyOn(nexusApi, 'getPlans').mockResolvedValue([
    plan('draft', 'DRAFT'),
    plan('approved', 'READY'),
  ]);
  vi.spyOn(nexusApi, 'getRuns').mockRejectedValue(new Error('down'));
  await show();
  expect(plans()).toEqual(['draft']);
  expect(node.textContent).toContain('Não foi possível ler as execuções');
  await click(radio('Histórico'));
  expect(node.textContent).not.toContain('Nada foi executado ainda');
});

it('tells a failed read apart from an empty list', async () => {
  vi.spyOn(nexusApi, 'getPlans').mockRejectedValue(new Error('down'));
  vi.spyOn(nexusApi, 'getRuns').mockResolvedValue([]);
  await show();
  expect(node.textContent).toContain('Não foi possível ler os planos');
  expect(node.textContent).not.toContain('Nenhum plano esperando');
});

it('opens a plan, comes back to it later and opens a run from the history', async () => {
  vi.spyOn(nexusApi, 'getPlans').mockResolvedValue([plan('draft', 'DRAFT')]);
  vi.spyOn(nexusApi, 'getRuns').mockResolvedValue([run('run-1', 'other', 'FAILED')]);
  const openRun = vi.fn();
  await show(openRun);
  await click(node.querySelector('[data-flow-plan] th button'));
  expect(node.querySelector('[data-editor="draft"]')).not.toBeNull();
  await act(async () => root.unmount());
  root = createRoot(node);
  await show(openRun);
  expect(node.querySelector('[data-editor="draft"]')).not.toBeNull();
  await click([...node.querySelectorAll('button')].find((b) => b.textContent === 'Histórico'));
  expect(runs()).toEqual(['run-1']);
  await click(node.querySelector('[data-flow-run] th button'));
  expect(openRun.mock.calls[0][0].id).toBe('run-1');
});

it('says the history is empty at the top, without a table that has no rows', async () => {
  vi.spyOn(nexusApi, 'getPlans').mockResolvedValue([]);
  vi.spyOn(nexusApi, 'getRuns').mockResolvedValue([]);
  vi.spyOn(nexusApi, 'getComparisons').mockResolvedValue([]);
  vi.spyOn(nexusApi, 'getComparisonCampaigns').mockResolvedValue([]);
  await show();
  await click(radio('Histórico'));
  expect(node.querySelector('table')).toBeNull();
  const empty = [...node.querySelectorAll('*')].find(
    (item) => item.textContent === 'Nada foi executado ainda',
  );
  expect(empty).toBeDefined();
  const comparison = node.querySelector('section');
  if (comparison) {
    expect(empty!.compareDocumentPosition(comparison) & Node.DOCUMENT_POSITION_FOLLOWING).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
  }
});
