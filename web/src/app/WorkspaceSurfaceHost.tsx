import React, { Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Network } from 'lucide-react';
import { toast } from 'sonner';
import { Button, EmptyState } from '../design-system';
import { providerLoginCommand } from '../lib/providerLoginCommand';
import { recoverOrStartAgent } from '../nexus/agentRecover';
import { withAgentExecutionMode } from '../nexus/agentExecutionMode';
import { isLiveRuntimeState, runtimeIdFromRecoverResult } from '../nexus/agentTerminalModel';
import { nexus } from '../nexus/api';
import { api } from '../api';
import type {
  Agent,
  EventRecord,
  ProfileInfo,
  Project,
  ProviderInfo,
  RuntimeSession,
  MissionRun,
  Workspace,
} from '../types';
import type { WorkspaceSurface } from '../workspace/model';
import { useTranslation } from 'react-i18next';
import { requestSettingsSection } from '../features/settings/settingsSections';
import { providerProfileLabel } from '../features/usage/loginCommand';
import {
  agentConfigSurface,
  agentTerminalSurface,
  flowRunSurface,
  projectSurface,
  projectShellSurface,
  withoutInitialPrompt,
} from './surfaces';
import { surfaceViewId } from '../workspace/model';
import { useWorkspacePresentation } from '../workspace/WorkspacePresentationProvider';
import { SurfaceLoadingFallback } from './SurfaceLoadingFallback';
import { mapDurableActivity } from './activityModel';
import { COMPOSER_FLOW_ENABLED, isExperimentalWorkspaceSurfaceBlocked } from './composerFlowFlag';

// Lazy-loaded Surfaces to isolate heavy dependencies (xterm.js, DAG canvas, settings)
const ProjectManagerSurface = React.lazy(() =>
  import('../features/projects/ProjectManagerSurface').then((m) => ({
    default: m.ProjectManagerSurface,
  })),
);
const ProjectOverviewSurface = React.lazy(() =>
  import('../features/overview/ProjectOverviewSurface').then((m) => ({
    default: m.ProjectOverviewSurface,
  })),
);
const WorkSurface = React.lazy(() =>
  import('../features/work/WorkSurface').then((m) => ({ default: m.WorkSurface })),
);
const FlowRunSurface = React.lazy(() =>
  import('../features/work/FlowRunSurface').then((m) => ({ default: m.FlowRunSurface })),
);
const FlowRunsHistorySurface = React.lazy(() =>
  import('../features/work/FlowRunsHistorySurface').then((m) => ({
    default: m.FlowRunsHistorySurface,
  })),
);
const AgentsSurface = React.lazy(() =>
  import('../features/agents/AgentsSurface').then((m) => ({ default: m.AgentsSurface })),
);
const AgentConfigurationSurface = React.lazy(() =>
  import('../features/agents/AgentConfigurationSurface').then((m) => ({
    default: m.AgentConfigurationSurface,
  })),
);
const SessionsSurface = React.lazy(() =>
  import('../features/sessions/SessionsSurface').then((m) => ({ default: m.SessionsSurface })),
);
const SettingsSurface = React.lazy(() =>
  import('../features/settings/SettingsSurface').then((m) => ({ default: m.SettingsSurface })),
);
const MaestroSurface = React.lazy(() =>
  import('../features/maestro/MaestroSurface').then((m) => ({ default: m.MaestroSurface })),
);
const ChatSurface = React.lazy(() =>
  import('../features/chat/ChatSurface').then((m) => ({ default: m.ChatSurface })),
);
const OutputsSurface = React.lazy(() =>
  import('../features/outputs/OutputsSurface').then((m) => ({ default: m.OutputsSurface })),
);
const BrowserSurface = React.lazy(() =>
  import('../features/browser/BrowserSurface').then((m) => ({ default: m.BrowserSurface })),
);
const ReviewPanel = React.lazy(() =>
  import('../features/agents/review/ReviewPanel').then((m) => ({ default: m.ReviewPanel })),
);
const ProjectShellSurface = React.lazy(() =>
  import('../features/shell/ProjectShellSurface').then((m) => ({ default: m.ProjectShellSurface })),
);
const AgentTerminal = React.lazy(() =>
  import('../nexus/AgentTerminal').then((m) => ({ default: m.AgentTerminal })),
);
const UsageSurface = React.lazy(() =>
  import('../features/usage/UsageSurface').then((m) => ({ default: m.UsageSurface })),
);
const TerminalPane = React.lazy(() =>
  import('../components/TerminalPane').then((m) => ({ default: m.TerminalPane })),
);
const Dashboard = React.lazy(() =>
  import('../components/Dashboard').then((m) => ({ default: m.Dashboard })),
);
const ProvidersView = React.lazy(() =>
  import('../components/ProvidersView').then((m) => ({ default: m.ProvidersView })),
);
const EventsView = React.lazy(() =>
  import('../components/EventsView').then((m) => ({ default: m.EventsView })),
);
const StartModal = React.lazy(() =>
  import('../components/StartModal').then((m) => ({ default: m.StartModal })),
);
const HandoffModal = React.lazy(() =>
  import('../components/HandoffModal').then((m) => ({ default: m.HandoffModal })),
);
const ContinueModal = React.lazy(() =>
  import('../components/ContinueModal').then((m) => ({ default: m.ContinueModal })),
);

