import { describe, expect, it } from 'vitest';
import {
  agentConfigSurface,
  agentTerminalSurface,
  flowRunSurface,
  projectShellSurface,
  projectSurface,
  withoutInitialPrompt,
} from './surfaces';

describe('workspace surfaces', () => {
  it('creates stable project surface ids', () => {
    const s = projectSurface('prj_1', 'overview');
    expect(s.id).toBe('project:prj_1:overview');
    expect(s.logicalKey).toBe('project:prj_1:overview');
    expect(s.viewId).toBe('view:project:prj_1:overview');
    expect(s.closable).toBe(false);
  });
  it('pins Composer, Flow, Overview and Terminals', () => {
    expect(projectSurface('prj_1', 'work').closable).toBe(false);
    expect(projectSurface('prj_1', 'terminals').closable).toBe(false);
    expect(projectSurface('prj_1', 'missions').closable).toBe(false);
  });
  it('creates projects hub surface id', () => {
    const s = projectSurface('prj_1', 'projects');
    expect(s.id).toBe('project:prj_1:projects');
    expect(s.logicalKey).toBe('project:prj_1:projects');
    expect(s.viewId).toBe('view:project:prj_1:projects');
  });
  it('keys terminals by AgentID', () => {
    const s = agentTerminalSurface('agt_9', 'Backend');
    expect(s.id).toBe('agent:agt_9:terminal');
    expect(s.logicalKey).toBe('agent:agt_9:terminal');
    expect(s.viewId).toBe('view:agent:agt_9:terminal');
  });
  it('keys config by AgentID', () => {
    const s = agentConfigSurface('agt_9', 'Backend');
    expect(s.id).toBe('agent:agt_9:config');
    expect(s.logicalKey).toBe('agent:agt_9:config');
    expect(s.viewId).toBe('view:agent:agt_9:config');
  });
  it('keys independent Project Shell views by stable slot id', () => {
    const shell = projectShellSurface('prj_1', 'rt_shell_1', 'Shell 1', {
      slotId: 'slot-1',
      cwd: '/projetos/nexus/web',
      startupCommand: 'npm run dev',
    });
    expect(shell.type).toBe('project-shell');
    expect(shell.logicalKey).toBe('shell-slot:slot-1');
    expect(shell.viewId).toBe('view:shell-slot:slot-1');
    expect(shell.data).toMatchObject({
      projectId: 'prj_1',
      runtimeId: 'rt_shell_1',
      slotId: 'slot-1',
      cwd: '/projetos/nexus/web',
      startupCommand: 'npm run dev',
    });
  });

  it('carries the owning project through a cross-project Agent terminal focus', () => {
    const surface = agentTerminalSurface('agt_9', 'Backend', '', 'rt-beta', 'project-beta');
    expect(surface.data).toEqual({
      agentId: 'agt_9',
      runtimeId: 'rt-beta',
      projectId: 'project-beta',
    });
  });
  it('tracks each initial Agent prompt as a one-shot request', () => {
    const first = agentTerminalSurface('agt_9', 'Backend', 'Fix the failing test');
    const second = agentTerminalSurface('agt_9', 'Backend', 'Fix the failing test');
    expect(first.data?.initialPrompt).toBe('Fix the failing test');
    expect(first.data?.initialPromptId).toBeTruthy();
    expect(second.data?.initialPromptId).not.toBe(first.data?.initialPromptId);
    expect(withoutInitialPrompt(first.data || {})).toEqual({ agentId: 'agt_9' });
  });
  it('keys Flow Run views by durable run id', () => {
    const surface = flowRunSurface('run_123', 'Flow Run · 123');
    expect(surface.type).toBe('flow-run');
    expect(surface.logicalKey).toBe('flow-run:run_123');
    expect(surface.viewId).toBe('view:flow-run:run_123');
    expect(surface.data).toEqual({ runId: 'run_123' });
  });
});
