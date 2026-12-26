import React from 'react';
import {
  KeyRound,
  LogOut,
  MoreHorizontal,
  Plus,
  RefreshCw,
  ShieldAlert,
  Star,
  Terminal,
  Trash2,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu, IconButton } from '../../design-system';
import type { ProviderAccount } from '../../types';
import styles from '../../shared/rowMenu.module.scss';

/** Everything an account row can do beyond showing its limits. */
export const AccountRowMenu: React.FC<{
  account: ProviderAccount;
  name: string;
  canControl: boolean;
  monitoringBusy: boolean;
  onOpenTerminal?: () => void;
  onRefresh: () => void;
  onLogin?: () => void;
  onMakeDefault: () => void;
  onToggleMonitoring: () => void;
  onAddProfile: () => void;
  onLogout: () => void;
  onRemove: () => void;
}> = ({ account, name, canControl, monitoringBusy, ...actions }) => {
  const { t } = useTranslation();
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <IconButton
          label={t('usage.accountActions', { name })}
          className={styles.trigger}
          data-tour={canControl ? 'usage-monitoring-policy' : undefined}
        >
          <MoreHorizontal size={16} aria-hidden="true" />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content className={styles.menu} side="bottom" align="end">
          {actions.onOpenTerminal ? (
            <DropdownMenu.Item className={styles.item} onSelect={actions.onOpenTerminal}>
              <Terminal size={14} aria-hidden="true" />
              {t('usage.openTerminalCta')}
            </DropdownMenu.Item>
          ) : null}
          <DropdownMenu.Item className={styles.item} onSelect={actions.onRefresh}>
            <RefreshCw size={14} aria-hidden="true" />
            {t('usage.refreshAccountCta')}
          </DropdownMenu.Item>
          {actions.onLogin ? (
            <DropdownMenu.Item className={styles.item} onSelect={actions.onLogin}>
              <KeyRound size={14} aria-hidden="true" />
              {account.provider?.toLowerCase() === 'opencode'
                ? t('usage.configProvidersCta')
                : t('usage.loginCta')}
            </DropdownMenu.Item>
          ) : null}
          {account.is_default ? null : (
            <DropdownMenu.Item className={styles.item} onSelect={actions.onMakeDefault}>
              <Star size={14} aria-hidden="true" />
              {t('usage.makeDefaultCta')}
            </DropdownMenu.Item>
          )}
          {canControl ? (
            <DropdownMenu.Item
              className={styles.item}
              disabled={monitoringBusy}
              onSelect={actions.onToggleMonitoring}
            >
              <ShieldAlert size={14} aria-hidden="true" />
              {account.monitoring_only
                ? t('usage.monitoring.allowExecutionAction')
                : t('usage.monitoring.reserveAction')}
            </DropdownMenu.Item>
          ) : null}
          <DropdownMenu.Item className={styles.item} onSelect={actions.onAddProfile}>
            <Plus size={14} aria-hidden="true" />
            {t('usage.addAnotherProfileCta')}
          </DropdownMenu.Item>
          <DropdownMenu.Separator className={styles.separator} />
          <DropdownMenu.Item className={styles.item} data-tone="danger" onSelect={actions.onLogout}>
            <LogOut size={14} aria-hidden="true" />
            {t('usage.logoutCta')}
          </DropdownMenu.Item>
          <DropdownMenu.Item className={styles.item} data-tone="danger" onSelect={actions.onRemove}>
            <Trash2 size={14} aria-hidden="true" />
            {t('usage.removeAccountCta')}
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};
