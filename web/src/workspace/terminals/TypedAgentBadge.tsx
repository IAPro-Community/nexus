import React from 'react';
import { useTranslation } from 'react-i18next';
import { agentLabel } from '../../shared/runtimeAgent';
import type { WorkspaceSurface } from '../model';
import styles from './TypedAgentBadge.module.scss';

/** Says which agent was typed into a terminal and whose login it uses. */
export const TypedAgentBadge: React.FC<{ surface: WorkspaceSurface }> = ({ surface }) => {
  const { t } = useTranslation();
  const provider = surface.data?.typedAgent;
  if (!provider) return null;
  const login = surface.data?.typedLogin === 'nexus' ? 'nexusLogin' : 'computerLogin';
  return (
    <span className={styles.badge} data-typed-agent={provider}>
      <strong>{agentLabel(provider)}</strong>
      <span className={styles.login}>{t(`typedAgent.${login}`)}</span>
    </span>
  );
};
