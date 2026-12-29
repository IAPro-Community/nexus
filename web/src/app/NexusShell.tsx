import React, { useEffect, useState } from 'react';
import { ArrowUpCircle, Bell, BellRing, ChevronDown, Command, Menu, Minimize2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { IconButton } from '../design-system';
import { ChromeOverflowMenu } from './components/ChromeOverflowMenu';
import { WorkspaceTaskbar } from '../workspace/WorkspaceTaskbar';
import { nexus } from '../nexus/api';
import { ProjectHeadContext, useProjectHead } from '../nexus/useProjectHead';
import { Toaster } from 'sonner';
import { AttentionIntermediationBanner } from '../components/AttentionIntermediationBanner';
import { pushNotifications } from '../notifications/PushNotificationManager';
import { InAppNotificationCenter } from '../notifications/InAppNotificationCenter';
import { ProjectCreateMenu } from '../features/projects/ProjectCreateMenu';
import type { Agent, AttentionItem, EventRecord, Project, RuntimeSession } from '../types';
import type { RadarRuntimeItem } from './attentionRadarModel';
import { VoiceCaptureButton } from '../features/voice/VoiceCaptureButton';
import { useOptionalFeatures } from './composerFlowFlag';
import {
  ProductUpdatesCenter,
  ProductUpdatesDialog,
  useProductAnnouncements,
} from './components/ProductUpdatesCenter';
import { useVisibleViewport } from '../shared/useVisibleViewport';
import type { SystemUpdateInfo } from './useSystemInfo';
import styles from './NexusShell.module.scss';
import type { SettingsSection } from '../features/settings/settingsSections';
import type { NoticePlacement } from '../notifications/InAppNotificationCenter';

export const NexusShell: React.FC<{
  project: Project;
  agents: Agent[];
  runtimes?: RuntimeSession[];
  events?: EventRecord[];
  rail: React.ReactNode;
  /** Name of the surface on screen, shown where the side menu has the project. */
  title?: string;
  /** Shared system info fetched once by the workspace coordinator. */
  sysInfo?: SystemUpdateInfo | null;
  /** Explicit placement for transient notices so headers, Send and tabs stay clear. */
  noticePlacement?: NoticePlacement;
  /**
   * Questions the page already lists, so no card floats over them: every one of
   * this project, or only those asked by its agents.
   */
  questionsOnPage?: 'project' | 'agents';
  children: React.ReactNode;
  zenMode?: boolean;
  onToggleZenMode?: () => void;
  onOpenRail: () => void;
  onOpenSurface?: (kind: string) => void;
  discoveryEnabled?: boolean;
  onCommand: () => void;
  onOpenWelcome: () => void;
  onOpenProjectManager: () => void;
  onSettings: (section?: SettingsSection) => void;
  onVoiceTranscript?: (text: string) => void | Promise<void>;
  onNewAgent?: () => void;
  onNewAISession?: () => void;
  onProjectShell?: () => void;
  onFocusRuntime?: (runtimeId: string) => void;
  onFocusAttention?: (item: RadarRuntimeItem) => void;
  onOpenMissionAttention?: (item: AttentionItem) => void;
  onFocusAgent?: (agentId: string) => void;
  onRestoreWorkspace?: () => void;
  restoringWorkspace?: boolean;
  /** Phone layout: this bar replaces the status bar and the floating cards. */
  mobileNav?: React.ReactNode;
  /** Phone screens with their own header, such as the terminal. */
  hideChrome?: boolean;
}> = ({
  project,
  agents,
  runtimes = [],
  events,
  rail,
  title,
  sysInfo: externalSysInfo,
  noticePlacement,
  questionsOnPage,
  children,
  zenMode = false,
  onToggleZenMode,
  onOpenRail,
  onOpenSurface,
  discoveryEnabled = true,
  onCommand,
  onOpenWelcome,
  onOpenProjectManager,
  onSettings,
  onVoiceTranscript,
  onNewAgent,
  onNewAISession,
  onProjectShell,
  onFocusRuntime,
  onFocusAttention,
  onOpenMissionAttention,
  onFocusAgent,
  onRestoreWorkspace,
  restoringWorkspace,
  mobileNav,
  hideChrome = false,
}) => {
  const { COMPOSER_FLOW_ENABLED, VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  const { t } = useTranslation();
  const head = useProjectHead(project.id);
  const phone = Boolean(mobileNav);
  const visible = useVisibleViewport(phone);
  const keyboardOpen = Boolean(visible?.keyboardOpen);
  const [notificationDrawerOpen, setNotificationDrawerOpen] = useState(false);
  const [updatesDialogOpen, setUpdatesDialogOpen] = useState(false);
  const [missionNeedsCount, setMissionNeedsCount] = useState(0);
  const [localSysInfo, setLocalSysInfo] = useState<SystemUpdateInfo | null>(null);
  const sysInfo = externalSysInfo !== undefined ? externalSysInfo : localSysInfo;
  const { unread: unreadAnnouncements } = useProductAnnouncements(phone && discoveryEnabled);

  useEffect(() => {
    if (externalSysInfo !== undefined) return;
    const load = () => {
      nexus
        .getSystemUpdates()
        .then(setLocalSysInfo)
        .catch(() => undefined);
    };
    load();
    // Check on startup, when the user returns, and hourly while the app stays open.
    // Detection only: installing an update remains an explicit, signed action.
    window.addEventListener('nexus:system-updates', load);
    window.addEventListener('focus', load);
    const refreshInterval = window.setInterval(load, 60 * 60 * 1000);
    return () => {
      window.removeEventListener('nexus:system-updates', load);
      window.removeEventListener('focus', load);
      window.clearInterval(refreshInterval);
    };
  }, [externalSysInfo]);

  const hasAvailableUpdates = Boolean(sysInfo?.nexus_update_available || sysInfo?.update_available);

  const hasAttentionAlerts =
    (COMPOSER_FLOW_ENABLED && missionNeedsCount > 0) ||
    runtimes.some(
      (rt) =>
        rt.attention_kind === 'needs_user' ||
        rt.attention_reason === 'QUESTION' ||
        rt.attention_reason === 'APPROVAL' ||
        rt.attention_reason === 'ERROR' ||
        rt.state === 'FAILED',
    );

  const isOnPage = (runtime: RuntimeSession) =>
    Boolean(questionsOnPage) &&
    runtime.project_id === project.id &&
    (questionsOnPage === 'project' || Boolean(runtime.agent_id));

  return (
    <div
      className={[
        'nx-os-shell',
        zenMode && !phone ? 'nx-os-shell--zen' : '',
        styles.shell,
        keyboardOpen ? styles.aboveKeyboard : '',
      ]
        .filter(Boolean)
        .join(' ')}
      data-zen={zenMode && !phone ? 'true' : undefined}
      style={
        keyboardOpen && visible
          ? ({
              '--nx-visible-top': `${visible.top}px`,
              '--nx-visible-height': `${visible.height}px`,
            } as React.CSSProperties)
          : undefined
      }
    >
      <a href="#nexus-workspace" className="nx-skip-link">
        {t('shell.skip')}
      </a>
      <ProjectHeadContext.Provider value={head}>{rail}</ProjectHeadContext.Provider>

      <div className={`nx-os-main ${styles.main} ${phone ? styles.phoneMain : ''}`.trim()}>
        {hideChrome ? null : (
          <div className="nx-shell-chrome">
            {/* Top OS Header */}
            <header className={`nx-topbar ${styles.topbar}`}>
              <div className={`nx-topbar__context ${styles.context}`}>
                <IconButton
                  className="nx-mobile-menu"
                  label={t('shell.openProjects')}
                  onClick={onOpenRail}
                >
                  <Menu size={16} />
                </IconButton>

                {title ? <p className={styles.title}>{title}</p> : null}

                {/* The side menu shows the project; this is for when it is a drawer. */}
                <button
                  type="button"
                  className={`nx-topbar__project-btn ${styles.projectButton}`}
                  data-with-title={title ? 'true' : undefined}
                  onClick={onOpenProjectManager}
                  title={t('shell.projectManagerShortcut', 'Open Project Manager (Ctrl+P)')}
                >
                  <span className="nx-project-avatar nx-project-avatar--top">
                    {(project.name || 'PR').slice(0, 2).toUpperCase()}
                  </span>
                  <span className="nx-project-info">
                    <strong>{project.name}</strong>
                    <small>{head.label}</small>
                  </span>
                  <ChevronDown size={12} className="nx-project-chevron" />
                </button>

                <ProjectCreateMenu
                  onNewAgent={onNewAgent}
                  onNewAISession={onNewAISession}
                  onProjectShell={onProjectShell}
                  size="sm"
                  variant="topbar"
                />
              </div>

              {/* Right Status Controls */}
              <div className={`nx-topbar__status ${styles.status}`} data-tour="status">
                <div className="nx-chrome-wide">
                  {hasAvailableUpdates && (
                    <button
                      type="button"
                      onClick={() => onSettings('general')}
                      className="nx-update-indicator"
                      title={t('settings.updates')}
                      aria-label={t('settings.updates')}
                    >
                      <ArrowUpCircle size={13} />
                      <span className="nx-update-badge">{t('settings.updates')}</span>
                    </button>
                  )}

                  {VOICE_ACTIONS_ENABLED && onVoiceTranscript && (
                    <VoiceCaptureButton
                      context="nexus"
                      showLabel
                      onTranscript={(text) => onVoiceTranscript(text)}
                    />
                  )}
                  <button
                    type="button"
                    className={`nx-command-trigger ${styles.commandButton}`}
                    data-tour="command"
                    onClick={onCommand}
                    title={t('shell.searchShortcut', 'Search & Commands (Ctrl+K)')}
                  >
                    <Command size={13} />
                    <span>{t('shell.search')}</span>
                    <kbd>Ctrl K</kbd>
                  </button>
                </div>

                {!phone ? (
                  <ProductUpdatesCenter
                    enabled={discoveryEnabled}
                    projectId={project.id}
                    onOpenSurface={onOpenSurface}
                  />
                ) : null}
                <div className={styles.notificationWrap}>
                  <IconButton
                    label={t('shell.notificationsAndRadar', 'Central de Notificações e Radar')}
                    onClick={() => setNotificationDrawerOpen((prev) => !prev)}
                    aria-expanded={notificationDrawerOpen}
                  >
                    {pushNotifications.getPermission() === 'granted' ? (
                      <BellRing size={15} className="text-[var(--nx-success)]" />
                    ) : (
                      <Bell size={15} />
                    )}
                  </IconButton>
                  {hasAttentionAlerts && <span className={styles.attentionIndicator} />}
                </div>

                {zenMode && onToggleZenMode ? (
                  <div className="nx-chrome-wide">
                    <button
                      type="button"
                      className={styles.focusToggleBtn}
                      data-active="true"
                      onClick={onToggleZenMode}
                      title={t('workspace.exitFocusMode')}
                    >
                      <Minimize2 size={13} aria-hidden="true" />
                      <span className={styles.focusBtnText}>{t('workspace.exitFocus')}</span>
                      <kbd>Ctrl+Shift+F</kbd>
                    </button>
                  </div>
                ) : null}

                <ChromeOverflowMenu
                  zenMode={zenMode}
                  updateAvailable={hasAvailableUpdates}
                  unreadAnnouncements={phone && discoveryEnabled ? unreadAnnouncements.length : 0}
                  onOpenAnnouncements={
                    phone && discoveryEnabled ? () => setUpdatesDialogOpen(true) : undefined
                  }
                  onCommand={onCommand}
                  onOpenWelcome={onOpenWelcome}
                  onSettings={onSettings}
                  onToggleZenMode={phone ? undefined : onToggleZenMode}
                />
              </div>
            </header>

            {/* Attention & Intermediation Alert Banner */}
            {phone ? null : (
              <AttentionIntermediationBanner
                runtimes={runtimes.filter((runtime) => !isOnPage(runtime))}
                focusedProjectId={project.id}
                onFocusRuntime={(rtId) => {
                  if (onFocusRuntime) onFocusRuntime(rtId);
                }}
              />
            )}
          </div>
        )}

        {/* Workspace Canvas (Tabs inside stacks) */}
        <main id="nexus-workspace" className={`nx-workspace-host ${styles.workspace}`}>
          {phone && <h1 className="nx-sr-only">{project.name}</h1>}
          <ProjectHeadContext.Provider value={head}>{children}</ProjectHeadContext.Provider>
        </main>

        {/* OS Status Bar with interactive direct agent focus */}
        {phone ? (
          keyboardOpen ? null : (
            mobileNav
          )
        ) : (
          <WorkspaceTaskbar
            head={head}
            project={project}
            agents={agents}
            sysInfo={sysInfo}
            onOpenUpdates={() => onSettings('general')}
            onFocusAgent={onFocusAgent}
            onRestoreWorkspace={onRestoreWorkspace}
            restoringWorkspace={restoringWorkspace}
          />
        )}
      </div>

      {phone ? (
        <>
          <Toaster
            position={
              (noticePlacement ?? (questionsOnPage ? 'above-tabs' : 'below-topbar')) ===
              'above-tabs'
                ? 'bottom-center'
                : 'top-center'
            }
            visibleToasts={2}
            mobileOffset={
              (noticePlacement ?? (questionsOnPage ? 'above-tabs' : 'below-topbar')) ===
              'above-tabs'
                ? { bottom: 'calc(68px + env(safe-area-inset-bottom, 0px))' }
                : noticePlacement === 'below-terminal-header'
                  ? { top: 'calc(58px + env(safe-area-inset-top, 0px))' }
                  : noticePlacement === 'below-chat-bar'
                    ? { top: 'calc(110px + env(safe-area-inset-top, 0px))' }
                    : { top: 'calc(8px + var(--nx-topbar) + env(safe-area-inset-top, 0px))' }
            }
            toastOptions={{ className: styles.phoneToast }}
          />
          <ProductUpdatesDialog
            open={updatesDialogOpen}
            enabled={discoveryEnabled}
            projectId={project.id}
            onClose={() => setUpdatesDialogOpen(false)}
            onOpenSurface={onOpenSurface}
          />
        </>
      ) : null}
      <InAppNotificationCenter
        runtimes={runtimes}
        events={events}
        focusedProjectId={project.id}
        isQuestionOnPage={(runtimeId) =>
          runtimes.some((runtime) => runtime.runtime_id === runtimeId && isOnPage(runtime))
        }
        aboveTabs={phone && Boolean(questionsOnPage)}
        placement={
          noticePlacement ??
          (phone ? (questionsOnPage ? 'above-tabs' : 'below-topbar') : 'below-topbar')
        }
        drawerOpen={notificationDrawerOpen}
        onCloseDrawer={() => setNotificationDrawerOpen(false)}
        onFocusRuntime={(runtimeId) => onFocusRuntime?.(runtimeId)}
        onFocusAttention={(item) => onFocusAttention?.(item)}
        onOpenMission={(item) => {
          if (onOpenMissionAttention) onOpenMissionAttention(item);
          else onOpenSurface?.('missions');
        }}
        onAttentionCountChange={setMissionNeedsCount}
      />
    </div>
  );
};
