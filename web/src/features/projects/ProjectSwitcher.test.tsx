// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { Agent, Project, ProjectAgentSummary } from '../../types';
import { ProjectSwitcher } from './ProjectSwitcher';
import type { ProjectOutlineAttention } from './useProjectRailOutline';
import type { useProjectRailOutline } from './useProjectRailOutline';

const projects = ['a', 'b', 'c', 'd'].map(
  (id) => ({ id, name: `Projeto ${id}`, canonical_path: `/w/${id}` }) as Project,
);
const outline: ReturnType<typeof useProjectRailOutline> = {
  summaryMap: new Map<string, ProjectAgentSummary>(),
  attentionByProject: new Map<string, ProjectOutlineAttention>(),
  expandedIds: new Set<string>(),
  agentsByProject: new Map<string, Agent[]>(),
  loadingAgents: new Set<string>(),
  toggleExpanded: () => true,
  setExpanded: () => undefined,
  loadAgents: async () => undefined,
  invalidateAgents: () => undefined,
  refreshOutline: async () => undefined,
};

describe('ProjectSwitcher keyboard focus', () => {
  let root: Root;
  let host: HTMLDivElement;

  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('returns focus to the trigger when Escape closes the project list', async () => {
    await act(async () => {
      root.render(
        <ProjectSwitcher
          projects={projects}
          selected={projects[0]}
          outline={outline}
          onSelect={vi.fn()}
          onAdd={vi.fn()}
          onOpenAgent={vi.fn()}
          onOpenAttention={vi.fn()}
          onProjectContextMenu={vi.fn()}
          onAgentContextMenu={vi.fn()}
        />,
      );
    });

    const trigger = host.querySelector<HTMLButtonElement>('button[aria-controls]');
    const filter = host.querySelector<HTMLInputElement>('input[type="search"]');
    expect(trigger).not.toBeNull();
    expect(filter).not.toBeNull();
    await act(async () => trigger?.click());
    filter?.focus();
    await act(async () => {
      filter?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    });

    expect(trigger?.getAttribute('aria-expanded')).toBe('false');
    expect(document.activeElement).toBe(trigger);
  });
});
