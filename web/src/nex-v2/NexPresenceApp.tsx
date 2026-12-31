import React, { Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NexAvatarView } from './NexAvatarView';
import { NexCompactBar } from './NexCompactBar';
import { NexMenu } from './NexMenu';
import { NexNotificationBubble } from './NexNotificationBubble';
import { NexOfflineBanner } from './NexOfflineBanner';
import { NexQuickCard } from './NexQuickCard';
import { NexSpeechBubble } from './NexSpeechBubble';
import './nexCompanionMessages';
import { deriveNexV2Mood, giveFocusBack, isNexV2Hotkey } from './nexPresenceRules';
import { useNexFeed } from './useNexFeed';
import { useNexHubStatus } from './useNexHubStatus';
import { useNexShellSync } from './useNexShellSync';
import { useNexTheme } from './useNexTheme';
import { countWorkingAgents, useNexVoice } from './useNexVoice';
import {
  ackCapacityAlert,
  defaultPlatformCapabilities,
  defaultPresenceState,
  ensureNexCoreConnection,
  holdNexStroll,
  loadNexV2Presence,
  openInDesktop,
  openWorkspaceChatFromNex,
  presetSizePixels,
  snoozeCapacityAlert,
  updateNexCardOpen,
  updateNexHush,
  updateNexQuietHours,
  updateNexStroll,
  updateNexTalkLevel,
  updateNexV2AlwaysOnTop,
  updateNexV2CompactBar,
  updateNexV2DisplayMode,
  updateNexV2DoNotDisturb,
  updateNexV2HudMemoryMode,
  updateNexV2NotificationCooldown,
  updateNexV2NotificationLevel,
  updateNexV2OverlayVisible,
  updateNexV2PanelOpen,
  updateNexV2Paused,
  updateNexV2Preset,
  updateNexV2PrivacyMode,
  updateNexV2ReducedMotion,
  updateNexV2SettingsOpen,
  updateNexV2ShowAvatar,
} from './nexPresenceClient';
import {
  countAttentionItems,
  hasCriticalAttention,
  loadDismissedNexV2Alerts,
  persistDismissedNexV2Alert,
  persistDismissedNexV2Alerts,
  pruneDismissedNexV2Alerts,
  resolveTopNexBubbleAlert,
} from './nexV2HudHelpers';
import type {
  NexSurfaceLayout,
  NexV2PlatformCapabilities,
  NexV2PresenceMetricsSnapshot,
  NexV2PresenceState,
  NexV2TabId,
} from './nexV2Types';
import styles from './NexPresenceApp.module.scss';

const HUSH_MINUTES = 60;
const LazyNexInteractionPanel = React.lazy(() => import('./NexInteractionPanel'));
const LazyNexSettingsDrawer = React.lazy(() => import('./NexSettingsDrawer'));

declare global {
  interface Window {
    __nexV2PresenceMetrics?: NexV2PresenceMetricsSnapshot;
  }
}

export interface NexPresenceAppProps {
  initialPanelOpen?: boolean;
  initialSettingsOpen?: boolean;
}

