// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Agent, RuntimeSession } from '../types';
import type { WorkspaceSurface } from './model';
import { useWorkspaceAutoRestore } from './useWorkspaceAutoRestore';
import {
  isWorkspaceAutoRestoreEnabled,
  setWorkspaceAutoRestoreEnabled,
} from './workspaceRestorePrefs';

declare global {
  var IS_REACT_ACT_ENVIRONMENT: boolean;
}
globalThis.IS_REACT_ACT_ENVIRONMENT = true;

const startProjectShellMock = vi.fn();
const recoverOrStartAgentMock = vi.fn();

vi.mock('../nexus/api', () => ({
  nexus: {
    startProjectShell: (...args: unknown[]) => startProjectShellMock(...args),
  },
}));

vi.mock('../nexus/agentRecover', () => ({
  recoverOrStartAgent: (...args: unknown[]) => recoverOrStartAgentMock(...args),
}));

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
  },
}));

const renderAutoRestore = <TProps, TResult>(
  hook: (props: TProps) => TResult,
  initialProps: TProps,
) => {
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  const result: { current: TResult } = { current: undefined as TResult };
  let currentProps = initialProps;
  const Probe: React.FC<{ props: TProps }> = ({ props }) => {
    result.current = hook(props);
    return null;
  };
  act(() => root.render(React.createElement(Probe, { props: currentProps })));
  return {
    result,
    rerender: (nextProps: TProps) => {
      currentProps = nextProps;
      act(() => root.render(React.createElement(Probe, { props: currentProps })));
    },
    unmount: () => {
      act(() => root.unmount());
      container.remove();
    },
  };
};

const flushMicrotasks = async () => {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
  });
};

const shellSurface: WorkspaceSurface = {
  id: 'shell-slot:s1',
  viewId: 'view:shell-slot:s1',
  logicalKey: 'shell-slot:s1',
  type: 'project-shell',
  title: 'Dev Server',
  data: {
    projectId: 'proj_1',
    slotId: 's1',
    runtimeId: 'rt_dead_shell',
    cwd: '/projetos/nexus/web',
    startupCommand: 'npm run dev',
  },
};

const agentSurface: WorkspaceSurface = {
  id: 'agent:agt_1:terminal',
  viewId: 'view:agent:agt_1:terminal',
  logicalKey: 'agent:agt_1:terminal',
  type: 'terminal',
  title: 'Agy',
  data: { agentId: 'agt_1', runtimeId: 'rt_dead_agent' },
};

const stoppedAgentSurface: WorkspaceSurface = {
  id: 'agent:agt_stopped:terminal',
  viewId: 'view:agent:agt_stopped:terminal',
  logicalKey: 'agent:agt_stopped:terminal',
  type: 'terminal',
  title: 'Stopped Agent',
  data: { agentId: 'agt_stopped', runtimeId: 'rt_stopped' },
};

const agents: Agent[] = [
  { id: 'agt_1', project_id: 'proj_1', name: 'Agy', status: 'RECOVERABLE' } as Agent,
  { id: 'agt_stopped', project_id: 'proj_1', name: 'Stopped', status: 'STOPPED' } as Agent,
];

