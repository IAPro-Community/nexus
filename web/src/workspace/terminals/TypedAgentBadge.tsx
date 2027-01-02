import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { agentLabel } from '../../shared/runtimeAgent';
import { offerNexusAccount } from '../../shared/useNexusAccount';
import type { WorkspaceSurface } from '../model';
import styles from './TypedAgentBadge.module.scss';

/**
 * Says which agent was typed into a terminal and whose login it uses, and
 * offers a Nexus account when there is one.
 */
export const TypedAgentBadge: React.FC<{ surface: WorkspaceSurface; name: string }> = ({
  surface,
  name,
}) => {
  const { t } = useTranslation();
  const { typedAgent, typedLogin, typedOffer, runtimeId } = surface.data ?? {};
  if (!typedAgent) return null;
  const login = typedLogin === 'nexus' ? 'nexusLogin' : 'computerLogin';
  return (
    <span className={styles.badge} data-typed-agent={typedAgent}>
      <strong>{agentLabel(typedAgent)}</strong>
      <span className={styles.login}>{t(`typedAgent.${login}`)}</span>
      {typedOffer === 'true' && runtimeId ? (
        // The header is a handle for moving the window.
        <span className={styles.offer} onPointerDown={(event) => event.stopPropagation()}>
          <Button
            size="sm"
            aria-label={t('typedAgent.useNamed', { name })}
            onClick={() => offerNexusAccount({ runtimeId, provider: typedAgent })}
          >
            {t('typedAgent.use')}
          </Button>
        </span>
      ) : null}
    </span>
  );
};
