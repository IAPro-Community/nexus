import React, { useCallback, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import {
  AlertTriangle,
  CheckCircle2,
  ClipboardList,
  Radio,
  Terminal,
  X,
  XCircle,
} from 'lucide-react';
import type { AttentionItem, EventRecord, RuntimeSession } from '../types';
import { api } from '../api';
import { nexus } from '../nexus/api';
import { useVisibilityInterval } from '../lib/useVisibilityInterval';
import { sanitizeAttentionText } from '../components/attentionText';
import { Button, IconButton } from '../design-system';
import { ContextDrawer } from '../design-system/primitives/ContextDrawer';
import { buildAttentionRadar, type RadarRuntimeItem } from '../app/attentionRadarModel';
import type { FocusQueueItem } from '../app/focusQueueModel';
import { FocusQueueSection } from './FocusQueueSection';
import { FeatureTour } from '../features/work/FeatureTour';
import {
  capacityAlertFromEvent,
  notificationFromQuotaEvent,
  isAgentQuestion,
  notificationFromRuntime,
  type InAppNotification,
  type InAppNotificationAction,
} from './inAppNotificationModel';
import { MissionAttentionPanel } from './MissionAttentionPanel';
import { useNexHubStatus } from './nexHubRouting';
import { useOptionalFeatures } from '../app/composerFlowFlag';

const DISMISS_AFTER_MS = 7_000;
const DISMISS_INFO_MS = 5_000;

export type NoticePlacement =
  'below-topbar' | 'below-terminal-header' | 'below-chat-bar' | 'above-tabs';

export const InAppNotificationCenter: React.FC<{
  runtimes: RuntimeSession[];
  events?: EventRecord[];
  focusedProjectId?: string;
  /** The page already lists this question: keep it in the history, without a toast. */
  isQuestionOnPage?: (runtimeId: string) => boolean;
  /** A phone page that is a list: its header has the controls, its end scrolls. */
  aboveTabs?: boolean;
  /** Explicit placement that keeps transient notices clear of headers, Send and tabs. */
  placement?: NoticePlacement;
  drawerOpen?: boolean;
  onCloseDrawer?: () => void;
  onFocusRuntime: (runtimeId: string) => void;
  onFocusAttention?: (item: RadarRuntimeItem) => void;
  onOpenMission?: (item: AttentionItem) => void;
  onAttentionCountChange?: (count: number) => void;
}> = ({
  runtimes,
  events,
  focusedProjectId,
  isQuestionOnPage,
  aboveTabs = false,
  placement,
  drawerOpen = false,
  onCloseDrawer,
  onFocusRuntime,
  onFocusAttention,
  onOpenMission,
  onAttentionCountChange,
}) => {
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  const nexHubStatus = useNexHubStatus();
  const { t } = useTranslation();
  const [notifications, setNotifications] = useState<InAppNotification[]>([]);
  const [history, setHistory] = useState<InAppNotification[]>([]);
  const [activeTab, setActiveTab] = useState<'missions' | 'radar' | 'notifications'>(
    COMPOSER_FLOW_ENABLED ? 'missions' : 'radar',
  );
  const [actionLoadingId, setActionLoadingId] = useState<string | null>(null);
  const [attentionNeedsCount, setAttentionNeedsCount] = useState(0);
  useEffect(() => {
    if (!COMPOSER_FLOW_ENABLED) {
      setActiveTab((tab) => (tab === 'missions' ? 'radar' : tab));
      setAttentionNeedsCount(0);
    }
  }, [COMPOSER_FLOW_ENABLED]);
  const observed = useRef(new Set<string>());
  const initialized = useRef(false);

  const loadNeedsCount = useCallback(() => {
    if (!COMPOSER_FLOW_ENABLED) return;
    void nexus
      .getAttention()
      .then((group) => {
        const count = Number.isFinite(group.total_needs) ? group.total_needs : 0;
        setAttentionNeedsCount(count);
        onAttentionCountChange?.(count);
      })
      .catch(() => undefined);
  }, [onAttentionCountChange, COMPOSER_FLOW_ENABLED]);

  useEffect(() => {
    if (!COMPOSER_FLOW_ENABLED) return;
    loadNeedsCount();
    window.addEventListener('focus', loadNeedsCount);
    return () => {
      window.removeEventListener('focus', loadNeedsCount);
    };
  }, [loadNeedsCount, COMPOSER_FLOW_ENABLED]);

  useVisibilityInterval(loadNeedsCount, COMPOSER_FLOW_ENABLED ? 30_000 : null, {
    refreshOnVisible: true,
  });

  const handleExecuteAction = async (action: InAppNotificationAction, notifId: string) => {
    if (!action.sourceRuntimeId) {
      dismiss(notifId);
      return;
    }
    setActionLoadingId(notifId);
    try {
      let newSession: RuntimeSession;
      if (action.type === 'account_handoff') {
        newSession = await api.accountHandoff(
          action.sourceRuntimeId,
          `${action.targetProvider}:${action.targetProfile}`,
        );
      } else {
        newSession = await api.contextContinue(
          action.sourceRuntimeId,
          action.targetProvider,
          action.targetProfile,
        );
      }
      dismiss(notifId);
      if (newSession?.runtime_id) {
        onFocusRuntime(newSession.runtime_id);
      }
    } catch (err) {
      console.error('Failed to execute failover handoff:', err);
    } finally {
      setActionLoadingId(null);
    }
  };

  useEffect(() => {
    const scoped = focusedProjectId
      ? runtimes.filter((runtime) => runtime.project_id === focusedProjectId)
      : [];
    const runtimeNotifs = scoped
      .filter(
        (runtime) => (runtime.provider_id || runtime.provider || '').toLowerCase() !== 'shell',
      )
      .map(notificationFromRuntime)
      .filter((notification): notification is InAppNotification => notification !== null);

    const quotaNotifs = (events || [])
      .map(
        (event) =>
          capacityAlertFromEvent(event, {
            lowTitle: (provider, remaining) =>
              t('attention.capacityLow', { provider, remaining, defaultValue: '' }) ||
              `Consumo de quota: ${provider} (${remaining})`,
            exhaustedTitle: (provider) =>
              t('attention.capacityExhausted', { provider, defaultValue: '' }) ||
              `Quota esgotada: ${provider}`,
            recoveredTitle: (provider) =>
              t('attention.capacityRecovered', { provider, defaultValue: '' }) ||
              `Quota recuperada: ${provider}`,
            stateLabel: (state) => t(`attention.capacityState_${state}`, { defaultValue: state }),
            resetLabel: (reset) =>
              t('attention.capacityReset', { reset, defaultValue: '' }) || `reset ${reset}`,
            freshnessLabel: (age) =>
              t('attention.capacityFreshness', { age, defaultValue: '' }) ||
              `Última leitura: ${age}`,
            recommendationLabel: (name, reason) =>
              t('attention.capacityRecommendation', { name, reason, defaultValue: '' }) ||
              (reason ? `Recomendado: ${name} — ${reason}` : `Recomendado: ${name}`),
          }) ||
          notificationFromQuotaEvent(event, {
            degradedTitle: t('attention.quotaMonitorDegraded'),
            degradedMessage: (reason) => t('attention.quotaMonitorDegradedMessage', { reason }),
          }),
      )
      .filter((notification): notification is InAppNotification => notification !== null);

    const next = [...quotaNotifs, ...runtimeNotifs];

    if (!initialized.current) {
      next.forEach((notification) => observed.current.add(notification.id));
      initialized.current = true;
      setHistory(next);
      return;
    }

    const fresh = next.filter((notification) => !observed.current.has(notification.id));
    if (fresh.length === 0) return;
    fresh.forEach((notification) => observed.current.add(notification.id));
    if (!nexHubStatus.active) {
      setNotifications((current) => [...fresh, ...current].slice(0, 3));
    }
    setHistory((current) => [...fresh, ...current].slice(0, 30));
  }, [runtimes, events, focusedProjectId, t, nexHubStatus.active]);

  useEffect(() => {
    if (nexHubStatus.active) {
      setNotifications([]);
    }
  }, [nexHubStatus.active]);

  useEffect(() => {
    if (notifications.length === 0) return;
    const oldest = notifications[notifications.length - 1];
    const delay = oldest?.tone === 'success' && !oldest.action ? DISMISS_INFO_MS : DISMISS_AFTER_MS;
    const timer = window.setTimeout(
      () => setNotifications((current) => current.slice(0, -1)),
      delay,
    );
    return () => window.clearTimeout(timer);
  }, [notifications]);

  const dismiss = (id: string) =>
    setNotifications((current) => current.filter((notification) => notification.id !== id));

  const resolvedPlacement: NoticePlacement =
    placement ?? (aboveTabs ? 'above-tabs' : 'below-topbar');

  const toasts = notifications.filter(
    (notification) =>
      !(isAgentQuestion(notification) && isQuestionOnPage?.(notification.runtimeId ?? '')),
  );
  const radarGroups = buildAttentionRadar(runtimes);
  const totalNeeds = radarGroups.reduce((sum, group) => sum + group.needsUserCount, 0);

  return (
    <>
      {/* Transient Toasts */}
      {toasts.length > 0 &&
        createPortal(
          <section
            className="nx-notification-center"
            data-above-tabs={resolvedPlacement === 'above-tabs' || undefined}
            data-placement={resolvedPlacement}
            role="region"
            aria-label={t('notifications.recent', 'Notificações recentes')}
            aria-live="polite"
          >
            {toasts.map((notification) => (
              <div
                className="nx-notification-toast"
                data-tone={notification.tone}
                key={notification.id}
                role="status"
              >
                {notification.tone === 'success' ? (
                  <CheckCircle2 size={18} />
                ) : notification.tone === 'warning' ? (
                  <AlertTriangle size={18} />
                ) : (
                  <XCircle size={18} />
                )}
                <div className="nx-notification-toast__body">
                  <strong>{notification.title}</strong>
                  <span>
                    {sanitizeAttentionText(notification.projectName, 'Projeto')} ·{' '}
                    {sanitizeAttentionText(notification.message, 'Sem detalhes adicionais.')}
                  </span>
                </div>
                {notification.action && notification.action.sourceRuntimeId && (
                  <Button
                    size="sm"
                    tone="brand"
                    disabled={actionLoadingId === notification.id}
                    onClick={() => void handleExecuteAction(notification.action!, notification.id)}
                  >
                    {actionLoadingId === notification.id
                      ? t('legacy.executingHandoff', 'Realizando Handoff...')
                      : notification.action.label}
                  </Button>
                )}
                {notification.runtimeId && (
                  <IconButton
                    label={t('notifications.openTerminal', 'Abrir terminal')}
                    onClick={() => onFocusRuntime(notification.runtimeId!)}
                  >
                    <Terminal size={15} />
                  </IconButton>
                )}
                <IconButton
                  label={t('notifications.dismiss', 'Fechar notificação')}
                  onClick={() => dismiss(notification.id)}
                >
                  <X size={15} />
                </IconButton>
              </div>
            ))}
          </section>,
          document.body,
        )}

      {/* Drawer: Central de Notificações & Radar de Atenção */}
      {drawerOpen && onCloseDrawer && (
        <ContextDrawer
          open={drawerOpen}
          onClose={onCloseDrawer}
          title={t('notifications.title', { defaultValue: 'Attention & Notifications Center' })}
          description={t('notifications.description', {
            defaultValue: 'Real-time radar of terminals and system alert history',
          })}
          width={440}
        >
          <div className="nx-notification-drawer" data-feature-tour-scope>
            {/* Tabs */}
            <div className="nx-notification-drawer__tabs" role="tablist">
              {COMPOSER_FLOW_ENABLED && (
                <button
                  type="button"
                  role="tab"
                  aria-selected={activeTab === 'missions'}
                  className={`nx-notification-drawer__tab ${activeTab === 'missions' ? 'nx-notification-drawer__tab--active' : ''}`}
                  onClick={() => setActiveTab('missions')}
                >
                  <ClipboardList size={13} />
                  <span>{t('notifications.missionAttentionTab')}</span>
                  {attentionNeedsCount > 0 && (
                    <span className="nx-notification-drawer__badge">{attentionNeedsCount}</span>
                  )}
                </button>
              )}
              <button
                type="button"
                role="tab"
                aria-selected={activeTab === 'radar'}
                className={`nx-notification-drawer__tab ${activeTab === 'radar' ? 'nx-notification-drawer__tab--active' : ''}`}
                onClick={() => setActiveTab('radar')}
              >
                <Radio size={13} />
                <span>{t('notifications.radarTab', { defaultValue: 'Attention Radar' })}</span>
                {totalNeeds > 0 && (
                  <span className="nx-notification-drawer__badge">{totalNeeds}</span>
                )}
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={activeTab === 'notifications'}
                className={`nx-notification-drawer__tab ${activeTab === 'notifications' ? 'nx-notification-drawer__tab--active' : ''}`}
                onClick={() => setActiveTab('notifications')}
              >
                <span>
                  {t('notifications.notificationsTab', { defaultValue: 'Notifications' })} (
                  {history.length})
                </span>
              </button>
            </div>

            {COMPOSER_FLOW_ENABLED && activeTab === 'missions' && (
              <div className="nx-notification-drawer__panel">
                <MissionAttentionPanel
                  onOpenMission={(item) => {
                    onCloseDrawer();
                    onOpenMission?.(item);
                  }}
                />
              </div>
            )}

            {/* Radar Panel */}
            {activeTab === 'radar' && (
              <div className="nx-notification-drawer__panel">
                <FocusQueueSection
                  runtimes={runtimes}
                  onFocus={(item: FocusQueueItem) => {
                    onCloseDrawer();
                    const radarItem: RadarRuntimeItem = {
                      runtimeId: item.runtimeId,
                      agentId: item.agentId,
                      projectId: item.projectId,
                      projectName: item.projectName,
                      title: item.title,
                      badge: item.severity,
                      context: item.context,
                      fingerprint: item.fingerprint,
                      promptKind: item.promptKind,
                    };
                    if (onFocusAttention) onFocusAttention(radarItem);
                    else onFocusRuntime(item.runtimeId);
                  }}
                />
                {radarGroups.length === 0 ? (
                  <div className="nx-notification-drawer__empty">
                    <Radio size={24} />
                    <p>
                      {t('notifications.noRuntimesRunning', {
                        defaultValue: 'No terminals or agents running at the moment.',
                      })}
                    </p>
                  </div>
                ) : (
                  radarGroups.map((group) => (
                    <section key={group.projectId} className="nx-attention-radar__group">
                      <header>
                        <strong>{group.projectName}</strong>
                        {group.projectId === focusedProjectId && (
                          <span>{t('common.current', { defaultValue: 'current' })}</span>
                        )}
                      </header>
                      <ul>
                        {group.items.map((item) => {
                          const label = sanitizeAttentionText(
                            item.context || item.title,
                            item.title,
                          );
                          return (
                            <li key={item.runtimeId}>
                              <button
                                type="button"
                                className="nx-attention-radar__item"
                                data-badge={item.badge}
                                data-runtime-id={item.runtimeId}
                                onClick={() => {
                                  onCloseDrawer();
                                  if (onFocusAttention) onFocusAttention(item);
                                  else onFocusRuntime(item.runtimeId);
                                }}
                                title={label}
                              >
                                <span className="nx-attention-radar__badge" data-badge={item.badge}>
                                  {item.badge === 'needs_user' ? (
                                    <AlertTriangle size={12} />
                                  ) : item.badge === 'error' ? (
                                    <AlertTriangle size={12} />
                                  ) : item.badge === 'completed' ? (
                                    <CheckCircle2 size={12} />
                                  ) : (
                                    <Radio size={12} />
                                  )}
                                  {t(`notifications.radarState.${item.badge}`, {
                                    defaultValue: item.badge,
                                  })}
                                </span>
                                <span className="nx-attention-radar__title">{label}</span>
                              </button>
                            </li>
                          );
                        })}
                      </ul>
                    </section>
                  ))
                )}
              </div>
            )}

            {/* History Panel */}
            {activeTab === 'notifications' && (
              <div className="nx-notification-drawer__panel">
                {history.length === 0 ? (
                  <div className="nx-notification-drawer__empty">
                    <p>
                      {t('notifications.noNotifications', {
                        defaultValue: 'No notifications recorded in this session.',
                      })}
                    </p>
                  </div>
                ) : (
                  history.map((notif) => (
                    <article
                      key={notif.id}
                      className="nx-notification-drawer__item"
                      data-tone={notif.tone}
                    >
                      <div className="nx-notification-drawer__item-main">
                        <div className="nx-notification-drawer__item-header">
                          <strong>{notif.title}</strong>
                          <small>{notif.projectName}</small>
                        </div>
                        <p>{notif.message}</p>
                      </div>
                      {notif.action && notif.action.sourceRuntimeId && (
                        <Button
                          size="sm"
                          tone="brand"
                          disabled={actionLoadingId === notif.id}
                          onClick={() => {
                            onCloseDrawer?.();
                            void handleExecuteAction(notif.action!, notif.id);
                          }}
                        >
                          {actionLoadingId === notif.id
                            ? t('legacy.executingHandoff', 'Realizando Handoff...')
                            : notif.action.label}
                        </Button>
                      )}
                      {notif.runtimeId && (
                        <IconButton
                          label={t('notifications.openTerminal', 'Abrir terminal')}
                          onClick={() => {
                            onCloseDrawer();
                            onFocusRuntime(notif.runtimeId!);
                          }}
                        >
                          <Terminal size={14} />
                        </IconButton>
                      )}
                    </article>
                  ))
                )}
              </div>
            )}

            {focusedProjectId && (
              <FeatureTour projectId={focusedProjectId} surface="notifications" compact />
            )}
          </div>
        </ContextDrawer>
      )}
    </>
  );
};
