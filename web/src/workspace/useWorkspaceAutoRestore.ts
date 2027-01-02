import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { asArray } from '../lib/safeArray';
import { recoverOrStartAgent } from '../nexus/agentRecover';
import { isLiveRuntimeState, runtimeIdFromRecoverResult } from '../nexus/agentTerminalModel';
import { nexus } from '../nexus/api';
import type { Agent, RuntimeSession } from '../types';
import type { WorkspaceSurface } from './model';
import {
  isWorkspaceAutoRestoreEnabled,
  subscribeWorkspaceAutoRestore,
} from './workspaceRestorePrefs';

type RestorableItem =
  | { kind: 'shell'; key: string; surface: WorkspaceSurface }
  | { kind: 'agent'; key: string; surface: WorkspaceSurface; agentId: string };

async function runBounded<T>(
  items: readonly T[],
  concurrency: number,
  worker: (item: T) => Promise<boolean>,
): Promise<{ succeeded: number; failed: number }> {
  let succeeded = 0;
  let failed = 0;
  let cursor = 0;
  const runners = Array.from({ length: Math.min(concurrency, items.length) }, async () => {
    while (cursor < items.length) {
      const idx = cursor++;
      try {
        const ok = await worker(items[idx]);
        if (ok) succeeded += 1;
        else failed += 1;
      } catch {
        failed += 1;
      }
    }
  });
  await Promise.all(runners);
  return { succeeded, failed };
}

export interface UseWorkspaceAutoRestoreOptions {
  projectId: string;
  layoutReady: boolean;
  dataLoaded: boolean;
  surfaces: WorkspaceSurface[];
  agents: Agent[];
  runtimes: RuntimeSession[];
  updateSurface: (surfaceId: string, patch: Partial<WorkspaceSurface>) => void;
  refreshAgents: () => Promise<void>;
  refreshGlobal: () => Promise<{ runtimes: RuntimeSession[] }>;
}