export const WorkspaceSurfaceHost: React.FC<{
  surface: WorkspaceSurface;
  project: Project;
  projects: Project[];
  agents: Agent[];
  workspaces: Workspace[];
  runtimes: RuntimeSession[];
  /** True once the backend runtimes list has been hydrated at least once. */
  runtimesLoaded?: boolean;
  restoringWorkspace?: boolean;
  flowRuns?: MissionRun[];
  providers: ProviderInfo[];
  profiles: ProfileInfo[];
  events: EventRecord[];
  refreshAgents: () => Promise<void>;
  refreshGlobal: () => Promise<{ runtimes: RuntimeSession[] }>;
  onSelectProject: (project: Project) => void;
  onProjectCreated: (project: Project) => void;
  onProjectUpdated: (project: Project) => void;
  openSurface: (surface: WorkspaceSurface) => void;
  updateSurface?: (surfaceId: string, patch: Partial<WorkspaceSurface>) => void;
  closeSurface: (surfaceId: string) => void;
  onTour: () => void;
  /** Phone only: a terminal is a screen of its own there. */
  onPhoneTerminal?: (runtimeId: string, projectId: string) => void;
  chatLink?: Omit<React.ComponentProps<typeof ChatSurface>, 'projectId'>;
}> = ({
  surface,
  project,
  projects,
  agents,
  workspaces,
  runtimes,
  runtimesLoaded = true,
  restoringWorkspace = false,
  flowRuns = [],
  providers,
  profiles,
  events,
  refreshAgents,
  refreshGlobal,
  onSelectProject,
  onProjectCreated,
  onProjectUpdated,
  openSurface,
  updateSurface,
  closeSurface,
  onTour,
  onPhoneTerminal,
  chatLink,
}) => {
  const { t } = useTranslation();
  const presentation = useWorkspacePresentation();
  const terminalChrome =
    presentation.state.mode === 'DESKTOP' ||
    presentation.state.mode === 'MOSAIC' ||
    presentation.state.zenMode
      ? 'window'
      : 'full';
  const agent = useMemo(
    () => agents.find((item) => item.id === surface.data?.agentId),
    [agents, surface.data?.agentId],
  );
  const [showStart, setShowStart] = useState(false);
  const [handoff, setHandoff] = useState<RuntimeSession | null>(null);
  const [cont, setCont] = useState<RuntimeSession | null>(null);
  const [activityEvents, setActivityEvents] = useState<EventRecord[]>([]);
  const surfaceDataRef = useRef(surface.data || {});
  surfaceDataRef.current = surface.data || {};

  const updateSurfaceData = useCallback(
    (nextData: (current: Record<string, string>) => Record<string, string>) => {
      const data = nextData(surfaceDataRef.current);
      surfaceDataRef.current = data;
      updateSurface?.(surface.id, { data });
    },
    [surface.id, updateSurface],
  );

  useEffect(() => {
    if (
      surface.type !== 'terminal' ||
      !surface.data?.initialPrompt ||
      surface.data.initialPromptId
    ) {
      return;
    }
    updateSurfaceData(withoutInitialPrompt);
    toast.warning(t('terminal.initialPromptLegacyNotResent'));
  }, [
    surface.id,
    surface.type,
    surface.data?.initialPrompt,
    surface.data?.initialPromptId,
    t,
    updateSurfaceData,
  ]);

  useEffect(() => {
    if (surface.type !== 'legacy-events') return;
    let active = true;
    void nexus
      .listProjectEvents(project.id)
      .then((items) => {
        if (active) setActivityEvents((items || []).map(mapDurableActivity));
      })
      .catch(() => {
        if (active) setActivityEvents([]);
      });
    return () => {
      active = false;
    };
  }, [project.id, surface.type]);

  const open = (kind: string) =>
    openSurface(projectSurface(project.id, kind as Parameters<typeof projectSurface>[1]));
  /** Opens the Composer, on one of its plans when the caller knows which. */
  const openComposer = (sessionId?: string) => {
    if (sessionId) {
      try {
        window.sessionStorage.setItem(`nexus:composer:focus:${project.id}`, sessionId);
      } catch {
        /* Navigation still opens the Composer if storage is unavailable. */
      }
      window.dispatchEvent(
        new CustomEvent('nexus:composer:focus', {
          detail: { projectId: project.id, sessionId },
        }),
      );
    }
    open('work');
  };
  const terminal = (target: Agent, initialPrompt = '', runtimeId = '') => {
    openSurface(agentTerminalSurface(target.id, target.name, initialPrompt, runtimeId));
    openSurface(projectSurface(project.id, 'terminals'));
  };
  const config = (target: Agent) => openSurface(agentConfigSurface(target.id, target.name));

  const renderSurfaceContent = () => {
    if (!COMPOSER_FLOW_ENABLED && isExperimentalWorkspaceSurfaceBlocked(surface)) {
      return (
        <EmptyState
          title={t('surfaces.unavailable', 'Feature unavailable')}
          hint={t('surfaces.experimentalDisabled', 'Composer and Flow are under validation.')}
          action={<Button onClick={() => open('overview')}>{t('surfaces.openOverview')}</Button>}
        />
      );
    }
    if (surface.type === 'projects') {
      return (
        <ProjectManagerSurface
          projects={projects}
          selectedProject={project}
          agents={agents}
          runtimes={runtimes}
          onSelectProject={onSelectProject}
          onProjectCreated={onProjectCreated}
          onProjectUpdated={onProjectUpdated}
          onOpenOverview={() => open('overview')}
        />
      );
    }

    if (surface.type === 'overview') {
      return (
        <ProjectOverviewSurface
          project={project}
          agents={agents}
          runtimes={runtimes}
          flowRuns={COMPOSER_FLOW_ENABLED ? flowRuns : []}
          onOpenAgent={(agent, runtimeId) => terminal(agent, '', runtimeId || '')}
          onAttachRuntime={(runtime) => {
            if (onPhoneTerminal) {
              onPhoneTerminal(runtime.runtime_id, project.id);
              return;
            }
            openSurface(
              projectShellSurface(
                project.id,
                runtime.runtime_id,
                runtime.dynamic_title || runtime.title || 'Terminal',
              ),
            );
            openSurface(projectSurface(project.id, 'terminals'));
          }}
          refreshAgents={refreshAgents}
          onNewAgent={() => window.dispatchEvent(new CustomEvent('nexus:new-agent'))}
          onConfigureAgent={config}
          onNewAISession={() => window.dispatchEvent(new CustomEvent('nexus:new-ai-session'))}
          onProjectShell={() => window.dispatchEvent(new CustomEvent('nexus:project-shell'))}
          onOpenAgents={() => open('agents')}
          onOpenRun={
            COMPOSER_FLOW_ENABLED
              ? (run) =>
                  openSurface(flowRunSurface(run.id, `Flow Run · ${(run.id || '').slice(-6)}`))
              : undefined
          }
          onOpenResources={() => open('resources')}
        />
      );
    }

    if (surface.type === 'work') {
      return (
        <WorkSurface
          project={project}
          agents={agents}
          onDirect={terminal}
          onFlowRun={(run) =>
            openSurface(flowRunSurface(run.id, `Flow Run · ${(run.id || '').slice(-6)}`))
          }
          onOpenFlowDrafts={() => open('missions')}
          onOpenIntelligenceSettings={() => {
            requestSettingsSection('intelligence');
            openSurface(projectSurface(project.id, 'settings'));
          }}
        />
      );
    }

    if (surface.type === 'flow-run') {
      return surface.data?.runId ? (
        <FlowRunSurface
          runId={surface.data.runId}
          project={project}
          agents={agents}
          onOpenAgent={terminal}
          onOpenResources={() => open('resources')}
          onOpenComposer={openComposer}
        />
      ) : (
        <EmptyState title="Flow Run unavailable" />
      );
    }

    if (surface.type === 'agents') {
      return (
        <AgentsSurface
          project={project}
          agents={agents}
          runtimes={runtimes}
          refresh={refreshAgents}
          onTerminal={terminal}
          onConfigure={config}
          onNewAgent={() => window.dispatchEvent(new CustomEvent('nexus:new-agent'))}
          onRemoved={(agentId) => closeSurface(`agent:${agentId}:terminal`)}
        />
      );
    }

    if (surface.type === 'agent-config') {
      return <AgentConfigurationSurface agent={agent} onApplied={refreshAgents} />;
    }

    if (surface.type === 'outputs') {
      return <OutputsSurface projectId={project.id} agents={agents} />;
    }
    if (surface.type === 'browser') {
      return (
        <BrowserSurface
          projectId={project.id}
          profileId={surface.id}
          initialUrl={surface.data?.initialUrl}
          initialSessionId={surface.data?.browserSessionId}
          onSessionReady={(id) => {
            if (surface.data?.browserSessionId !== id) {
              updateSurfaceData((data) => ({ ...data, browserSessionId: id }));
            }
          }}
          onUrlChange={(url) => {
            if (surface.data?.initialUrl !== url) {
              updateSurfaceData((data) => ({ ...data, initialUrl: url }));
            }
          }}
        />
      );
    }
    if (surface.type === 'review') {
      return (
        <ReviewPanel
          key={project.id}
          project={project}
          agents={agents}
          workspace={surface.data?.workspace}
          onWorkspaceChange={(workspace) => updateSurfaceData((data) => ({ ...data, workspace }))}
          onSentToAgent={(sent) => terminal(sent)}
        />
      );
    }
    if (surface.type === 'project-shell') {
      const shellRuntimeId = surface.data?.runtimeId;
      const shellLive = shellRuntimeId
        ? runtimes.some(
            (item) => item.runtime_id === shellRuntimeId && isLiveRuntimeState(item.state),
          )
        : false;
      const slotId = surface.data?.slotId || surface.id;
      return shellRuntimeId ? (
        <ProjectShellSurface
          surfaceId={surface.id}
          runtimeId={shellRuntimeId}
          title={surface.title}
          liveTitleKey={surfaceViewId(surface)}
          hostDefinitelyDead={runtimesLoaded && !shellLive}
          restoring={restoringWorkspace}
          startupCommand={surface.data?.startupCommand}
          onSetStartupCommand={(command) => {
            updateSurfaceData((data) => {
              const next: Record<string, string> = { ...data, slotId };
              if (command) next.startupCommand = command;
              else delete next.startupCommand;
              return next;
            });
          }}
          onRuntimeChanged={async (nextTitle) => {
            updateSurface?.(surface.id, { title: nextTitle });
            await refreshGlobal();
          }}
          onRestart={async () => {
            const result = await nexus.startProjectShell(project.id, {
              slot_id: slotId,
              title: surface.title,
              cwd: surface.data?.cwd,
              startup_command: surface.data?.startupCommand,
              restore_snapshot: true,
            });
            await refreshGlobal();
            updateSurfaceData((data) => ({
              ...data,
              projectId: project.id,
              slotId,
              runtimeId: result.runtime.runtime_id,
              ...(result.restored_cwd ? { cwd: result.restored_cwd } : {}),
            }));
          }}
        />
      ) : (
        <EmptyState title="Project shell unavailable" />
      );
    }

    if (surface.type === 'terminal') {
      const agentId = surface.data?.agentId;
      const preferredRuntimeId = (surface.data?.runtimeId || '').trim();
      const agentRuntimes = runtimes.filter((r) => r.agent_id === agentId);
      const preferredLive = preferredRuntimeId
        ? agentRuntimes.find(
            (r) => r.runtime_id === preferredRuntimeId && isLiveRuntimeState(r.state),
          )
        : undefined;
      const liveRuntime = preferredLive || agentRuntimes.find((r) => isLiveRuntimeState(r.state));
      const observedRuntime = liveRuntime || agentRuntimes[0];
      return agentId ? (
        <div className="nx-agent-terminal-surface">
          <Suspense fallback={<SurfaceLoadingFallback />}>
            <AgentTerminal
              agentId={agentId}
              projectId={project.id}
              runtimeAvailable={Boolean(liveRuntime)}
              runtimeId={liveRuntime?.runtime_id}
              preferredRuntimeId={preferredLive?.runtime_id}
              initialPrompt={surface.data?.initialPrompt}
              initialPromptId={surface.data?.initialPromptId}
              onInitialPromptStored={() => updateSurfaceData(withoutInitialPrompt)}
              provider={observedRuntime?.provider_id || observedRuntime?.provider || 'claude'}
              profile={observedRuntime?.profile_id || observedRuntime?.profile || 'default'}
              agentName={agent?.name || surface.title}
              chrome={terminalChrome}
              liveTitleKey={surfaceViewId(surface)}
              onBoundRuntimeChange={(nextId) => {
                updateSurfaceData((data) => ({
                  ...data,
                  agentId,
                  runtimeId: nextId,
                }));
              }}
              onRecover={async () => {
                try {
                  const result = await recoverOrStartAgent(agentId);
                  const nextRuntimeId = runtimeIdFromRecoverResult(result);
                  if (nextRuntimeId) {
                    updateSurfaceData((data) => ({ ...data, agentId, runtimeId: nextRuntimeId }));
                  }
                  await refreshAgents();
                  await refreshGlobal();
                  return result?.runtime;
                } catch (err) {
                  throw err instanceof Error
                    ? err
                    : new Error(
                        'Não foi possível iniciar ou recuperar o runtime do agente. Verifique o provedor e a conta configurados.',
                      );
                }
              }}
              onRestartWithMode={async (newMode: 'Safe' | 'YOLO') => {
                if (!agent) return;
                const currentCfg = await nexus.getAgentConfig(agent.id);
                await nexus.applyAgentConfig(agent.id, {
                  ...currentCfg.config,
                  continuity_policy: 'new_session',
                  options: withAgentExecutionMode(currentCfg.config.options, newMode),
                });
                await refreshAgents();
                const globalData = await refreshGlobal();
                const latestRuntime = (globalData?.runtimes || []).find(
                  (item: RuntimeSession) => item.agent_id === agent.id && item.state === 'RUNNING',
                );
                if (latestRuntime?.runtime_id) {
                  updateSurfaceData((data) => ({
                    ...data,
                    agentId: agent.id,
                    runtimeId: latestRuntime.runtime_id,
                  }));
                }
                return latestRuntime;
              }}
              onClose={async (stopRuntime) => {
                if (stopRuntime) {
                  const currentRuntimeId =
                    liveRuntime?.runtime_id ||
                    runtimes.find(
                      (item) => item.agent_id === agentId && isLiveRuntimeState(item.state),
                    )?.runtime_id;
                  if (currentRuntimeId) await api.stopRuntime(currentRuntimeId);
                  else await nexus.stopAgent(agentId);
                  await refreshGlobal();
                }
                closeSurface(surface.id);
              }}
              onDelete={async () => {
                try {
                  await nexus.stopAgent(agentId);
                } catch {
                  /* may already be dead / unreachable */
                }
                await nexus.deleteAgent(agentId);
                await refreshAgents();
                await refreshGlobal();
                closeSurface(surface.id);
              }}
            />
          </Suspense>
        </div>
      ) : (
        <EmptyState title={t('surfaces.terminalUnavailable')} />
      );
    }

    if (surface.type === 'resources') {
      const openProviderShell = (provider: string, profile: string, login: boolean) => {
        const command = login
          ? providerLoginCommand(provider, profile)
          : `nexus ${provider}:${profile}`;
        if (!login) {
          void navigator.clipboard?.writeText(command).catch(() => undefined);
        }
        void nexus
          .startProjectShell(project.id)
          .then((result) => {
            openSurface(
              projectShellSurface(
                project.id,
                result.runtime.runtime_id,
                `${login ? 'Login' : 'Provider'} · ${providerProfileLabel(provider, profile)}`,
              ),
            );
            // The login dialog already showed the command; repeating it here
            // duplicated the same instruction twice in a row. The command is
            // in the clipboard, so the toast only confirms the handoff.
            toast.info(
              login
                ? t('surfaces.loginTerminalReady', {
                    provider,
                    defaultValue:
                      'Terminal aberto para o login de {{provider}}. O comando está no seu clipboard.',
                  })
                : `Execute ${command} no terminal. Copie o comando manualmente se necessário.`,
            );
          })
          .catch((err) => {
            toast.error(err instanceof Error ? err.message : String(err));
          });
      };
      return (
        <UsageSurface
          projectId={project.id}
          onStartTerminalLogin={(provider, profile) => openProviderShell(provider, profile, true)}
          onOpenProviderTerminal={(provider, profile) =>
            openProviderShell(provider, profile, false)
          }
        />
      );
    }

    if (surface.type === 'maestro') {
      return (
        <MaestroSurface
          projectId={project.id}
          onCreateMission={
            COMPOSER_FLOW_ENABLED
              ? () => openSurface(projectSurface(project.id, 'work'))
              : undefined
          }
        />
      );
    }

    if (surface.type === 'chat') {
      return <ChatSurface projectId={project.id} {...chatLink} />;
    }

    if (surface.type === 'missions') {
      return (
        <FlowRunsHistorySurface
          project={project}
          agents={agents}
          onOpenRun={(run) =>
            openSurface(flowRunSurface(run.id, t('flow.list.runOf', { id: run.id.slice(-6) })))
          }
          onOpenComposer={openComposer}
        />
      );
    }

    if (surface.type === 'sessions')
      return (
        <SessionsSurface
          projectId={project.id}
          agents={agents}
          runtimes={runtimes}
          refresh={refreshAgents}
          onTerminal={terminal}
        />
      );

    if (surface.type === 'settings')
      return <SettingsSurface onTour={onTour} projectId={project.id} />;

    if (surface.type === 'legacy-providers') {
      return (
        <div className="nx-legacy-surface">
          <ProvidersView providers={providers} />
        </div>
      );
    }

    if (surface.type === 'legacy-events') {
      return (
        <div className="nx-legacy-surface">
          <EventsView events={activityEvents.length > 0 ? activityEvents : events} />
        </div>
      );
    }

    if (surface.type === 'legacy-terminal') {
      const runtime = runtimes.find((item) => item.runtime_id === surface.data?.runtimeId);
      if (!runtime) return <EmptyState title={t('surfaces.runtimeUnavailable')} />;
      return (
        <TerminalPane
          runtimeId={runtime.runtime_id}
          title={runtime.title}
          provider={runtime.provider_id || runtime.provider || 'AI'}
          profile={runtime.profile_id || runtime.profile || 'default'}
          hideHeader={
            presentation.state.zenMode ||
            presentation.state.mode === 'DESKTOP' ||
            presentation.state.mode === 'MOSAIC'
          }
          liveTitleKey={surfaceViewId(surface)}
          onUpdateTitle={async (id, title) => {
            await api.updateRuntimeTitle(id, title);
            updateSurface?.(surface.id, { title });
            await refreshGlobal();
          }}
        />
      );
    }

    if (surface.type === 'legacy-runtimes') {
      return (
        <div className="nx-legacy-surface">
          <Dashboard
            runtimes={runtimes}
            providers={providers}
            workspaces={workspaces}
            activeWorkspace={project.canonical_path}
            onOpenTerminal={(runtimeId) => {
              const runtime = runtimes.find((item) => item.runtime_id === runtimeId);
              openSurface({
                id: `runtime:${runtimeId}:terminal`,
                type: 'legacy-terminal',
                title: runtime?.title || runtimeId,
                data: { runtimeId },
              });
            }}
            onOpenStartModal={() => setShowStart(true)}
            onOpenHandoffModal={setHandoff}
            onOpenContinueModal={setCont}
            onStopRuntime={async (id) => {
              await api.stopRuntime(id);
              await refreshGlobal();
            }}
            onDeleteRuntime={async (id) => {
              await api.deleteRuntime(id);
              await refreshGlobal();
            }}
            onCleanInactive={async () => {
              await api.cleanRuntimes();
              await refreshGlobal();
            }}
          />
          {showStart && (
            <StartModal
              providers={providers}
              profiles={profiles}
              workspace={project.canonical_path}
              workspaces={workspaces}
              onClose={() => setShowStart(false)}
              onSuccess={async () => {
                setShowStart(false);
                await refreshGlobal();
              }}
            />
          )}
          {handoff && (
            <HandoffModal
              runtime={handoff}
              profiles={profiles}
              onClose={() => setHandoff(null)}
              onSuccess={async () => {
                setHandoff(null);
                await refreshGlobal();
              }}
            />
          )}
          {cont && (
            <ContinueModal
              runtime={cont}
              providers={providers}
              profiles={profiles}
              onClose={() => setCont(null)}
              onSuccess={async () => {
                setCont(null);
                await refreshGlobal();
              }}
            />
          )}
        </div>
      );
    }

    return (
      <div className="nx-surface-center">
        <EmptyState
          icon={<Network size={22} />}
          title={t('surfaces.unavailable')}
          hint={t('surfaces.unknown', { type: surface.type })}
          action={<Button onClick={() => open('overview')}>{t('surfaces.openOverview')}</Button>}
        />
      </div>
    );
  };

  return (
    <Suspense fallback={<SurfaceLoadingFallback label={surface.title || surface.type} />}>
      {renderSurfaceContent()}
    </Suspense>
  );
};
