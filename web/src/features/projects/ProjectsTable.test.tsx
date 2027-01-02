import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import '../../i18n';
import type { Project, RuntimeSession } from '../../types';
import { ProjectsTable } from './ProjectsTable';
import type { ProjectGit } from './projectRowModel';

const projects = [
  { id: 'a', name: 'portal', canonical_path: '/w/portal' },
  { id: 'b', name: 'antigo', canonical_path: '/w/antigo' },
] as Project[];
const noop = () => undefined;
const render = (counts: ReadonlyMap<string, number> | null, git: [string, ProjectGit][]) =>
  renderToStaticMarkup(
    <ProjectsTable
      projects={projects}
      selectedId="a"
      git={new Map(git)}
      agentCounts={counts}
      runtimes={[
        {
          project_id: 'a',
          state: 'RUNNING',
          attention_kind: 'needs_user',
          attention_context: 'Continue?',
          prompt_kind: 'yn',
        } as RuntimeSession,
      ]}
      canRemove
      onOpen={noop}
      actions={{
        onReview: noop,
        onSwitchBranch: noop,
        onConfigure: noop,
        onOpenInOS: noop,
        onCopyPath: noop,
        onRemove: noop,
      }}
    />,
  );

describe('ProjectsTable', () => {
  it('shows branch, changes, agents and who waits', () => {
    const html = render(new Map([['a', 2]]), [
      ['a', { kind: 'ready', branch: 'main', detached: false, changes: 1, worktrees: [] }],
      ['b', { kind: 'missing' }],
    ]);
    for (const text of [
      'main',
      '1 arquivo alterado',
      '2 agentes',
      '1 espera você',
      'Nenhum agente',
    ])
      expect(html).toContain(text);
    expect(html).toContain('Pasta não encontrada');
    expect(html).not.toContain('Sem mudanças');
    expect(html.match(/aria-current="true"/g)).toHaveLength(1);
  });

  it('does not turn a failed read into zero', () => {
    const html = render(null, []);
    expect(html).toContain('Sem leitura');
    expect(html).toContain('Lendo…');
    expect(html).not.toContain('Nenhum');
  });
});
