import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { LoaderCircle, X } from 'lucide-react';
import {
  api,
  request,
  initSession,
  rotateSession,
  tryLoopbackReauth,
  type BrowserSession,
} from '../api';
import { setNexusCSRF, nexus } from '../nexus/api';
import { OPEN_CITED_FILE, type CitedFile } from '../nexus/sessionFileLinks';
import { ThemeProvider } from '../design-system';
import { loadInitialNativeTheme, saveNativeTheme } from '../platform/nativeTheme';
import { NexusSplashScreen } from './NexusSplashScreen';
import { AccessCodeGate } from './AccessCodeGate';
import { NexusUnreachable } from './NexusUnreachable';
import { isLoopbackHostname } from './remoteRecovery';
import { ConnectReturn } from '../shared/ConnectReturn';
import unauthorizedStyles from './NexusUnauthorized.module.scss';
import { WorkspaceProvider, useWorkspace } from '../workspace/WorkspaceProvider';
import { useWorkspaceAutoRestore } from '../workspace/useWorkspaceAutoRestore';
import {
  WorkspacePresentationProvider,
  useWorkspacePresentation,
} from '../workspace/WorkspacePresentationProvider';
import { PtyLiveChromeProvider } from '../workspace/PtyLiveChromeContext';
import { WorkspaceRenderer } from '../workspace/WorkspaceRenderer';
import {
  createWorkspace,
  isSurfaceMatch,
  listStacks,
  listSurfaces,
  surfaceViewId,
  type WorkspaceSurface,
} from '../workspace/model';
import { serializeWorkspace } from '../workspace/state';
import {
  requestSettingsSection,
  settingsSectionFromKind,
} from '../features/settings/settingsSections';
import { countOverviewDecisions } from '../features/overview/overviewResumeModel';
import { ProjectRail } from '../features/projects/ProjectRail';
import { railToolFor } from '../features/projects/railTools';
import { ProjectHub } from '../features/projects/ProjectHub';
import { ProjectsUnavailable } from '../features/projects/ProjectsUnavailable';
import { subscribeDesktopCommand, type DesktopCommandPayload } from '../platform/desktopEvents';
import { destinationCommands } from './commands/destinations';
import type { NexusCommand } from './commands/registry';
import type { DirectSessionRequest } from '../features/work/DirectSessionLauncher';
import { NexusShell } from './NexusShell';
import shellStyles from './NexusShell.module.scss';
import { useSystemInfo } from './useSystemInfo';
import { WorkspaceSurfaceHost } from './WorkspaceSurfaceHost';
import { useCompactViewport } from '../shared/useCompactViewport';
import { AgentInbox } from '../features/mobile/AgentInbox';
import {
  buildAgentInbox,
  countNeedsYou,
  inboxFacets,
  type AgentInboxItem,
} from '../features/mobile/agentInboxModel';
import { withWaitingAgents } from '../features/mobile/agentSummaryModel';
import { useAgentSummary } from '../features/mobile/useAgentSummary';
import { MobileNav } from '../features/mobile/MobileNav';
import { mobileMoreItems } from '../features/mobile/mobileMoreItems';
import { PhoneTerminals } from '../features/mobile/PhoneTerminals';
import {
  lastPhoneTerminal,
  phoneTerminalTarget,
  type PhoneTerminalFallback,
} from '../features/mobile/phoneTerminalRoute';
import { mobileTabForRoute } from '../features/mobile/mobileNavModel';
import { sweepExpiredDiffAskDrafts } from '../features/agents/diffAskDrafts';
import { isLiveRuntimeState } from '../nexus/agentTerminalModel';
import { sweepExpiredTerminalDrafts } from '../features/mobile/terminalDraft';
import { usePushSubscriptionChangeListener } from '../shared/usePushNotifications';
import { useAppBadge } from '../shared/useAppBadge';
import { asArray } from '../lib/safeArray';
import { useSessionRole } from '../shared/useSessionRole';

const CommandPalette = React.lazy(() =>
  import('./commands/CommandPalette').then((m) => ({ default: m.CommandPalette })),
);
const ProductTour = React.lazy(() =>
  import('./tour/ProductTour').then((m) => ({ default: m.ProductTour })),
);
const WelcomeModal = React.lazy(() =>
  import('./modals/WelcomeModal').then((m) => ({ default: m.WelcomeModal })),
);
const WorkspaceWelcome = React.lazy(() =>
  import('./modals/WorkspaceWelcome').then((m) => ({ default: m.WorkspaceWelcome })),
);
const NewAgentModal = React.lazy(() =>
  import('../features/agents/NewAgentModal').then((m) => ({ default: m.NewAgentModal })),
);
const StopAgentRequest = React.lazy(() =>
  import('../features/mobile/StopAgentRequest').then((module) => ({
    default: module.StopAgentRequest,
  })),
);
const PhoneSessionLauncher = React.lazy(() =>
  import('../features/work/PhoneSessionLauncher').then((module) => ({
    default: module.PhoneSessionLauncher,
  })),
);
const PhoneDiffReview = React.lazy(() =>
  import('../features/agents/PhoneDiffReview').then((module) => ({
    default: module.PhoneDiffReview,
  })),
);
const TypedAgentAccountHost = React.lazy(() =>
  import('../features/sessions/TypedAgentAccountHost').then((m) => ({
    default: m.TypedAgentAccountHost,
  })),
);
const DirectSessionLauncher = React.lazy(() =>
  import('../features/work/DirectSessionLauncher').then((m) => ({
    default: m.DirectSessionLauncher,
  })),
);
const TerminalActionDialog = React.lazy(() =>
  import('../nexus/TerminalActionDialog').then((m) => ({ default: m.TerminalActionDialog })),
);
import { useLocation, useNavigate } from 'react-router-dom';
import {
  agentConfigSurface,
  agentTerminalSurface,
  browserSurface,
  reviewSurface,
  flowRunSurface,
  isPtySurface,
  projectShellSurface,
  projectSurface,
  withoutInitialPrompt,
} from './surfaces';
import {
  buildProjectRoute,
  parseRouteLocation,
  routeToWorkspaceSurface,
  globalSurfaceToProjectSurface,
  validProjectSurfaces,
  type GlobalSurfaceKind,
  type ParsedRoute,
  railSurfaceForRoute,
} from './routes';
import { buildDocumentTitle, isHonestNeedsUser } from './documentTitle';
import { planFocusAttention, type RadarRuntimeItem } from './attentionRadarModel';
import { resolveProjectSelection, resolveStaleProjectRoute, withProject } from './projectSelection';
import { searchEntries } from './commands/searchEntries';
import { NEW_CONVERSATION } from '../shared/chatLink';
import { useNexusData } from './useNexusData';
import type { Agent, AttentionItem, ExecutionRole, MissionRun, Project } from '../types';
import { currentRuntimeForAgent } from './runtimeAgentMapping';
import { opensWelcomeByItself, rememberWelcomeSeen } from './welcomeGuide';
import { rememberGuideResume, takeGuideResume } from './modals/onboardingGuideModel';
import { useTranslation } from 'react-i18next';
import { agentLabel, foregroundAgent, isPlainShell } from '../shared/runtimeAgent';
import { shouldMarkUnread, surfaceTitleFromAgent } from '../workspace/surfaceAttention';
import { shellAgentData } from '../workspace/terminals/shellAgentData';
import { KeyboardShortcutRegistry } from '../keyboard/KeyboardShortcutRegistry';
import { pushNotifications } from '../notifications/PushNotificationManager';
import {
  cacheCapacityNotificationCategories,
  loadNotificationPrefs,
  playAttentionSound,
} from '../notifications/notificationPrefs';
import { attentionPushContext, formatAttentionPushBody } from '../notifications/attentionPushCopy';
import { attentionPushKey, isPtyAttentionFocused } from '../notifications/attentionDelivery';
import { useNexHubStatus } from '../notifications/nexHubRouting';
import { interpretNexusVoiceCommand } from '../features/voice/voiceCommand';
import {
  useOptionalFeatures,
  loadOptionalFeatures,
  applyOptionalFeatureSnapshot,
  isExperimentalComposerFlowSurface,
  isExperimentalRouteBlocked,
  isExperimentalWorkspaceSurfaceBlocked,
} from './composerFlowFlag';
import { sanitizeAttentionText } from '../components/attentionText';

const selectedProjectKey = 'iapro:nexus:selected-project:v1';
const tourKey = 'iapro:nexus:tour-complete:v1';
type AttentionFocusSelection =
  RadarRuntimeItem | { runtimeId: string; projectId?: string; agentId?: string };

