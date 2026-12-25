import React from 'react';
import { Plus, Sparkles } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import type { ProviderInfo } from '../../types';
import styles from './HostSessionsDiscovery.module.scss';

interface HostSessionsDiscoveryProps {
  providers: ProviderInfo[];
  connectingProvider: string | null;
  onConnect: (providerId: string) => void;
  onConnectAll: () => void;
}

/**
 * CLI sessions already signed in on this computer. One session keeps the
 * single banner; several collapse into one compact card so they stop pushing
 * the accounts below the fold.
 */
export const HostSessionsDiscovery: React.FC<HostSessionsDiscoveryProps> = ({
  providers,
  connectingProvider,
  onConnect,
  onConnectAll,
}) => {
  const { t } = useTranslation();
  if (providers.length === 0) return null;
  const busy = connectingProvider !== null;

  if (providers.length === 1) {
    const prov = providers[0];
    return (
      <div className={styles.banner} role="status">
        <Sparkles size={16} className={styles.icon} aria-hidden="true" />
        <div className={styles.content}>
          <strong>
            {t('usage.discoveryTitle', {
              provider: prov.id,
            })}
          </strong>
          <span>
            {prov.host_session?.email
              ? t('usage.discoveryEmailDesc', {
                  email: prov.host_session.email,
                })
              : t('usage.discoveryReadyDesc')}
          </span>
        </div>
        <Button tone="brand" size="sm" disabled={busy} onClick={() => onConnect(prov.id)}>
          <Plus size={14} />
          {busy ? t('usage.connecting') : t('usage.quickConnect')}
        </Button>
      </div>
    );
  }

  return (
    <section className={styles.group} aria-label={t('usage.discoveryGroupLabel')}>
      <div className={styles.content}>
        <strong>
          {t('usage.discoveryGroupTitle', {
            count: providers.length,
          })}
        </strong>
        <ul className={styles.chips}>
          {providers.map((prov) => (
            <li key={prov.id}>
              <button
                type="button"
                className={styles.chip}
                disabled={busy}
                title={prov.host_session?.email || undefined}
                aria-label={t('usage.connectProvider', {
                  provider: prov.id,
                })}
                onClick={() => onConnect(prov.id)}
              >
                {prov.id}
              </button>
            </li>
          ))}
        </ul>
      </div>
      <Button tone="brand" size="sm" disabled={busy} onClick={onConnectAll}>
        <Plus size={14} />
        {busy ? t('usage.connecting') : t('usage.connectAll')}
      </Button>
    </section>
  );
};
