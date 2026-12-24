import React, { useEffect, useState } from 'react';
import {
  ArrowUpCircle,
  Bell,
  BellRing,
  ChevronDown,
  CircleHelp,
  Command,
  Globe,
  Maximize2,
  Menu,
  Minimize2,
  MoonStar,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { IconButton } from '../design-system';
import { LanguagePicker } from './components/LanguagePicker';
import { FontScalePicker } from './components/FontScalePicker';
import { ChromeOverflowMenu } from './components/ChromeOverflowMenu';
import { WorkspaceTaskbar } from '../workspace/WorkspaceTaskbar';
import { nexus } from '../nexus/api';
import { ProjectHeadContext, useProjectHead } from '../nexus/useProjectHead';
import { AttentionIntermediationBanner } from '../components/AttentionIntermediationBanner';
import { pushNotifications } from '../notifications/PushNotificationManager';
import { InAppNotificationCenter } from '../notifications/InAppNotificationCenter';
import { ProjectCreateMenu } from '../features/projects/ProjectCreateMenu';
import type { Agent, AttentionItem, EventRecord, Project, RuntimeSession } from '../types';
import type { RadarRuntimeItem } from './attentionRadarModel';
import { VoiceCaptureButton } from '../features/voice/VoiceCaptureButton';
import { useOptionalFeatures } from './composerFlowFlag';
import { ProductUpdatesCenter } from './components/ProductUpdatesCenter';
import { useVisibleViewport } from '../shared/useVisibleViewport';
import styles from './NexusShell.module.scss';

export const NexusShell: React.FC<{
  project: Project;
  agents: Agent[];
  runtimes?: RuntimeSession[];
  events?: EventRecord[];
  rail: React.ReactNode;
  children: React.ReactNode;
  zenMode?: boolean;
  onToggleZenMode?: () => void;
  onOpenRail: () => void;
  onOpenSurface?: (kind: string) => void;
  discoveryEnabled?: boolean;
  onCommand: () => void;
  onOpenWelcome: () => void;
  onOpenProjectManager: () => void;
  onSettings: (tab?: 'appearance' | 'accessibility' | 'updates' | 'remote' | 'hud') => void;
  onVoiceTranscript?: (text: string) => void | Promise<void>;
  onNewAgent?: () => void;
  onNewAISession?: () => void;
  onProjectShell?: () => void;
  onFocusRuntime?: (runtimeId: string) => void;
  onFocusAttention?: (item: RadarRuntimeItem) => void;
  onOpenMissionAttention?: (item: AttentionItem) => void;
  onFocusAgent?: (agentId: string) => void;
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
  const [missionNeedsCount, setMissionNeedsCount] = useState(0);
  const [sysInfo, setSysInfo] = useState<{
    nexus_version: string;
    maestro_version: string;
    maestro_available: boolean;
    update_available: boolean;
    nexus_update_available?: boolean;
  } | null>(null);

  useEffect(() => {
    const load = () => {
      nexus
        .getSystemUpdates()
        .then(setSysInfo)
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
  }, []);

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
      {rail}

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

                {/* Clickable Project Switcher */}
                <button
                  type="button"
                  className={`nx-topbar__project-btn ${styles.projectButton}`}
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
                  <div
                    className="nx-topbar-version-pill"
                    title={t('settings.nexusVersion', 'Nexus version')}
                  >
                    {/* The server reports "unknown" before the build stamps a
                      version: never render "Nexus vunknown". */}
                    <span className="nx-ver-nexus">
                      {sysInfo?.nexus_version && sysInfo.nexus_version !== 'unknown'
                        ? `Nexus v${sysInfo.nexus_version}`
                        : 'Nexus'}
                    </span>
                  </div>

                  {hasAvailableUpdates && (
                    <button
                      type="button"
                      onClick={() => onSettings('updates')}
                      className="nx-update-indicator"
                      title={t('settings.updates')}
                      aria-label={t('settings.updates')}
                    >
                      <ArrowUpCircle size={13} />
                      <span className="nx-update-badge">{t('settings.updates')}</span>
                    </button>
                  )}

                  <LanguagePicker />
                  <FontScalePicker />
                  {VOICE_ACTIONS_ENABLED && onVoiceTranscript && (
                    <VoiceCaptureButton
                      context="nexus"
                      showLabel
                      onTranscript={(text) => onVoiceTranscript(text)}
                    />
                  )}
                  <IconButton
                    label={t('settings.remote.title', 'Acesso remoto')}
                    onClick={() => onSettings('remote')}
                    title={t(
                      'settings.remote.description',
                      'Acesso Nexus de outro dispositivo via túnel Cloudflare',
                    )}
                  >
                    <Globe size={15} aria-hidden="true" />
                  </IconButton>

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

                <ProductUpdatesCenter
                  enabled={discoveryEnabled}
                  projectId={project.id}
                  onOpenSurface={onOpenSurface}
                />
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

                <div className="nx-chrome-wide">
                  <IconButton
                    className="nx-topbar-tour-btn"
                    label={t('shell.tour')}
                    onClick={onOpenWelcome}
                  >
                    <CircleHelp size={15} />
                  </IconButton>

                  {onToggleZenMode && (
                    <button
                      type="button"
                      className={styles.focusToggleBtn}
                      data-active={zenMode ? 'true' : 'false'}
                      onClick={onToggleZenMode}
                      title={zenMode ? t('workspace.exitFocusMode') : t('workspace.focusMode')}
                      aria-label={zenMode ? t('workspace.exitFocusMode') : t('workspace.focusMode')}
                    >
                      {zenMode ? <Minimize2 size={13} /> : <Maximize2 size={13} />}
                      <span className={styles.focusBtnText}>
                        {zenMode
                          ? t('workspace.exitFocus')
                          : t('workspace.focusModeShort', 'Modo Foco')}
                      </span>
                      <kbd>Ctrl+Shift+F</kbd>
                    </button>
                  )}

                  <IconButton
                    label={t('shell.appearance')}
                    onClick={() => onSettings('appearance')}
                  >
                    <MoonStar size={15} />
                  </IconButton>
                </div>

                <ChromeOverflowMenu
                  zenMode={zenMode}
                  updateAvailable={hasAvailableUpdates}
                  onCommand={onCommand}
                  onOpenWelcome={onOpenWelcome}
                  onSettings={onSettings}
                  onToggleZenMode={onToggleZenMode}
                />
              </div>
            </header>

            {/* Attention & Intermediation Alert Banner */}
            {phone ? null : (
              <AttentionIntermediationBanner
                runtimes={runtimes}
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
            onFocusAgent={onFocusAgent}
          />
        )}
      </div>

      <InAppNotificationCenter
        runtimes={runtimes}
        events={events}
        focusedProjectId={project.id}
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
