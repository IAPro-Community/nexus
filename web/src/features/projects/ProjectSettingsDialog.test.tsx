// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import type { Project } from '../../types';
import { ProjectSettingsDialog } from './ProjectSettingsDialog';

vi.mock('../../nexus/api', () => ({
  nexus: { getProjectBranches: vi.fn(), updateProject: vi.fn() },
}));

let root: Root;
beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.mocked(nexus.getProjectBranches).mockResolvedValue({ branches: ['main'] } as never);
  vi.mocked(nexus.updateProject)
    .mockReset()
    .mockResolvedValue({} as never);
  root = createRoot(document.body.appendChild(document.createElement('div')));
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
});

const click = (text: string) =>
  act(async () => {
    const button = [...document.querySelectorAll('button')].find(
      (item) => item.textContent === text,
    );
    expect(button, text).toBeTruthy();
    button?.click();
  });

it('keeps a stored provider preference unless the person replaces it', async () => {
  const project = {
    id: 'a',
    name: 'portal',
    default_branch: 'main',
    resource_policy: '{"prefer_provider":"claude"}',
  } as Project;
  const render = () =>
    act(async () =>
      root.render(
        <ProjectSettingsDialog project={project} onClose={() => {}} onSaved={() => {}} />,
      ),
    );
  await render();
  expect(document.querySelector('[data-active="true"]')?.textContent).toBe('Preferir claude');
  await click('Salvar Alterações');
  expect(nexus.updateProject).toHaveBeenLastCalledWith('a', { name: 'portal' });

  act(() => root.render(null));
  await render();
  await click('Preservar limites');
  await click('Salvar Alterações');
  expect(nexus.updateProject).toHaveBeenLastCalledWith('a', {
    name: 'portal',
    resource_policy: 'PRESERVE_QUOTA',
  });
});