export const NexPresenceApp: React.FC<NexPresenceAppProps> = ({
  initialPanelOpen = false,
  initialSettingsOpen = false,
}) => {
  const { t } = useTranslation();
  const [presence, setPresence] = useState<NexV2PresenceState>(() => defaultPresenceState());
  const [capabilities, setCapabilities] = useState<NexV2PlatformCapabilities>(() =>
    defaultPlatformCapabilities(),
  );
  const [layout, setLayout] = useState<NexSurfaceLayout>({ growsLeft: true, growsUp: true });
  const [panelOpen, setPanelOpen] = useState(initialPanelOpen);
  const [settingsOpen, setSettingsOpen] = useState(initialSettingsOpen);
  const [floating, setFloating] = useState<'card' | 'menu' | null>(null);
  const [activeTab, setActiveTab] = useState<NexV2TabId>('now');
  const [question, setQuestion] = useState<string | null>(null);
  const [strolling, setStrolling] = useState<-1 | 0 | 1>(0);
  const [dismissedAlerts, setDismissedAlerts] =
    useState<Record<string, boolean>>(loadDismissedNexV2Alerts);
  const [chunkLoaded, setChunkLoaded] = useState(false);
  const [chatThinking, setChatThinking] = useState(false);

  const openMsRef = useRef<{ cold: number | null; warm: number | null }>({
    cold: null,
    warm: null,
  });
  const openStartRef = useRef<number | null>(null);
  const toggleCountRef = useRef(0);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const settingsTriggerRef = useRef<HTMLElement | null>(null);
  const cooldownUntilRef = useRef(0);

  const { refreshTheme, reducedMotion } = useNexTheme();
  const { hudState, modelWatch, events, eventRevision, backoffMs, offline, poll } = useNexFeed(
    presence,
    refreshTheme,
  );
  const { alert: rawTopAlert, totalPending: pendingBubbleCount } = useMemo(
    () =>
      resolveTopNexBubbleAlert(
        hudState,
        dismissedAlerts,
        { missionNeedsUserFallback: t('nexV2.missionNeedsUserBadge') },
        presence.notificationLevel,
      ),
    [dismissedAlerts, hudState, presence.notificationLevel, t],
  );
  const topAlert = useMemo(() => {
    if (!rawTopAlert) return null;
    const critical = (rawTopAlert.severity || '').toUpperCase() === 'CRITICAL';
    const cooling = presence.notificationCooldownSec > 0 && Date.now() < cooldownUntilRef.current;
    return !critical && cooling ? null : rawTopAlert;
  }, [presence.notificationCooldownSec, rawTopAlert]);

  const surfaceOpen = panelOpen || settingsOpen || floating !== null;
  const { speech, request, silent, react, announce, dismissSpeech } = useNexVoice(
    hudState,
    presence,
    { busy: surfaceOpen || Boolean(topAlert), offline },
  );
  useNexHubStatus(presence, silent, offline);

  const save = useCallback(
    (change: Promise<NexV2PresenceState>) => void change.then(setPresence),
    [],
  );

  useEffect(() => {
    let active = true;
    void loadNexV2Presence().then(({ state, capabilities: caps }) => {
      if (!active) return;
      setPresence(state);
      setCapabilities(caps);
    });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!hudState) return;
    const current = pruneDismissedNexV2Alerts(dismissedAlerts, hudState);
    const currentKeys = Object.keys(current);
    if (
      currentKeys.length === Object.keys(dismissedAlerts).length &&
      currentKeys.every((key) => dismissedAlerts[key])
    ) {
      return;
    }
    setDismissedAlerts(current);
    persistDismissedNexV2Alerts(current);
  }, [dismissedAlerts, hudState]);

  const setFloat = useCallback((next: 'card' | 'menu' | null) => {
    // The window grows before the card is drawn and shrinks after it is gone.
    if (next) void updateNexCardOpen(true).then(() => setFloating(next));
    else {
      setFloating(null);
      void updateNexCardOpen(false);
    }
  }, []);

  const closeFloat = useCallback(() => {
    setFloat(null);
    window.setTimeout(() => giveFocusBack(null), 0);
  }, [setFloat]);

  const setPanelVisibility = useCallback(
    (nextOpen: boolean, tab?: NexV2TabId) => {
      if (tab) setActiveTab(tab);
      setPanelOpen((prev) => {
        if (prev === nextOpen) return prev;
        toggleCountRef.current += 1;
        if (nextOpen) {
          openStartRef.current = performance.now();
          previousFocusRef.current = document.activeElement as HTMLElement | null;
        } else if (previousFocusRef.current) {
          const returnTo = previousFocusRef.current;
          previousFocusRef.current = null;
          window.setTimeout(() => giveFocusBack(returnTo), 0);
        }
        return nextOpen;
      });
      void updateNexV2PanelOpen(nextOpen);
      if (nextOpen) setFloat(null);
    },
    [setFloat],
  );

  const setSettingsVisibility = useCallback(
    (nextOpen: boolean) => {
      if (nextOpen && document.activeElement instanceof HTMLElement) {
        settingsTriggerRef.current = document.activeElement;
      }
      setSettingsOpen(nextOpen);
      void updateNexV2SettingsOpen(nextOpen);
      if (nextOpen) setFloat(null);
    },
    [setFloat],
  );

  useNexShellSync(
    (shell) => {
      setPresence(shell.state);
      setLayout(shell.layout);
      if (shell.panelOpen !== panelOpen) setPanelVisibility(shell.panelOpen);
      if (shell.settingsOpen !== settingsOpen) setSettingsVisibility(shell.settingsOpen);
    },
    poll,
    setStrolling,
  );

  useEffect(() => {
    if (settingsOpen || !settingsTriggerRef.current) return;
    giveFocusBack(settingsTriggerRef.current);
    settingsTriggerRef.current = null;
  }, [settingsOpen]);

  useEffect(() => {
    if (panelOpen && !settingsOpen) setChunkLoaded(true);
    if (!panelOpen || openStartRef.current === null) return;
    const elapsed = Number((performance.now() - openStartRef.current).toFixed(2));
    openStartRef.current = null;
    if (openMsRef.current.cold === null) openMsRef.current.cold = elapsed;
    else openMsRef.current.warm = elapsed;
  }, [panelOpen, settingsOpen]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !event.defaultPrevented && (settingsOpen || floating)) {
        event.preventDefault();
        if (settingsOpen) setSettingsVisibility(false);
        else closeFloat();
        return;
      }
      if (isNexV2Hotkey(event, presence.hotkey)) {
        event.preventDefault();
        if (settingsOpen) setSettingsVisibility(false);
        else setPanelVisibility(!panelOpen);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [
    closeFloat,
    floating,
    panelOpen,
    presence.hotkey,
    setFloat,
    setPanelVisibility,
    settingsOpen,
    setSettingsVisibility,
  ]);

  const mood = useMemo(() => deriveNexV2Mood(hudState, offline), [hudState, offline]);
  const attentionCount = useMemo(() => countAttentionItems(hudState), [hudState]);
  const criticalAttention = useMemo(() => hasCriticalAttention(hudState), [hudState]);
  const resumable =
    hudState?.runtime_attention[0]?.runtime_id ?? hudState?.runtime_finished?.[0]?.runtime_id;
  const hushed = (presence.hushUntil ?? 0) > Date.now();

  useEffect(() => {
    window.__nexV2PresenceMetrics = {
      panelOpen,
      panelOpenColdMs: openMsRef.current.cold,
      panelOpenWarmMs: openMsRef.current.warm,
      panelToggleCount: toggleCountRef.current,
      activeTab,
      settingsOpen,
      avatarVisible: presence.showAvatar,
      compactBar: presence.compactBar || !presence.showAvatar,
      doNotDisturb: presence.doNotDisturb,
      privacyMode: presence.privacyMode,
      offline,
      mood,
      chunkLoaded,
      eventRevision,
      modelWatchFreshness: modelWatch?.freshness || 'UNKNOWN',
      backoffMs,
    };
  });

  const dismissAlert = useCallback(
    (fingerprint: string) => {
      if (presence.notificationCooldownSec > 0) {
        cooldownUntilRef.current = Date.now() + presence.notificationCooldownSec * 1000;
      }
      persistDismissedNexV2Alert(fingerprint);
      setDismissedAlerts((prev) => ({ ...prev, [fingerprint]: true }));
    },
    [presence.notificationCooldownSec],
  );

  const openSession = useCallback(
    (runtimeId: string) => openInDesktop('open-runtime', runtimeId),
    [],
  );
  const openSessionFromBubble = (runtimeId: string) => {
    const fingerprint = topAlert?.fingerprint;
    void openSession(runtimeId).then((opened) => {
      if (fingerprint) dismissAlert(fingerprint);
      if (!opened) announce(t('nexCompanion:desktopClosed'));
    });
  };

  const hush = useCallback(
    (minutes: number) => {
      save(updateNexHush(minutes, presence));
      setFloat(null);
    },
    [presence, save, setFloat],
  );

  const showCompactBar = presence.compactBar || !presence.showAvatar;
  const collapsed = !panelOpen && !settingsOpen;
  const bubble = topAlert && !silent && !offline && !surfaceOpen && presence.showAvatar;
  const words = speech && !bubble && !surfaceOpen && presence.showAvatar ? speech : null;
  const hasOverlay =
    !surfaceOpen && presence.showAvatar && (offline || Boolean(bubble) || Boolean(words));
  useEffect(() => {
    void updateNexV2OverlayVisible(hasOverlay);
  }, [hasOverlay]);

  let shellClassName = styles.shell;
  if (collapsed && !hasOverlay && !floating && !showCompactBar)
    shellClassName += ` ${styles.shellAvatarOnly}`;
  else if (collapsed && !hasOverlay && !presence.showAvatar)
    shellClassName += ` ${styles.shellCompactBarOnly}`;

  return (
    <main
      className={shellClassName}
      aria-label={t('nexV2.presenceShellLabel')}
      data-nex-presence
      data-grows-left={layout.growsLeft}
      data-grows-up={layout.growsUp}
      onPointerEnter={() => void holdNexStroll(true)}
      onPointerLeave={() => void holdNexStroll(false)}
    >
      {offline && !surfaceOpen && presence.showAvatar && (
        <NexOfflineBanner onRetry={() => void ensureNexCoreConnection().then(() => poll())} />
      )}

      {panelOpen && (!settingsOpen || chunkLoaded) && (
        <Suspense
          fallback={settingsOpen ? null : <div className={styles.loadingFallback}>...</div>}
        >
          <LazyNexInteractionPanel
            hidden={settingsOpen}
            activeTab={activeTab}
            mood={mood}
            hudState={hudState}
            modelWatch={modelWatch}
            events={events}
            privacyMode={presence.privacyMode}
            offline={offline}
            question={question}
            onQuestionTaken={() => setQuestion(null)}
            onSelectTab={setActiveTab}
            onClose={() => setPanelVisibility(false)}
            onOpenSettings={() => setSettingsVisibility(true)}
            onOpenSession={openSession}
            onAckAlert={(fp) => void ackCapacityAlert(fp).then(() => poll())}
            onSnoozeAlert={(fp) => void snoozeCapacityAlert(fp, 30).then(() => poll())}
            onSendingChange={setChatThinking}
            onReplyResolved={() => react('proud')}
            onCoreReconnected={() => void poll()}
            onOpenWorkspaceChat={openWorkspaceChatFromNex}
          />
        </Suspense>
      )}

      {settingsOpen && (
        <Suspense fallback={null}>
          <LazyNexSettingsDrawer
            open={settingsOpen}
            canGoBack={panelOpen}
            state={presence}
            capabilities={capabilities}
            onClose={() => setSettingsVisibility(false)}
            onPresetChange={(presetId) => save(updateNexV2Preset(presetId, presence))}
            onDisplayModeChange={(showAvatar, compactBar) =>
              save(updateNexV2DisplayMode(showAvatar, compactBar, presence))
            }
            onToggleShowAvatar={(visible) => save(updateNexV2ShowAvatar(visible, presence))}
            onToggleCompactBar={(enabled) => save(updateNexV2CompactBar(enabled, presence))}
            onToggleAlwaysOnTop={(enabled) => save(updateNexV2AlwaysOnTop(enabled, presence))}
            onToggleDoNotDisturb={(enabled) => save(updateNexV2DoNotDisturb(enabled, presence))}
            onTogglePrivacyMode={(enabled) => save(updateNexV2PrivacyMode(enabled, presence))}
            onTogglePaused={(paused) => save(updateNexV2Paused(paused, presence))}
            onToggleReducedMotion={(enabled) => save(updateNexV2ReducedMotion(enabled, presence))}
            onNotificationLevelChange={(level) =>
              save(updateNexV2NotificationLevel(level, presence))
            }
            onNotificationCooldownChange={(seconds) =>
              save(updateNexV2NotificationCooldown(seconds, presence))
            }
            onToggleHudMemoryMode={(onDemand) =>
              save(updateNexV2HudMemoryMode(onDemand ? 'ondemand' : 'persistent', presence))
            }
            onTalkLevelChange={(level) => save(updateNexTalkLevel(level, presence))}
            onQuietHoursChange={(start, end) => save(updateNexQuietHours(start, end, presence))}
            onToggleStroll={(enabled) => save(updateNexStroll(enabled, presence))}
          />
        </Suspense>
      )}

      {collapsed && floating === 'card' && (
        <NexQuickCard
          attentionCount={attentionCount}
          workingCount={countWorkingAgents(hudState)}
          offline={offline}
          privacyMode={presence.privacyMode}
          canResume={Boolean(resumable)}
          onAsk={(text) => {
            setQuestion(text);
            setPanelVisibility(true, 'chat');
          }}
          onOpenAttention={() => setPanelVisibility(true, 'now')}
          onResume={() => (resumable ? openSession(resumable) : Promise.resolve(false))}
          onNewAgent={() => openInDesktop('new-agent')}
          onOpenPanel={() => setPanelVisibility(true)}
          onOpenSettings={() => setSettingsVisibility(true)}
          onClose={closeFloat}
        />
      )}
      {collapsed && floating === 'menu' && (
        <NexMenu
          hushed={hushed}
          doNotDisturb={presence.doNotDisturb}
          onOpenPanel={() => setPanelVisibility(true)}
          onHush={() => hush(hushed ? 0 : HUSH_MINUTES)}
          onToggleDoNotDisturb={() => {
            save(updateNexV2DoNotDisturb(!presence.doNotDisturb, presence));
            setFloat(null);
          }}
          onOpenSettings={() => setSettingsVisibility(true)}
          onHide={() => {
            setFloat(null);
            save(updateNexV2DisplayMode(false, true, presence));
          }}
        />
      )}

      <NexNotificationBubble
        alert={topAlert}
        pendingCount={pendingBubbleCount}
        doNotDisturb={silent}
        privacyMode={presence.privacyMode}
        panelOpen={surfaceOpen || !presence.showAvatar}
        offline={offline}
        onDismiss={dismissAlert}
        onOpenAttention={() => setPanelVisibility(true, 'now')}
        onOpenSession={openSessionFromBubble}
      />
      {words && (
        <NexSpeechBubble
          speech={words}
          onDismiss={dismissSpeech}
          onHush={() => hush(HUSH_MINUTES)}
        />
      )}

      {showCompactBar && (
        <NexCompactBar
          mood={mood}
          hudState={hudState}
          offline={offline}
          doNotDisturb={presence.doNotDisturb}
          panelOpen={panelOpen}
          onTogglePanel={() => setPanelVisibility(!panelOpen)}
          onOpenAttention={() => setPanelVisibility(true, 'now')}
          onOpenSettings={() => setSettingsVisibility(!settingsOpen)}
        />
      )}

      {presence.showAvatar && (
        <div className={styles.avatarRow}>
          {collapsed && attentionCount > 0 && !presence.doNotDisturb && (
            <span
              className={styles.avatarBadge}
              data-severity={criticalAttention ? 'CRITICAL' : 'WARNING'}
              data-nex-avatar-badge={attentionCount}
              aria-label={t('nexV2.statusSummaryUrgent', { count: attentionCount })}
            >
              {attentionCount}
            </span>
          )}
          <NexAvatarView
            mood={mood}
            motionEnabled={!presence.paused && !presence.reducedMotion && !reducedMotion}
            presetSizePx={presetSizePixels(presence.placement.presetId)}
            thinkingActive={chatThinking}
            listening={surfaceOpen}
            strolling={strolling}
            request={request}
            expanded={panelOpen || floating !== null}
            onActivate={() => {
              if (panelOpen) setPanelVisibility(false);
              else setFloat(floating ? null : 'card');
            }}
            onMenu={collapsed ? () => setFloat(floating === 'menu' ? null : 'menu') : undefined}
          />
        </div>
      )}
    </main>
  );
};