export function useWorkspaceAutoRestore({
  projectId,
  layoutReady,
  dataLoaded,
  surfaces,
  agents,
  runtimes,
  updateSurface,
  refreshAgents,
  refreshGlobal,
}: UseWorkspaceAutoRestoreOptions) {
  const { t } = useTranslation();
  const [autoRestoreEnabled, setAutoRestoreEnabled] = useState(isWorkspaceAutoRestoreEnabled);
  const [restoring, setRestoring] = useState(false);
  const attemptedKeysRef = useRef<Set<string>>(new Set());
  const hydratedProjectRef = useRef<string | null>(null);
  const runningRef = useRef(false);
  const updateSurfaceRef = useRef(updateSurface);
  updateSurfaceRef.current = updateSurface;
  const refreshAgentsRef = useRef(refreshAgents);
  refreshAgentsRef.current = refreshAgents;
  const refreshGlobalRef = useRef(refreshGlobal);
  refreshGlobalRef.current = refreshGlobal;
  const tRef = useRef(t);
  tRef.current = t;

  useEffect(() => subscribeWorkspaceAutoRestore(setAutoRestoreEnabled), []);

  const restorableItems = useMemo<RestorableItem[]>(() => {
    const safeRuntimes = asArray<RuntimeSession>(runtimes);
    const safeAgents = asArray<Agent>(agents);
    const runtimeById = new Map(safeRuntimes.map((r) => [r.runtime_id, r]));
    const liveRuntimeIds = new Set(
      safeRuntimes.filter((r) => isLiveRuntimeState(r.state)).map((r) => r.runtime_id),
    );
    const liveAgentIds = new Set(
      safeRuntimes
        .filter((r) => isLiveRuntimeState(r.state) && r.agent_id)
        .map((r) => r.agent_id as string),
    );
    const agentsById = new Map(safeAgents.map((a) => [a.id, a]));
    const items: RestorableItem[] = [];

    for (const surface of surfaces) {
      if (surface.type === 'project-shell') {
        const runtimeId = (surface.data?.runtimeId || '').trim();
        if (runtimeId && liveRuntimeIds.has(runtimeId)) continue;
        // Respect explicitly stopped shells (e.g. user ran exit or stopped it
        // in the UI); only auto-restore missing/crashed/rebooted runtimes.
        const known = runtimeId ? runtimeById.get(runtimeId) : undefined;
        if (known && String(known.state || '').toUpperCase() === 'STOPPED') continue;
        items.push({
          kind: 'shell',
          key: `${projectId}:${surface.id}:${runtimeId || 'none'}`,
          surface,
        });
      } else if (surface.type === 'terminal') {
        const agentId = (surface.data?.agentId || '').trim();
        if (!agentId) continue;
        const agent = agentsById.get(agentId);
        // Never resurrect intentionally stopped or unknown agents.
        if (!agent || agent.status === 'STOPPED') continue;
        if (liveAgentIds.has(agentId)) continue;
        items.push({
          kind: 'agent',
          key: `${projectId}:${surface.id}:${surface.data?.runtimeId || 'none'}`,
          surface,
          agentId,
        });
      }
    }
    return items;
  }, [projectId, surfaces, agents, runtimes]);

  const executeRestore = useCallback(
    async (items: RestorableItem[]) => {
      if (runningRef.current || items.length === 0) return;
      runningRef.current = true;
      setRestoring(true);
      for (const item of items) {
        attemptedKeysRef.current.add(item.key);
      }

      const shells = items.filter(
        (item): item is Extract<RestorableItem, { kind: 'shell' }> => item.kind === 'shell',
      );
      const agentItems = items.filter(
        (item): item is Extract<RestorableItem, { kind: 'agent' }> => item.kind === 'agent',
      );

      let totalSucceeded = 0;
      let totalFailed = 0;
      try {
        if (shells.length > 0) {
          const shellRes = await runBounded(shells, 4, async ({ surface }) => {
            const slotId = surface.data?.slotId || surface.id;
            const res = await nexus.startProjectShell(projectId, {
              slot_id: slotId,
              title: surface.title,
              cwd: surface.data?.cwd,
              startup_command: surface.data?.startupCommand,
              restore_snapshot: true,
            });
            const nextRuntimeId = res?.runtime?.runtime_id;
            if (!nextRuntimeId) return false;
            updateSurfaceRef.current(surface.id, {
              data: {
                ...(surface.data || {}),
                projectId,
                slotId,
                runtimeId: nextRuntimeId,
                ...(res.restored_cwd ? { cwd: res.restored_cwd } : {}),
              },
            });
            return true;
          });
          totalSucceeded += shellRes.succeeded;
          totalFailed += shellRes.failed;
        }

        if (agentItems.length > 0) {
          const agentRes = await runBounded(agentItems, 3, async ({ surface, agentId }) => {
            const res = await recoverOrStartAgent(agentId);
            const nextRuntimeId = runtimeIdFromRecoverResult(res);
            if (nextRuntimeId) {
              updateSurfaceRef.current(surface.id, {
                data: {
                  ...(surface.data || {}),
                  agentId,
                  runtimeId: nextRuntimeId,
                },
              });
            }
            return Boolean(nextRuntimeId || res);
          });
          totalSucceeded += agentRes.succeeded;
          totalFailed += agentRes.failed;
        }

        await refreshAgentsRef.current().catch(() => undefined);
        await refreshGlobalRef.current().catch(() => undefined);

        if (totalSucceeded > 0 && totalFailed === 0) {
          toast.success(tRef.current('workspace.autoRestore.restored', { count: totalSucceeded }));
        } else if (totalSucceeded > 0 && totalFailed > 0) {
          toast.warning(
            tRef.current('workspace.autoRestore.partial', {
              restored: totalSucceeded,
              failed: totalFailed,
            }),
          );
        } else if (totalFailed > 0) {
          toast.warning(tRef.current('workspace.autoRestore.failed', { count: totalFailed }));
        }
      } finally {
        runningRef.current = false;
        setRestoring(false);
      }
    },
    [projectId],
  );

  useEffect(() => {
    if (!layoutReady || !dataLoaded || runningRef.current) return;
    // Run automatic post-reboot recovery once per project hydration pass so
    // shells/terminals created interactively later in the session (whose
    // runtime row may not have arrived in the poll yet) are never duplicated.
    if (hydratedProjectRef.current === projectId) return;
    hydratedProjectRef.current = projectId;
    if (!autoRestoreEnabled) return;
    const unattempted = restorableItems.filter((item) => !attemptedKeysRef.current.has(item.key));
    if (unattempted.length === 0) return;
    void executeRestore(unattempted);
  }, [projectId, layoutReady, dataLoaded, autoRestoreEnabled, restorableItems, executeRestore]);

  const restoreAll = useCallback(() => {
    if (runningRef.current || restorableItems.length === 0) return;
    for (const item of restorableItems) {
      attemptedKeysRef.current.delete(item.key);
    }
    void executeRestore(restorableItems);
  }, [restorableItems, executeRestore]);

  return {
    restorableCount: restorableItems.length,
    restoring,
    restoreAll,
  };
}
