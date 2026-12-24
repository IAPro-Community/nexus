import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
import {
  api,
  request,
  initSession,
  rotateSession,
  tryLoopbackReauth,
  type BrowserSession,
} from '../api';
import { setNexusCSRF, nexus } from '../nexus/api';
import { ThemeProvider } from '../design-system';
import { NexusSplashScreen } from './NexusSplashScreen';
import { AccessCodeGate } from './AccessCodeGate';
import unauthorizedStyles from './NexusUnauthorized.module.scss';
import { WorkspaceProvider, useWorkspace } from '../workspace/WorkspaceProvider';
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
import { ProjectRail } from '../features/projects/ProjectRail';
import { ProjectHub } from '../features/projects/ProjectHub';
import { subscribeDesktopCommand } from '../platform/desktopEvents';
import type { NexusCommand } from './commands/registry';
import type { DirectSessionRequest } from '../features/work/DirectSessionLauncher';
import { NexusShell } from './NexusShell';
import shellStyles from './NexusShell.module.scss';
import { WorkspaceSurfaceHost } from './WorkspaceSurfaceHost';
import { useCompactViewport } from '../shared/useCompactViewport';
import { AgentInbox } from '../features/mobile/AgentInbox';
import { buildAgentInbox, countNeedsYou } from '../features/mobile/agentInboxModel';
import { MobileNav } from '../features/mobile/MobileNav';
import { mobileMoreItems } from '../features/mobile/mobileMoreItems';
import { PhoneTerminals } from '../features/mobile/PhoneTerminals';
import { lastPhoneTerminal, phoneTerminalTarget } from '../features/mobile/phoneTerminalRoute';
import { mobileTabForRoute } from '../features/mobile/mobileNavModel';

