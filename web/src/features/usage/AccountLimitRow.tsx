import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, ConfirmDialog } from '../../design-system';
import { translateStatus } from '../../i18n';
import type { CapacityResourceStatus, ProviderAccount } from '../../types';
import { AccountDetails } from './AccountDetails';
import { AccountMeterBar } from './AccountMeterBar';
import { AccountRowMenu } from './AccountRowMenu';
import { accountLabel, type AccountRow, type AccountRowStatus } from './accountRowModel';
import type { AccountInUse } from './accountsInUseModel';
import { capacityProjection } from './capacityProjectionModel';
import { quotaReadAt, relativeAge } from './usageModel';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { useAccountActions } from './useAccountActions';
import styles from './AccountLimitRow.module.scss';

const STATUS_TONE: Record<AccountRowStatus, 'success' | 'warning' | 'danger' | 'default'> = {
  available: 'success',
  nearLimit: 'warning',
  degraded: 'warning',
  unavailable: 'default',
  limited: 'danger',
  unknown: 'default',
  reserved: 'warning',
  signIn: 'danger',
};

export interface AccountRowHandlers {
  onRefreshNeeded: (account: ProviderAccount) => Promise<void>;
  onCapacityChange?: () => void;
  onRequestLogin: (account: ProviderAccount) => void;
  onOpenTerminal?: (provider: string, profile: string) => void;
  onAddProfile: (provider: string) => void;
}

export const AccountLimitRow: React.FC<
  AccountRowHandlers & {
    row: AccountRow;
    now: number;
    canControl: boolean;
    inUse?: AccountInUse;
    monitorState?: CapacityResourceStatus | null;
  }
> = ({ row, now, canControl, inUse, monitorState, ...handlers }) => {
  const { t, i18n } = useTranslation();
  const [confirming, setConfirming] = useState<'' | 'remove' | 'allow'>('');
  const { account, name, status, meters } = row;
  const actions = useAccountActions(account, {
    canControl,
    monitorState,
    onRefreshNeeded: () => handlers.onRefreshNeeded(account),
    onCapacityChange: handlers.onCapacityChange,
    onOpenTerminal: handlers.onOpenTerminal,
  });
  const exact = accountLabel(account);
  const readAt = quotaReadAt(account.quota_view);
  const age = relativeAge(readAt, now);
  const exhaustsAt = capacityProjection(monitorState, now)?.exhaustsAt;
  // Old percentages describe the past: say so once instead of on every window.
  const readable = meters.some(({ reading }) => !['expired', 'unmeasured'].includes(reading.state));
  const signIn = status === 'signIn';
  const manageable = signIn || account.provider?.toLowerCase() === 'opencode';

  return (
    <article className={styles.row} data-status={status} data-recommended={row.recommended}>
      <div className={styles.identity}>
        <h3 className={styles.name}>{name}</h3>
        {name === exact ? null : <span className={styles.muted}>{exact}</span>}
        {row.outReason ? (
          <span className={styles.muted}>
            {t(`usage.entryOrder.out.${row.outReason.code}`, {
              defaultValue: row.outReason.text,
            })}
          </span>
        ) : null}
        {inUse ? (
          <span className={styles.muted}>
            {t('usage.balancing.sessions', { count: inUse.sessions })}
          </span>
        ) : null}
        <span className={styles.badges}>
          {row.position ? (
            <span data-tour="usage-entry-order">
              <Badge>{t('usage.entryOrder.position', { position: row.position })}</Badge>
            </span>
          ) : null}
          {row.recommended ? <Badge tone="brand">{t('usage.bestChoice')}</Badge> : null}
          {row.recommended && status === 'available' ? null : (
            <Badge tone={STATUS_TONE[status]}>
              {status === 'degraded'
                ? translateStatus(account.health)
                : t(`usage.rowStatus.${status}`)}
            </Badge>
          )}
          {account.is_default ? <Badge>{t('usage.defaultAccount')}</Badge> : null}
          {inUse?.needsUser ? (
            <Badge tone="warning">
              {t('usage.balancing.needsUser', { count: inUse.needsUser })}
            </Badge>
          ) : null}
        </span>
      </div>

      {readable && !signIn ? (
        <div className={styles.meters}>
          {meters.map((meter) => (
            <AccountMeterBar key={meter.key} meter={meter} />
          ))}
          {readAt ? (
            <p className={styles.readAt}>
              {t('usage.readAgo', { ago: formatOpenedAgo(readAt, i18n.language, '') })}
            </p>
          ) : null}
        </div>
      ) : (
        <p className={styles.note}>
          {signIn
            ? t('usage.signInHint')
            : age
              ? t(`usage.lastReading.${age.unit}`, { count: age.count })
              : t('usage.noReading')}
        </p>
      )}

      <div className={styles.actions}>
        {signIn ? (
          <Button tone="brand" onClick={() => handlers.onRequestLogin(account)}>
            {t('usage.loginCta')}
          </Button>
        ) : status === 'unknown' ? (
          <Button disabled={actions.refreshing} onClick={() => void actions.refresh()}>
            {actions.refreshing ? t('usage.refreshing') : t('usage.readNow')}
          </Button>
        ) : null}
        <AccountRowMenu
          account={account}
          name={name}
          canControl={canControl}
          monitoringBusy={actions.monitoringBusy}
          onOpenTerminal={
            (account.available || account.authenticated) && !account.monitoring_only
              ? actions.openTerminal
              : undefined
          }
          onRefresh={() => void actions.refresh()}
          onLogin={manageable ? () => handlers.onRequestLogin(account) : undefined}
          onMakeDefault={() => void actions.makeDefault()}
          onToggleMonitoring={() => {
            if (account.monitoring_only) setConfirming('allow');
            else void actions.setMonitoringOnly(true);
          }}
          onAddProfile={() => handlers.onAddProfile(account.provider)}
          onLogout={() => void actions.logout()}
          onRemove={() => setConfirming('remove')}
        />
      </div>

      <div className={styles.footer}>
        {exhaustsAt !== undefined && monitorState?.pace ? (
          <p className={styles.warning}>
            {t('usage.paceForecast', {
              time: new Intl.DateTimeFormat(i18n.language, {
                dateStyle: 'short',
                timeStyle: 'short',
              }).format(exhaustsAt),
              confidence: monitorState.pace.confidence,
            })}
          </p>
        ) : null}
        {account.account_warning === 'host_account_changed' ? (
          <p className={styles.warning}>{t('usage.hostAccountChanged')}</p>
        ) : null}
        <AccountDetails
          account={account}
          monitorState={monitorState}
          now={now}
          acking={actions.acking}
          onAcknowledge={() => void actions.acknowledge()}
        />
      </div>

      <ConfirmDialog
        open={confirming === 'remove'}
        title={t('usage.removeAccountConfirmTitle', { name: account.profile })}
        description={t('usage.removeAccountConfirmDesc')}
        confirmLabel={t('usage.removeAccountCta')}
        tone="danger"
        onConfirm={() => {
          setConfirming('');
          void actions.remove();
        }}
        onCancel={() => setConfirming('')}
      />
      <ConfirmDialog
        open={confirming === 'allow'}
        title={t('usage.monitoring.allowExecutionTitle')}
        description={t('usage.monitoring.allowExecutionDescription')}
        confirmLabel={t('usage.monitoring.allowExecutionConfirm')}
        tone="warning"
        onConfirm={() => {
          setConfirming('');
          void actions.setMonitoringOnly(false);
        }}
        onCancel={() => setConfirming('')}
      />
    </article>
  );
};
