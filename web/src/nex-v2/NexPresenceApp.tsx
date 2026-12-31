import React, { Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Settings } from 'lucide-react';
import { NexAvatarView } from './NexAvatarView';
import { NexCompactBar } from './NexCompactBar';
import { NexNotificationBubble } from './NexNotificationBubble';
import { NexSettingsDrawer } from './NexSettingsDrawer';
import { useNexTheme } from './useNexTheme';
import { useNexShellSync } from './useNexShellSync';
import type { NexOperationalMood } from './motion/nexBehaviorState';
import {
  ackCapacityAlert,
  computeReconnectBackoffMs,
  defaultPlatformCapabilities,
  defaultPresenceState,
  ensureNexCoreConnection,
  fetchNexV2Events,
  fetchNexV2Hud,
  fetchNexV2ModelWatch,
  isDesktopShell,
  loadNexV2Presence,
  openWorkspaceChatFromNex,
  presetSizePixels,
  reportNexHubStatus,
  snoozeCapacityAlert,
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
  resolveDefaultNexV2Tab,
  resolveTopNexBubbleAlert,
} from './nexV2HudHelpers';
import type {
  NexV2EventEnvelope,
  NexV2HudState,
  NexV2ModelCatalogWatchSnapshot,
  NexV2PlatformCapabilities,
  NexV2PresenceMetricsSnapshot,
  NexV2PresenceState,
  NexV2PresetId,
  NexV2TabId,
} from './nexV2Types';
import styles from './NexPresenceApp.module.scss';

export function isNexV2Hotkey(
  event: Pick<KeyboardEvent, 'ctrlKey' | 'metaKey' | 'altKey' | 'shiftKey' | 'key' | 'code'>,
  shortcut: string,
) {
  const modifiers = shortcut
    .toLowerCase()
    .split('+')
    .map((modifier) => modifier.trim());
  const usesMetaKey = modifiers.includes('cmd');
  const usesAltKey = modifiers.includes('alt') || modifiers.includes('option');
  const primaryModifierPressed = usesMetaKey ? event.metaKey : event.ctrlKey;
  return (
    primaryModifierPressed &&
    event.altKey === usesAltKey &&
    event.shiftKey &&
    (event.code ? event.code === 'KeyN' : event.key.toLowerCase() === 'n')
  );
}

const LazyNexInteractionPanel = React.lazy(() => import('./NexInteractionPanel'));

declare global {
  interface Window {
    __nexV2PresenceMetrics?: NexV2PresenceMetricsSnapshot;
  }
}

