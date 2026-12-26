import React from 'react';
import { ChevronDown } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu } from '../../design-system';
import styles from './PhoneTerminal.module.scss';

export interface PhoneTerminalSession {
  runtimeId: string;
  projectId: string;
  title: string;
  projectName: string;
  /** Already translated, such as "Needs you". */
  state: string;
  needsYou: boolean;
}

export const PhoneTerminalSwitcher: React.FC<{
  current?: PhoneTerminalSession;
  sessions: PhoneTerminalSession[];
  onSelect: (session: PhoneTerminalSession) => void;
  disabled?: boolean;
}> = ({ current, sessions, onSelect, disabled = false }) => {
  const { t } = useTranslation();
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button
          type="button"
          className={styles.switcher}
          aria-label={t('mobile.switchSession')}
          disabled={disabled}
        >
          <span>
            <strong>{current?.title ?? t('mobile.terminal')}</strong>
            <small>{current?.projectName}</small>
          </span>
          <ChevronDown size={16} aria-hidden="true" />
        </button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content className={styles.menu} align="center" sideOffset={6}>
          {sessions.map((session) => (
            <DropdownMenu.Item
              key={session.runtimeId}
              className={styles.menuItem}
              aria-current={session.runtimeId === current?.runtimeId ? 'true' : undefined}
              data-needs-you={session.needsYou ? 'true' : undefined}
              onSelect={() => onSelect(session)}
            >
              <span>
                <strong>{session.title}</strong>
                <small>{session.projectName}</small>
              </span>
              <em>{session.state}</em>
            </DropdownMenu.Item>
          ))}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};