const CommandPalette = React.lazy(() =>
  import('./commands/CommandPalette').then((m) => ({ default: m.CommandPalette })),
);
const ProductTour = React.lazy(() =>
  import('./tour/ProductTour').then((m) => ({ default: m.ProductTour })),
);
const WelcomeModal = React.lazy(() =>
  import('./modals/WelcomeModal').then((m) => ({ default: m.WelcomeModal })),
);
const MaestroControlModal = React.lazy(() =>
  import('./modals/MaestroControlModal').then((m) => ({ default: m.MaestroControlModal })),
);
const NewAgentModal = React.lazy(() =>
  import('../features/agents/NewAgentModal').then((m) => ({ default: m.NewAgentModal })),
);
// The floating HUD lives in its own lazy chunk: it mounts after the workspace
// paints and never blocks the first render of the project shell.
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
const NexusHud = React.lazy(() =>
  import('../features/hud/NexusHud').then((m) => ({ default: m.NexusHud })),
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
  flowRunSurface,
  isPtySurface,
  projectShellSurface,
  projectSurface,
} from './surfaces';
import {
  buildProjectRoute,
  parseRouteLocation,
  routeToWorkspaceSurface,
  globalSurfaceToProjectSurface,
  validProjectSurfaces,
  type GlobalSurfaceKind,
  type ParsedRoute,
} from './routes';
import { buildDocumentTitle, isHonestNeedsUser } from './documentTitle';
import { planFocusAttention, type RadarRuntimeItem } from './attentionRadarModel';
import { resolveProjectSelection, resolveStaleProjectRoute } from './projectSelection';
import { useNexusData } from './useNexusData';
import type { Agent, AttentionItem, ExecutionRole, MissionRun, Project } from '../types';
import { currentRuntimeForAgent } from './runtimeAgentMapping';
import { useTranslation } from 'react-i18next';
import { shouldMarkUnread, surfaceTitleFromAgent } from '../workspace/surfaceAttention';
import { KeyboardShortcutRegistry } from '../keyboard/KeyboardShortcutRegistry';
import { pushNotifications } from '../notifications/PushNotificationManager';
import {
  cacheCapacityNotificationCategories,
  loadNotificationPrefs,
  playAttentionSound,
} from '../notifications/notificationPrefs';
import { formatAttentionPushBody } from '../notifications/attentionPushCopy';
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

  useEffect(() => {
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
        setAuthenticated(session.authenticated);
        if (session.authenticated) scheduleRotation(session);
      })
      .finally(() => setSessionReady(true));
    return () => {
      mounted = false;
      window.removeEventListener('nexus:session-expired', onExpired);
      if (rotationTimer !== undefined) window.clearTimeout(rotationTimer);
    };
  }, []);

  if (!sessionReady) {
    return <NexusSplashScreen stage="starting" />;
  }

  if (!authenticated) {
    const hostname = window.location.hostname.toLowerCase();
    const loopbackHost = [
      'localhost',
      '127.0.0.1',
      '[::1]',
      'nexus.localhost',
      'nexus.dev',
      'wails.localhost',
    ].includes(hostname);
    return (
      <ThemeProvider>
        <div className={`nx-app-unauthorized ${unauthorizedStyles.container}`}>
          <div className={unauthorizedStyles.card}>
            <span className="nx-brand-mark nx-brand-mark--hero">
              <img src="./nexus-icon.png" alt="Nexus" className="nx-brand-mark__img" />
            </span>
            <h2 className={unauthorizedStyles.title}>{t('auth.sessionExpired')}</h2>
            <p className={unauthorizedStyles.hint}>
              {window.location.protocol === 'http:' && !loopbackHost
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
              <AccessCodeGate
                onPaired={(csrfToken) => {
                  if (csrfToken) setNexusCSRF(csrfToken);
                  void loadOptionalFeatures().then(() => setAuthenticated(true));
                }}
              />
            )}
            <button
              type="button"
              className="nx-button"
              data-tone="brand"
              onClick={() => {
                void (async () => {
                  const reauth = await tryLoopbackReauth();
                  if (reauth?.authenticated) {
                    if (reauth.csrf_token) setNexusCSRF(reauth.csrf_token);
                    await loadOptionalFeatures();
                    setAuthenticated(true);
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
    <ThemeProvider>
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
const HubWelcomeMount: React.FC<{ onOpenAccounts: () => void }> = ({ onOpenAccounts }) => {
  const [open, setOpen] = useState(() => {
    try {
      return window.localStorage?.getItem('iapro:welcome:v1:seen') !== '1';
    } catch {
      return false;
    }
  });
  useEffect(() => {
    const openGuide = () => setOpen(true);
    window.addEventListener('nexus:open-welcome', openGuide);
    return () => window.removeEventListener('nexus:open-welcome', openGuide);
  }, []);
  useEffect(() => {
    if (!open) return;
    try {
      window.localStorage?.setItem('iapro:welcome:v1:seen', '1');
    } catch {
      // storage unavailable: opens again next session (same as the workspace)
    }
  }, [open]);
  if (!open) return null;
  return (
    <React.Suspense fallback={null}>
      <WelcomeModal
        open={open}
        onClose={() => setOpen(false)}
        onStartTour={() => setOpen(false)}
        onOpenAccounts={() => {
          setOpen(false);
          onOpenAccounts();
        }}
      />
    </React.Suspense>
  );
};

const NexusWorkspaceSessionBody: React.FC<{
  popoutSurface?: WorkspaceSurface;
  initialGlobalSurface?: GlobalSurfaceKind;
}> = ({ popoutSurface: explicitPopout, initialGlobalSurface }) => {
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

  // The first-run guide must be reachable before any project exists: the hub
  // returns early, and the workspace shell that used to mount WelcomeModal was
  // never reached, so a brand new installation never saw it. The modal is
  // mounted by this wrapper (which owns the global window event) for the hub
  // path too.
  if (initialGlobalSurface === 'projects' || (!selected && data.projects.length === 0)) {
    return (
      <>
        <ProjectHub
          onCreated={(project) => {
            data.setProjects((current) => [project, ...current]);
            setSelectedId(project.id);
            navigate(buildProjectRoute(project.id, 'overview'));
          }}
        />
        <HubWelcomeMount onOpenAccounts={() => navigate('/settings')} />
      </>
    );
  }

  if (!selected) {
    return (
      <>
        <ProjectHub
          onCreated={(project) => {
            data.setProjects((current) => [project, ...current]);
            setSelectedId(project.id);
            navigate(buildProjectRoute(project.id, 'overview'));
          }}
        />
        <HubWelcomeMount onOpenAccounts={() => navigate('/settings')} />
      </>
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
  const { COMPOSER_FLOW_ENABLED, SMART_LAYOUTS_ENABLED } = useOptionalFeatures();
  const compact = useCompactViewport();
  const { t } = useTranslation();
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
  const [settingsInitialTab, setSettingsInitialTab] = useState<
    'appearance' | 'accessibility' | 'updates' | 'remote' | 'hud' | 'notifications'
  >('appearance');
  const [welcomeOpen, setWelcomeOpen] = useState(() => {
    // First-run discovery: the welcome guide used to require finding a rail
    // entry or a route, so brand-new users never saw it. Auto-open once per
    // installation; dismissal is remembered and every entry point still
    // opens it on demand.
    try {
      return window.localStorage?.getItem('iapro:welcome:v1:seen') !== '1';
    } catch {
      return false;
    }
  });

  // Surfaces deep in the tree (readiness banner) ask for the first-steps guide
  // with a window event instead of threading a callback through every layer.
  useEffect(() => {
    const open = () => setWelcomeOpen(true);
    window.addEventListener('nexus:open-welcome', open);
    return () => window.removeEventListener('nexus:open-welcome', open);
  }, []);

  useEffect(() => {
    if (!welcomeOpen) return;
    try {
      window.localStorage?.setItem('iapro:welcome:v1:seen', '1');
    } catch {
      // Storage unavailable (private mode): the guide simply opens every
      // session until it can persist; not worth blocking on.
    }
  }, [welcomeOpen]);
  const [maestroControlOpen, setMaestroControlOpen] = useState(false);
  const [newAgentOpen, setNewAgentOpen] = useState(false);
  // The phone starts with a short form; this opens the complete one from it.
  const [completeAgentForm, setCompleteAgentForm] = useState(false);

  // The HUD (another window, possibly another process) asks the Core to open
  // the new agent flow or the persisted chat; the native shell relays it here
  // as a desktop command. openKind is declared later in the component, so the
  // subscription reads it through a ref (no re-subscribe on every render).
  const openPhoneTerminal = useCallback(
    (runtimeId: string, projectId = '', replace = false) => {
      const known = data.projects.some((entry) => entry.id === projectId);
      navigate(buildProjectRoute(known ? projectId : project.id, 'terminals', runtimeId), {
        replace,
      });
    },
    [data.projects, navigate, project.id],
  );
  const openPhoneAgent = useCallback(
    (agentId: string, projectId: string, prompt = '') =>
      navigate(buildProjectRoute(projectId, 'agents', agentId), { state: { prompt } }),
    [navigate],
  );
  const openKindRef = useRef<((kind: string) => void) | null>(null);
  useEffect(
    () =>
      subscribeDesktopCommand((action) => {
        if (action === 'new-agent') setNewAgentOpen(true);
        else if (action === 'open-chat') openKindRef.current?.('chat');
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

  const requestCloseSurface = (surface: WorkspaceSurface) => setCloseTarget(surface);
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
    (kind: string) => {
      if (!COMPOSER_FLOW_ENABLED && isExperimentalComposerFlowSurface(kind)) return;
      if (kind === 'mobile-agents') {
        navigate('/agents');
        return;
      }
      if (kind === 'settings-notifications') {
        open({
          ...projectSurface(project.id, 'settings'),
          data: { settingsTab: 'notifications' },
        });
        return;
      }
      open(projectSurface(project.id, kind as any));
    },
    [open, navigate, project.id, COMPOSER_FLOW_ENABLED],
  );
  // Late binding for the desktop-command subscription created earlier.
  openKindRef.current = openKind;
  const openTerminals = useCallback(
    () => open(projectSurface(project.id, 'terminals')),
    [open, project.id],
  );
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
      if (live || initialPrompt) {
        const existing = listSurfaces(workspace.model.root).find((entry) =>
          isSurfaceMatch(entry, surface.id),
        );
        workspace.updateSurface(surface.id, {
          data: {
            ...(existing?.data || {}),
            agentId: agent.id,
            ...(live ? { runtimeId: live } : {}),
            ...(initialPrompt ? { initialPrompt } : {}),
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

  const phoneTerminal = compact
    ? phoneTerminalTarget(parsedRoute, data.runtimes, [lastPhoneTerminal()])
    : null;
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
      const result = await nexus.startProjectShell(project.id);
      if (compact) {
        openPhoneTerminal(result.runtime.runtime_id, project.id);
        await data.refreshGlobal().catch(() => undefined);
        return;
      }
      workspace.open(
        projectShellSurface(
          project.id,
          result.runtime.runtime_id,
          result.runtime.title || 'Terminal',
        ),
      );
      workspace.open(projectSurface(project.id, 'terminals'));
      await data.refreshGlobal().catch(() => undefined);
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

  // Ensure pinned product tabs exist without stealing Overview focus.
  useEffect(() => {
    workspace.ensure(projectSurface(project.id, 'terminals'));
    if (COMPOSER_FLOW_ENABLED) workspace.ensure(projectSurface(project.id, 'work'));
  }, [project.id, workspace, COMPOSER_FLOW_ENABLED]);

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

  const commands = useMemo<NexusCommand[]>(
    () => [
      {
        id: 'projects',
        label: t('commands.open', { name: t('projectManager.desktopsTitle') }),
        group: t('commands.project'),
        keywords: ['workspace', 'desktops', 'hub'],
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
        description: entry.canonical_path,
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
      ...data.agents.flatMap((agent) => [
        {
          id: `terminal-${agent.id}`,
          kind: 'agent' as const,
          label: t('commands.open', { name: `${agent.name} terminal` }),
          group: t('nav.agents'),
          keywords: ['terminal', agent.role],
          run: () => terminal(agent),
        },
        {
          id: `config-${agent.id}`,
          kind: 'agent' as const,
          label: t('commands.configure', { name: agent.name }),
          group: t('nav.agents'),
          keywords: ['settings', agent.role],
          run: () => config(agent),
        },
      ]),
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
      {
        id: 'maestro-control',
        label: t('maestroControl.title'),
        group: 'Nexus',
        keywords: ['skills', 'gates', 'update', 'library'],
        run: () => setMaestroControlOpen(true),
      },
      {
        id: 'project-manager',
        label: t('projectManager.title'),
        group: t('commands.project'),
        keywords: ['switch', 'create', 'workspace'],
        run: () => openKind('projects'),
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
      {
        id: 'runtime',
        label: t('commands.open', { name: t('nav.runtimes') }),
        group: t('commands.advanced'),
        keywords: ['runtime', 'legacy'],
        run: () => openKind('legacy-runtimes'),
      },
      {
        id: 'providers',
        label: t('commands.open', { name: t('nav.providers') }),
        group: t('commands.advanced'),
        keywords: ['provider'],
        run: () => openKind('legacy-providers'),
      },
      ...(COMPOSER_FLOW_ENABLED ? flowRuns : []).map((run) => ({
        id: `flow-run-${run.id}`,
        label: `Flow Run · ${run.id.slice(-6)}`,
        group: t('commands.project'),
        keywords: ['flow', 'run', 'mission', run.state],
        run: () => open(flowRunSurface(run.id, `Flow Run · ${run.id.slice(-6)}`)),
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
      flowRuns,
      COMPOSER_FLOW_ENABLED,
      SMART_LAYOUTS_ENABLED,
      t,
      presentation,
      open,
      openKind,
      openNewAISession,
      terminal,
      config,
      shell,
    ],
  );

  const handleNexusVoiceTranscript = useCallback(
    async (transcript: string) => {
      const intent = interpretNexusVoiceCommand(transcript);
      if (intent.kind === 'voice-settings') {
        setSettingsInitialTab('accessibility');
        openKind('settings');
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
  // z-index changes.
  const renderSurface = useCallback(
    (surface: WorkspaceSurface) => (
      <WorkspaceSurfaceHost
        surface={surface}
        project={project}
        projects={data.projects}
        agents={data.agents}
        workspaces={data.workspaces}
        runtimes={data.runtimes}
        flowRuns={allFlowRuns.filter((run) => !run.project_id || run.project_id === project.id)}
        providers={data.providers}
        profiles={data.profiles}
        events={data.events}
        refreshAgents={() => data.refreshAgents(project.id)}
        refreshGlobal={data.refreshGlobal}
        onSelectProject={setProject}
        onProjectCreated={(created) => {
          data.setProjects((current) => [created, ...current]);
          setProject(created);
        }}
        onProjectUpdated={handleProjectUpdated}
        openSurface={open}
        updateSurface={workspace.updateSurface}
        closeSurface={workspace.close}
        onTour={() => setWelcomeOpen(true)}
        settingsInitialTab={settingsInitialTab}
      />
    ),
    // ``data`` is a fresh hook result object every render, but every field it
    // exposes here is listed individually; setProject is the state setter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [
      project,
      data.projects,
      data.agents,
      data.workspaces,
      data.runtimes,
      data.providers,
      data.profiles,
      data.events,
      data.refreshAgents,
      data.refreshGlobal,
      allFlowRuns,
      handleProjectUpdated,
      open,
      workspace.updateSurface,
      workspace.close,
      settingsInitialTab,
    ],
  );

  const renderer = (
    <WorkspaceRenderer
      renderSurface={renderSurface}
      onRequestClose={requestCloseSurface}
      onActivateSurface={open}
      createActions={{
        onNewAgent: () => setNewAgentOpen(true),
        onNewAISession: openNewAISession,
        onNewBrowser: () => {
          open(browserSurface(project.id), false);
          openTerminals();
        },
        onProjectShell: () => {
          void shell();
        },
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

    document.title = buildDocumentTitle(project.name, data.runtimes);
  }, [
    data.runtimes,
    data.agents,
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
        (agentId && data.agents.find((agent) => agent.id === agentId)?.name) ||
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
    [data, open, project.id],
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
      const provider = (runtime.provider_id || runtime.provider || '').toLowerCase();
      if (provider === 'shell') continue;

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
              surface.type === 'terminal' &&
              surface.data?.agentId &&
              surface.data.agentId === runtime.agent_id,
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

      const agentName =
        data.agents.find((agent) => agent.id === runtime.agent_id)?.name ||
        runtime.dynamic_title ||
        runtime.title ||
        undefined;
      const runtimeProject = data.projects.find((p) => p.id === runtime.project_id);
      const projName = runtime.project_name || runtimeProject?.name || project.name;
      const body = formatAttentionPushBody({
        reason,
        context: runtime.attention_context || runtime.last_task_summary || '',
        promptKind: runtime.prompt_kind,
        agentName,
        projectName: projName,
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
            context: runtime.attention_context || runtime.last_task_summary || body,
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
    data.agents,
    data.projects,
    project.id,
    project.name,
    workspace.model.root,
    presentation.state.activePtyViewId,
    handleFocusAttention,
    nexHubStatus.active,
  ]);

  if (popout) return <div className="nx-popout-shell">{renderer}</div>;

  const rail = (
    <ProjectRail
      projects={data.projects}
      selected={project}
      open={railOpen}
      onClose={() => setRailOpen(false)}
      onSelect={setProject}
      onCreated={(created) => {
        data.setProjects((current) => [created, ...current]);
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
      onNewAgent={() => setNewAgentOpen(true)}
      onNewAISession={openNewAISession}
      onProjectShell={() => {
        void shell();
      }}
      onOpenGlobal={(kind) => {
        if (kind === 'overview') openKind('overview');
        else openKind(kind);
      }}
    />
  );

  const handleFocusRuntime = (runtimeId: string) => {
    handleFocusAttention({ runtimeId });
  };

  const agentSections = compact ? buildAgentInbox(data.runtimes, data.agents) : [];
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
      needsYou={countNeedsYou(agentSections)}
      onAgents={() => navigate('/agents')}
      onTerminal={openTerminals}
      onProject={() => openKind('overview')}
      moreItems={mobileMoreItems({
        t,
        optionalFeatures: COMPOSER_FLOW_ENABLED,
        onOpen: openKind,
        onCommands: openPalette,
      })}
    />
  ) : undefined;

  return (
    <>
      <NexusShell
        mobileNav={mobileNav}
        hideChrome={showAgentInbox || phoneTerminal?.kind === 'runtime'}
        project={project}
        agents={data.agents}
        runtimes={data.runtimes}
        events={data.events}
        rail={rail}
        zenMode={presentation.state.zenMode}
        onToggleZenMode={presentation.toggleZenMode}
        onOpenRail={() => setRailOpen(true)}
        onOpenSurface={openKind}
        discoveryEnabled={COMPOSER_FLOW_ENABLED}
        onCommand={() => openPalette()}
        onOpenWelcome={() => setWelcomeOpen(true)}
        onOpenProjectManager={() => openKind('projects')}
        onSettings={(tab) => {
          setSettingsInitialTab(tab || 'appearance');
          openKind('settings');
        }}
        onVoiceTranscript={handleNexusVoiceTranscript}
        onNewAgent={() => setNewAgentOpen(true)}
        onNewAISession={openNewAISession}
        onProjectShell={() => {
          void shell();
        }}
        onFocusRuntime={handleFocusRuntime}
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
            {shellError}
          </div>
        )}
        <div className={shellStyles.workspaceContent} aria-busy={!layoutReady}>
          {showAgentInbox ? (
            <AgentInbox
              projectId={project.id}
              sections={agentSections}
              onOpen={(item) => openPhoneTerminal(item.runtime.runtime_id, item.projectId)}
              onNewAgent={() => setNewAgentOpen(true)}
              onReview={(item) =>
                navigate('/agents', { state: { review: item.runtime.runtime_id } })
              }
            />
          ) : phoneTerminal ? (
            <PhoneTerminals
              target={phoneTerminal}
              projectId={project.id}
              sections={agentSections}
              runtimes={data.runtimes}
              initialPrompt={(location.state as { prompt?: string } | null)?.prompt}
              onBack={() => navigate('/agents')}
              onOpen={openPhoneTerminal}
              onOpenAgent={openPhoneAgent}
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

      <React.Suspense fallback={null}>
        <NexusHud
          projectId={project.id}
          onOpenRuntime={(attention) => {
            // HUD actionability (review item 7): a pending terminal wait
            // opens the exact runtime terminal in one click instead of just
            // focusing the app — the same routing the attention radar uses.
            handleFocusAttention({
              runtimeId: attention.runtime_id,
              projectId: attention.project_id,
              agentId: attention.agent_id,
            });
          }}
          onOpenUsage={() => openKind('resources')}
          onOpenAgents={() => openKind('agents')}
          onOpenNewAgent={() => setNewAgentOpen(true)}
          onOpenMissions={COMPOSER_FLOW_ENABLED ? () => openKind('missions') : undefined}
          onOpenSettings={() => {
            setSettingsInitialTab('hud');
            openKind('settings');
          }}
        />
      </React.Suspense>

      {palette && (
        <React.Suspense fallback={null}>
          <CommandPalette open={palette} onClose={closePalette} commands={commands} />
        </React.Suspense>
      )}

      {welcomeOpen && (
        <React.Suspense fallback={null}>
          <WelcomeModal
            open={welcomeOpen}
            onClose={() => setWelcomeOpen(false)}
            onStartTour={() => {
              setWelcomeOpen(false);
              setTour(true);
            }}
            onOpenAccounts={() => openKind('resources')}
          />
        </React.Suspense>
      )}

      {maestroControlOpen && (
        <React.Suspense fallback={null}>
          <MaestroControlModal
            open={maestroControlOpen}
            onClose={() => setMaestroControlOpen(false)}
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
            onStarted={openStartedPhoneAgent}
          />
        </React.Suspense>
      )}

      {reviewed && reviewedProject && (
        <React.Suspense fallback={null}>
          <PhoneDiffReview
            project={reviewedProject}
            agentId={reviewed.runtime.agent_id}
            workspace={reviewed.runtime.workspace}
            onClose={() => navigate(-1)}
            onSentToAgent={(agent) => openPhoneAgent(agent.id, reviewedProject.id)}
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

      {directSession && (
        <React.Suspense fallback={null}>
          <DirectSessionLauncher
            open={!!directSession}
            project={project}
            request={directSession}
            onClose={() => setDirectSession(null)}
            refreshAgents={() => data.refreshAgents(project.id)}
            onStarted={(created, prompt) => {
              if (compact) {
                terminal(created, prompt);
                return;
              }
              open(agentTerminalSurface(created.id, created.name, prompt));
              openTerminals();
            }}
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