export function deriveNexV2Mood(
  hudState: NexV2HudState | null,
  offline: boolean,
): NexOperationalMood {
  if (offline) return 'offline';
  if (!hudState) return 'idle';
  if (hasCriticalAttention(hudState)) {
    return 'critical';
  }
  if (countAttentionItems(hudState) > 0) {
    return 'attention';
  }
  if (
    hudState.agents.some((a) => ['WORKING', 'RUNNING'].includes((a.status || '').toUpperCase())) ||
    hudState.missions.some((m) => ['RUNNING', 'EXECUTING'].includes((m.state || '').toUpperCase()))
  ) {
    return 'working';
  }
  return 'idle';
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
  const [hudState, setHudState] = useState<NexV2HudState | null>(null);
  const [modelWatch, setModelWatch] = useState<NexV2ModelCatalogWatchSnapshot | null>(null);
  const [events, setEvents] = useState<NexV2EventEnvelope[]>([]);
  const [eventRevision, setEventRevision] = useState(0);
  const [backoffMs, setBackoffMs] = useState(0);
  const [offline, setOffline] = useState(false);
  const [panelOpen, setPanelOpen] = useState(initialPanelOpen);
  const [settingsOpen, setSettingsOpen] = useState(initialSettingsOpen);
  const [activeTab, setActiveTab] = useState<NexV2TabId>('resources');
  const [dismissedAlerts, setDismissedAlerts] =
    useState<Record<string, boolean>>(loadDismissedNexV2Alerts);
  const [chunkLoaded, setChunkLoaded] = useState(false);
  const [chatThinking, setChatThinking] = useState(false);
  const [chatResolvedTick, setChatResolvedTick] = useState(0);

  const userSelectedTabRef = useRef(false);
  const hudStateRef = useRef<NexV2HudState | null>(null);
  hudStateRef.current = hudState;
  const presenceRef = useRef(presence);
  presenceRef.current = presence;

  const coldOpenMsRef = useRef<number | null>(null);
  const warmOpenMsRef = useRef<number | null>(null);
  const openStartRef = useRef<number | null>(null);
  const toggleCountRef = useRef(0);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const settingsTriggerRef = useRef<HTMLElement | null>(null);
  const pollInFlightRef = useRef(false);
  const cursorRef = useRef(0);
  const failuresRef = useRef(0);
  const cooldownUntilRef = useRef(0);

  // Carry only the explicit draft and project into Workspace Chat. The HUD
  // conversation stays in this window and the Desktop never auto-sends it.
  const handleOpenWorkspaceChat = useCallback((draft: string, projectId: string) => {
    return openWorkspaceChatFromNex(draft, projectId);
  }, []);

  const { refreshTheme, reducedMotion } = useNexTheme();
  const pollHud = useCallback(async () => {
    if (pollInFlightRef.current) return;
    pollInFlightRef.current = true;
    void refreshTheme();
    try {
      const [hudRes, evRes, watchRes] = await Promise.all([
        fetchNexV2Hud(presenceRef.current),
        fetchNexV2Events(cursorRef.current, presenceRef.current),
        fetchNexV2ModelWatch(),
      ]);
      const isOffline = hudRes.offline || evRes.offline;
      setOffline(isOffline);
      if (isOffline) {
        failuresRef.current += 1;
        setBackoffMs(computeReconnectBackoffMs(failuresRef.current));
      } else {
        failuresRef.current = 0;
        setBackoffMs(0);
      }
      setHudState(hudRes.state);
      setModelWatch(watchRes);
      if (!evRes.offline) {
        if (evRes.revision > cursorRef.current) {
          cursorRef.current = evRes.revision;
          setEventRevision(evRes.revision);
        }
        if (evRes.events.length > 0) {
          setEvents((prev) => {
            const seen = new Set(prev.map((e) => e.fingerprint || e.event_id));
            const merged = [...prev];
            for (const ev of evRes.events) {
              const key = ev.fingerprint || ev.event_id;
              if (!seen.has(key)) {
                seen.add(key);
                merged.push(ev);
              }
            }
            return merged.slice(-64);
          });
        }
      }
    } finally {
      pollInFlightRef.current = false;
    }
  }, [refreshTheme]);

  useEffect(() => {
    let active = true;
    void loadNexV2Presence().then(({ state, capabilities: caps }) => {
      if (!active) return;
      setPresence(state);
      setCapabilities(caps);
    });
    void pollHud();
    return () => {
      active = false;
    };
  }, [pollHud]);

  useEffect(() => {
    if (!hudState) return;
    const current = pruneDismissedNexV2Alerts(dismissedAlerts, hudState);
    const currentKeys = Object.keys(current);
    const dismissedKeys = Object.keys(dismissedAlerts);
    if (
      currentKeys.length === dismissedKeys.length &&
      currentKeys.every((key) => dismissedAlerts[key])
    ) {
      return;
    }
    setDismissedAlerts(current);
    persistDismissedNexV2Alerts(current);
  }, [dismissedAlerts, hudState]);

  useEffect(() => {
    void reportNexHubStatus(
      {
        paused: presence.paused,
        showAvatar: presence.showAvatar,
        compactBar: presence.compactBar,
        doNotDisturb: presence.doNotDisturb,
        notificationLevel: presence.notificationLevel,
        hudMemoryMode: presence.hudMemoryMode,
      },
      offline,
    );
  }, [
    offline,
    presence.compactBar,
    presence.doNotDisturb,
    presence.hudMemoryMode,
    presence.notificationLevel,
    presence.paused,
    presence.showAvatar,
  ]);

  useEffect(() => {
    const release = () => {
      // When Wails HUD hibernates in on-demand mode, the Go tray watcher keeps the hub lease alive.
      if (isDesktopShell() && presenceRef.current.hudMemoryMode === 'ondemand') {
        return;
      }
      void reportNexHubStatus({ ...presenceRef.current, paused: true }, true, true);
    };
    window.addEventListener('pagehide', release);
    window.addEventListener('beforeunload', release);
    return () => {
      window.removeEventListener('pagehide', release);
      window.removeEventListener('beforeunload', release);
    };
  }, []);

  useEffect(() => {
    if (presence.paused) return;
    const baseMs = Math.min(hudState?.system.cache_ttl_millis || 8_000, 8_000);
    const intervalMs = backoffMs > 0 ? Math.max(backoffMs, 2000) : baseMs;
    let timer: number;
    function schedule(delay: number) {
      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        if (document.visibilityState === 'visible') void pollHud();
        schedule(intervalMs);
      }, delay);
    }
    // Network hints alone cannot tell us whether the local Core is reachable.
    // Coalesce wake-up signals and use only the existing read-only poll.
    const refresh = () => {
      if (document.visibilityState === 'visible') schedule(50);
    };
    schedule(intervalMs);
    window.addEventListener('online', refresh);
    window.addEventListener('offline', refresh);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('online', refresh);
      window.removeEventListener('offline', refresh);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [backoffMs, hudState?.system.cache_ttl_millis, pollHud, presence.paused]);

  const setPanelVisibility = useCallback((nextOpen: boolean, tab?: NexV2TabId) => {
    if (tab) {
      userSelectedTabRef.current = true;
      setActiveTab(tab);
    } else if (nextOpen && !userSelectedTabRef.current) {
      setActiveTab(resolveDefaultNexV2Tab(hudStateRef.current));
    }
    setPanelOpen((prev) => {
      if (prev === nextOpen) return prev;
      toggleCountRef.current += 1;
      if (nextOpen && typeof performance !== 'undefined') {
        openStartRef.current = performance.now();
        previousFocusRef.current =
          typeof document !== 'undefined' ? (document.activeElement as HTMLElement | null) : null;
      } else if (!nextOpen && previousFocusRef.current) {
        const returnTo = previousFocusRef.current;
        previousFocusRef.current = null;
        window.setTimeout(() => returnTo.focus(), 0);
      }
      return nextOpen;
    });
    void updateNexV2PanelOpen(nextOpen);
  }, []);

  const setSettingsVisibility = useCallback((nextOpen: boolean) => {
    if (nextOpen && document.activeElement instanceof HTMLElement) {
      settingsTriggerRef.current = document.activeElement;
    }
    setSettingsOpen(nextOpen);
    void updateNexV2SettingsOpen(nextOpen);
  }, []);

  useNexShellSync((shell) => {
    setPresence(shell.state);
    if (shell.panelOpen !== panelOpen) setPanelVisibility(shell.panelOpen);
    if (shell.settingsOpen !== settingsOpen) setSettingsVisibility(shell.settingsOpen);
  });

  useEffect(() => {
    if (settingsOpen) return;
    settingsTriggerRef.current?.focus();
    settingsTriggerRef.current = null;
  }, [settingsOpen]);

  useEffect(() => {
    if (panelOpen && !settingsOpen) setChunkLoaded(true);
    if (panelOpen && openStartRef.current !== null && typeof performance !== 'undefined') {
      const elapsed = Number((performance.now() - openStartRef.current).toFixed(2));
      openStartRef.current = null;
      if (coldOpenMsRef.current === null) {
        coldOpenMsRef.current = elapsed;
      } else {
        warmOpenMsRef.current = elapsed;
      }
    }
  }, [panelOpen, settingsOpen]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (settingsOpen && event.key === 'Escape' && !event.defaultPrevented) {
        event.preventDefault();
        setSettingsVisibility(false);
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
  }, [panelOpen, presence.hotkey, setPanelVisibility, settingsOpen, setSettingsVisibility]);

  const mood = useMemo(() => deriveNexV2Mood(hudState, offline), [hudState, offline]);
  const presetPx = presetSizePixels(presence.placement.presetId);
  const attentionCount = useMemo(() => countAttentionItems(hudState), [hudState]);
  const criticalAttention = useMemo(() => hasCriticalAttention(hudState), [hudState]);

  const { alert: rawTopAlert, totalPending: pendingBubbleCount } = useMemo(
    () =>
      resolveTopNexBubbleAlert(
        hudState,
        dismissedAlerts,
        {
          missionNeedsUserFallback: t('nexV2.missionNeedsUserBadge'),
        },
        presence.notificationLevel,
      ),
    [dismissedAlerts, hudState, presence.notificationLevel, t],
  );

  const topAlert = useMemo(() => {
    if (!rawTopAlert) return null;
    const isCritical = (rawTopAlert.severity || '').toUpperCase() === 'CRITICAL';
    if (
      !isCritical &&
      presence.notificationCooldownSec > 0 &&
      Date.now() < cooldownUntilRef.current
    ) {
      return null;
    }
    return rawTopAlert;
  }, [presence.notificationCooldownSec, rawTopAlert]);

  useEffect(() => {
    if (typeof window !== 'undefined') {
      window.__nexV2PresenceMetrics = {
        panelOpen,
        panelOpenColdMs: coldOpenMsRef.current,
        panelOpenWarmMs: warmOpenMsRef.current,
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
    }
  }, [
    activeTab,
    backoffMs,
    chunkLoaded,
    eventRevision,
    modelWatch?.freshness,
    mood,
    offline,
    panelOpen,
    presence.compactBar,
    presence.doNotDisturb,
    presence.privacyMode,
    presence.showAvatar,
    settingsOpen,
  ]);

  const showCompactBar = presence.compactBar || !presence.showAvatar;
  const hasCollapsedOverlay =
    !panelOpen &&
    !settingsOpen &&
    presence.showAvatar &&
    (offline || Boolean(topAlert && !presence.doNotDisturb));

  useEffect(() => {
    void updateNexV2OverlayVisible(hasCollapsedOverlay);
  }, [hasCollapsedOverlay]);

  const isAvatarOnly =
    presence.showAvatar && !showCompactBar && !panelOpen && !settingsOpen && !hasCollapsedOverlay;
  const isCompactBarOnly =
    !presence.showAvatar && showCompactBar && !panelOpen && !settingsOpen && !hasCollapsedOverlay;

  const shellClassName = isAvatarOnly
    ? `${styles.shell} ${styles.shellAvatarOnly}`
    : isCompactBarOnly
      ? `${styles.shell} ${styles.shellCompactBarOnly}`
      : styles.shell;

  const showAvatarControls = !panelOpen && !settingsOpen;

  return (
    <main className={shellClassName} aria-label={t('nexV2.presenceShellLabel')} data-nex-presence>
      {offline && !panelOpen && !settingsOpen && presence.showAvatar && (
        <section className={styles.offlineBanner} role="alert" data-nex-offline-banner>
          <strong>{t('nexV2.offlineBannerTitle')}</strong>
          <p className={styles.offlineBody}>{t('nexV2.offlineBannerBody')}</p>
          <div className={styles.offlineActions}>
            <button
              type="button"
              className={styles.offlineRetryBtn}
              data-nex-offline-retry
              onClick={() => {
                void ensureNexCoreConnection().then(() => pollHud());
              }}
            >
              {t('nexV2.offlineRetryBtn')}
            </button>
          </div>
        </section>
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
            onSelectTab={(tab) => {
              userSelectedTabRef.current = true;
              setActiveTab(tab);
            }}
            onClose={() => setPanelVisibility(false)}
            onOpenSettings={() => setSettingsVisibility(true)}
            onAckAlert={(fp) => void ackCapacityAlert(fp).then(() => pollHud())}
            onSnoozeAlert={(fp) => void snoozeCapacityAlert(fp, 30).then(() => pollHud())}
            onSendingChange={setChatThinking}
            onReplyResolved={() => setChatResolvedTick((count) => count + 1)}
            onCoreReconnected={() => void pollHud()}
            onOpenWorkspaceChat={handleOpenWorkspaceChat}
          />
        </Suspense>
      )}

      <NexSettingsDrawer
        open={settingsOpen}
        canGoBack={panelOpen}
        state={presence}
        capabilities={capabilities}
        onClose={() => setSettingsVisibility(false)}
        onPresetChange={(presetId: NexV2PresetId) =>
          void updateNexV2Preset(presetId, presence).then(setPresence)
        }
        onDisplayModeChange={(showAvatar, compactBar) =>
          void updateNexV2DisplayMode(showAvatar, compactBar, presence).then(setPresence)
        }
        onToggleShowAvatar={(visible) =>
          void updateNexV2ShowAvatar(visible, presence).then(setPresence)
        }
        onToggleCompactBar={(enabled) =>
          void updateNexV2CompactBar(enabled, presence).then(setPresence)
        }
        onToggleAlwaysOnTop={(enabled) =>
          void updateNexV2AlwaysOnTop(enabled, presence).then(setPresence)
        }
        onToggleDoNotDisturb={(enabled) =>
          void updateNexV2DoNotDisturb(enabled, presence).then(setPresence)
        }
        onTogglePrivacyMode={(enabled) =>
          void updateNexV2PrivacyMode(enabled, presence).then(setPresence)
        }
        onTogglePaused={(paused) => void updateNexV2Paused(paused, presence).then(setPresence)}
        onToggleReducedMotion={(enabled) =>
          void updateNexV2ReducedMotion(enabled, presence).then(setPresence)
        }
        onNotificationLevelChange={(level) =>
          void updateNexV2NotificationLevel(level, presence).then(setPresence)
        }
        onNotificationCooldownChange={(seconds) =>
          void updateNexV2NotificationCooldown(seconds, presence).then(setPresence)
        }
        onToggleHudMemoryMode={(onDemand) =>
          void updateNexV2HudMemoryMode(onDemand ? 'ondemand' : 'persistent', presence).then(
            setPresence,
          )
        }
      />

      <NexNotificationBubble
        alert={topAlert}
        pendingCount={pendingBubbleCount}
        doNotDisturb={presence.doNotDisturb}
        privacyMode={presence.privacyMode}
        panelOpen={panelOpen || settingsOpen || !presence.showAvatar}
        offline={offline}
        onDismiss={(fp) => {
          if (presence.notificationCooldownSec > 0) {
            cooldownUntilRef.current = Date.now() + presence.notificationCooldownSec * 1000;
          }
          persistDismissedNexV2Alert(fp);
          setDismissedAlerts((prev) => ({ ...prev, [fp]: true }));
        }}
        onOpenAttention={() => setPanelVisibility(true, 'attention')}
      />

      {showCompactBar && (
        <NexCompactBar
          mood={mood}
          hudState={hudState}
          offline={offline}
          doNotDisturb={presence.doNotDisturb}
          panelOpen={panelOpen}
          onTogglePanel={() => setPanelVisibility(!panelOpen)}
          onOpenAttention={() => setPanelVisibility(true, 'attention')}
          onOpenSettings={() => setSettingsVisibility(!settingsOpen)}
        />
      )}

      {presence.showAvatar && (
        <div className={styles.avatarRow}>
          {showAvatarControls && attentionCount > 0 && !presence.doNotDisturb && (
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
            presetSizePx={presetPx}
            thinkingActive={chatThinking}
            resolvedSignal={chatResolvedTick}
            onActivate={() => setPanelVisibility(!panelOpen)}
          />
          {!showCompactBar && showAvatarControls && (
            <button
              type="button"
              className={styles.quickSettingsBtn}
              aria-label={t('nexV2.openSettingsLabel')}
              data-nex-quick-settings
              onClick={() => setSettingsVisibility(true)}
            >
              <Settings size={12} aria-hidden="true" />
            </button>
          )}
        </div>
      )}
    </main>
  );
};
