import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NexusRequestError } from '../../api';
import { formatLocaleTime } from '../../lib/localeDate';
import {
  Activity,
  CheckCircle2,
  Clock,
  HelpCircle,
  KeyRound,
  Link2,
  LogOut,
  MoreVertical,
  Plus,
  RefreshCw,
  ShieldAlert,
  Star,
  Terminal,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import {
  Badge,
  Button,
  ConfirmDialog,
  DropdownMenu,
  IconButton,
  Progress,
} from '../../design-system';
import { translateStatus } from '../../i18n';
import type { CapacityResourceStatus, ProviderAccount } from '../../types';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import {
  accountQuotaState,
  capabilityLabelKey,
  displayLabelKey,
  formatResetDescription,
  getQuotaProgressTone,
  groupHasCapacity,
  isAccountAuthRequired,
  isQuotaObservationCurrent,
  projectUsageWindow,
  relativeAge,
  type UsageWindowState,
  windowDurationMinutes,
  windowKindLabelKey,
  windowResetsSoon,
} from './usageModel';
import { capacityProjection } from './capacityProjectionModel';
import styles from './UsageAccountCard.module.scss';

const healthTone = (health: string) =>
  health === 'healthy'
    ? 'success'
    : health === 'degraded'
      ? 'warning'
      : health === 'unhealthy'
        ? 'danger'
        : 'default';

const quotaTone = (state: string) =>
  state === 'confirmed' ? 'success' : state === 'stale' ? 'warning' : 'danger';

// A window without a measured percentage must say why instead of drawing an
// invented bar: only `measured` windows reach the Progress primitive.
const WINDOW_STATE_LABEL_KEY: Record<Exclude<UsageWindowState, 'measured'>, string> = {
  unlimited: 'usage.windowState.unlimited',
  limited: 'usage.windowState.limited',
  unmeasured: 'usage.windowState.unmeasured',
  expired: 'usage.windowState.expired',
};

export interface UsageAccountCardProps {
  account: ProviderAccount;
  canControl?: boolean;
  now?: number;
  isRecommended?: boolean;
  monitorState?: CapacityResourceStatus | null;
  onRefreshNeeded: () => Promise<void>;
  onCapacityChange?: () => void;
  onRequestLogin: (account: ProviderAccount) => void;
  onRequestExplain: () => void;
  onOpenTerminal?: (provider: string, profile: string) => void;
  onAddProfile?: (provider: string) => void;
}

const monitorTone = (state: string) =>
  state === 'HEALTHY' || state === 'RECOVERED'
    ? 'success'
    : state === 'WARNING'
      ? 'warning'
      : state === 'CRITICAL' || state === 'EXHAUSTED'
        ? 'danger'
        : 'default';

const monitoringErrorKey = (error: unknown): string => {
  if (!(error instanceof NexusRequestError)) {
    return error instanceof TypeError
      ? 'usage.monitoring.networkFailure'
      : 'usage.monitoring.genericFailure';
  }

  switch (error.code?.toLowerCase()) {
    case 'monitoring_policy_conflict':
    case 'profile_busy':
      return 'usage.monitoring.conflict';
    case 'admission_unavailable':
      return 'usage.monitoring.unavailable';
    case 'profile_not_found':
      return 'usage.monitoring.profileNotFound';
    case 'authentication_required':
    case 'controller_required':
      return 'usage.monitoring.forbidden';
  }

  switch (error.status) {
    case 401:
    case 403:
      return 'usage.monitoring.forbidden';
    case 404:
      return 'usage.monitoring.profileNotFound';
    case 409:
      return 'usage.monitoring.conflict';
    case 503:
      return 'usage.monitoring.unavailable';
    default:
      return 'usage.monitoring.genericFailure';
  }
};

export const UsageAccountCard: React.FC<UsageAccountCardProps> = ({
  account,
  canControl = false,
  now,
  isRecommended,
  monitorState,
  onRefreshNeeded,
  onCapacityChange,
  onRequestLogin,
  onRequestExplain,
  onOpenTerminal,
  onAddProfile,
}) => {
  const nowMs = now ?? Date.now();
  const projection = capacityProjection(monitorState, nowMs);
  const { t, i18n } = useTranslation();
  const [refreshing, setRefreshing] = useState(false);
  const [confirmRemove, setConfirmRemove] = useState(false);
  const [confirmAllowExecution, setConfirmAllowExecution] = useState(false);
  const [monitoringBusy, setMonitoringBusy] = useState(false);
  const [acking, setAcking] = useState(false);
  const dateTime = new Intl.DateTimeFormat(i18n.language, {
    dateStyle: 'short',
    timeStyle: 'short',
  });
  const qv = account.quota_view;
  const groups = asArray<
    NonNullable<NonNullable<ProviderAccount['quota_view']>['model_groups']>[number]
  >(qv?.model_groups);
  const multi = groups.length > 1;
  const quotaState = accountQuotaState(account, nowMs);
  const authRequired = isAccountAuthRequired(account);
  const capabilities = Object.entries(account.capabilities || {})
    .filter(([, value]) => value && value !== 'false')
    .slice(0, 5);

  const planKey = displayLabelKey(qv?.plan);
  const linkedFromHost = account.auth_source?.origin === 'host';
  const linkedFromHostHint = t(
    'usage.linkedFromHostHint',
    'Esta conta usa o login do terminal (Codex CLI) já autenticado neste computador.',
  );
  const age = relativeAge(qv?.fetched_at, now);
  const statusLabel = translateStatus(qv?.status || 'UNKNOWN');
  const freshness = age
    ? t(`usage.freshness.${age.unit}`, { status: statusLabel, count: age.count })
    : statusLabel;

  const handleRefreshAccount = async () => {
    setRefreshing(true);
    try {
      await nexus.refreshResources(account.provider, account.profile);
      await onRefreshNeeded();
      toast.success(t('usage.refreshSuccess', 'Cota atualizada com sucesso'));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setRefreshing(false);
    }
  };

  const handleAckMonitor = async () => {
    if (!monitorState?.fingerprint) return;
    setAcking(true);
    try {
      await nexus.ackCapacityAlert(monitorState.fingerprint);
      toast.success(t('settings.capacityAcked', 'Acknowledged'));
      onCapacityChange?.();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setAcking(false);
    }
  };

  const handleMakeDefault = async () => {
    try {
      await nexus.setDefaultProfile(account.provider, account.profile);
      await onRefreshNeeded();
      toast.success(
        t('usage.makeDefaultSuccess', { name: account.profile, provider: account.provider }),
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleLogout = async () => {
    try {
      const result = await nexus.logoutProfile(account.provider, account.profile);
      await onRefreshNeeded();
      // The backend reports partial failure (provider-side logout failed) —
      // claiming success would leave the user believing credentials were
      // revoked when they are still active.
      if (result && result.status === 'partial') {
        toast.warning(
          t('usage.logoutPartial', {
            error: result.error || t('usage.logoutPartialGeneric'),
          }),
        );
      } else {
        toast.success(t('usage.logoutSuccess'));
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleRemoveProfile = async () => {
    try {
      await nexus.deleteProfile(account.provider, account.profile);
      await onRefreshNeeded();
      toast.success(t('common.deleted', 'Perfil removido com sucesso'));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setConfirmRemove(false);
    }
  };

  const handleMonitoringPolicyChange = async (enabled: boolean) => {
    if (!canControl || monitoringBusy) return;
    setMonitoringBusy(true);
    try {
      try {
        await nexus.setProfileMonitoringPolicy(
          account.provider,
          account.profile,
          enabled,
          account.monitoring_revision ?? 0,
        );
      } catch (err) {
        try {
          await onRefreshNeeded();
        } catch {
          // Keep the localized policy error when the refresh also fails.
        }
        toast.error(
          t('usage.monitoring.updateFailed', {
            error: t(monitoringErrorKey(err)),
          }),
        );
        return;
      }

      toast.success(
        enabled
          ? t('usage.monitoring.reserveSuccess')
          : t('usage.monitoring.allowExecutionSuccess'),
      );
      try {
        await onRefreshNeeded();
      } catch {
        toast.warning(t('usage.monitoring.refreshFailed'));
      }
    } finally {
      setMonitoringBusy(false);
    }
  };

  const handleTerminalLaunch = () => {
    if (onOpenTerminal) {
      onOpenTerminal(account.provider, account.profile);
    } else {
      window.dispatchEvent(
        new CustomEvent('nexus:terminal-launch', {
          detail: {
            provider: account.provider,
            profile: account.profile,
            args: [],
            title: `${account.provider} · ${account.profile}`,
          },
        }),
      );
    }
  };

  return (
    <>
      <article
        className={styles.card}
        data-quota-state={quotaState}
        data-available={account.available}
        data-recommended={isRecommended ? 'true' : 'false'}
      >
        <header className={styles.header}>
          <div className={styles.headerLeft}>
            <span className={styles.icon} aria-hidden="true">
              {account.rate_limited ? <ShieldAlert size={18} /> : <Activity size={18} />}
            </span>
            <div className={styles.titleBlock}>
              <div className={styles.titleRow}>
                <span className={styles.accountName}>
                  {account.display_name || `${account.provider} (${account.profile})`}
                </span>
                {account.is_default ? (
                  <Badge tone="brand">
                    <Star size={10} style={{ marginRight: 3 }} />
                    {t('common.default', 'padrão')}
                  </Badge>
                ) : null}
                {isRecommended ? (
                  <Badge tone="brand">{t('usage.bestChoice', 'Melhor escolha')} #1</Badge>
                ) : null}
                <Badge tone={healthTone(account.health)}>{translateStatus(account.health)}</Badge>
                <Badge tone={quotaTone(quotaState)}>
                  {quotaState === 'confirmed'
                    ? t('resources.confirmed')
                    : quotaState === 'exhausted'
                      ? t('resources.exhausted')
                      : quotaState === 'blocked'
                        ? t('resources.rateLimited')
                        : quotaState === 'unauthenticated'
                          ? t('resources.reauthRequired')
                          : quotaState === 'stale'
                            ? t('resources.stale')
                            : t('resources.unknown')}
                </Badge>
                {account.quota_projection?.auxiliary_only ? (
                  <Badge tone="warning">
                    {t('usage.auxiliaryFallbackBadge', 'Fallback auxiliar')}
                  </Badge>
                ) : null}
                {account.quota_projection?.diagnostic_code ? (
                  <Badge tone="danger">{account.quota_projection.diagnostic_code}</Badge>
                ) : null}
                {account.monitoring_only ? (
                  <Badge tone="warning">{t('usage.monitoring.reservedBadge')}</Badge>
                ) : null}
                {linkedFromHost ? (
                  <span className={styles.linkedBadge} title={linkedFromHostHint}>
                    <Badge tone="info">
                      <Link2 size={10} className={styles.badgeIcon} />
                      {t('usage.linkedFromHost', 'conta do terminal')}
                    </Badge>
                  </span>
                ) : null}
              </div>

              <div className={styles.metaRow}>
                {qv?.plan ? <small>{planKey ? t(planKey) : qv.plan}</small> : null}
                {qv?.account ? <small>{qv.account}</small> : null}
                <small>
                  <Clock size={11} />
                  {freshness}
                </small>
                {account.cooldown_until ? (
                  <small className={styles.cooldown}>
                    {t('usage.cooldown')}: {formatLocaleTime(account.cooldown_until, i18n.language)}
                  </small>
                ) : null}
              </div>

              {account.account_warning === 'host_account_changed' ? (
                <p className={styles.accountWarning} role="status">
                  <ShieldAlert size={12} aria-hidden="true" />
                  {t(
                    'usage.hostAccountChanged',
                    'O login do terminal mudou de conta. Este perfil continua usando a conta vinculada; refaça o vínculo em Uso/Contas se quiser trocar.',
                  )}
                </p>
              ) : null}
            </div>
          </div>

          <DropdownMenu.Root>
            <DropdownMenu.Trigger asChild>
              <IconButton
                label={t('common.actions', 'Ações')}
                className={styles.menuButton}
                data-tour={canControl ? 'usage-monitoring-policy' : undefined}
              >
                <MoreVertical size={16} />
              </IconButton>
            </DropdownMenu.Trigger>
            <DropdownMenu.Portal>
              <DropdownMenu.Content className={styles.menuContent} side="bottom" align="end">
                {(account.available || account.authenticated) && !account.monitoring_only && (
                  <DropdownMenu.Item className={styles.menuItem} onClick={handleTerminalLaunch}>
                    <Terminal size={14} />
                    {t('usage.openTerminalCta')}
                  </DropdownMenu.Item>
                )}
                <DropdownMenu.Item
                  className={styles.menuItem}
                  onClick={() => void handleRefreshAccount()}
                >
                  <RefreshCw size={14} className={refreshing ? 'nx-spin' : ''} />
                  {t('usage.refreshAccountCta')}
                </DropdownMenu.Item>
                {(authRequired || account.provider?.toLowerCase() === 'opencode') && (
                  <DropdownMenu.Item
                    className={styles.menuItem}
                    onClick={() => onRequestLogin(account)}
                  >
                    <KeyRound size={14} />
                    {account.provider?.toLowerCase() === 'opencode'
                      ? t('usage.configProvidersCta', 'Gerenciar provedores')
                      : t('usage.loginCta')}
                  </DropdownMenu.Item>
                )}
                {!account.is_default && (
                  <DropdownMenu.Item
                    className={styles.menuItem}
                    onClick={() => void handleMakeDefault()}
                  >
                    <Star size={14} />
                    {t('usage.makeDefaultCta')}
                  </DropdownMenu.Item>
                )}
                <DropdownMenu.Item className={styles.menuItem} onClick={onRequestExplain}>
                  <HelpCircle size={14} />
                  {t('usage.explainSchedulerCta')}
                </DropdownMenu.Item>
                {canControl ? (
                  <DropdownMenu.Item
                    className={styles.menuItem}
                    disabled={monitoringBusy}
                    onClick={() => {
                      if (account.monitoring_only) setConfirmAllowExecution(true);
                      else void handleMonitoringPolicyChange(true);
                    }}
                  >
                    <ShieldAlert size={14} />
                    {account.monitoring_only
                      ? t('usage.monitoring.allowExecutionAction')
                      : t('usage.monitoring.reserveAction')}
                  </DropdownMenu.Item>
                ) : null}
                {onAddProfile && (
                  <DropdownMenu.Item
                    className={styles.menuItem}
                    onClick={() => onAddProfile(account.provider)}
                  >
                    <Plus size={14} />
                    {t('usage.addAnotherProfileCta', 'Adicionar outro perfil')}
                  </DropdownMenu.Item>
                )}
                <DropdownMenu.Separator className={styles.menuSeparator} />
                <DropdownMenu.Item
                  className={styles.menuItem}
                  data-danger="true"
                  onClick={() => void handleLogout()}
                >
                  <LogOut size={14} />
                  {t('usage.logoutCta')}
                </DropdownMenu.Item>
              </DropdownMenu.Content>
            </DropdownMenu.Portal>
          </DropdownMenu.Root>
        </header>

        {capabilities.length > 0 ? (
          <div className={styles.capsSection}>
            <span className={styles.capsLabel}>{t('usage.capabilitiesTitle')}</span>
            <div className={styles.capsList}>
              {capabilities.map(([key]) => (
                <span key={key} className={styles.capChip}>
                  {t(capabilityLabelKey(key), { defaultValue: key })}
                </span>
              ))}
            </div>
          </div>
        ) : null}

        <div className={styles.quota}>
          {monitorState && monitorState.state !== 'UNKNOWN' ? (
            <p className={styles.stateLine} data-state={monitorState.state.toLowerCase()}>
              <Badge tone={monitorTone(monitorState.state)}>
                {t(`attention.capacityState_${monitorState.state}`, {
                  defaultValue: monitorState.state,
                })}
              </Badge>
              {(() => {
                const moved = relativeAge(monitorState.transitioned_at, now);
                const stateLabel = t(`attention.capacityState_${monitorState.state}`, {
                  defaultValue: monitorState.state,
                });
                return moved
                  ? t(`usage.freshness.${moved.unit}`, {
                      status: stateLabel,
                      count: moved.count,
                    })
                  : stateLabel;
              })()}
              {monitorState.acked ? (
                <span>{t('settings.capacityAcked', 'Acknowledged')}</span>
              ) : monitorState.fingerprint ? (
                <Button size="sm" disabled={acking} onClick={() => void handleAckMonitor()}>
                  {t('settings.capacityAck', 'Acknowledge')}
                </Button>
              ) : null}
            </p>
          ) : null}
          {projection?.resetAt !== undefined ? (
            <p className={styles.stateLine}>
              <Clock size={12} aria-hidden="true" />
              <span>
                {t('usage.capacityResetAt', { time: dateTime.format(projection.resetAt) })}
              </span>
            </p>
          ) : null}
          {projection?.percent !== undefined && monitorState ? (
            <p
              className={styles.stateLine}
              data-state={projection.percent >= 100 ? 'warning' : undefined}
            >
              <Activity size={12} aria-hidden="true" />
              <span>
                {t('usage.capacityProjectedAtReset', {
                  percent: new Intl.NumberFormat(i18n.language, {
                    style: 'percent',
                    maximumFractionDigits: 1,
                  }).format(projection.percent / 100),
                  window: monitorState.window_kind,
                })}
              </span>
            </p>
          ) : null}
          {projection?.exhaustsAt !== undefined && monitorState?.pace ? (
            <p className={styles.stateLine} data-state="warning">
              <Clock size={12} aria-hidden="true" />
              <span>
                {t('usage.paceForecast', {
                  time: dateTime.format(projection.exhaustsAt),
                  confidence: monitorState.pace.confidence,
                })}
              </span>
            </p>
          ) : null}
          {groups.length > 0 ? (
            groups.map((group, index) => {
              const groupLabelKey = displayLabelKey(group.name, group.key);
              const groupUsable = groupHasCapacity(group, nowMs, qv?.status, qv?.fetched_at ?? '');
              return (
                <section key={group.key || group.name || index} className={styles.group}>
                  {multi && (groupLabelKey || group.name) ? (
                    <div className={styles.groupHeading}>
                      <span>{groupLabelKey ? t(groupLabelKey) : group.name}</span>
                      {group.tier ? (
                        <Badge tone={group.tier === 'auxiliary' ? 'default' : 'info'}>
                          {group.tier === 'auxiliary'
                            ? t('usage.tierAuxiliary', 'Auxiliar')
                            : t('usage.tierPrimary', 'Principal')}
                        </Badge>
                      ) : null}
                      <Badge tone={groupUsable ? 'success' : 'danger'}>
                        {groupUsable ? t('usage.groupAvailable') : t('usage.groupUnavailable')}
                      </Badge>
                    </div>
                  ) : null}
                  {asArray<NonNullable<typeof group.windows>[number]>(group.windows).map(
                    (window, index) => {
                      const windowProjection = projectUsageWindow(window, {
                        now: nowMs,
                        status: qv?.status,
                        fetchedAt: qv?.fetched_at ?? '',
                      });
                      const minutes = windowDurationMinutes(window.kind);
                      const windowKey =
                        windowKindLabelKey(window.kind) || displayLabelKey(window.label);
                      const reset = formatResetDescription(
                        window.reset_desc,
                        i18n.language,
                        (key, options) => t(key, options),
                      );
                      const resetsSoon =
                        isQuotaObservationCurrent(qv?.fetched_at, nowMs) &&
                        windowResetsSoon(window, nowMs);
                      return (
                        <div
                          key={`${window.kind || window.label}-${index}`}
                          className={styles.window}
                          data-window-state={windowProjection.state}
                        >
                          <span className={styles.windowLabel}>
                            {windowKey
                              ? t(windowKey)
                              : minutes != null
                                ? t('usage.window.minutes', { count: minutes })
                                : window.label || window.kind || t('usage.window.unknown')}
                          </span>
                          {windowProjection.state === 'measured' ? (
                            <Progress
                              value={windowProjection.remaining}
                              label={`${Math.round(windowProjection.remaining)}%`}
                              data-tone={getQuotaProgressTone(windowProjection.remaining)}
                            />
                          ) : (
                            <Badge
                              tone={
                                windowProjection.state === 'unlimited'
                                  ? 'success'
                                  : windowProjection.state === 'limited'
                                    ? 'danger'
                                    : windowProjection.state === 'expired'
                                      ? 'warning'
                                      : 'default'
                              }
                            >
                              {t(WINDOW_STATE_LABEL_KEY[windowProjection.state])}
                            </Badge>
                          )}
                          {reset ? (
                            <span className={styles.reset}>
                              <Clock size={10} />
                              {reset}
                            </span>
                          ) : null}
                          {resetsSoon ? <Badge tone="brand">{t('usage.resetsSoon')}</Badge> : null}
                        </div>
                      );
                    },
                  )}
                </section>
              );
            })
          ) : (
            <p className={styles.stateLine}>{t('resources.state.unknown')}</p>
          )}
        </div>

        <footer className={styles.footer}>
          {account.eligibility ? (
            <span className={styles.eligibilityNote} data-eligible={account.eligibility.eligible}>
              {account.eligibility.eligible ? (
                <CheckCircle2 size={13} />
              ) : (
                <ShieldAlert size={13} />
              )}
              {t(`resources.eligibility.${account.eligibility.reason}`, {
                defaultValue: account.eligibility.message || account.eligibility.reason,
              })}
            </span>
          ) : (
            <span />
          )}

          <div className={styles.footerActions}>
            {authRequired ? (
              <Button size="sm" tone="warning" onClick={() => onRequestLogin(account)}>
                <KeyRound size={13} />
                {t('usage.loginCta')}
              </Button>
            ) : (account.available || account.authenticated) && !account.monitoring_only ? (
              <Button size="sm" tone="brand" onClick={handleTerminalLaunch}>
                <Terminal size={13} />
                {t('usage.openTerminalCta')}
              </Button>
            ) : null}
            <Button size="sm" tone="danger" onClick={() => setConfirmRemove(true)}>
              <Trash2 size={13} />
              {t('usage.removeAccountCta')}
            </Button>
          </div>
        </footer>
      </article>

      <ConfirmDialog
        open={confirmRemove}
        title={t('usage.removeAccountConfirmTitle', { name: account.profile })}
        description={t('usage.removeAccountConfirmDesc')}
        confirmLabel={t('usage.removeAccountCta')}
        tone="danger"
        onConfirm={() => void handleRemoveProfile()}
        onCancel={() => setConfirmRemove(false)}
      />
      <ConfirmDialog
        open={confirmAllowExecution}
        title={t('usage.monitoring.allowExecutionTitle')}
        description={t('usage.monitoring.allowExecutionDescription')}
        confirmLabel={t('usage.monitoring.allowExecutionConfirm')}
        tone="warning"
        onConfirm={() => {
          setConfirmAllowExecution(false);
          void handleMonitoringPolicyChange(false);
        }}
        onCancel={() => setConfirmAllowExecution(false)}
      />
    </>
  );
};