describe('useWorkspaceAutoRestore', () => {
  beforeEach(() => {
    window.localStorage.clear();
    startProjectShellMock.mockReset();
    recoverOrStartAgentMock.mockReset();
  });

  it('defaults auto-restore to disabled and persists explicit opt-in', () => {
    expect(isWorkspaceAutoRestoreEnabled()).toBe(false);
    setWorkspaceAutoRestoreEnabled(false);
    expect(isWorkspaceAutoRestoreEnabled()).toBe(false);
    setWorkspaceAutoRestoreEnabled(true);
    expect(isWorkspaceAutoRestoreEnabled()).toBe(true);
  });

  it('keeps automatic restore disabled when local storage cannot be read', () => {
    const getItem = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('storage unavailable');
    });

    try {
      expect(isWorkspaceAutoRestoreEnabled()).toBe(false);
    } finally {
      getItem.mockRestore();
    }
  });

  it('auto-restores dead shells in-place and recoverable agents while skipping STOPPED agents', async () => {
    setWorkspaceAutoRestoreEnabled(true);
    startProjectShellMock.mockResolvedValue({
      runtime: { runtime_id: 'rt_new_shell' },
      restored_cwd: '/projetos/nexus/web',
    });
    recoverOrStartAgentMock.mockResolvedValue({
      runtime: { runtime_id: 'rt_new_agent' },
    });

    const updateSurface = vi.fn();
    const refreshAgents = vi.fn().mockResolvedValue(undefined);
    const refreshGlobal = vi.fn().mockResolvedValue({ runtimes: [] as RuntimeSession[] });

    const rendered = renderAutoRestore(useWorkspaceAutoRestore, {
      projectId: 'proj_1',
      layoutReady: true,
      dataLoaded: true,
      surfaces: [shellSurface, agentSurface, stoppedAgentSurface],
      agents,
      runtimes: [] as RuntimeSession[],
      updateSurface,
      refreshAgents,
      refreshGlobal,
    });

    await flushMicrotasks();

    expect(startProjectShellMock).toHaveBeenCalledTimes(1);
    expect(recoverOrStartAgentMock).toHaveBeenCalledTimes(1);
    expect(startProjectShellMock).toHaveBeenCalledWith('proj_1', {
      slot_id: 's1',
      title: 'Dev Server',
      cwd: '/projetos/nexus/web',
      startup_command: 'npm run dev',
      restore_snapshot: true,
    });
    expect(recoverOrStartAgentMock).toHaveBeenCalledWith('agt_1');
    expect(recoverOrStartAgentMock).not.toHaveBeenCalledWith('agt_stopped');
    expect(updateSurface).toHaveBeenCalledWith('shell-slot:s1', {
      data: expect.objectContaining({
        slotId: 's1',
        runtimeId: 'rt_new_shell',
        cwd: '/projetos/nexus/web',
      }),
    });
    expect(updateSurface).toHaveBeenCalledWith('agent:agt_1:terminal', {
      data: expect.objectContaining({
        agentId: 'agt_1',
        runtimeId: 'rt_new_agent',
      }),
    });
    rendered.unmount();
  });

  it('respects disabled preference and still allows manual restoreAll', async () => {
    setWorkspaceAutoRestoreEnabled(false);
    startProjectShellMock.mockResolvedValue({
      runtime: { runtime_id: 'rt_manual_shell' },
      restored_cwd: '/projetos/nexus/web',
    });

    const rendered = renderAutoRestore(useWorkspaceAutoRestore, {
      projectId: 'proj_1',
      layoutReady: true,
      dataLoaded: true,
      surfaces: [shellSurface],
      agents: [] as Agent[],
      runtimes: [] as RuntimeSession[],
      updateSurface: vi.fn(),
      refreshAgents: vi.fn().mockResolvedValue(undefined),
      refreshGlobal: vi.fn().mockResolvedValue({ runtimes: [] as RuntimeSession[] }),
    });

    await flushMicrotasks();
    expect(rendered.result.current.restorableCount).toBe(1);
    expect(startProjectShellMock).not.toHaveBeenCalled();

    act(() => {
      rendered.result.current.restoreAll();
    });
    await flushMicrotasks();

    expect(startProjectShellMock).toHaveBeenCalledTimes(1);
    rendered.unmount();
  });

  it('attempts each failing dead surface automatically only once', async () => {
    setWorkspaceAutoRestoreEnabled(true);
    startProjectShellMock.mockRejectedValue(new Error('boom'));
    const baseProps = {
      projectId: 'proj_1',
      layoutReady: true,
      dataLoaded: true,
      surfaces: [shellSurface],
      agents: [] as Agent[],
      runtimes: [] as RuntimeSession[],
      updateSurface: vi.fn(),
      refreshAgents: vi.fn().mockResolvedValue(undefined),
      refreshGlobal: vi.fn().mockResolvedValue({ runtimes: [] as RuntimeSession[] }),
    };
    const rendered = renderAutoRestore(useWorkspaceAutoRestore, baseProps);

    await flushMicrotasks();
    expect(startProjectShellMock).toHaveBeenCalledTimes(1);

    rendered.rerender({ ...baseProps, surfaces: [shellSurface] });
    await flushMicrotasks();
    expect(startProjectShellMock).toHaveBeenCalledTimes(1);
    rendered.unmount();
  });

  it('skips explicitly STOPPED shells and auto-restores STALE shells', async () => {
    setWorkspaceAutoRestoreEnabled(true);
    startProjectShellMock.mockResolvedValue({
      runtime: { runtime_id: 'rt_recovered_stale' },
      restored_cwd: '/projetos/nexus/web',
    });

    const stoppedShell: WorkspaceSurface = {
      ...shellSurface,
      id: 'shell-slot:stopped',
      viewId: 'view:shell-slot:stopped',
      logicalKey: 'shell-slot:stopped',
      data: { ...shellSurface.data, slotId: 'stopped', runtimeId: 'rt_stopped_shell' },
    };
    const staleShell: WorkspaceSurface = {
      ...shellSurface,
      id: 'shell-slot:stale',
      viewId: 'view:shell-slot:stale',
      logicalKey: 'shell-slot:stale',
      data: { ...shellSurface.data, slotId: 'stale', runtimeId: 'rt_stale_shell' },
    };

    const rendered = renderAutoRestore(useWorkspaceAutoRestore, {
      projectId: 'proj_1',
      layoutReady: true,
      dataLoaded: true,
      surfaces: [stoppedShell, staleShell],
      agents: [] as Agent[],
      runtimes: [
        { runtime_id: 'rt_stopped_shell', state: 'STOPPED' } as RuntimeSession,
        { runtime_id: 'rt_stale_shell', state: 'STALE' } as RuntimeSession,
      ],
      updateSurface: vi.fn(),
      refreshAgents: vi.fn().mockResolvedValue(undefined),
      refreshGlobal: vi.fn().mockResolvedValue({ runtimes: [] as RuntimeSession[] }),
    });

    await flushMicrotasks();
    expect(startProjectShellMock).toHaveBeenCalledTimes(1);
    expect(startProjectShellMock).toHaveBeenCalledWith('proj_1', {
      slot_id: 'stale',
      title: 'Dev Server',
      cwd: '/projetos/nexus/web',
      startup_command: 'npm run dev',
      restore_snapshot: true,
    });
    expect(rendered.result.current.restorableCount).toBe(1);
    rendered.unmount();
  });

  it('does not auto-restore a newly opened shell added after initial hydration', async () => {
    setWorkspaceAutoRestoreEnabled(true);
    const baseProps = {
      projectId: 'proj_1',
      layoutReady: true,
      dataLoaded: true,
      surfaces: [] as WorkspaceSurface[],
      agents: [] as Agent[],
      runtimes: [] as RuntimeSession[],
      updateSurface: vi.fn(),
      refreshAgents: vi.fn().mockResolvedValue(undefined),
      refreshGlobal: vi.fn().mockResolvedValue({ runtimes: [] as RuntimeSession[] }),
    };
    const rendered = renderAutoRestore(useWorkspaceAutoRestore, baseProps);
    await flushMicrotasks();
    expect(startProjectShellMock).not.toHaveBeenCalled();

    // Simulate clicking "+ Novo terminal" before the runtimes poll reflects it.
    rendered.rerender({ ...baseProps, surfaces: [shellSurface] });
    await flushMicrotasks();
    expect(startProjectShellMock).not.toHaveBeenCalled();
    rendered.unmount();
  });
});
