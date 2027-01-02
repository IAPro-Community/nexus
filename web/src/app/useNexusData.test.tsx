// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

declare global {
  // React only batches updates inside act() when the flag is exposed on the
  // global object; Vitest's jsdom environment does not set it for us.
  var IS_REACT_ACT_ENVIRONMENT: boolean;
}
globalThis.IS_REACT_ACT_ENVIRONMENT = true;
import { api, NexusRequestError } from '../api';
import { nexus } from '../nexus/api';
import { FAST_POLL_MS, METADATA_POLL_MS, PROVIDERS_POLL_MS, useNexusData } from './useNexusData';

const renderHook = <T,>(hook: () => T) => {
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  const result: { current: T } = { current: undefined as T };
  const Probe = () => {
    result.current = hook();
    return null;
  };
  act(() => root.render(React.createElement(Probe)));
  return {
    result,
    unmount: () => {
      act(() => root.unmount());
      container.remove();
    },
  };
};

const settle = async () => {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });
};

const wait = async (ms: number) => {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
};

describe('useNexusData polling lanes', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.spyOn(nexus, 'listProjects').mockResolvedValue([]);
    vi.spyOn(api, 'getWorkspaces').mockResolvedValue([]);
    vi.spyOn(api, 'getRuntimes').mockResolvedValue(null as never);
    vi.spyOn(api, 'getProviders').mockResolvedValue([]);
    vi.spyOn(api, 'getProfiles').mockResolvedValue([]);
    vi.spyOn(api, 'getEvents').mockResolvedValue(null as never);
    vi.spyOn(nexus, 'searchDirectory').mockResolvedValue({ agents: [], conversations: [] });
    Object.defineProperty(document, 'hidden', { configurable: true, value: false });
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.useRealTimers();
  });

  it('keeps metadata on the slow cadence while runtime state polls on the fast one', async () => {
    const hook = renderHook(useNexusData);
    await settle();
    expect(nexus.listProjects).toHaveBeenCalledTimes(1);
    expect(api.getRuntimes).toHaveBeenCalledTimes(1);

    await wait(FAST_POLL_MS);
    expect(api.getRuntimes).toHaveBeenCalledTimes(2);
    expect(api.getEvents).toHaveBeenCalledTimes(2);
    expect(nexus.listProjects).toHaveBeenCalledTimes(1);
    expect(api.getWorkspaces).toHaveBeenCalledTimes(1);
    expect(api.getProviders).toHaveBeenCalledTimes(1);
    expect(api.getProfiles).toHaveBeenCalledTimes(1);

    await wait(FAST_POLL_MS);
    expect(api.getRuntimes).toHaveBeenCalledTimes(3);
    expect(nexus.listProjects).toHaveBeenCalledTimes(1);

    // 30s: metadata ticks without re-running expensive provider binary probes.
    await wait(METADATA_POLL_MS - 2 * FAST_POLL_MS);
    expect(api.getRuntimes).toHaveBeenCalledTimes(7);
    expect(api.getWorkspaces).toHaveBeenCalledTimes(2);
    expect(nexus.listProjects).toHaveBeenCalledTimes(2);
    expect(api.getProfiles).toHaveBeenCalledTimes(2);
    expect(api.getProviders).toHaveBeenCalledTimes(1);

    // 5m: provider binary discovery refreshes on its dedicated cadence.
    await wait(PROVIDERS_POLL_MS - METADATA_POLL_MS);
    expect(api.getProviders).toHaveBeenCalledTimes(2);
    hook.unmount();
  });

  it('pauses both lanes while the document is hidden and refreshes when visible again', async () => {
    const hook = renderHook(useNexusData);
    await settle();
    Object.defineProperty(document, 'hidden', { configurable: true, value: true });
    // Ticks registered before the visibility flip still fire; start counting
    // after the next fast cadence so both lanes are provably idle while hidden.
    await wait(FAST_POLL_MS);
    const initialRuntimes = vi.mocked(api.getRuntimes).mock.calls.length;
    const initialProjects = vi.mocked(nexus.listProjects).mock.calls.length;

    await wait(METADATA_POLL_MS * 2);
    expect(api.getRuntimes).toHaveBeenCalledTimes(initialRuntimes);
    expect(nexus.listProjects).toHaveBeenCalledTimes(initialProjects);

    Object.defineProperty(document, 'hidden', { configurable: true, value: false });
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });
    expect(api.getRuntimes).toHaveBeenCalledTimes(initialRuntimes + 1);
    expect(nexus.listProjects).toHaveBeenCalledTimes(initialProjects + 1);
    hook.unmount();
  });

  it('stays loading until the project list arrives, even when runtimes answer first', async () => {
    let resolveProfiles: (value: never[]) => void = () => {};
    vi.mocked(nexus.listProjects).mockResolvedValue([{ id: 'prj_a', name: 'A' }] as never);
    vi.mocked(api.getProfiles).mockReturnValue(
      new Promise<never[]>((resolve) => {
        resolveProfiles = resolve;
      }) as never,
    );
    const hook = renderHook(useNexusData);
    await settle();
    // Runtimes and events are done, but the metadata lane is still waiting on
    // the (slow) profile probe: ending the load now would expose an empty
    // project list and send the root route to /projects.
    expect(api.getRuntimes).toHaveBeenCalledTimes(1);
    expect(hook.result.current.loading).toBe(true);
    expect(hook.result.current.projects).toEqual([]);

    await act(async () => {
      resolveProfiles([]);
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(hook.result.current.loading).toBe(false);
    expect(hook.result.current.projects).toHaveLength(1);
    hook.unmount();
  });

  it('refreshGlobal refreshes both lanes and returns the runtime snapshot', async () => {
    const hook = renderHook(useNexusData);
    await settle();
    vi.mocked(api.getRuntimes).mockClear();
    vi.mocked(nexus.listProjects).mockClear();

    let snapshot: { runtimes: unknown[] } | undefined;
    await act(async () => {
      snapshot = await hook.result.current.refreshGlobal();
    });
    expect(api.getRuntimes).toHaveBeenCalledTimes(1);
    expect(nexus.listProjects).toHaveBeenCalledTimes(1);
    expect(api.getProviders).toHaveBeenCalledTimes(2);
    // Go encodes empty slices as null; the hook must normalize to [].
    expect(snapshot).toEqual({ runtimes: [] });
    expect(hook.result.current.runtimes).toEqual([]);
    hook.unmount();
  });

  it('keeps showing who waits when the event feed or a later read fails', async () => {
    const waiting = { runtime_id: 'r1', agent_id: 'a1', state: 'WAITING' };
    vi.mocked(api.getRuntimes).mockResolvedValue([waiting] as never);
    vi.mocked(api.getEvents).mockRejectedValue(new Error('events down'));
    const hook = renderHook(useNexusData);
    await settle();
    expect(hook.result.current.runtimes).toHaveLength(1);
    expect(hook.result.current.reading.state).toBe('ready');
    const at = hook.result.current.reading.at;

    vi.mocked(api.getRuntimes).mockRejectedValue(new Error('HTTP 500'));
    await wait(FAST_POLL_MS);
    expect(hook.result.current.runtimes).toHaveLength(1);
    expect(hook.result.current.reading).toEqual({ state: 'stale', at });
    let snapshot: { runtimes: unknown[] } | undefined;
    await act(async () => {
      snapshot = await hook.result.current.refreshGlobal();
    });
    expect(snapshot?.runtimes).toHaveLength(1);

    vi.mocked(api.getRuntimes).mockResolvedValue([waiting] as never);
    await wait(FAST_POLL_MS);
    expect(hook.result.current.reading.state).toBe('ready');
    hook.unmount();
  });

  it('shows an answer that was submitted even when nothing else changed', async () => {
    const waiting = { runtime_id: 'r1', state: 'WAITING', attention_revision: 2 };
    vi.mocked(api.getRuntimes).mockResolvedValue([waiting] as never);
    const hook = renderHook(useNexusData);
    await settle();
    vi.mocked(api.getRuntimes).mockResolvedValue([
      { ...waiting, attention_submitted_revision: 2 },
    ] as never);
    await wait(FAST_POLL_MS);
    expect(hook.result.current.runtimes[0]?.attention_submitted_revision).toBe(2);
    hook.unmount();
  });

  it('shows an agent typed into a terminal, its conversation and its end', async () => {
    const shell = { runtime_id: 'r1', provider_id: 'shell', state: 'RUNNING' };
    const agent = { provider_id: 'claude', started_at: 'x', login: 'computer' };
    vi.mocked(api.getRuntimes).mockResolvedValue([shell] as never);
    const hook = renderHook(useNexusData);
    await settle();
    for (const typed of [
      agent,
      { ...agent, provider_session_id: 'c' },
      { ...agent, started_at: 'y' },
      undefined,
    ]) {
      vi.mocked(api.getRuntimes).mockResolvedValue([
        { ...shell, foreground_agent: typed },
      ] as never);
      await wait(FAST_POLL_MS);
      expect(hook.result.current.runtimes[0]?.foreground_agent).toEqual(typed);
    }
    hook.unmount();
  });

  it('asks for the name of an unknown agent once', async () => {
    vi.mocked(api.getRuntimes).mockResolvedValue([
      { runtime_id: 'r1', agent_id: 'worker', state: 'RUNNING' },
    ] as never);
    const hook = renderHook(useNexusData);
    await settle();
    const asked = vi.mocked(nexus.searchDirectory).mock.calls.length;
    await wait(FAST_POLL_MS * 3);
    expect(vi.mocked(nexus.searchDirectory).mock.calls.length - asked).toBeLessThanOrEqual(1);
    hook.unmount();
  });

  it('loads Agents for the selected project and clears them when no project is selected', async () => {
    const listAgents = vi
      .spyOn(nexus, 'listAgents')
      .mockResolvedValue([{ id: 'agent-a', name: 'Revisor', status: 'STOPPED' }] as never);
    const hook = renderHook(useNexusData);
    await settle();

    await act(async () => {
      await hook.result.current.refreshAgents('project-a');
    });
    expect(listAgents).toHaveBeenCalledWith('project-a');
    expect(hook.result.current.agents.map((item) => item.id)).toEqual(['agent-a']);

    await act(async () => {
      await hook.result.current.refreshAgents(null);
    });
    expect(listAgents).toHaveBeenCalledTimes(1);
    expect(hook.result.current.agents).toEqual([]);
    hook.unmount();
  });

  it('tells a database that did not open apart from an installation without projects', async () => {
    const payload = { error: 'nexus database unavailable', code: 'DATABASE_UNAVAILABLE' };
    vi.spyOn(nexus, 'listProjects').mockRejectedValueOnce(
      new NexusRequestError(503, payload, payload.error),
    );
    const hook = renderHook(useNexusData);
    await wait(0);
    expect(hook.result.current.loading).toBe(false);
    expect(hook.result.current.projectsProblem?.kind).toBe('database');

    // The fast lane clears the general error; the reason must survive it.
    await wait(FAST_POLL_MS);
    expect(hook.result.current.projectsProblem?.kind).toBe('database');

    await wait(METADATA_POLL_MS);
    expect(hook.result.current.projectsProblem).toBeNull();
    hook.unmount();
  });

  it('keeps the projects when only the profiles cannot be read', async () => {
    vi.spyOn(nexus, 'listProjects').mockResolvedValue([{ id: 'p1', name: 'App' } as never]);
    vi.spyOn(api, 'getProfiles').mockRejectedValue(new Error('profiles failed'));
    const hook = renderHook(useNexusData);
    await wait(0);
    expect(hook.result.current.projects).toHaveLength(1);
    expect(hook.result.current.projectsProblem).toBeNull();
    hook.unmount();
  });
});
