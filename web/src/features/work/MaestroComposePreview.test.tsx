// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { MaestroComposePreviewResult, Project, WorkPlan } from '../../types';
import { MaestroComposePreview } from './MaestroComposePreview';

const project = { id: 'project' } as Project;
const planFor = (artifact: string): WorkPlan => ({
  id: `plan-${artifact}`,
  project_id: 'project',
  title: '',
  description: '',
  status: 'DRAFT',
  current_revision: 1,
  structured_facts: {
    'nexus.source_artifact_id': artifact,
    'nexus.source_artifact_revision': '1',
  },
  phases: [],
  created_at: '',
  updated_at: '',
});
const result = (id: string, version = 1): MaestroComposePreviewResult => ({
  schemaVersion: 1,
  authority: 'MAESTRO',
  source: 'maestro-semantic-planner',
  providerId: 'codex',
  reviewOnly: true,
  executable: false,
  requiresApproval: true,
  artifact: { id, version, sha256: 'a'.repeat(64) },
  context: { contentDigest: 'b'.repeat(64) },
  validation: { valid: true, blockers: [], warnings: [] },
  tasks: [
    { id: 'api', title: 'API', objective: 'Build', dependsOn: [], acceptanceCriteria: ['Works'] },
  ],
});

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

function mount() {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const container = document.createElement('div');
  const root = createRoot(container);
  const show = (artifact: string) =>
    act(async () =>
      root.render(
        <MaestroComposePreview project={project} plan={planFor(artifact)} onApply={vi.fn()} />,
      ),
    );
  const buttons = () => [...container.querySelectorAll<HTMLButtonElement>('button')];
  const ask = async () => {
    await act(async () => container.querySelector<HTMLElement>('input[type=checkbox]')!.click());
    await act(async () => buttons()[0].click());
  };
  return { container, root, show, buttons, ask };
}

it('does not let the answer for the previous plan release a newer request', async () => {
  const pending: Array<(value: MaestroComposePreviewResult) => void> = [];
  const call = vi
    .spyOn(nexusApi, 'previewMaestroComposition')
    .mockImplementation(() => new Promise((resolve) => pending.push(resolve)));
  const { container, root, show, buttons, ask } = mount();
  await show('one');
  await ask();
  await show('two');
  await ask();
  expect(call).toHaveBeenCalledTimes(2);
  await act(async () => pending[0](result('one')));
  await act(async () => container.querySelector<HTMLElement>('input[type=checkbox]')!.click());
  expect(buttons()[0].disabled).toBe(true);
  expect(container.querySelector('ol')).toBeNull();
  await act(async () => pending[1](result('two')));
  expect(container.querySelector('ol')).not.toBeNull();
  await act(async () => root.unmount());
});

it('explains and blocks a proposal made from another version of the prompt', async () => {
  vi.spyOn(nexusApi, 'previewMaestroComposition').mockResolvedValue(result('one', 2));
  const { container, root, show, buttons, ask } = mount();
  await show('one');
  await ask();
  expect(container.querySelector('ol')).not.toBeNull();
  expect(buttons().at(-1)!.disabled).toBe(true);
  expect(container.querySelector('[data-origin-mismatch]')).not.toBeNull();
  await act(async () => root.unmount());
});
