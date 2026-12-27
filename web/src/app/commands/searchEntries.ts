import type { TFunction } from 'i18next';
import type { AgentInboxItem, AgentInboxSection } from '../../features/mobile/agentInboxModel';
import { formatOpenedAgo } from '../../shared/relativeTime';
import type { SearchDirectory } from '../../nexus/api';
import { NEW_CONVERSATION } from '../../shared/chatLink';
import type { Project } from '../../types';
import type { NexusCommand } from './registry';

/**
 * What a person looks for by name, in every project: agents, plain terminals
 * and conversations. Whoever waits for an answer comes first. Typing a name
 * also offers what can be done with it: stop the agent, talk in the project.
 */
export function searchEntries({
  t,
  locale,
  sections,
  directory,
  projects,
  onAgent,
  onStopAgent,
  onStoppedAgent,
  onConversation,
}: {
  t: TFunction;
  locale: string;
  sections: AgentInboxSection[];
  directory: SearchDirectory;
  projects: Project[];
  onAgent: (item: AgentInboxItem) => void;
  /** Asks before stopping. Absent when this session only watches. */
  onStopAgent?: (item: AgentInboxItem) => void;
  onStoppedAgent: (agentId: string, projectId: string) => void;
  onConversation: (projectId: string, sessionId: string) => void;
}): NexusCommand[] {
  const running = new Set<string>();
  const live = sections.flatMap((section) =>
    section.items.map((item): NexusCommand => {
      if (item.runtime.agent_id) running.add(item.runtime.agent_id);
      const state = t(`mobile.section.${item.kind}`);
      return {
        id: `agent-runtime-${item.runtime.runtime_id}`,
        kind: 'agent',
        label: item.title,
        group: t('commands.scopeAgents'),
        description: `${item.projectName} · ${state}`,
        urgent: item.kind === 'needs_user',
        keywords: [
          'terminal',
          item.runtime.provider_id || '',
          item.runtime.profile_id || '',
          item.question || '',
          item.runtime.dynamic_title || '',
        ],
        run: () => onAgent(item),
      };
    }),
  );
  const stopped = directory.agents
    .filter((agent) => !running.has(agent.id))
    .map((agent): NexusCommand => ({
      id: `agent-stopped-${agent.id}`,
      kind: 'agent',
      label: agent.name,
      group: t('commands.scopeAgents'),
      description: `${agent.project_name} · ${t('commands.agentStopped')}`,
      keywords: ['terminal', agent.role || ''],
      run: () => onStoppedAgent(agent.id, agent.project_id),
    }));
  const conversations = directory.conversations.map((entry): NexusCommand => ({
    id: `conversation-${entry.id}`,
    kind: 'conversation',
    label: entry.title || t('workspaceChat.untitled'),
    group: t('commands.scopeConversations'),
    description: `${entry.project_name} · ${formatOpenedAgo(entry.updated_at, locale, '')}`,
    keywords: ['chat'],
    run: () => onConversation(entry.project_id, entry.id),
  }));
  const stops = onStopAgent
    ? sections.flatMap((section) =>
        section.items.map((item): NexusCommand => ({
          id: `agent-stop-${item.runtime.runtime_id}`,
          kind: 'agent',
          label: t('mobile.stop.action', { agent: item.title }),
          group: t('commands.scopeAgents'),
          description: item.projectName,
          onlyWhenTyped: true,
          subject: item.title,
          stops: true,
          run: () => onStopAgent(item),
        })),
      )
    : [];
  const newConversations = projects.map((project): NexusCommand => ({
    id: `conversation-new-${project.id}`,
    kind: 'conversation',
    label: t('commands.newConversationIn', { project: project.name || project.id }),
    group: t('commands.scopeConversations'),
    keywords: ['chat', t('nav.chat')],
    onlyWhenTyped: true,
    subject: project.name || project.id,
    run: () => onConversation(project.id, NEW_CONVERSATION),
  }));
  return [...live, ...stopped, ...conversations, ...stops, ...newConversations];
}
