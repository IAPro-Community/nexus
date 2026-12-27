import React from 'react';
import { Bot, FolderGit2, Menu, MessageSquare, TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu } from '../../design-system';
import type { MobileTab } from './mobileNavModel';
import styles from './MobileNav.module.scss';

export interface MobileMoreItem {
  id: string;
  label: string;
  icon: React.ReactNode;
  onSelect: () => void;
}

/** The phone's only navigation: replaces the open tabs and the status bar. */
export const MobileNav: React.FC<{
  active: MobileTab;
  needsYou: number;
  moreItems: MobileMoreItem[];
  onAgents: () => void;
  onChat: () => void;
  onTerminal: () => void;
  onProject: () => void;
}> = ({ active, needsYou, moreItems, onAgents, onChat, onTerminal, onProject }) => {
  const { t } = useTranslation();
  const current = (tab: MobileTab) => (active === tab ? ('page' as const) : undefined);
  const stroke = (tab: MobileTab) => (active === tab ? 2.15 : 1.75);
  return (
    <nav className={styles.nav} data-mobile-nav aria-label={t('mobile.nav')}>
      <button type="button" aria-current={current('agents')} onClick={onAgents}>
        <span className={styles.icon}>
          <Bot size={20} strokeWidth={stroke('agents')} aria-hidden="true" />
          {needsYou > 0 ? (
            <span className={styles.count} aria-hidden="true">
              {needsYou > 99 ? '99+' : needsYou}
            </span>
          ) : null}
        </span>
        <span>{t('nav.agents')}</span>
        {needsYou > 0 ? (
          <span className={styles.srOnly}>{t('mobile.waitingForYou', { count: needsYou })}</span>
        ) : null}
      </button>
      <button
        type="button"
        data-tab="chat"
        data-tour="mobile-chat"
        aria-current={current('chat')}
        onClick={onChat}
      >
        <span className={styles.icon}>
          <MessageSquare size={20} strokeWidth={stroke('chat')} aria-hidden="true" />
        </span>
        <span>{t('nav.chat')}</span>
      </button>
      <button type="button" aria-current={current('terminal')} onClick={onTerminal}>
        <span className={styles.icon}>
          <TerminalSquare size={20} strokeWidth={stroke('terminal')} aria-hidden="true" />
        </span>
        <span>{t('mobile.terminal')}</span>
      </button>
      <button
        type="button"
        data-tab="project"
        aria-current={current('project')}
        onClick={onProject}
      >
        <span className={styles.icon}>
          <FolderGit2 size={20} strokeWidth={stroke('project')} aria-hidden="true" />
        </span>
        <span>{t('mobile.project')}</span>
      </button>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger asChild>
          <button type="button" data-tab="more" aria-current={current('more')}>
            <span className={styles.icon}>
              <Menu size={20} strokeWidth={stroke('more')} aria-hidden="true" />
            </span>
            <span>{t('mobile.more')}</span>
          </button>
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content className={styles.menu} side="top" align="end" sideOffset={8}>
            {moreItems.map((item) => (
              <DropdownMenu.Item
                key={item.id}
                className={styles.item}
                data-kind={item.id}
                onSelect={item.onSelect}
              >
                {item.icon}
                {item.label}
              </DropdownMenu.Item>
            ))}
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>
    </nav>
  );
};
