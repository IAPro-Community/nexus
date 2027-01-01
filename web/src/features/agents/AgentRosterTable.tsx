import React from 'react';
import { Play, RotateCcw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { translateStatus } from '../../i18n';
import { agentStatusTone } from '../../shared/agentStatusTone';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { folderName } from '../../shared/runtimeStatus';
import type { Agent, AgentGroup } from '../../types';
import { AgentRowMenu, type AgentRowActions } from './AgentRowMenu';
import { parkingStatusKey } from './agentParkingModel';
import type { RosterRow } from './agentRosterModel';
import styles from '../../shared/listTable.module.scss';

export const AgentRosterTable: React.FC<{
  rows: RosterRow[];
  groups: AgentGroup[];
  busy: string;
  isTerminalOpen: (agent: Agent) => boolean;
  onTerminal: (agent: Agent) => void;
  onLaunch: (row: RosterRow) => void;
  actions: AgentRowActions;
}> = ({ rows, groups, busy, isTerminalOpen, onTerminal, onLaunch, actions }) => {
  const { t, i18n } = useTranslation();

  const taskOf = ({ agent, task, answered, action }: RosterRow) => {
    if (answered) return t('mobile.answered');
    if (task) return task;
    if (action === 'stop') return t('agents.noTask');
    return agent.last_started_at
      ? t('agents.lastRun', { when: formatOpenedAgo(agent.last_started_at, i18n.language, '') })
      : t('agents.neverRan');
  };

  return (
    <div className={styles.frame} data-tour="agent-roster">
      <table className={styles.table}>
        <caption className="nx-sr-only">{t('nav.agents')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('agents.column.agent')}</th>
            <th scope="col" className={styles.status}>
              {t('agents.column.status')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('agents.column.task')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('agents.column.account')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('agents.column.folder')}
            </th>
            <th scope="col">
              <span className="nx-sr-only">{t('agents.column.actions')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => {
            const { agent, runtime, status, action } = row;
            const name = agent.name || agent.id;
            const role = agent.role
              ? t(`agents.agentModes.${agent.role}.name`, { defaultValue: agent.role })
              : '';
            const group = groups.find((candidate) => candidate.agent_ids.includes(agent.id));
            const account = [
              runtime?.provider_id || runtime?.provider,
              runtime?.profile_id || runtime?.profile,
            ]
              .filter(Boolean)
              .join(', ');
            const folder = folderName(runtime?.workspace || '');
            const terminalOpen = isTerminalOpen(agent);
            // Hiding a terminal is visual only: the process is not paused.
            const parking = parkingStatusKey(terminalOpen, action === 'stop');
            const badge =
              row.bucket === 'needsYou' ? (
                <Badge tone="warning">
                  {t(row.guessed ? 'agents.seemsToNeedYou' : 'agents.needsYou')}
                </Badge>
              ) : (
                <Badge tone={agentStatusTone(status)}>{translateStatus(status)}</Badge>
              );
            return (
              <tr key={agent.id} data-agent-id={agent.id}>
                <th scope="row" className={styles.identity}>
                  <button
                    type="button"
                    className={styles.name}
                    title={t('agents.openTerminalNamed', { name })}
                    onClick={() => onTerminal(agent)}
                  >
                    {name}
                  </button>
                  <span className={styles.phoneStatus}>{badge}</span>
                  <span className={styles.muted}>
                    {[role, group?.name].filter(Boolean).join(', ')}
                  </span>
                  <span className={styles.compact}>{taskOf(row)}</span>
                  {account ? (
                    <span className={`${styles.compact} ${styles.muted}`}>
                      {[account, folder].filter(Boolean).join(', ')}
                    </span>
                  ) : null}
                </th>
                <td className={styles.status} title={parking ? t(parking) : undefined}>
                  {badge}
                </td>
                <td className={styles.wide}>
                  <span className={styles.task}>{taskOf(row)}</span>
                </td>
                <td className={styles.wide}>
                  {account || <span className={styles.muted}>{t('agents.noAccount')}</span>}
                </td>
                <td className={styles.wide}>
                  <span className={styles.folder} title={runtime?.workspace}>
                    {folder}
                  </span>
                </td>
                <td>
                  <div className={styles.actions}>
                    {action === 'stop' ? null : (
                      <Button
                        size="sm"
                        disabled={busy === agent.id}
                        aria-label={t(`agents.${action}Named`, { name })}
                        onClick={() => onLaunch(row)}
                      >
                        {action === 'recover' ? (
                          <RotateCcw size={13} aria-hidden="true" />
                        ) : (
                          <Play size={13} aria-hidden="true" />
                        )}
                        <span className={styles.launchLabel}>{t(`agents.${action}`)}</span>
                      </Button>
                    )}
                    <AgentRowMenu
                      agent={agent}
                      name={name}
                      groups={groups}
                      canStop={action === 'stop'}
                      terminalOpen={terminalOpen}
                      busy={busy === agent.id}
                      actions={actions}
                    />
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};
