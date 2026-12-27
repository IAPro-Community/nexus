import React, { useMemo, useState } from 'react';
import { ChevronDown } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Dialog, SearchInput } from '../../design-system';
import styles from './PhoneTerminalSwitcher.module.scss';

export interface PhoneTerminalSession {
  runtimeId: string;
  projectId: string;
  title: string;
  projectName: string;
  /** Already translated, such as "Needs you". */
  state: string;
  needsYou: boolean;
}

const plain = (value: string) =>
  value
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLocaleLowerCase();

/** Sessions in the order given (who waits first), under their state. */
export function groupSessions(sessions: PhoneTerminalSession[], query: string) {
  const words = plain(query).split(/\s+/).filter(Boolean);
  const groups = new Map<string, PhoneTerminalSession[]>();
  for (const session of sessions) {
    const text = plain(`${session.title} ${session.projectName} ${session.state}`);
    if (!words.every((word) => text.includes(word))) continue;
    groups.set(session.state, [...(groups.get(session.state) ?? []), session]);
  }
  return [...groups].map(([state, items]) => ({ state, items }));
}

export const PhoneTerminalSwitcher: React.FC<{
  current?: PhoneTerminalSession;
  sessions: PhoneTerminalSession[];
  harnessName?: string;
  status?: string;
  onSelect: (session: PhoneTerminalSession) => void;
  disabled?: boolean;
}> = ({ current, sessions, harnessName, status, onSelect, disabled = false }) => {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState('');
  const groups = useMemo(() => groupSessions(sessions, query), [query, sessions]);
  const close = () => {
    setOpen(false);
    setQuery('');
  };
  return (
    <>
      <button
        type="button"
        className={styles.switcher}
        aria-label={t('mobile.switchSession')}
        aria-haspopup="dialog"
        disabled={disabled}
        onClick={() => setOpen(true)}
      >
        <span>
          <strong>{current?.title ?? t('mobile.terminal')}</strong>
          <small className={styles.meta}>
            {status ? (
              <span className={styles.liveDot} data-status={status} aria-hidden="true" />
            ) : null}
            <span className={styles.project}>{current?.projectName}</span>
            {harnessName ? <span className={styles.harness}>{harnessName}</span> : null}
          </small>
        </span>
        <ChevronDown size={16} strokeWidth={1.75} aria-hidden="true" />
      </button>
      <Dialog open={open} onClose={close} title={t('mobile.switchSession')} full>
        <div className={styles.sheet}>
          <SearchInput value={query} onChange={setQuery} placeholder={t('mobile.switchSearch')} />
          <div className={styles.list}>
            {groups.map((group) => (
              <section key={group.state || 'other'}>
                <h3>
                  {group.state || t('mobile.otherTerminals')} <span>{group.items.length}</span>
                </h3>
                <ul>
                  {group.items.map((session) => (
                    <li key={session.runtimeId}>
                      <button
                        type="button"
                        aria-current={session.runtimeId === current?.runtimeId ? 'true' : undefined}
                        data-needs-you={session.needsYou ? 'true' : undefined}
                        onClick={() => {
                          close();
                          onSelect(session);
                        }}
                      >
                        <strong>{session.title}</strong>
                        <small>{session.projectName}</small>
                      </button>
                    </li>
                  ))}
                </ul>
              </section>
            ))}
            {groups.length === 0 ? <p role="status">{t('mobile.switchNone')}</p> : null}
          </div>
        </div>
      </Dialog>
    </>
  );
};
