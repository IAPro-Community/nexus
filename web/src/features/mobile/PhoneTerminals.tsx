import React, { useEffect, useMemo, useRef } from 'react';
import { TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { EmptyState } from '../../design-system';
import type { RuntimeSession } from '../../types';
import { agentTitle, type AgentInboxSection } from './agentInboxModel';
import { PhoneTerminalScreen } from './PhoneTerminalScreen';
import type { PhoneTerminalSession } from './PhoneTerminalSwitcher';
import { rememberPhoneTerminal, type PhoneTerminalTarget } from './phoneTerminalRoute';
import { findHarnessProfile } from './terminalProfiles';
import { useSessionRole } from '../../shared/useSessionRole';

/** The phone's Terminal area: the chosen session, or why there is none. */
export const PhoneTerminals: React.FC<{
  target: Exclude<PhoneTerminalTarget, null>;
  projectId: string;
  sections: AgentInboxSection[];
  runtimes: RuntimeSession[];
  initialPrompt?: string;
  onInitialPromptStored?: () => void;
  onBack: () => void;
  onOpen: (runtimeId: string, projectId: string, replace?: boolean) => void;
  onOpenAgent: (agentId: string, projectId: string) => void;
}> = ({
  target,
  projectId,
  sections,
  runtimes,
  initialPrompt,
  onInitialPromptStored,
  onBack,
  onOpen,
  onOpenAgent,
}) => {
  const { t } = useTranslation();
  const role = useSessionRole();
  const lastAgent = useRef<{ runtimeId: string; agentId: string } | null>(null);
  const runtimeId = target.kind === 'runtime' ? target.runtimeId : '';
  useEffect(() => {
    if (runtimeId) rememberPhoneTerminal(runtimeId);
  }, [runtimeId]);

  const sessions = useMemo(() => {
    const agents = sections.flatMap((section) =>
      section.items.map((item): PhoneTerminalSession => ({
        runtimeId: item.runtime.runtime_id,
        projectId: item.projectId,
        title: item.title,
        projectName: item.projectName,
        state: t(`notifications.radarState.${item.kind}`),
        needsYou: item.kind === 'needs_user',
      })),
    );
    const listed = new Set(agents.map((session) => session.runtimeId));
    const others = runtimes
      .filter(
        (runtime) =>
          !listed.has(runtime.runtime_id) &&
          (runtime.runtime_id === runtimeId ||
            ['RUNNING', 'WAITING', 'STARTING', 'DETACHED'].includes(runtime.state)),
      )
      .map((runtime): PhoneTerminalSession => ({
        runtimeId: runtime.runtime_id,
        projectId: runtime.project_id || projectId,
        title: agentTitle(runtime, []),
        projectName: runtime.project_name || '',
        state: '',
        needsYou: false,
      }));
    return [...agents, ...others];
  }, [projectId, runtimeId, runtimes, sections, t]);
  const runtime = runtimes.find((entry) => entry.runtime_id === runtimeId);
  const agentId = runtime?.agent_id;
  const stableAgentId =
    agentId || (lastAgent.current?.runtimeId === runtimeId ? lastAgent.current.agentId : undefined);
  useEffect(() => {
    if (runtimeId && agentId) lastAgent.current = { runtimeId, agentId };
  }, [agentId, runtimeId]);

  if (role === 'viewer') {
    return (
      <EmptyState
        icon={<TerminalSquare size={28} aria-hidden="true" />}
        title={t('mobile.viewerTerminal')}
      />
    );
  }
  if (!runtimeId) {
    return (
      <EmptyState
        icon={<TerminalSquare size={28} aria-hidden="true" />}
        title={t('mobile.noTerminalTitle')}
        hint={t('mobile.noTerminalHint')}
      />
    );
  }
  // The server refuses terminals to read-only sessions; wait for the role.
  if (role === null) return null;

  return (
    <PhoneTerminalScreen
      key={runtimeId}
      runtimeId={runtimeId}
      draftKey={stableAgentId || runtimeId}
      provider={
        runtime?.provider_id || runtime?.provider || findHarnessProfile(runtimeId.split('-')[0])?.id
      }
      initialPrompt={initialPrompt}
      onInitialPromptStored={onInitialPromptStored}
      projectId={projectId}
      sessions={sessions}
      onBack={onBack}
      onSelect={(session) => onOpen(session.runtimeId, session.projectId, true)}
      onRuntimeChanged={(next) => onOpen(next, projectId, true)}
      onRestart={
        stableAgentId
          ? () => onOpenAgent(stableAgentId, runtime?.project_id || projectId)
          : undefined
      }
    />
  );
};