export const NexusWorkspaceSession: React.FC<{
  popoutSurface?: WorkspaceSurface;
  initialGlobalSurface?: GlobalSurfaceKind;
}> = ({ popoutSurface, initialGlobalSurface }) => {
  const { t } = useTranslation();
  const [sessionReady, setSessionReady] = useState(false);
  const [authenticated, setAuthenticated] = useState(true);
  const [unreachable, setUnreachable] = useState(false);
  const [invalidOrigin, setInvalidOrigin] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const connecting = useRef(true);
  const reconnect = useCallback(() => {
    // One attempt at a time: a slow tunnel must not be asked again meanwhile.
    if (connecting.current) return;
    connecting.current = true;
    setAttempt((current) => current + 1);
  }, []);
  const refreshSession = useCallback(() => {
    connecting.current = true;
    setSessionReady(false);
    setUnreachable(false);
    setInvalidOrigin(false);
    setAttempt((current) => current + 1);
  }, []);

  useEffect(() => {
    sweepExpiredDiffAskDrafts();
    sweepExpiredTerminalDrafts();
    let rotationTimer: number | undefined;
    let mounted = true;
    const retryRotation = async () => {
      try {
        const rotated = await rotateSession();
        if (!mounted) return;
        setAuthenticated(rotated.authenticated);
        if (rotated.authenticated) scheduleRotation(rotated);
        else applyOptionalFeatureSnapshot(null);
      } catch {
        // A temporary network/server failure is not a revoked session.
        // Retry without logging out or creating an unhandled promise.
        if (mounted) rotationTimer = window.setTimeout(() => void retryRotation(), 60_000);
      }
    };
    const scheduleRotation = (session: BrowserSession) => {
      if (!session.expires_at) return;
      const expiresAt = Date.parse(session.expires_at);
      if (!Number.isFinite(expiresAt)) return;
      const delay = Math.max(30_000, expiresAt - Date.now() - 30 * 60 * 1000);
      if (rotationTimer !== undefined) window.clearTimeout(rotationTimer);
      rotationTimer = window.setTimeout(() => void retryRotation(), delay);
    };
    const onExpired = () => {
      if (mounted) {
        setAuthenticated(false);
        applyOptionalFeatureSnapshot(null);
      }
    };
    window.addEventListener('nexus:session-expired', onExpired);
    initSession()
      .then(async (session) => {
        if (!mounted) return;
        if (session.csrf_token) setNexusCSRF(session.csrf_token);
        if (session.authenticated) await loadOptionalFeatures();
        if (!mounted) return;
        setUnreachable(Boolean(session.unreachable));
        setInvalidOrigin(session.problem === 'invalid_origin');
        setAuthenticated(session.authenticated);
        if (session.authenticated) scheduleRotation(session);
      })
      .finally(() => {
        connecting.current = false;
        setSessionReady(true);
      });
    return () => {
      mounted = false;
      window.removeEventListener('nexus:session-expired', onExpired);
      if (rotationTimer !== undefined) window.clearTimeout(rotationTimer);
    };
  }, [attempt]);

  if (!sessionReady) {
    return <NexusSplashScreen stage="starting" />;
  }

  if (unreachable) {
    return <NexusUnreachable onRetry={reconnect} />;
  }

  if (!authenticated) {
    const loopbackHost = isLoopbackHostname(window.location.hostname);
    return (
      <ThemeProvider>
        <div className={`nx-app-unauthorized ${unauthorizedStyles.container}`}>
          <div className={unauthorizedStyles.card}>
            <span className="nx-brand-mark nx-brand-mark--hero">
              <img src="./nexus-icon.png" alt="Nexus" className="nx-brand-mark__img" />
            </span>
            <h2 className={unauthorizedStyles.title}>{t('auth.sessionExpired')}</h2>
            <p className={unauthorizedStyles.hint}>
              {invalidOrigin
                ? t('auth.accessCodeMisconfigured')
                : loopbackHost
                  ? t('auth.sessionExpiredDesc')
                  : window.location.protocol === 'http:'
                    ? t('auth.networkHttpsRequired', {
                        defaultValue:
                          'Acesso LAN por HTTP não permite autenticação segura. Configure HTTPS confiável ou utilize o túnel HTTPS.',
                      })
                    : t('auth.remoteInvitationNotice', {
                        defaultValue:
                          'Sessão inválida, expirada ou convite já utilizado. Para um novo dispositivo, gere um convite de acesso no Nexus principal.',
                      })}
            </p>
            {!loopbackHost && (
              <>
                <div className={unauthorizedStyles.actions}>
                  <ConnectReturn
                    message={{ type: 'remoteconnect:reconnect' }}
                    className={`nx-button ${unauthorizedStyles.actionLink}`}
                    tone="brand"
                  >
                    {t('auth.reopenViaConnect')}
                  </ConnectReturn>
                </div>
                <p className={unauthorizedStyles.connectHint}>{t('auth.reopenViaConnectHint')}</p>
                <AccessCodeGate
                  onPaired={(csrfToken) => {
                    if (csrfToken) setNexusCSRF(csrfToken);
                    refreshSession();
                  }}
                />
              </>
            )}
            <button
              type="button"
              className="nx-button"
              data-tone={loopbackHost ? 'brand' : undefined}
              onClick={() => {
                void (async () => {
                  const reauth = await tryLoopbackReauth();
                  if (reauth?.authenticated) {
                    if (reauth.csrf_token) setNexusCSRF(reauth.csrf_token);
                    refreshSession();
                    return;
                  }
                  window.location.reload();
                })();
              }}
            >
              {t('auth.reloadApp')}
            </button>
          </div>
        </div>
      </ThemeProvider>
    );
  }

  return (
    <ThemeProvider onPreferencesChange={saveNativeTheme} loadFallback={loadInitialNativeTheme}>
      <NexusWorkspaceSessionBody
        popoutSurface={popoutSurface}
        initialGlobalSurface={initialGlobalSurface}
      />
    </ThemeProvider>
  );
};

/**
 * Opens the first-run guide on the hub (no project yet). It listens to the
 * same `nexus:open-welcome` event the workspace uses and stores the global
 * dismissal, so the guide can be opened once per installation or on demand.
 */
const HubWelcomeMount: React.FC = () => {
  const [open, setOpen] = useState(opensWelcomeByItself);
  useEffect(() => {
    const openGuide = () => setOpen(true);
    window.addEventListener('nexus:open-welcome', openGuide);
    return () => window.removeEventListener('nexus:open-welcome', openGuide);
  }, []);
  useEffect(() => {
    if (!open) return;
    rememberWelcomeSeen();
  }, [open]);
  if (!open) return null;
  return (
    <React.Suspense fallback={null}>
      <WelcomeModal
        open={open}
        onClose={() => setOpen(false)}
        onContinueLocal={() => {
          setOpen(false);
          // Let the dialog release its focus trap before focusing the folder.
          requestAnimationFrame(() => document.getElementById('nexus-hub-project-path')?.focus());
        }}
        onChooseFolder={() => {
          setOpen(false);
          // The folder opens the workspace; ask it to bring the guide back.
          rememberGuideResume();
          window.dispatchEvent(new CustomEvent('nexus:choose-project-folder'));
        }}
      />
    </React.Suspense>
  );
};

