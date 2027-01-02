import React, { useEffect, useMemo, useRef } from 'react';
import { TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { EmptyState } from '../../design-system';
import type { RuntimeSession } from '../../types';
import { agentTitle, type AgentInboxSection, type NamedAgent } from './agentInboxModel';
import { recoverOrStartAgent } from '../../nexus/agentRecover';
import { PhoneTerminalScreen } from './PhoneTerminalScreen';
import type { PhoneTerminalSession } from './PhoneTerminalSwitcher';
import {
  rememberPhoneTerminal,
  type PhoneTerminalFallback,
  type PhoneTerminalTarget,
} from './phoneTerminalRoute';
import { findHarnessProfile } from './terminalProfiles';
import { agentProvider } from '../../shared/runtimeAgent';
import { useSessionRole } from '../../shared/useSessionRole';

const NO_AGENTS: NamedAgent[] = [];

/** The phone's Terminal area: the chosen session, or why there is none. */
export const PhoneTerminals: React.FC<{
  target: Exclude<PhoneTerminalTarget, null>;
  projectId: string;
  sections: AgentInboxSection[];
  runtimes: RuntimeSession[];
  fallbackSession?: PhoneTerminalFallback;
  initialPrompt?: string;
  onInitialPromptStored?: () => void;
  onBack: () => void;
  onOpen: (
    runtimeId: string,
    projectId: string,
    replace?: boolean,
    fallbackSession?: PhoneTerminalFallback,
  ) => void;
  onOpenAgent: (agentId: string, projectId: string) => void;
  onStopped: () => void;
  agents?: NamedAgent[];
}> = ({
  target,
  projectId,
  sections,
  runtimes,
  fallbackSession,
  initialPrompt,
  onInitialPromptStored,
  onBack,
  onOpen,
  onOpenAgent,
  onStopped,
  agents: known = NO_AGENTS,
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
    const fallback =
      fallbackSession?.runtimeId === runtimeId && !listed.has(runtimeId)
        ? [
            {
              runtimeId,
              projectId: fallbackSession.projectId || projectId,
              title: fallbackSession.title,
              projectName: fallbackSession.projectName,
              state: fallbackSession.state || '',
              needsYou: fallbackSession.needsYou ?? false,
            },
          ]
        : [];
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
        title: agentTitle(runtime, known),
        projectName: runtime.project_name || '',
        state: '',
        needsYou: false,
      }));
    return [...agents, ...fallback, ...others];
  }, [fallbackSession, known, projectId, runtimeId, runtimes, sections, t]);
  const runtime = runtimes.find((entry) => entry.runtime_id === runtimeId);
  const resuming = useRef(false);
  // What the person is looking at, read after the computer answers.
  const onScreen = useRef<string | null>(runtimeId);
  useEffect(() => {
    onScreen.current = runtimeId;
    return () => {
      onScreen.current = null;
    };
  }, [runtimeId]);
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

  // Resuming starts the agent and shows its terminal. What needs a choice, such
  // as the account, is done on the agent's own screen.
  const resume = async (agent: string) => {
    if (resuming.current) return;
    resuming.current = true;
    const project = runtime?.project_id || projectId;
    const from = runtimeId;
    try {
      const { runtime: started } = await recoverOrStartAgent(agent);
      if (onScreen.current !== from) return;
      if (started?.runtime_id) onOpen(started.runtime_id, project, true);
      else onOpenAgent(agent, project);
    } catch {
      if (onScreen.current === from) onOpenAgent(agent, project);
    } finally {
      resuming.current = false;
    }
  };

  return (
    <PhoneTerminalScreen
      key={runtimeId}
      runtimeId={runtimeId}
      draftKey={stableAgentId || runtimeId}
      provider={
        (runtime && agentProvider(runtime)) ||
        (fallbackSession?.runtimeId === runtimeId ? fallbackSession.providerId : undefined) ||
        findHarnessProfile(runtimeId.split('-')[0])?.id
      }
      initialPrompt={initialPrompt}
      onInitialPromptStored={onInitialPromptStored}
      projectId={
        fallbackSession?.runtimeId === runtimeId
          ? fallbackSession.projectId || projectId
          : projectId
      }
      sessions={sessions}
      onBack={onBack}
      agentId={stableAgentId}
      onStopped={onStopped}
      onSelect={(session) =>
        onOpen(
          session.runtimeId,
          session.projectId,
          true,
          session.runtimeId === fallbackSession?.runtimeId ? fallbackSession : undefined,
        )
      }
      onRuntimeChanged={(next) => onOpen(next, projectId, true)}
      onRestart={stableAgentId ? () => resume(stableAgentId) : undefined}
    />
  );
};
