import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import type { ProviderAccount, ProviderInfo } from '../../types';
import { HostSessionsDiscovery } from './HostSessionsDiscovery';
import { installedProvidersWithoutAccounts } from './usageModel';
import { useHostSessions } from './useHostSessions';
import styles from './HostAccountsSection.module.scss';

/** What this computer already has that could become an account. */
export const HostAccountsSection: React.FC<{
  providers: ProviderInfo[];
  accounts: ProviderAccount[];
  onReload: () => Promise<unknown>;
  onRegister: (provider: string) => void;
}> = ({ providers, accounts, onReload, onRegister }) => {
  const { t } = useTranslation();
  const host = useHostSessions(onReload);
  const signedIn = new Set(
    accounts.filter((item) => item.authenticated).map((item) => item.provider.toLowerCase()),
  );
  const discoverable = providers.filter(
    ({ id, installed, host_session }) =>
      installed &&
      host_session?.available &&
      id.toLowerCase() !== 'agy' &&
      !signedIn.has(id.toLowerCase()),
  );
  const withoutLogin = installedProvidersWithoutAccounts(providers, accounts).filter(
    (provider) => !discoverable.includes(provider),
  );
  if (!providers.some((provider) => provider.installed)) return null;

  return (
    <section className={styles.section} aria-labelledby="usage-host-title">
      <h2 id="usage-host-title" className={styles.title}>
        {t('usage.host.title')}
      </h2>
      {discoverable.length > 0 ? (
        <div data-tour="usage-provider-discovery" data-feature-tour-scope>
          <HostSessionsDiscovery
            providers={discoverable}
            connectingProvider={host.connecting}
            onConnect={(id) => void host.connect(id)}
            onConnectAll={() => void host.connectAll(discoverable.map(({ id }) => id))}
          />
        </div>
      ) : null}
      {withoutLogin.length > 0 ? (
        <div className={styles.line}>
          <span className={styles.copy}>
            {t('usage.host.withoutAccount', {
              count: withoutLogin.length,
              names: withoutLogin.map(({ id }) => id).join(', '),
            })}
          </span>
          <Button onClick={() => onRegister(withoutLogin.length === 1 ? withoutLogin[0].id : '')}>
            {t('usage.registerProvider')}
          </Button>
        </div>
      ) : null}
      <div className={styles.line}>
        <span className={styles.copy}>{t('usage.importHostSessionsDescription')}</span>
        <Button
          disabled={host.importing}
          data-testid="usage-import-host-sessions"
          onClick={() => void host.importAll()}
        >
          {host.importing ? t('usage.importHostSessionsLoading') : t('usage.importHostSessions')}
        </Button>
      </div>
      {host.summary ? <InlineAlert tone="success">{host.summary}</InlineAlert> : null}
      {host.error ? <InlineAlert tone="danger">{host.error}</InlineAlert> : null}
    </section>
  );
};
