import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { translateStatus } from '../../i18n';
import { formatOpenedAgo } from '../../shared/relativeTime';
import type { Agent } from '../../types';
import { agentStatusTone } from '../../shared/agentStatusTone';
import { OverviewCard } from './OverviewCard';
import rows from './OverviewRows.module.scss';
import { agentRoleLabel } from '../../shared/agentRoleLabel';

/** Agents of the project without a live session, and how to bring each back. */
export const IdleAgentsCard: React.FC<{
  agents: Agent[];
  busy: string;
  onOpen: (agent: Agent) => void;
  onStart: (agent: Agent) => void;
  onRecover: (agent: Agent) => void;
  onConfigure?: (agent: Agent) => void;
}> = ({ agents, busy, onOpen, onStart, onRecover, onConfigure }) => {
  const { t, i18n } = useTranslation();
  return (
    <OverviewCard id="overview-idle-title" title={t('overview.idleAgents')}>
      <ul className={rows.list}>
        {agents.map((agent) => {
          const name = agent.name || agent.id;
          const working = busy === agent.id;
          return (
            <li key={agent.id} className={rows.row}>
              <span className={rows.copy}>
                <strong>{name}</strong>
                <span className={rows.muted}>
                  {[
                    agent.role ? agentRoleLabel(t, agent.role) : t('overview.developmentAgent'),
                    formatOpenedAgo(agent.last_started_at, i18n.language, t('common.never')),
                  ].join(', ')}
                </span>
              </span>
              <span className={rows.status}>
                <Badge tone={agentStatusTone(agent.status)}>
                  {agent.status === 'RECOVERABLE'
                    ? t('overview.runtimeStopped')
                    : translateStatus(agent.status)}
                </Badge>
              </span>
              <span className={rows.actions}>
                {agent.status === 'RECOVERABLE' ? (
                  <Button size="sm" disabled={working} onClick={() => onRecover(agent)}>
                    {working ? t('overview.recovering') : t('overview.recover')}
                  </Button>
                ) : agent.status === 'STOPPED' ? (
                  <Button size="sm" disabled={working} onClick={() => onStart(agent)}>
                    {working ? t('overview.starting') : t('overview.start')}
                  </Button>
                ) : (
                  <Button
                    size="sm"
                    aria-label={t('overview.openNamed', { name })}
                    onClick={() => onOpen(agent)}
                  >
                    {t('overview.open')}
                  </Button>
                )}
                {onConfigure ? (
                  <Button size="sm" tone="ghost" onClick={() => onConfigure(agent)}>
                    {t('agents.configure')}
                  </Button>
                ) : null}
              </span>
            </li>
          );
        })}
      </ul>
    </OverviewCard>
  );
};
