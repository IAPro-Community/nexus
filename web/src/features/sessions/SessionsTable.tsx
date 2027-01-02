import React from 'react';
import { Copy, Play, RotateCcw, Terminal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, IconButton } from '../../design-system';
import { translateStatus } from '../../i18n';
import { agentStatusTone } from '../../shared/agentStatusTone';
import styles from '../../shared/listTable.module.scss';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { runtimeStatus, waitsForAnswer } from '../../shared/runtimeStatus';
import { SessionMoveMenu } from './SessionMoveMenu';
import {
  formatDuration,
  sessionAccount,
  sessionDuration,
  sessionFailed,
  sessionOriginKey,
  sessionTask,
  type SessionRow,
} from './sessionRowModel';

const icons = { open: Terminal, continue: RotateCcw, new: Play };

export const SessionsTable: React.FC<{
  rows: SessionRow[];
  /** Agent whose session is being opened. */
  busy: string;
  onAct: (row: SessionRow) => void;
  onCopyId: (row: SessionRow) => void;
  onMove: (row: SessionRow, move: 'switch' | 'continue') => void;
}> = ({ rows, busy, onAct, onCopyId, onMove }) => {
  const { t, i18n } = useTranslation();

  const badge = (row: SessionRow) => {
    const { live, runtime } = row;
    if (live && runtime) {
      if (waitsForAnswer(runtime)) return <Badge tone="warning">{t('agents.needsYou')}</Badge>;
      const status = runtimeStatus(runtime);
      return <Badge tone={agentStatusTone(status)}>{translateStatus(status)}</Badge>;
    }
    return sessionFailed(row) ? (
      <Badge tone="danger">{translateStatus('FAILED')}</Badge>
    ) : (
      <Badge tone="default">{t('sessions.ended')}</Badge>
    );
  };

  const when = (row: SessionRow) => {
    const { started_at: started, stopped_at: stopped } = row.generation;
    const ago = (value?: string) => formatOpenedAgo(value, i18n.language, t('common.unknown'));
    if (row.live) return t('sessions.openedAgo', { when: ago(started) });
    const duration = sessionDuration(row);
    if (duration === null) return t('sessions.endUnknown', { when: ago(started) });
    return t('sessions.endedAgo', {
      when: ago(stopped),
      duration: formatDuration(duration, i18n.language),
    });
  };

  const exact = ({ generation }: SessionRow) => {
    const started = new Date(generation.started_at);
    return Number.isNaN(started.getTime())
      ? undefined
      : new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium', timeStyle: 'short' }).format(
          started,
        );
  };

  return (
    <div className={styles.frame} data-tour="sessions-list">
      <table className={styles.table}>
        <caption className="nx-sr-only">{t('nav.sessions')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('sessions.column.agent')}</th>
            <th scope="col" className={styles.status}>
              {t('sessions.column.status')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('sessions.column.account')}
            </th>
            <th scope="col" className={styles.wide}>
              {t('sessions.column.when')}
            </th>
            <th scope="col">
              <span className="nx-sr-only">{t('sessions.column.actions')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => {
            const { action, agent, generation } = row;
            const name = agent.name || agent.id;
            const origin = sessionOriginKey(row);
            const task = sessionTask(row);
            const Icon = action ? icons[action] : null;
            return (
              <tr key={row.id} data-session-id={row.id}>
                <th scope="row" className={styles.identity}>
                  <strong>{name}</strong>
                  <span className={styles.phoneStatus}>{badge(row)}</span>
                  {task ? <span className={styles.task}>{task}</span> : null}
                  {origin ? <span className={styles.note}>{t(origin)}</span> : null}
                  <span className={`${styles.compact} ${styles.muted}`}>{sessionAccount(row)}</span>
                  <span className={`${styles.compact} ${styles.muted}`}>{when(row)}</span>
                </th>
                <td className={styles.status}>{badge(row)}</td>
                <td className={styles.wide}>{sessionAccount(row)}</td>
                <td className={styles.wide} title={exact(row)}>
                  {when(row)}
                </td>
                <td>
                  <div className={styles.actions}>
                    {action && Icon ? (
                      <Button
                        size="sm"
                        disabled={busy === agent.id}
                        aria-label={t(`sessions.${action}Named`, { name })}
                        onClick={() => onAct(row)}
                      >
                        <Icon size={13} aria-hidden="true" />
                        <span className={styles.launchLabel}>{t(`sessions.${action}`)}</span>
                      </Button>
                    ) : null}
                    {row.runtime && action ? (
                      <SessionMoveMenu
                        name={name}
                        onSwitch={row.live ? () => onMove(row, 'switch') : undefined}
                        onContinue={() => onMove(row, 'continue')}
                      />
                    ) : null}
                    {generation.provider_session ? (
                      <IconButton
                        label={t('sessions.copyIdNamed', { name })}
                        onClick={() => onCopyId(row)}
                      >
                        <Copy size={15} aria-hidden="true" />
                      </IconButton>
                    ) : null}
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
