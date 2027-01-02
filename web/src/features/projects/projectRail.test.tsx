// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import { ProjectHeadContext } from '../../nexus/useProjectHead';
import type { Project } from '../../types';
import { ProjectRail } from './ProjectRail';

const project = (id: string) =>
  ({ id, name: `Projeto ${id}`, canonical_path: `/w/${id}` }) as Project;
const projects = ['a', 'b', 'c', 'd'].map(project);

let root: Root;
const onOpenGlobal = vi.fn();
const onSelect = vi.fn();
const onClose = vi.fn();

const render = async (props: Partial<React.ComponentProps<typeof ProjectRail>> = {}) => {
  const host = document.createElement('div');
  document.body.append(host);
  root = createRoot(host);
  await act(async () => {
    root.render(
      <ProjectHeadContext.Provider value={{ projectId: 'a', label: 'release/2.4' }}>
        <ProjectRail
          projects={projects}
          selected={projects[0]}
          activeSurface="agents"
          open={false}
          onClose={onClose}
          onSelect={onSelect}
          onCreated={vi.fn()}
          onOpenGlobal={onOpenGlobal}
          {...props}
        />
      </ProjectHeadContext.Provider>,
    );
  });
};
const button = (name: RegExp) =>
  [...document.querySelectorAll('button')].find((item) => name.test(item.textContent || ''))!;
const click = (element: Element) =>
  act(async () => element.dispatchEvent(new MouseEvent('click', { bubbles: true })));

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.spyOn(nexus, 'listProjectSummaries').mockResolvedValue([]);
  vi.spyOn(nexus, 'getAttention').mockResolvedValue({
    needs_you: [],
    completed: [],
    failed: [],
    all_items: [],
    total_needs: 0,
  });
});
afterEach(async () => {
  window.localStorage.clear();
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.restoreAllMocks();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});

describe('Project rail', () => {
  it('marks only the surface on screen as the current page', async () => {
    await render();
    const current = [...document.querySelectorAll('[aria-current="page"]')];
    expect(current.map((item) => item.getAttribute('data-surface'))).toEqual(['agents']);
  });

  it('opens a place and closes the drawer', async () => {
    await render();
    await click(document.querySelector('[data-surface="resources"]')!);
    expect(onOpenGlobal).toHaveBeenCalledWith('resources');
    expect(onClose).toHaveBeenCalled();
  });

  it('says how many decisions wait, and shows nothing when there are none', async () => {
    await render({ decisions: 3 });
    expect(document.querySelector('[data-surface="overview"]')?.textContent).toContain(
      '3 decisões esperam por você',
    );
    await act(async () => root.unmount());
    document.body.replaceChildren();
    await render({ decisions: 0 });
    expect(document.querySelector('[data-surface="overview"]')?.textContent).toBe('Início');
  });

  it('keeps the less used places behind "Mais" until the person opens it', async () => {
    await render();
    const toggle = button(/^Mais$/);
    expect(toggle.getAttribute('aria-expanded')).toBe('false');
    const list = document.getElementById(toggle.getAttribute('aria-controls')!)!;
    expect(list.hidden).toBe(true);
    expect(list.querySelector('[data-surface="maestro"]')).not.toBeNull();

    await click(toggle);
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    expect(list.hidden).toBe(false);
  });

  it('remembers that "Mais" was left open', async () => {
    await render();
    await click(button(/^Mais$/));
    await act(async () => root.unmount());
    document.body.replaceChildren();
    await render();
    expect(button(/^Mais$/).getAttribute('aria-expanded')).toBe('true');
  });

  it('opens "Mais" by itself while the current page is inside it', async () => {
    await render({ activeSurface: 'maestro' });
    expect(button(/^Mais$/).getAttribute('aria-expanded')).toBe('true');
    const current = document.querySelector('[aria-current="page"]');
    expect(current?.closest('[hidden]')).toBeNull();
  });

  it('hides Composer and Flow while the optional features are off', async () => {
    await render();
    const ids = [...document.querySelectorAll('[data-surface]')].map((item) =>
      item.getAttribute('data-surface'),
    );
    expect(ids).toContain('terminals');
    expect(ids).not.toContain('work');
    expect(ids).not.toContain('missions');
  });

  it('shows the real branch and switches project from the tree on demand', async () => {
    await render();
    const trigger = document.querySelector<HTMLButtonElement>('button[aria-controls]')!;
    expect(trigger.textContent).toContain('release/2.4');
    const panel = document.getElementById(trigger.getAttribute('aria-controls')!)!;
    expect(panel.hidden).toBe(true);
    await click(trigger);
    expect(panel.hidden).toBe(false);
    expect(panel.querySelector('input[type="search"]')).not.toBeNull();
    await click(button(/^PRProjeto b/));
    expect(onSelect).toHaveBeenCalledWith(projects[1]);
    expect(panel.hidden).toBe(true);
  });

  it('does not select a project when only its outline is expanded', async () => {
    vi.spyOn(nexus, 'listAgents').mockResolvedValue([]);
    await render();
    await click(document.querySelector('button[aria-controls]')!);
    await click(document.querySelector('[role="treeitem"] button[aria-expanded]')!);
    expect(onSelect).not.toHaveBeenCalled();
    expect(document.querySelector('[role="treeitem"]')?.getAttribute('aria-expanded')).toBe('true');
  });

  it('shows the version pill only for a known version and opens general settings', async () => {
    const onOpenVersion = vi.fn();
    await render({ version: 'unknown', onOpenVersion });
    expect(document.querySelector('[data-testid="rail-version-pill"]')).toBeNull();
    await act(async () => root.unmount());
    document.body.replaceChildren();

    await render({ version: '1.0.1', updateAvailable: true, onOpenVersion });
    const pill = document.querySelector<HTMLButtonElement>('[data-testid="rail-version-pill"]')!;
    expect(pill).not.toBeNull();
    expect(pill.textContent).toBe('v1.0.1');
    expect(pill.getAttribute('data-update')).toBe('true');
    expect(pill.getAttribute('aria-label')).toContain('atualização disponível');
    await click(pill);
    expect(onOpenVersion).toHaveBeenCalledTimes(1);
    expect(onClose).toHaveBeenCalled();
  });
});