const NexusWorkspaceSessionBody: React.FC<{
  popoutSurface?: WorkspaceSurface;
  initialGlobalSurface?: GlobalSurfaceKind;
}> = ({ popoutSurface: explicitPopout, initialGlobalSurface }) => {
  usePushSubscriptionChangeListener();
  useAppBadge();
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  const compact = useCompactViewport();
  const location = useLocation();
  const navigate = useNavigate();
  const [pendingAttentionFocus, setPendingAttentionFocus] =
    useState<AttentionFocusSelection | null>(null);
  const data = useNexusData();
  const { refreshAgents } = data;

  const parsedRoute = useMemo(
    () => parseRouteLocation(location.pathname, location.search),
    [location.pathname, location.search],
  );

  const popoutSurface = useMemo(() => {
    if (explicitPopout) {
      return COMPOSER_FLOW_ENABLED || !isExperimentalComposerFlowSurface(explicitPopout.type)
        ? explicitPopout
        : undefined;
    }
    if (parsedRoute.kind === 'popout') {
      if (!COMPOSER_FLOW_ENABLED && isExperimentalComposerFlowSurface(parsedRoute.surface))
        return undefined;
      return projectSurface(parsedRoute.projectId, parsedRoute.surface as any);
    }
    return undefined;
  }, [explicitPopout, parsedRoute, COMPOSER_FLOW_ENABLED]);

  useEffect(() => {
    if (
      !COMPOSER_FLOW_ENABLED &&
      (parsedRoute.kind === 'project' || parsedRoute.kind === 'popout') &&
      isExperimentalRouteBlocked(
        parsedRoute.surface,
        parsedRoute.kind === 'project' ? parsedRoute.subId : undefined,
      )
    ) {
      navigate(buildProjectRoute(parsedRoute.projectId, 'overview'), { replace: true });
    }
  }, [navigate, parsedRoute, COMPOSER_FLOW_ENABLED]);

  useEffect(() => {
    let active = true;
    void nexus
      .getCapacityPreferences()
      .then((preferences) => {
        if (active) cacheCapacityNotificationCategories(preferences);
      })
      .catch(() => {
        // The local cache remains usable while the preferences API is offline.
      });
    return () => {
      active = false;
    };
  }, []);

  const routeProjectId =
    parsedRoute.kind === 'project' || parsedRoute.kind === 'popout'
      ? parsedRoute.projectId
      : undefined;

  const [selectedId, setSelectedId] = useState(
    () => routeProjectId || window.localStorage.getItem(selectedProjectKey) || '',
  );

  useEffect(() => {
    const decision = resolveStaleProjectRoute(data.projects, routeProjectId);
    if (decision.kind === 'redirect') {
      const surface = parsedRoute.kind === 'project' ? parsedRoute.surface : 'overview';
      navigate(buildProjectRoute(decision.projectId, surface), { replace: true });
      return;
    }
    if (decision.kind === 'keep' && routeProjectId && routeProjectId !== selectedId) {
      setSelectedId(routeProjectId);
    }
  }, [data.projects, navigate, parsedRoute, routeProjectId, selectedId]);

  const resolvedSelection = resolveProjectSelection(data.projects, selectedId);
  // Hold the last known project across empty polls so WorkspaceProvider does not remount.
  const stickyProjectRef = useRef<Project | null>(null);
  if (resolvedSelection) {
    stickyProjectRef.current = resolvedSelection;
  } else if (!selectedId) {
    stickyProjectRef.current = null;
  } else if (stickyProjectRef.current && stickyProjectRef.current.id !== selectedId) {
    stickyProjectRef.current = null;
  }
  const selected =
    resolvedSelection ??
    (selectedId && stickyProjectRef.current?.id === selectedId ? stickyProjectRef.current : null);
  const selectedProjectId = selected?.id;
  const [layout, setLayout] = useState<string | undefined>();
  const [layoutRevision, setLayoutRevision] = useState<number | undefined>();
  const [layoutReady, setLayoutReady] = useState(false);
  const [layoutProjectId, setLayoutProjectId] = useState('');

  useEffect(() => {
    if (!selectedProjectId) return;
    let cancelled = false;
    setLayoutReady(false);
    setLayoutProjectId('');
    setSelectedId(selectedProjectId);
    window.localStorage.setItem(selectedProjectKey, selectedProjectId);
    void refreshAgents(selectedProjectId);
    nexus
      .getProject(selectedProjectId)
      .then((detail) => {
        if (cancelled) return;
        setLayout(detail.layout || undefined);
        setLayoutRevision(detail.revision);
      })
      .catch(() => {
        if (cancelled) return;
        setLayout(undefined);
        setLayoutRevision(undefined);
      })
      .finally(() => {
        if (!cancelled) {
          setLayoutProjectId(selectedProjectId);
          setLayoutReady(true);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [refreshAgents, selectedProjectId]);

  useEffect(() => {
    if (data.loading) return;
    if (parsedRoute.kind === 'root') {
      if (selected) {
        navigate(compact ? '/agents' : buildProjectRoute(selected.id, 'overview'), {
          replace: true,
        });
      } else if (data.projects.length === 0) {
        navigate('/projects', { replace: true });
      }
    } else if (parsedRoute.kind === 'global' && parsedRoute.surface === 'agents') {
      // The agent list is the phone's home; a computer has the workspace.
      if (selected && !compact) {
        navigate(buildProjectRoute(selected.id, 'overview'), { replace: true });
      }
    }
  }, [compact, data.loading, parsedRoute, selected, data.projects.length, navigate]);

  if (data.loading) {
    return <NexusSplashScreen stage="loading" />;
  }

  if (data.projectsProblem && data.projects.length === 0) {
    return (
      <ProjectsUnavailable
        problem={data.projectsProblem.kind}
        detail={data.projectsProblem.detail}
        onRetry={data.refreshMetadata}
      />
    );
  }

  if (initialGlobalSurface === 'projects' || !selected) {
    return (
      <ProjectHub
        onCreated={(project) => {
          data.setProjects((current) => withProject(current, project));
          setSelectedId(project.id);
          navigate(buildProjectRoute(project.id, 'overview'));
        }}
      >
        <HubWelcomeMount />
      </ProjectHub>
    );
  }

  const initial = popoutSurface ? serializeWorkspace(createWorkspace(popoutSurface)) : layout;

  // Do not mount the workspace with a fallback layout and then replace it
  // after the route effect runs. On a deep link, that replacement can discard
  // the routed surface and leave the URL and active tab out of sync.
  if (!layoutReady) {
    return <NexusSplashScreen stage="loading" />;
  }

  return (
    <WorkspaceProvider
      key={`${selected.id}:${popoutSurface?.id || 'main'}`}
      projectId={selected.id}
      initialLayout={initial}
      initialRevision={layoutRevision}
      saveLayout={
        !layoutReady || popoutSurface
          ? undefined
          : (next, revision) => nexus.saveLayout(selected.id, next, revision)
      }
    >
      <WorkspacePresentationProvider projectId={selected.id}>
        <PtyLiveChromeProvider>
          <WorkspaceCoordinator
            project={selected}
            setProject={(project) => {
              setSelectedId(project.id);
              navigate(buildProjectRoute(project.id, 'overview'));
            }}
            pendingAttentionFocus={pendingAttentionFocus}
            setPendingAttentionFocus={setPendingAttentionFocus}
            layoutProjectId={layoutProjectId}
            data={data}
            popout={Boolean(popoutSurface)}
            parsedRoute={parsedRoute}
            layoutReady={layoutReady}
          />
        </PtyLiveChromeProvider>
      </WorkspacePresentationProvider>
    </WorkspaceProvider>
  );
};

const WorkspaceCoordinator: React.FC<{
  project: Project;
  setProject: (project: Project) => void;
  pendingAttentionFocus: AttentionFocusSelection | null;
  setPendingAttentionFocus: (focus: AttentionFocusSelection | null) => void;
  layoutProjectId: string;
  data: ReturnType<typeof useNexusData>;
  popout: boolean;
  parsedRoute: ParsedRoute;
  layoutReady: boolean;
}> = ({
  project,
  setProject,
  pendingAttentionFocus,
  setPendingAttentionFocus,
  layoutProjectId,
  data,
  popout,
  parsedRoute,
  layoutReady,
}) => {
  const { COMPOSER_FLOW_ENABLED, SMART_LAYOUTS_ENABLED, VOICE_ACTIONS_ENABLED } =
    useOptionalFeatures();
  const compact = useCompactViewport();
  const { t, i18n } = useTranslation();
  const sysInfo = useSystemInfo();
  const sessionRole = useSessionRole();
  const navigate = useNavigate();
  const location = useLocation();
  const workspace = useWorkspace();
  const presentation = useWorkspacePresentation();
  const [railOpen, setRailOpen] = useState(false);
  const [palette, setPalette] = useState(false);
  const paletteOpenerRef = useRef<HTMLElement | null>(null);
  const openPalette = useCallback(() => {
    paletteOpenerRef.current =
      document.activeElement instanceof HTMLElement ? document.activeElement : null;
    setPalette(true);
  }, []);
  const closePalette = useCallback(() => {
    setPalette(false);
    window.requestAnimationFrame(() => {
      window.requestAnimationFrame(() => paletteOpenerRef.current?.focus());
    });
  }, []);
  const [welcomeOpen, setWelcomeOpen] = useState(opensWelcomeByItself);
  // Once shown, the guide stays mounted so it can return after a terminal step.
  const [welcomeUsed, setWelcomeUsed] = useState(false);
  useEffect(() => {
    if (welcomeOpen) setWelcomeUsed(true);
  }, [welcomeOpen]);
  useEffect(() => {
    if (takeGuideResume()) setWelcomeOpen(true);
  }, []);

  // Surfaces deep in the tree (readiness banner) ask for the first-steps guide
  // with a window event instead of threading a callback through every layer.
  useEffect(() => {
    const open = () => setWelcomeOpen(true);
    window.addEventListener('nexus:open-welcome', open);
    return () => window.removeEventListener('nexus:open-welcome', open);
  }, []);

  useEffect(() => {
    if (!welcomeOpen) return;
    rememberWelcomeSeen();
  }, [welcomeOpen]);
  const [newAgentOpen, setNewAgentOpen] = useState(false);
  const [stopping, setStopping] = useState<AgentInboxItem | null>(null);
  // The phone starts with a short form; this opens the complete one from it.
  const [completeAgentForm, setCompleteAgentForm] = useState(false);

  // The HUD (another window, possibly another process) asks the Core to open
  // the new agent flow or the persisted chat; the native shell relays it here
  // as a desktop command. openKind is declared later in the component, so the
  // subscription reads it through a ref (no re-subscribe on every render).
  const openPhoneTerminal = useCallback(
    (
      runtimeId: string,
      projectId = '',
      replace = false,
      fallbackSession?: PhoneTerminalFallback,
    ) => {
      const requestedProjectId = projectId || fallbackSession?.projectId || '';
      const known = data.projects.some((entry) => entry.id === requestedProjectId);
      const targetProjectId = known ? requestedProjectId : project.id;
      const terminalFallback = fallbackSession
        ? { ...fallbackSession, projectId: targetProjectId }
        : undefined;
      navigate(buildProjectRoute(targetProjectId, 'terminals', runtimeId), {
        replace,
        state: terminalFallback ? { terminalFallback } : null,
      });
    },
    [data.projects, navigate, project.id],
  );
  const openPhoneAgent = useCallback(
    (agentId: string, projectId: string, prompt = '') =>
      navigate(buildProjectRoute(projectId, 'agents', agentId), { state: { prompt } }),
    [navigate],
  );
  // Names of every project first; the open project knows its own changes sooner.
  const knownAgents = useMemo(
    () => [...data.agents, ...data.directory.agents],
    [data.agents, data.directory.agents],
  );
  const openConversation = useCallback(
    (projectId: string, sessionId: string, draft = '') =>
      navigate(buildProjectRoute(projectId, 'chat', sessionId || undefined), {
        state: draft ? { draft } : null,
      }),
    [navigate],
  );
  // While another project opens, this one is still on screen for a moment: an
  // address that belongs to the next must not be answered here.
  const linkedConversation =
    parsedRoute.kind === 'project' &&
    parsedRoute.surface === 'chat' &&
    parsedRoute.projectId === project.id
      ? parsedRoute.subId
      : undefined;
  const chatLink = useMemo(
    () => ({
      sessionId: linkedConversation,
      conversations: data.directory.conversations,
      onSession: (sessionId: string) =>
        navigate(buildProjectRoute(project.id, 'chat', sessionId || undefined), { replace: true }),
      onOpenElsewhere: openConversation,
      projects: data.projects,
      draft: (location.state as { draft?: string } | null)?.draft,
    }),
    [
      data.directory.conversations,
      data.projects,
      linkedConversation,
      location.state,
      navigate,
      openConversation,
      project.id,
    ],
  );
  const openRuntimeRef = useRef<((runtimeId: string) => void) | null>(null);
  const openKindRef = useRef<((kind: string, command?: DesktopCommandPayload) => void) | null>(
    null,
  );
  useEffect(
    () =>
      subscribeDesktopCommand((action, command) => {
        if (action === 'new-agent') setNewAgentOpen(true);
        else if (action === 'open-chat') openKindRef.current?.('chat', command);
        else if (action === 'open-runtime') openRuntimeRef.current?.(command?.runtimeId ?? '');
        else if (action === 'agents' || action === 'overview') openKindRef.current?.(action);
      }),
    [],
  );
  const [directSession, setDirectSession] = useState<DirectSessionRequest | null>(null);
  const [tour, setTour] = useState(false);
  const [shellError, setShellError] = useState('');
  const [flowRuns, setFlowRuns] = useState<MissionRun[]>([]);
  const [allFlowRuns, setAllFlowRuns] = useState<MissionRun[]>([]);
  const [executionRoles, setExecutionRoles] = useState<ExecutionRole[]>([]);
  const [closeTarget, setCloseTarget] = useState<WorkspaceSurface | null>(null);
  const shellInFlight = useRef(false);

  useEffect(() => {
    let mounted = true;
    void nexus
      .listExecutionRoles()
      .then((roles) => {
        if (mounted) setExecutionRoles(Array.isArray(roles) ? roles : []);
      })
      .catch(() => {
        if (mounted) setExecutionRoles([]);
      });
    return () => {
      mounted = false;
    };
  }, []);

  useEffect(() => {
    if (!COMPOSER_FLOW_ENABLED) return;
    let mounted = true;
    void nexus
      .getRuns()
      .then((runs) => {
        if (!mounted) return;
        setAllFlowRuns(runs);
        const active = runs.filter(
          (run) =>
            !['COMPLETED_VERIFIED', 'CANCELED_BY_USER', 'FAILED_BUDGET_EXCEEDED'].includes(
              run.state,
            ),
        );
        setFlowRuns(active);
      })
      .catch(() => mounted && setFlowRuns([]));
    return () => {
      mounted = false;
    };
  }, [project.id, COMPOSER_FLOW_ENABLED]);

  const open = useCallback(
    (surface: WorkspaceSurface, updateUrl = true) => {
      if (!COMPOSER_FLOW_ENABLED && isExperimentalWorkspaceSurfaceBlocked(surface)) return;
      workspace.open(surface);
      const routeProjectId = surface.data?.projectId || project.id;
      if (updateUrl && !popout) {
        if (surface.type === 'flow-run' && surface.data?.runId) {
          navigate(buildProjectRoute(routeProjectId, 'missions', surface.data.runId));
        } else if (surface.type === 'project-shell' && surface.data?.runtimeId) {
          navigate(buildProjectRoute(routeProjectId, 'terminals', surface.data.runtimeId));
        } else if (surface.type === 'terminal' && surface.data?.agentId) {
          navigate(buildProjectRoute(routeProjectId, 'agents', surface.data.agentId));
        } else if (surface.type === 'agent-config' && surface.data?.agentId) {
          navigate(buildProjectRoute(routeProjectId, 'agents', surface.data.agentId, 'config'));
        } else if (validProjectSurfaces.has(surface.type as any)) {
          navigate(buildProjectRoute(routeProjectId, surface.type as any));
        }
      }
    },
    [workspace, popout, navigate, project.id, COMPOSER_FLOW_ENABLED],
  );

  // A review or an inspector runs nothing, so closing them has nothing to ask about.
  const requestCloseSurface = (surface: WorkspaceSurface) =>
    ['review', 'inspector'].includes(surface.type)
      ? workspace.close(surface.id)
      : setCloseTarget(surface);
  const closeConfirmed = async (stopRuntime: boolean) => {
    if (!closeTarget) return;
    const target = closeTarget;
    const runtimeId = target.data?.runtimeId;
    const agentId = target.data?.agentId;
    setCloseTarget(null);
    workspace.close(target.id);
    if (target.type === 'browser' && target.data?.browserSessionId) {
      void request<{ status: string }>(
        `/api/v1/browser/sessions/${encodeURIComponent(target.data.browserSessionId)}`,
        { method: 'DELETE' },
      ).catch(() => undefined);
      return;
    }
    if (!stopRuntime) return;
    void (async () => {
      try {
        if (target.type === 'project-shell' && runtimeId) {
          await api.stopRuntime(runtimeId);
        } else if (target.type === 'terminal' && agentId) {
          await nexus.stopAgent(agentId);
        }
      } finally {
        await data.refreshGlobal().catch(() => undefined);
      }
    })();
  };
  const openKind = useCallback(
    (kind: string, command?: DesktopCommandPayload) => {
      if (!COMPOSER_FLOW_ENABLED && isExperimentalComposerFlowSurface(kind)) return;
      if (kind === 'chat' && (command?.draft || command?.projectId)) {
        openConversation(
          command.projectId?.trim() || project.id,
          NEW_CONVERSATION,
          command.draft ?? '',
        );
        return;
      }
      if (kind === 'mobile-agents') {
        navigate('/agents');
        return;
      }
      const settingsSection = settingsSectionFromKind(kind);
      if (settingsSection) {
        requestSettingsSection(settingsSection);
        open(projectSurface(project.id, 'settings'));
        return;
      }
      open(projectSurface(project.id, kind as any));
    },
    [open, navigate, openConversation, project.id, COMPOSER_FLOW_ENABLED],
  );
  // Late binding for the desktop-command subscription created earlier.
  openKindRef.current = openKind;
  const openTerminals = useCallback(
    () => open(projectSurface(project.id, 'terminals')),
    [open, project.id],
  );
  const openReview = useCallback(() => {
    open(reviewSurface(project.id, t('review.title')), false);
    openTerminals();
  }, [open, openTerminals, project.id, t]);
  // A changed file cited in a terminal opens in the review, beside it.
  const updateSurface = workspace.updateSurface;
  useEffect(() => {
    const openFile = (event: Event) => {
      const { projectId, ...data } = (event as CustomEvent<CitedFile>).detail;
      if (compact || projectId !== project.id) return;
      const surface = reviewSurface(project.id, t('review.title'));
      open(surface, false);
      openTerminals();
      updateSurface(surface.id, {
        data: { projectId, workspace: data.workspace, file: data.file, fileAt: String(Date.now()) },
      });
    };
    window.addEventListener(OPEN_CITED_FILE, openFile);
    return () => window.removeEventListener(OPEN_CITED_FILE, openFile);
  }, [compact, open, openTerminals, project.id, t, updateSurface]);
  // The chat's team tracker asks to open the Mission that the approved
  // proposal dispatched. The Flow Run surface is the same projection of the
  // persisted Mission (no second source of truth).
  useEffect(() => {
    const openRun = (event: Event) => {
      const runId = (event as CustomEvent<{ runId?: string }>).detail?.runId;
      if (!runId) return;
      open(flowRunSurface(runId, `Flow Run · ${runId.slice(-6)}`));
    };
    window.addEventListener('nexus:open-flow-run', openRun);
    return () => window.removeEventListener('nexus:open-flow-run', openRun);
  }, [open]);
  const openNewAISession = useCallback(() => setDirectSession({ mode: 'direct', prompt: '' }), []);
  const terminal = useCallback(
    (agent: Agent, initialPrompt = '', runtimeId = '') => {
      if (compact) {
        openPhoneAgent(agent.id, agent.project_id || project.id, initialPrompt);
        return;
      }
      const live = runtimeId || currentRuntimeForAgent(data.runtimes, agent.id)?.runtime_id || '';
      const surface = agentTerminalSurface(agent.id, agent.name, initialPrompt, live);
      open(surface);
      const existing = listSurfaces(workspace.model.root).find((entry) =>
        isSurfaceMatch(entry, surface.id),
      );
      if (live || initialPrompt || existing?.data?.initialPrompt) {
        workspace.updateSurface(surface.id, {
          data: {
            ...withoutInitialPrompt(existing?.data || {}),
            agentId: agent.id,
            ...(live ? { runtimeId: live } : {}),
            ...(initialPrompt && surface.data?.initialPromptId
              ? {
                  initialPrompt,
                  initialPromptId: surface.data.initialPromptId,
                }
              : {}),
          },
        });
      }
      openTerminals();
    },
    [compact, open, openPhoneAgent, openTerminals, data.runtimes, project.id, workspace],
  );
  const config = useCallback(
    (agent: Agent) => open(agentConfigSurface(agent.id, agent.name)),
    [open],
  );

  const browserOpen = listSurfaces(workspace.model.root).some(
    (surface) =>
      surface.type === 'browser' && surfaceViewId(surface) === presentation.state.activePtyViewId,
  );
  const phoneTerminal = compact
    ? phoneTerminalTarget(parsedRoute, data.runtimes, [lastPhoneTerminal()], browserOpen)
    : null;
  const openPhoneTerminals = () => {
    // With a browser open the plain address shows it; the tab means a terminal.
    const target = browserOpen
      ? phoneTerminalTarget(
          { kind: 'project', projectId: project.id, surface: 'terminals' },
          data.runtimes,
          [lastPhoneTerminal()],
        )
      : null;
    if (target?.kind === 'runtime') openPhoneTerminal(target.runtimeId, project.id);
    else openTerminals();
  };
  const agentSummary = useAgentSummary(
    compact,
    sessionRole === 'controller' && phoneTerminal?.kind === 'runtime'
      ? phoneTerminal.runtimeId
      : '',
  );
  const lastSyncedRouteRef = useRef<string>('');
  useEffect(() => {
    // The phone terminal is a screen of its own, never a tab of the layout
    // that the computer restores.
    if (!layoutReady || phoneTerminal) return;
    const routeKey = `${parsedRoute.kind}:${parsedRoute.kind === 'project' ? parsedRoute.surface : ''}:${location.pathname}:${location.search}`;
    const routeChanged = lastSyncedRouteRef.current !== routeKey;

    if (parsedRoute.kind === 'project' && parsedRoute.projectId === project.id) {
      // A link to a runtime, such as a notification, opens the agent it runs.
      const linked =
        parsedRoute.surface === 'terminals' && parsedRoute.subId
          ? data.runtimes.find((entry) => entry.runtime_id === parsedRoute.subId)
          : undefined;
      const targetSurface = linked?.agent_id
        ? agentTerminalSurface(
            linked.agent_id,
            data.agents.find((agent) => agent.id === linked.agent_id)?.name ||
              linked.title ||
              linked.agent_id,
            '',
            linked.runtime_id,
          )
        : routeToWorkspaceSurface(parsedRoute, { agents: data.agents });
      if (targetSurface && routeChanged) {
        lastSyncedRouteRef.current = routeKey;
        const existing = listSurfaces(workspace.model.root).find((surface) =>
          isSurfaceMatch(surface, targetSurface.id),
        );
        if (!existing) {
          workspace.open(targetSurface);
        } else {
          const targetStack = listStacks(workspace.model.root).find((stack) =>
            stack.tabs.some((surface) => surface.id === existing.id),
          );
          if (targetStack && targetStack.activeId !== existing.id) {
            workspace.activate(existing.id);
          }
        }
      }
    } else if (parsedRoute.kind === 'global') {
      const projectSurfaceKind = globalSurfaceToProjectSurface(parsedRoute.surface);
      if (projectSurfaceKind && routeChanged) {
        lastSyncedRouteRef.current = routeKey;
        if (parsedRoute.surface === 'updates') requestSettingsSection('general');
        workspace.open(projectSurface(project.id, projectSurfaceKind));
      }
      if (parsedRoute.surface === 'welcome') setWelcomeOpen(true);
    }
  }, [
    parsedRoute,
    project.id,
    data.agents,
    data.runtimes,
    phoneTerminal,
    location.pathname,
    location.search,
    workspace,
    layoutReady,
  ]);
  const shell = useCallback(async () => {
    if (shellInFlight.current) return;
    shellInFlight.current = true;
    setShellError('');
    try {
      const slotId = globalThis.crypto?.randomUUID?.() || `slot-${Date.now().toString(36)}`;
      const result = await nexus.startProjectShell(project.id, { slot_id: slotId });
      if (compact) {
        await data.refreshGlobal().catch(() => undefined);
        openPhoneTerminal(result.runtime.runtime_id, project.id);
        return;
      }
      // Hydrate runtimes before mounting the shell window so TerminalPane sees
      // the new runtime as live immediately instead of flashing dead-host UI.
      await data.refreshGlobal().catch(() => undefined);
      workspace.open(
        projectShellSurface(
          project.id,
          result.runtime.runtime_id,
          result.runtime.title || 'Terminal',
          { slotId },
        ),
      );
      workspace.open(projectSurface(project.id, 'terminals'));
    } catch (error) {
      setShellError(error instanceof Error ? error.message : String(error));
    } finally {
      shellInFlight.current = false;
    }
  }, [compact, openPhoneTerminal, project.id, workspace, data]);

  const activeAgentRuntimeId = useMemo(() => {
    const activeViewId = presentation.state.activePtyViewId;
    if (!activeViewId) return '';
    const surface = listSurfaces(workspace.model.root).find(
      (entry) =>
        entry.type === 'terminal' && isPtySurface(entry) && surfaceViewId(entry) === activeViewId,
    );
    return String(surface?.data?.runtimeId || '');
  }, [presentation.state.activePtyViewId, workspace.model.root]);

  // Ensure the pinned Terminals tab exists without stealing Overview focus.
  useEffect(() => {
    workspace.ensure(projectSurface(project.id, 'terminals'));
  }, [project.id, workspace]);

  useEffect(() => {
    const handleNewAgentEvent = () => setNewAgentOpen(true);
    const handleProjectShellEvent = () => {
      void shell();
    };
    const handleNewAISession = () => setDirectSession({ mode: 'direct', prompt: '' });
    window.addEventListener('nexus:new-agent', handleNewAgentEvent);
    window.addEventListener('nexus:new-ai-session', handleNewAISession);
    window.addEventListener('nexus:project-shell', handleProjectShellEvent);
    return () => {
      window.removeEventListener('nexus:new-agent', handleNewAgentEvent);
      window.removeEventListener('nexus:new-ai-session', handleNewAISession);
      window.removeEventListener('nexus:project-shell', handleProjectShellEvent);
    };
  }, [shell]);

  const agentSections = useMemo(
    () => buildAgentInbox(withWaitingAgents(data.runtimes, agentSummary.summary), knownAgents),
    [agentSummary.summary, data.runtimes, knownAgents],
  );
  // The desktop cards and the bell say who asks, not which process runs.
  const namedRuntimes = useMemo(() => {
    const names = new Map(knownAgents.map(({ id, name }) => [id, name]));
    return data.runtimes.map((runtime) => {
      const name = runtime.agent_id ? names.get(runtime.agent_id) : undefined;
      return name && name !== runtime.title ? { ...runtime, title: name } : runtime;
    });
  }, [data.runtimes, knownAgents]);
  const waitingByProject = useMemo(
    () => new Map(inboxFacets(agentSections).projects.map(({ id, waiting }) => [id, waiting])),
    [agentSections],
  );

  const commands = useMemo<NexusCommand[]>(
    () => [
      {
        id: 'projects',
        label: t('commands.open', { name: t('projectManager.desktopsTitle') }),
        group: t('commands.project'),
        keywords: ['workspace', 'desktops', 'hub', 'switch', 'create', 'manager', 'gerenciador'],
        run: () => openKind('projects'),
      },
      {
        id: 'overview',
        label: t('commands.open', { name: t('nav.overview') }),
        group: t('commands.project'),
        keywords: ['home'],
        run: () => openKind('overview'),
      },
      {
        id: 'terminals',
        label: t('commands.open', { name: t('nav.terminals') }),
        group: t('commands.project'),
        keywords: ['pty', 'shell'],
        run: () => openKind('terminals'),
      },
      {
        id: 'new-ai-session',
        label: t('commands.newAiSession', { defaultValue: 'New AI Session' }),
        group: t('commands.project'),
        keywords: ['agent', 'session', 'direct', 'create', 'terminal'],
        run: openNewAISession,
      },
      {
        id: 'project-shell',
        label: t('commands.newTerminal', { defaultValue: 'New Terminal' }),
        group: t('commands.project'),
        keywords: ['shell', 'terminal', 'bash', 'powershell'],
        run: () => void shell(),
      },
      {
        id: 'switch-git-branch',
        label: t('commands.switchGitBranch'),
        group: t('commands.project'),
        keywords: ['git', 'branch', 'worktree', 'checkout', 'switch'],
        run: () => window.dispatchEvent(new CustomEvent('nexus:open-branch-switcher')),
      },
      {
        id: 'refresh-workspace-state',
        label: t('commands.refreshWorkspaceState'),
        group: 'Nexus',
        keywords: ['refresh', 'sync', 'quota', 'providers', 'accounts', 'sessions'],
        run: async () => {
          await data.refreshGlobal();
          await data.refreshAgents(project.id);
        },
      },
      {
        id: 'outputs',
        label: 'Abrir Outputs · galeria e arquivos',
        group: t('commands.project'),
        keywords: ['outputs', 'artefatos', 'arquivos', 'imagens', 'galeria', 'mobile'],
        run: () => openKind('outputs'),
      },
      {
        id: 'agents',
        label: t('commands.open', { name: t('nav.agents') }),
        group: t('commands.project'),
        keywords: ['fleet', 'workers', 'terminals'],
        run: () => openKind('agents'),
      },
      ...data.projects.map((entry) => ({
        id: `switch-project-${entry.id}`,
        kind: 'project' as const,
        label: entry.name || entry.id,
        group: t('commands.scopeProjects'),
        description: waitingByProject.get(entry.id)
          ? t('commands.projectWaiting', { count: waitingByProject.get(entry.id) })
          : entry.canonical_path,
        keywords: [entry.id, entry.canonical_path || '', 'switch', 'workspace'],
        run: () => setProject(entry),
      })),
      ...listSurfaces(workspace.model.root).map((surface) => {
        const surfaceName = surface.titleKey
          ? t(surface.titleKey, surface.titleParams)
          : surface.title;
        return {
          id: `surface-${surface.logicalKey || surface.id}`,
          kind: 'surface' as const,
          label: t('commands.open', { name: surfaceName }),
          group: t('commands.scopeSurfaces'),
          description: surface.subtitle,
          keywords: [surface.type, surface.data?.agentId || '', surface.data?.runtimeId || ''],
          run: () => {
            open(surface);
            if (isPtySurface(surface)) {
              presentation.setActivePty(surfaceViewId(surface));
              presentation.focus(surfaceViewId(surface));
            }
          },
        };
      }),
      ...data.agents.map((agent) => ({
        id: `config-${agent.id}`,
        kind: 'action' as const,
        label: t('commands.configure', { name: agent.name }),
        group: t('nav.agents'),
        keywords: ['settings', agent.role],
        run: () => config(agent),
      })),
      ...(activeAgentRuntimeId
        ? executionRoles.map((role) => ({
            id: `execution-role-${role.id}`,
            label: t('commands.switchExecutionRole', {
              defaultValue: 'Switch execution role: {{role}}',
              role: role.label,
            }),
            group: t('nav.agents'),
            description: t('commands.switchExecutionRoleDescription', {
              defaultValue: 'Change the operational role of the active AI terminal',
            }),
            keywords: ['role', 'agent', 'review', 'investigate', 'verify', role.id],
            run: () =>
              window.dispatchEvent(
                new CustomEvent('nexus:execution-role-switch', {
                  detail: { runtimeId: activeAgentRuntimeId, roleId: role.id },
                }),
              ),
          }))
        : []),
      ...(COMPOSER_FLOW_ENABLED
        ? [
            {
              id: 'work',
              label: t('commands.openComposer', { defaultValue: 'Open Composer' }),
              group: t('commands.project'),
              keywords: ['composer', 'prompt', 'goal', 'plan'],
              run: () => openKind('work'),
            },
            {
              id: 'plan',
              label: t('commands.openFlowRuns', { defaultValue: 'Open Flow Runs history' }),
              group: t('commands.project'),
              keywords: ['flow', 'mission', 'history', 'runs'],
              run: () => openKind('missions'),
            },
          ]
        : []),
      {
        id: 'resource-chooser',
        kind: 'resource' as const,
        label: t('commands.chooseAccountModel'),
        group: t('commands.scopeResources'),
        keywords: ['account', 'profile', 'model', 'scheduler', 'ai'],
        run: openNewAISession,
      },
      ...(listSurfaces(workspace.model.root).filter(isPtySurface).length >= 2
        ? [
            {
              id: 'split-terminals-vertical',
              kind: 'action' as const,
              label: t('workspace.splitSideBySide'),
              group: t('commands.scopeActions'),
              keywords: ['split', 'vertical', 'side by side', 'terminais'],
              run: () => {
                presentation.setSplitOrientation('vertical');
                presentation.setMode('SPLIT');
                openKind('terminals');
              },
            },
            {
              id: 'split-terminals-horizontal',
              kind: 'action' as const,
              label: t('workspace.splitStacked'),
              group: t('commands.scopeActions'),
              keywords: ['split', 'horizontal', 'stacked', 'terminais'],
              run: () => {
                presentation.setSplitOrientation('horizontal');
                presentation.setMode('SPLIT');
                openKind('terminals');
              },
            },
          ]
        : []),
      {
        id: 'resources',
        kind: 'resource' as const,
        label: t('commands.open', { name: t('nav.resources') }),
        group: 'Nexus',
        keywords: ['quota', 'provider', 'accounts'],
        run: () => openKind('resources'),
      },
      ...destinationCommands({
        t,
        open: openKind,
        newAgent: () => setNewAgentOpen(true),
        review: compact ? undefined : openReview,
        voice: VOICE_ACTIONS_ENABLED,
      }),
      {
        id: 'maestro',
        label: t('commands.open', { name: t('nav.maestro') }),
        group: 'Nexus',
        keywords: ['skills', 'gates', 'update', 'library'],
        run: () => openKind('maestro'),
      },
      {
        id: 'sessions',
        label: t('commands.open', { name: t('nav.sessions') }),
        group: t('commands.project'),
        keywords: ['resume', 'continuity'],
        run: () => openKind('sessions'),
      },
      {
        id: 'settings',
        label: t('commands.open', { name: t('nav.settings') }),
        group: 'Nexus',
        keywords: ['theme', 'accessibility'],
        run: () => openKind('settings'),
      },
      ...(COMPOSER_FLOW_ENABLED ? allFlowRuns : []).map((run) => ({
        id: `flow-run-${run.id}`,
        kind: 'mission' as const,
        label: `Flow Run · ${run.id.slice(-6)}`,
        group: t('commands.scopeMissions'),
        description: [
          data.projects.find((entry) => entry.id === run.project_id)?.name,
          t(`flow.state.${run.state}`, { defaultValue: run.state }),
        ]
          .filter(Boolean)
          .join(' · '),
        urgent: Boolean(run.needs_human),
        keywords: ['flow', 'run', 'mission', run.id, run.state],
        run: () =>
          run.project_id && run.project_id !== project.id
            ? navigate(buildProjectRoute(run.project_id, 'missions', run.id))
            : open(flowRunSurface(run.id, `Flow Run · ${run.id.slice(-6)}`)),
      })),
      ...[
        {
          id: 'preset-automatic',
          label: t('layoutPreset.automatic', { defaultValue: 'Layout: Automatic (Smart)' }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'automatic' as const,
        },
        {
          id: 'preset-terminal-focus',
          label: t('layoutPreset.terminalFocus', {
            defaultValue: 'Layout: Terminal Focus (68/32)',
          }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'terminal-focus' as const,
        },
        {
          id: 'preset-two-columns',
          label: t('layoutPreset.twoColumns', { defaultValue: 'Layout: Two Columns (50/50)' }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'two-columns' as const,
        },
        {
          id: 'preset-three-columns',
          label: t('layoutPreset.threeColumns', {
            defaultValue: 'Layout: Three Columns (33/33/33)',
          }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'three-columns' as const,
        },
        {
          id: 'preset-terminal-chat',
          label: t('layoutPreset.terminalChat', { defaultValue: 'Layout: Terminal + Chat' }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'terminal-chat' as const,
        },
        {
          id: 'preset-terminal-flow',
          label: t('layoutPreset.terminalFlow', { defaultValue: 'Layout: Terminal + Flow' }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'terminal-flow' as const,
        },
        {
          id: 'preset-focus-mode',
          label: t('layoutPreset.focusMode', {
            defaultValue: 'Layout: Focus Mode (Active window)',
          }),
          group: t('layoutPreset.group', { defaultValue: 'Layout Presets' }),
          preset: 'focus-mode' as const,
        },
        {
          id: 'preset-restore-default',
          label: 'Layout: Restore Default',
          group: 'Layout Presets',
          preset: 'restore-default' as const,
        },
      ]
        .filter(
          (p) =>
            (COMPOSER_FLOW_ENABLED || p.preset !== 'terminal-flow') &&
            (SMART_LAYOUTS_ENABLED || p.preset !== 'automatic'),
        )
        .map((p) => ({
          id: p.id,
          label: p.label,
          group: p.group,
          keywords: ['layout', 'preset', 'window', 'arrange', 'grid', 'columns', 'tile'],
          run: () => {
            presentation.setMode('MOSAIC');
            presentation.rearrangePreset(p.preset);
          },
        })),
      {
        id: 'welcome',
        label: t('welcome.title'),
        group: t('commands.help'),
        keywords: ['guide', 'help', 'onboarding'],
        run: () => setWelcomeOpen(true),
      },
      {
        id: 'tour',
        label: t('commands.tour'),
        group: t('commands.help'),
        keywords: ['help', 'onboarding'],
        run: () => setTour(true),
      },
    ],
    [
      data,
      project.id,
      setProject,
      workspace.model.root,
      executionRoles,
      activeAgentRuntimeId,
      allFlowRuns,
      waitingByProject,
      navigate,
      COMPOSER_FLOW_ENABLED,
      SMART_LAYOUTS_ENABLED,
      t,
      presentation,
      open,
      openKind,
      openNewAISession,
      openReview,
      compact,
      VOICE_ACTIONS_ENABLED,
      config,
      shell,
    ],
  );

  const handleNexusVoiceTranscript = useCallback(
    async (transcript: string) => {
      const intent = interpretNexusVoiceCommand(transcript);
      if (intent.kind === 'voice-settings') {
        openKind('settings-voice');
        return;
      }
      if (intent.kind === 'palette') {
        openPalette();
        return;
      }
      if (intent.kind === 'command') {
        const command = commands.find((entry) => entry.id === intent.commandId);
        if (!command) throw new Error(`Comando de voz indisponível: ${intent.commandId}`);
        await command.run();
        return;
      }
      throw new Error(`Comando de voz não reconhecido: "${transcript}"`);
    },
    [commands, openKind, openPalette],
  );

  // Scoped Keyboard Shortcuts via KeyboardShortcutRegistry
  useEffect(() => {
    const registry = KeyboardShortcutRegistry.getInstance();
    const unregisterK = registry.register({
      id: 'open-palette',
      key: 'k',
      ctrlOrMeta: true,
      scope: 'global',
      description: 'Open Command Palette',
      preventDefault: true,
      action: () => (palette ? closePalette() : openPalette()),
    });
    const unregisterShiftP = registry.register({
      id: 'open-palette-shift',
      key: 'p',
      ctrlOrMeta: true,
      shift: true,
      scope: 'global',
      description: 'Open Command Palette',
      preventDefault: true,
      action: () => openPalette(),
    });
    const unregisterP = registry.register({
      id: 'open-projects',
      key: 'p',
      ctrlOrMeta: true,
      shift: false,
      scope: 'global',
      description: 'Open Project Hub',
      preventDefault: true,
      action: () => openKind('projects'),
    });
    const unregisterZen = registry.register({
      id: 'toggle-zen',
      key: 'f',
      ctrlOrMeta: true,
      shift: true,
      scope: 'global',
      description: 'Toggle Focus / Zen Mode',
      preventDefault: true,
      action: () => presentation.toggleZenMode(),
    });
    const unregisterF11 = registry.register({
      id: 'toggle-zen-f11',
      key: 'F11',
      scope: 'global',
      description: 'Toggle Focus / Zen Mode',
      preventDefault: true,
      action: () => presentation.toggleZenMode(),
    });
    const unregisterRail = registry.register({
      id: 'toggle-rail',
      key: 'b',
      ctrlOrMeta: true,
      shift: false,
      scope: 'global',
      description: 'Toggle Project Rail',
      preventDefault: true,
      action: () => setRailOpen((prev) => !prev),
    });
    // Inside a terminal, where Ctrl+B is the CLI's, this is the way to the rail.
    const unregisterRailShift = registry.register({
      id: 'toggle-rail-shift',
      key: 'b',
      ctrlOrMeta: true,
      shift: true,
      scope: 'global',
      description: 'Toggle Project Rail',
      preventDefault: true,
      action: () => setRailOpen((prev) => !prev),
    });
    const unregisterNewTerm = registry.register({
      id: 'new-terminal-shortcut',
      key: 't',
      ctrlOrMeta: true,
      shift: true,
      scope: 'global',
      description: 'New Terminal',
      preventDefault: true,
      action: () => {
        void shell();
      },
    });
    const unregisterExecutionRole = registry.register({
      id: 'focus-execution-role',
      key: 'a',
      ctrlOrMeta: true,
      shift: true,
      scope: 'global',
      description: 'Focus Execution Role Selector',
      preventDefault: true,
      action: () => {
        if (!activeAgentRuntimeId) return;
        const selector = Array.from(
          document.querySelectorAll<HTMLSelectElement>('[data-execution-role-selector="true"]'),
        ).find((element) => element.dataset.runtimeId === activeAgentRuntimeId);
        selector?.focus();
      },
    });
    const unregisterAltTabs = [1, 2, 3, 4, 5, 6, 7, 8, 9].map((num) =>
      registry.register({
        id: `switch-pty-${num}`,
        key: String(num),
        alt: true,
        scope: 'global',
        description: `Switch to Terminal ${num}`,
        preventDefault: true,
        action: () => {
          const ptys = listSurfaces(workspace.model.root).filter(isPtySurface);
          const target = ptys[num - 1];
          if (target) {
            presentation.setActivePty(surfaceViewId(target));
            presentation.focus(surfaceViewId(target));
          }
        },
      }),
    );

    return () => {
      unregisterK();
      unregisterShiftP();
      unregisterP();
      unregisterZen();
      unregisterF11();
      unregisterRail();
      unregisterRailShift();
      unregisterNewTerm();
      unregisterExecutionRole();
      unregisterAltTabs.forEach((unreg) => unreg());
    };
  }, [
    project.id,
    presentation,
    workspace.model.root,
    openKind,
    shell,
    activeAgentRuntimeId,
    palette,
    openPalette,
    closePalette,
  ]);

  const handleProjectUpdated = (updated: Project) => {
    data.setProjects((cur) => cur.map((p) => (p.id === updated.id ? updated : p)));
    if (project.id === updated.id) {
      setProject(updated);
    }
  };

  const handleProjectDeleted = (deleted: Project) => {
    const remaining = data.projects.filter((entry) => entry.id !== deleted.id);
    data.setProjects(remaining);
    if (project.id !== deleted.id) return;
    const next = remaining[0];
    if (next) {
      setProject(next);
    } else {
      navigate('/projects');
    }
  };

  // Stable callback identity keeps the memoized WorkspaceRenderer (and every
  // mounted surface inside it) from re-rendering when only window chrome or
  const refreshProjectAgents = useCallback(
    () => data.refreshAgents(project.id),
    [data, project.id],
  );
  const workspaceSurfaces = useMemo(
    () => listSurfaces(workspace.model.root),
    [workspace.model.root],
  );
  const runtimesReady = !data.loading && data.reading.state === 'ready';
  const autoRestore = useWorkspaceAutoRestore({
    projectId: project.id,
    layoutReady,
    dataLoaded: runtimesReady,
    surfaces: workspaceSurfaces,
    agents: data.agents,
    runtimes: data.runtimes,
    updateSurface: workspace.updateSurface,
    refreshAgents: refreshProjectAgents,
    refreshGlobal: data.refreshGlobal,
  });

  // z-index changes.
  const renderSurface = useCallback(
    (surface: WorkspaceSurface) => (
      <WorkspaceSurfaceHost
        surface={surface}
        project={project}
        projects={data.projects}
        agents={data.agents}
        runtimes={data.runtimes}
        runtimesLoaded={runtimesReady}
        restoringWorkspace={autoRestore.restoring}
        flowRuns={allFlowRuns.filter((run) => !run.project_id || run.project_id === project.id)}
        providers={data.providers}
        profiles={data.profiles}
        refreshAgents={() => data.refreshAgents(project.id)}
        refreshGlobal={data.refreshGlobal}
        onSelectProject={setProject}
        onProjectCreated={(created) => {
          data.setProjects((current) => withProject(current, created));
          setProject(created);
        }}
        onProjectUpdated={handleProjectUpdated}
        openSurface={open}
        updateSurface={workspace.updateSurface}
        closeSurface={workspace.close}
        onTour={() => setWelcomeOpen(true)}
        onPhoneTerminal={compact ? openPhoneTerminal : undefined}
        chatLink={surface.type === 'chat' ? chatLink : undefined}
      />
    ),
    // ``data`` is a fresh hook result object every render, but every field it
    // exposes here is listed individually; setProject is the state setter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [
      project,
      data.projects,
      data.agents,
      data.runtimes,
      data.reading.state,
      data.providers,
      data.profiles,
      data.refreshAgents,
      data.refreshGlobal,
      allFlowRuns,
      handleProjectUpdated,
      open,
      workspace.updateSurface,
      workspace.close,
      autoRestore.restoring,
    ],
  );

  const renderer = (
    <WorkspaceRenderer
      renderSurface={renderSurface}
      onRequestClose={requestCloseSurface}
      onActivateSurface={open}
      createActions={{
        projectId: project.id,
        onNewAgent: () => setNewAgentOpen(true),
        onNewAISession: openNewAISession,
        onNewBrowser: () => {
          open(browserSurface(project.id), false);
          openTerminals();
        },
        onReview: openReview,
        onProjectShell: () => {
          void shell();
        },
        running: data.runtimes
          .filter((item) => item.project_id === project.id && isLiveRuntimeState(item.state))
          .map((item) => {
            const agent = data.agents.find((entry) => entry.id === item.agent_id);
            const title =
              agent?.name || item.dynamic_title || item.title || item.provider_id || 'Terminal';
            return {
              id: item.runtime_id,
              title,
              open: () => {
                if (agent) return terminal(agent, '', item.runtime_id);
                open(projectShellSurface(project.id, item.runtime_id, title));
                openTerminals();
              },
            };
          }),
        restorableCount: autoRestore.restorableCount,
        restoringWorkspace: autoRestore.restoring,
        onRestoreWorkspace: autoRestore.restoreAll,
      }}
    />
  );

  const notifiedFingerprints = useRef<Set<string>>(new Set());
  const prefsRef = useRef(loadNotificationPrefs());

  useEffect(() => {
    const refreshPrefs = () => {
      prefsRef.current = loadNotificationPrefs();
    };
    window.addEventListener('nexus:notification-prefs', refreshPrefs);
    return () => window.removeEventListener('nexus:notification-prefs', refreshPrefs);
  }, []);

  // Keep agent name stable, append short status suffix, and sync attention markers.
  useEffect(() => {
    const allSurfaces = listSurfaces(workspace.model.root);
    const stacks = listStacks(workspace.model.root);
    const focusedIds = new Set(stacks.map((stack) => stack.activeId));
    const terminalsProductId = projectSurface(project.id, 'terminals').id;
    const activePtyViewId = presentation.state.activePtyViewId;

    data.agents.forEach((agent) => {
      const surfaceId = `agent:${agent.id}:terminal`;
      const runtime = currentRuntimeForAgent(data.runtimes, agent.id);
      const surface = allSurfaces.find((s) => isSurfaceMatch(s, surfaceId));
      if (!surface) return;

      const next = surfaceTitleFromAgent(agent.name, runtime);
      const focused = isPtyAttentionFocused({
        terminalsProductSurfaceId: terminalsProductId,
        agentViewId: surfaceViewId(surface),
        stackActiveIds: focusedIds,
        activePtyViewId,
      });
      const previousFingerprint = surface.data?.attentionFingerprint || '';
      const previousUnread = surface.data?.unreadAttention === 'true';
      let unread = previousUnread;
      if (focused) {
        unread = false;
      } else if (
        shouldMarkUnread({
          previousFingerprint,
          nextFingerprint: next.fingerprint,
          hasAttention: next.hasAttention,
          surfaceFocused: focused,
          attentionKind: next.attentionKind,
        })
      ) {
        unread = true;
      } else if (!next.hasAttention) {
        unread = false;
      }

      const providerLabel = runtime
        ? `${runtime.provider_id || runtime.provider || 'claude'}${
            runtime.profile_id && runtime.profile_id !== 'default' ? `:${runtime.profile_id}` : ''
          }`
        : '';

      const needsUpdate =
        surface.title !== next.title ||
        surface.data?.hasAttention !== (next.hasAttention ? 'true' : 'false') ||
        surface.data?.unreadAttention !== (unread ? 'true' : 'false') ||
        surface.data?.attentionKind !== next.attentionKind ||
        surface.data?.statusSuffix !== next.statusSuffix ||
        surface.data?.dynamicTitle !== next.dynamicTitle ||
        surface.data?.attentionFingerprint !== next.fingerprint ||
        surface.data?.providerLabel !== providerLabel ||
        surface.data?.agentName !== agent.name;

      if (needsUpdate) {
        workspace.updateSurface(surface.id, {
          title: next.title,
          data: {
            ...surface.data,
            agentName: agent.name,
            hasAttention: next.hasAttention ? 'true' : 'false',
            unreadAttention: unread ? 'true' : 'false',
            attentionKind: next.attentionKind,
            statusSuffix: next.statusSuffix,
            dynamicTitle: next.dynamicTitle,
            attentionFingerprint: next.fingerprint,
            providerLabel,
          },
        });
      }
    });

    const providersWithAccount = new Set(
      sessionRole && sessionRole !== 'viewer'
        ? asArray<{ provider: string }>(data.profiles).map((item) => item.provider)
        : [],
    );
    for (const surface of allSurfaces) {
      if (surface.type !== 'project-shell') continue;
      const runtime = data.runtimes.find((item) => item.runtime_id === surface.data?.runtimeId);
      const focused = isPtyAttentionFocused({
        terminalsProductSurfaceId: terminalsProductId,
        agentViewId: surfaceViewId(surface),
        stackActiveIds: focusedIds,
        activePtyViewId,
      });
      const shellData = shellAgentData(surface, runtime, focused, providersWithAccount);
      if (shellData) workspace.updateSurface(surface.id, { data: shellData });
    }

    document.title = buildDocumentTitle(project.name, data.runtimes);
  }, [
    data.runtimes,
    data.agents,
    data.profiles,
    sessionRole,
    project.name,
    project.id,
    workspace.model.root,
    presentation.state.activePtyViewId,
    workspace,
  ]);

  const openAttentionInCurrentProject = useCallback(
    (item: AttentionFocusSelection) => {
      const runtimeId = item.runtimeId;
      const runtime = data.runtimes.find((entry) => entry.runtime_id === runtimeId);
      const projectId =
        'projectId' in item && item.projectId ? item.projectId : runtime?.project_id;
      if (projectId && projectId !== project.id) return;
      const agentId = 'agentId' in item && item.agentId ? item.agentId : runtime?.agent_id;
      const agentName =
        (agentId && knownAgents.find((agent) => agent.id === agentId)?.name) ||
        runtime?.dynamic_title ||
        runtime?.title;

      const actions = planFocusAttention(
        { projectId, agentId, runtimeId },
        { currentProjectId: project.id, runtime, agentName },
      );
      const openActions = actions.filter((action) => action.type !== 'switch-project');
      const targetProjectId = projectId || project.id;
      for (const action of openActions) {
        if (action.type === 'open-agent-terminal') {
          open(
            agentTerminalSurface(
              action.agentId,
              action.title,
              '',
              action.runtimeId || '',
              targetProjectId,
            ),
          );
          open(projectSurface(targetProjectId, 'terminals'));
        } else if (action.type === 'open-project-shell') {
          open(projectShellSurface(action.projectId, action.runtimeId, action.title));
          open(projectSurface(action.projectId, 'terminals'));
        } else if (action.type === 'refresh-agents') {
          void data.refreshAgents(action.projectId).catch(() => undefined);
        }
      }
    },
    [data, knownAgents, open, project.id],
  );
  const handleFocusAttention = useCallback(
    (item: AttentionFocusSelection) => {
      const runtime = data.runtimes.find((entry) => entry.runtime_id === item.runtimeId);
      const projectId =
        ('projectId' in item && item.projectId ? item.projectId : undefined) || runtime?.project_id;
      if (compact) {
        openPhoneTerminal(item.runtimeId, projectId);
        return;
      }
      if (projectId && projectId !== project.id) {
        const next = data.projects.find((entry) => entry.id === projectId);
        if (!next) return;
        setPendingAttentionFocus({ ...item, projectId });
        setProject(next);
        return;
      }
      openAttentionInCurrentProject(item);
    },
    [
      compact,
      openPhoneTerminal,
      data.projects,
      data.runtimes,
      openAttentionInCurrentProject,
      project.id,
      setPendingAttentionFocus,
      setProject,
    ],
  );

  // A session that ended meanwhile leads to the list instead of an empty terminal.
  openRuntimeRef.current = (runtimeId) => {
    const runtime = data.runtimes.find((entry) => entry.runtime_id === runtimeId);
    if (!runtime) openKind('agents');
    else
      handleFocusAttention({
        runtimeId,
        projectId: runtime.project_id,
        agentId: runtime.agent_id,
      });
  };

  useEffect(() => {
    if (!layoutReady || layoutProjectId !== project.id || !pendingAttentionFocus) return;
    const targetProjectId =
      ('projectId' in pendingAttentionFocus && pendingAttentionFocus.projectId) || '';
    if (!targetProjectId || targetProjectId !== project.id) return;
    setPendingAttentionFocus(null);
    openAttentionInCurrentProject(pendingAttentionFocus);
  }, [
    layoutReady,
    layoutProjectId,
    openAttentionInCurrentProject,
    pendingAttentionFocus,
    project.id,
    setPendingAttentionFocus,
  ]);

  // Universal attention delivery across all projects (radar remains global).
  const nexHubStatus = useNexHubStatus();
  useEffect(() => {
    const prefs = prefsRef.current;
    if (!prefs.notificationsEnabled && !prefs.soundEnabled) return;

    const stacks = listStacks(workspace.model.root);
    const focusedIds = new Set(stacks.map((stack) => stack.activeId));
    const allSurfaces = listSurfaces(workspace.model.root);
    const terminalsProductId = projectSurface(project.id, 'terminals').id;
    const activePtyViewId = presentation.state.activePtyViewId;

    for (const runtime of data.runtimes) {
      if (isPlainShell(runtime)) continue;

      const reason = runtime.attention_reason;
      if (
        reason !== 'QUESTION' &&
        reason !== 'APPROVAL' &&
        reason !== 'AUTH' &&
        reason !== 'TASK_COMPLETED' &&
        reason !== 'ERROR'
      ) {
        continue;
      }
      if (reason === 'QUESTION' || reason === 'APPROVAL') {
        if (!isHonestNeedsUser(runtime)) continue;
      }
      const fingerprint = attentionPushKey(runtime);
      if (!fingerprint || notifiedFingerprints.current.has(fingerprint)) continue;

      const isCurrentProject = !runtime.project_id || runtime.project_id === project.id;
      const agentSurface = isCurrentProject
        ? allSurfaces.find(
            (surface) =>
              (surface.type === 'terminal' &&
                surface.data?.agentId &&
                surface.data.agentId === runtime.agent_id) ||
              (surface.type === 'project-shell' && surface.data?.runtimeId === runtime.runtime_id),
          )
        : null;
      const focused = agentSurface
        ? isPtyAttentionFocused({
            terminalsProductSurfaceId: terminalsProductId,
            agentViewId: surfaceViewId(agentSurface),
            stackActiveIds: focusedIds,
            activePtyViewId,
          })
        : false;
      if (focused) {
        notifiedFingerprints.current.add(fingerprint);
        continue;
      }

      notifiedFingerprints.current.add(fingerprint);

      const typed = foregroundAgent(runtime);
      const agentName =
        knownAgents.find((agent) => agent.id === runtime.agent_id)?.name ||
        (typed && agentLabel(typed.provider_id)) ||
        runtime.dynamic_title ||
        runtime.title ||
        undefined;
      const runtimeProject = data.projects.find((p) => p.id === runtime.project_id);
      const projName = runtime.project_name || runtimeProject?.name || project.name;
      const body = formatAttentionPushBody({
        reason,
        context: sanitizeAttentionText(runtime.attention_context || runtime.last_task_summary, ''),
        promptKind: runtime.prompt_kind,
        agentName,
        projectName: projName,
        translate: (key, options) => String(t(key, options)),
        rich: false,
      });
      if (!body) continue;

      if (!nexHubStatus.active) {
        if (prefs.soundEnabled) playAttentionSound();

        if (prefs.notificationsEnabled) {
          pushNotifications.sendPush({
            runtimeId: runtime.runtime_id,
            projectName: projName,
            agentName,
            reason,
            context: attentionPushContext(
              reason,
              sanitizeAttentionText(runtime.attention_context, ''),
              runtime.last_task_summary || '',
              body,
            ),
            dynamicTitle: runtime.dynamic_title,
            fingerprint,
            promptKind: runtime.prompt_kind,
            onClick: () =>
              handleFocusAttention({
                runtimeId: runtime.runtime_id,
                projectId: runtime.project_id,
                agentId: runtime.agent_id,
              }),
          });
        }
      }
    }
  }, [
    data.runtimes,
    knownAgents,
    data.projects,
    project.id,
    project.name,
    workspace.model.root,
    presentation.state.activePtyViewId,
    handleFocusAttention,
    nexHubStatus.active,
    t,
  ]);

  if (popout) return <div className="nx-popout-shell">{renderer}</div>;

  const activeSurface = railSurfaceForRoute(parsedRoute);
  const activeTool = railToolFor(activeSurface);
  const versionUpdateAvailable = Boolean(
    sysInfo?.nexus_update_available || sysInfo?.update_available,
  );
  const rail = (
    <ProjectRail
      projects={data.projects}
      selected={project}
      activeSurface={activeSurface}
      decisions={countOverviewDecisions(
        project,
        data.runtimes,
        data.agents,
        COMPOSER_FLOW_ENABLED ? flowRuns : [],
      )}
      version={sysInfo?.nexus_version}
      updateAvailable={versionUpdateAvailable}
      onOpenVersion={() => openKind('settings-general')}
      open={railOpen}
      onClose={() => setRailOpen(false)}
      onSelect={setProject}
      onCreated={(created) => {
        data.setProjects((current) => withProject(current, created));
        setProject(created);
      }}
      onProjectUpdated={handleProjectUpdated}
      onProjectDeleted={handleProjectDeleted}
      onOpenAgent={(agent) => {
        const target = data.projects.find((entry) => entry.id === agent.project_id);
        if (target && target.id !== project.id) {
          setProject(target);
          window.setTimeout(() => terminal(agent), 0);
          return;
        }
        terminal(agent);
      }}
      onOpenAttention={
        COMPOSER_FLOW_ENABLED
          ? (targetProject, item) =>
              navigate(buildProjectRoute(targetProject.id, 'missions', item.mission_id))
          : undefined
      }
      onOpenGlobal={openKind}
    />
  );

  const handleFocusRuntime = (runtimeId: string) => {
    handleFocusAttention({ runtimeId });
  };

  const showAgentInbox =
    compact && parsedRoute.kind === 'global' && parsedRoute.surface === 'agents';
  // Kept in the history entry, so the Back button closes the review.
  const reviewId = (location.state as { review?: string } | null)?.review;
  const reviewed =
    showAgentInbox && reviewId
      ? agentSections
          .flatMap((section) => section.items)
          .find((item) => item.runtime.runtime_id === reviewId)
      : undefined;
  const reviewedProject = data.projects.find((entry) => entry.id === reviewed?.projectId);
  const openStartedAgent = (agent: Agent, prompt = '') => {
    if (compact) {
      terminal(agent, prompt);
      return;
    }
    open(agentTerminalSurface(agent.id, agent.name, prompt));
    openTerminals();
  };

  const openStartedPhoneAgent = async (agent: Agent, projectId: string, prompt: string) => {
    // The terminal opens by its live runtime: a poll that began before the
    // start does not list it yet.
    for (let attempt = 0; attempt < 3; attempt += 1) {
      const { runtimes } = await data.refreshGlobal();
      if (currentRuntimeForAgent(runtimes, agent.id)) break;
    }
    if (projectId === project.id) await data.refreshAgents(projectId);
    openPhoneAgent(agent.id, projectId, prompt);
  };
  const mobileNav = compact ? (
    <MobileNav
      active={mobileTabForRoute(parsedRoute)}
      needsYou={
        countNeedsYou(agentSections) +
        (COMPOSER_FLOW_ENABLED ? (agentSummary.summary?.missions ?? 0) : 0)
      }
      onAgents={() => navigate('/agents')}
      onChat={() => openKind('chat')}
      onTerminal={openPhoneTerminals}
      onProject={() => openKind('overview')}
      moreItems={mobileMoreItems({
        t,
        optionalFeatures: COMPOSER_FLOW_ENABLED,
        onOpen: openKind,
        onCommands: openPalette,
      })}
    />
  ) : undefined;

  const searchCommands = palette
    ? searchEntries({
        t,
        locale: i18n.language,
        sections: agentSections,
        directory: data.directory,
        projects: data.projects,
        onStopAgent: sessionRole === 'controller' ? setStopping : undefined,
        onAgent: (item) =>
          handleFocusAttention({
            runtimeId: item.runtime.runtime_id,
            projectId: item.projectId,
            agentId: item.runtime.agent_id,
          }),
        onStoppedAgent: openPhoneAgent,
        onConversation: openConversation,
      })
    : [];

  const noticePlacement = !compact
    ? 'below-topbar'
    : phoneTerminal?.kind === 'runtime'
      ? 'below-terminal-header'
      : activeSurface === 'chat'
        ? 'below-chat-bar'
        : 'above-tabs';

  return (
    <>
      <NexusShell
        mobileNav={mobileNav}
        hideChrome={showAgentInbox || phoneTerminal?.kind === 'runtime'}
        project={project}
        agents={data.agents}
        runtimes={namedRuntimes}
        events={data.events}
        rail={rail}
        sysInfo={sysInfo}
        noticePlacement={noticePlacement}
        title={activeTool ? t(activeTool.labelKey) : undefined}
        questionsOnPage={
          activeSurface === 'overview'
            ? 'project'
            : activeSurface === 'agents'
              ? 'agents'
              : undefined
        }
        zenMode={presentation.state.zenMode}
        onToggleZenMode={presentation.toggleZenMode}
        onOpenRail={() => setRailOpen(true)}
        onOpenSurface={openKind}
        discoveryEnabled={COMPOSER_FLOW_ENABLED}
        onCommand={() => openPalette()}
        onOpenWelcome={() => setWelcomeOpen(true)}
        onOpenProjectManager={() => openKind('projects')}
        onSettings={(section) => openKind(section ? `settings-${section}` : 'settings')}
        onVoiceTranscript={handleNexusVoiceTranscript}
        onNewAgent={() => setNewAgentOpen(true)}
        onNewAISession={openNewAISession}
        onProjectShell={() => {
          void shell();
        }}
        onFocusRuntime={handleFocusRuntime}
        onRestoreWorkspace={
          autoRestore.restorableCount > 0 || autoRestore.restoring
            ? autoRestore.restoreAll
            : undefined
        }
        restoringWorkspace={autoRestore.restoring}
        onFocusAttention={handleFocusAttention}
        onOpenMissionAttention={(item: AttentionItem) => {
          open(flowRunSurface(item.mission_id));
        }}
        onFocusAgent={(agentId) => {
          const agent = data.agents.find((a) => a.id === agentId);
          if (agent) terminal(agent);
          else {
            const rt = currentRuntimeForAgent(data.runtimes, agentId);
            if (rt) handleFocusRuntime(rt.runtime_id);
          }
        }}
      >
        {shellError && (
          <div className="nx-workspace-global-error" role="alert">
            <span>{shellError}</span>
            <button
              type="button"
              className="nx-workspace-global-error__close"
              aria-label={t('common.close')}
              onClick={() => setShellError('')}
            >
              <X size={14} aria-hidden="true" />
            </button>
          </div>
        )}
        <div className={shellStyles.workspaceContent} aria-busy={!layoutReady}>
          {showAgentInbox ? (
            <AgentInbox
              projectId={project.id}
              sections={agentSections}
              reading={data.reading}
              onRefresh={() => void data.refreshGlobal()}
              onSearch={openPalette}
              onOpenAccounts={() => openKind('resources')}
              onOpen={(item) =>
                openPhoneTerminal(item.runtime.runtime_id, item.projectId, false, {
                  runtimeId: item.runtime.runtime_id,
                  projectId: item.projectId,
                  projectName: item.projectName,
                  title: item.title,
                  providerId: item.runtime.provider_id || item.runtime.provider || undefined,
                  state: t(`notifications.radarState.${item.kind}`),
                  needsYou: item.kind === 'needs_user',
                })
              }
              onNewAgent={() => setNewAgentOpen(true)}
              onReview={(item) =>
                navigate('/agents', { state: { review: item.runtime.runtime_id } })
              }
              summary={agentSummary.summary}
              summaryStatus={agentSummary.summaryStatus}
              finished={agentSummary.finished}
              onOpenFinished={(item) => {
                const targetProjectID = data.projects.some((entry) => entry.id === item.project_id)
                  ? item.project_id
                  : project.id;
                if (item.runtime_open) {
                  openPhoneTerminal(item.runtime_id, targetProjectID, false, {
                    runtimeId: item.runtime_id,
                    projectId: targetProjectID,
                    projectName: item.project_name,
                    title: item.title,
                    providerId: item.provider_id,
                    state: t(item.failed ? 'mobile.summary.failed' : 'mobile.summary.finished'),
                    needsYou: false,
                  });
                  return;
                }
                agentSummary.markSeen([item]);
                // A finished row can outlive its terminal. Return to that
                // project's agents instead of opening a dead runtime route.
                navigate(buildProjectRoute(targetProjectID, 'agents'));
              }}
              onDismissFinished={(items) => agentSummary.markSeen(items)}
              onOpenMissions={
                COMPOSER_FLOW_ENABLED
                  ? (target) =>
                      navigate(
                        buildProjectRoute(
                          target?.project_id || project.id,
                          'missions',
                          target?.mission_id,
                        ),
                      )
                  : undefined
              }
            />
          ) : phoneTerminal ? (
            <PhoneTerminals
              target={phoneTerminal}
              projectId={project.id}
              sections={agentSections}
              runtimes={data.runtimes}
              initialPrompt={(location.state as { prompt?: string } | null)?.prompt}
              fallbackSession={
                (location.state as { terminalFallback?: PhoneTerminalFallback } | null)
                  ?.terminalFallback
              }
              onInitialPromptStored={() => {
                const terminalFallback = (
                  location.state as { terminalFallback?: PhoneTerminalFallback } | null
                )?.terminalFallback;
                navigate(location, {
                  replace: true,
                  state: terminalFallback ? { terminalFallback } : null,
                });
              }}
              onBack={() => navigate('/agents')}
              onOpen={openPhoneTerminal}
              onOpenAgent={openPhoneAgent}
              onStopped={() => void data.refreshGlobal()}
              agents={knownAgents}
            />
          ) : (
            renderer
          )}
          {!layoutReady && !popout && (
            <div className={shellStyles.projectSwitchStatus} role="status" aria-live="polite">
              <LoaderCircle
                className={shellStyles.projectSwitchIcon}
                size={14}
                aria-hidden="true"
              />
              <span>{t('app.switchingProject', 'Carregando projeto…')}</span>
            </div>
          )}
        </div>
      </NexusShell>

      {palette && (
        <React.Suspense fallback={null}>
          <CommandPalette
            open={palette}
            onClose={closePalette}
            commands={[...searchCommands, ...commands]}
          />
        </React.Suspense>
      )}

      {stopping && (
        <React.Suspense fallback={null}>
          <StopAgentRequest
            key={stopping.runtime.runtime_id}
            item={stopping}
            onStopped={() => void data.refreshGlobal()}
            onClose={() => setStopping((current) => (current === stopping ? null : current))}
          />
        </React.Suspense>
      )}

      {(welcomeOpen || welcomeUsed) && (
        <React.Suspense fallback={null}>
          <WorkspaceWelcome
            open={welcomeOpen}
            onOpenChange={setWelcomeOpen}
            project={project}
            refreshAgents={() => data.refreshAgents(project.id)}
            onStartTour={() => setTour(true)}
            onOpenAccounts={() => openKind('resources')}
            onTerminal={(runtimeId, title) =>
              open(projectShellSurface(project.id, runtimeId, title))
            }
            onAgent={openStartedAgent}
          />
        </React.Suspense>
      )}

      {newAgentOpen && compact && !completeAgentForm && (
        <React.Suspense fallback={null}>
          <PhoneSessionLauncher
            project={project}
            projects={data.projects}
            onClose={() => setNewAgentOpen(false)}
            onMoreOptions={() => setCompleteAgentForm(true)}
            onChat={(projectId, text) => {
              setNewAgentOpen(false);
              openConversation(projectId, NEW_CONVERSATION, text);
            }}
            onStarted={openStartedPhoneAgent}
          />
        </React.Suspense>
      )}

      {reviewed && reviewedProject && (
        <React.Suspense fallback={null}>
          <PhoneDiffReview
            key={reviewed.runtime.runtime_id}
            project={reviewedProject}
            agentId={reviewed.runtime.agent_id}
            workspace={reviewed.runtime.workspace}
            onClose={() => navigate(-1)}
            onSentToAgent={(agent) => openPhoneAgent(agent.id, reviewedProject.id)}
            onTerminal={() => openPhoneTerminal(reviewed.runtime.runtime_id, reviewedProject.id)}
          />
        </React.Suspense>
      )}

      {newAgentOpen && (!compact || completeAgentForm) && (
        <React.Suspense fallback={null}>
          <NewAgentModal
            open={newAgentOpen}
            onClose={() => {
              setNewAgentOpen(false);
              setCompleteAgentForm(false);
            }}
            project={project}
            onCreated={(created) => {
              data.setAgents((cur) => [created, ...cur]);
              terminal(created);
            }}
          />
        </React.Suspense>
      )}

      <React.Suspense fallback={null}>
        <TypedAgentAccountHost onDone={async () => void (await data.refreshGlobal())} />
      </React.Suspense>

      {directSession && (
        <React.Suspense fallback={null}>
          <DirectSessionLauncher
            open={!!directSession}
            project={project}
            request={directSession}
            onClose={() => setDirectSession(null)}
            refreshAgents={() => data.refreshAgents(project.id)}
            onStarted={openStartedAgent}
          />
        </React.Suspense>
      )}

      {tour && (
        <React.Suspense fallback={null}>
          <ProductTour
            open={tour}
            onClose={() => {
              setTour(false);
              window.localStorage.setItem(tourKey, 'true');
            }}
          />
        </React.Suspense>
      )}

      {closeTarget && (
        <React.Suspense fallback={null}>
          <TerminalActionDialog
            close
            shell={closeTarget.type === 'project-shell'}
            onCancel={() => setCloseTarget(null)}
            onCloseTab={() => void closeConfirmed(false)}
            onStopRuntime={() => void closeConfirmed(true)}
          />
        </React.Suspense>
      )}
    </>
  );
};
