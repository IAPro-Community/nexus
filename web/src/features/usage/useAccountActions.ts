import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { nexus } from '../../nexus/api';
import type { CapacityResourceStatus, ProviderAccount } from '../../types';
import { monitoringErrorKey } from './monitoringErrorKey';

/** What a person can do to one account, with the outcome the server reported. */
export function useAccountActions(
  account: ProviderAccount,
  {
    canControl,
    monitorState,
    onRefreshNeeded,
    onCapacityChange,
    onOpenTerminal,
  }: {
    canControl: boolean;
    monitorState?: CapacityResourceStatus | null;
    onRefreshNeeded: () => Promise<void>;
    onCapacityChange?: () => void;
    onOpenTerminal?: (provider: string, profile: string) => void;
  },
) {
  const { t } = useTranslation();
  const [refreshing, setRefreshing] = useState(false);
  const [monitoringBusy, setMonitoringBusy] = useState(false);
  const [acking, setAcking] = useState(false);

  const refresh = async () => {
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

  const acknowledge = async () => {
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

  const makeDefault = async () => {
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

  const logout = async () => {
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

  const remove = async () => {
    try {
      await nexus.deleteProfile(account.provider, account.profile);
      await onRefreshNeeded();
      toast.success(t('common.deleted', 'Perfil removido com sucesso'));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const setMonitoringOnly = async (enabled: boolean) => {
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

  const openTerminal = () => {
    if (onOpenTerminal) {
      onOpenTerminal(account.provider, account.profile);
    } else {
      window.dispatchEvent(
        new CustomEvent('nexus:terminal-launch', {
          detail: {
            provider: account.provider,
            profile: account.profile,
            args: [],
            title: `${account.provider}, ${account.profile}`,
          },
        }),
      );
    }
  };

  return {
    refreshing,
    monitoringBusy,
    acking,
    refresh,
    acknowledge,
    makeDefault,
    logout,
    remove,
    setMonitoringOnly,
    openTerminal,
  };
}
