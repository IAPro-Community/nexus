import React from 'react';
import {
  ArrowUpCircle,
  Command,
  Globe,
  Maximize2,
  Megaphone,
  Minimize2,
  MoonStar,
  MoreHorizontal,
  CircleHelp,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, DropdownMenu, IconButton } from '../../design-system';
import styles from './ChromeOverflowMenu.module.scss';
import type { SettingsSection } from '../../features/settings/settingsSections';

export const ChromeOverflowMenu: React.FC<{
  zenMode?: boolean;
  updateAvailable?: boolean;
  /** Shown inside this menu on phones so the top bar leaves room for the project name. */
  unreadAnnouncements?: number;
  onOpenAnnouncements?: () => void;
  onCommand: () => void;
  onOpenWelcome: () => void;
  onSettings: (section?: SettingsSection) => void;
  onToggleZenMode?: () => void;
}> = ({
  zenMode = false,
  updateAvailable = false,
  unreadAnnouncements = 0,
  onOpenAnnouncements,
  onCommand,
  onOpenWelcome,
  onSettings,
  onToggleZenMode,
}) => {
  const { t } = useTranslation();

  return (
    <div className={styles.root}>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger asChild>
          <IconButton className={styles.trigger} label={t('shell.moreActions', 'More actions')}>
            <MoreHorizontal size={18} aria-hidden="true" />
            {unreadAnnouncements > 0 && onOpenAnnouncements ? (
              <span className={styles.dot} aria-hidden="true" />
            ) : null}
          </IconButton>
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content className={styles.menu} align="end" sideOffset={6}>
            <DropdownMenu.Item asChild onSelect={onCommand}>
              <button type="button" className={styles.item}>
                <Command size={16} aria-hidden="true" />
                {t('shell.search')}
              </button>
            </DropdownMenu.Item>
            {onOpenAnnouncements ? (
              <DropdownMenu.Item asChild onSelect={onOpenAnnouncements}>
                <button type="button" className={styles.item}>
                  <Megaphone size={16} aria-hidden="true" />
                  <span className={styles.itemLabel}>{t('discovery.globalTitle')}</span>
                  {unreadAnnouncements > 0 ? (
                    <Badge tone="brand">{unreadAnnouncements}</Badge>
                  ) : null}
                </button>
              </DropdownMenu.Item>
            ) : null}
            <DropdownMenu.Item asChild onSelect={() => onSettings('appearance')}>
              <button type="button" className={styles.item}>
                <MoonStar size={16} aria-hidden="true" />
                {t('shell.appearance')}
              </button>
            </DropdownMenu.Item>
            <DropdownMenu.Item asChild onSelect={() => onSettings('remote')}>
              <button type="button" className={styles.item}>
                <Globe size={16} aria-hidden="true" />
                {t('settings.remote.title', 'Remote access')}
              </button>
            </DropdownMenu.Item>
            {updateAvailable ? (
              <DropdownMenu.Item asChild onSelect={() => onSettings('general')}>
                <button type="button" className={styles.item}>
                  <ArrowUpCircle size={16} aria-hidden="true" />
                  {t('settings.updates')}
                </button>
              </DropdownMenu.Item>
            ) : null}
            <DropdownMenu.Item asChild onSelect={onOpenWelcome}>
              <button type="button" className={styles.item}>
                <CircleHelp size={16} aria-hidden="true" />
                {t('shell.tour')}
              </button>
            </DropdownMenu.Item>
            {onToggleZenMode ? (
              <DropdownMenu.Item asChild onSelect={onToggleZenMode}>
                <button
                  type="button"
                  className={styles.item}
                  data-active={zenMode ? 'true' : 'false'}
                >
                  {zenMode ? (
                    <Minimize2 size={16} aria-hidden="true" />
                  ) : (
                    <Maximize2 size={16} aria-hidden="true" />
                  )}
                  {zenMode ? t('workspace.exitFocusMode') : t('workspace.focusMode')}
                </button>
              </DropdownMenu.Item>
            ) : null}
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>
    </div>
  );
};
