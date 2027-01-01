import { useEffect, useState } from 'react';
import { nexus } from '../../nexus/api';
import type { AgentGroup } from '../../types';
import { moveAgentToGroup, reorderGroupAgent } from './agentGroupsModel';

export type AgentGroupDraft = Pick<AgentGroup, 'name' | 'task' | 'worktree' | 'feature'>;

const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));

/** Groups of a project. Changes show at once and roll back if the server refuses. */
export function useAgentGroups(projectId: string, onError: (message: string) => void) {
  const [groups, setGroups] = useState<AgentGroup[]>([]);

  /** Counts the times the list was asked for again, after changes made elsewhere. */
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    setGroups([]);
  }, [projectId]);

  useEffect(() => {
    let current = true;
    void nexus
      .listAgentGroups(projectId)
      .then((list) => {
        if (current) setGroups(list || []);
      })
      .catch((error: unknown) => {
        if (current) onError(messageOf(error));
      });
    return () => {
      current = false;
    };
  }, [projectId, onError, revision]);

  const save = async (next: AgentGroup[], changedId: string | undefined) => {
    const changed = next.find((group) => group.id === changedId);
    if (!changed) return;
    const previous = groups;
    setGroups(next);
    try {
      const saved = await nexus.updateAgentGroup(projectId, changed);
      setGroups((list) => list.map((group) => (group.id === saved.id ? saved : group)));
    } catch (error) {
      setGroups(previous);
      onError(messageOf(error));
    }
  };

  return {
    groups,
    reload: () => setRevision((value) => value + 1),
    create: async (draft: AgentGroupDraft): Promise<AgentGroup> => {
      const created = await nexus.createAgentGroup(projectId, draft);
      setGroups((list) => [...list, created]);
      return created;
    },
    remove: async (groupId: string): Promise<boolean> => {
      try {
        await nexus.deleteAgentGroup(projectId, groupId);
        setGroups((list) => list.filter((group) => group.id !== groupId));
        return true;
      } catch (error) {
        onError(messageOf(error));
        return false;
      }
    },
    assign: (agentId: string, targetId: string) =>
      save(
        moveAgentToGroup(groups, agentId, targetId),
        // Leaving every group is saved on the group the agent came from.
        targetId || groups.find((group) => group.agent_ids.includes(agentId))?.id,
      ),
    reorder: (group: AgentGroup, agentId: string, delta: -1 | 1) => {
      const next = reorderGroupAgent(group, agentId, delta);
      if (next === group) return Promise.resolve();
      return save(
        groups.map((candidate) => (candidate.id === group.id ? next : candidate)),
        group.id,
      );
    },
  };
}
