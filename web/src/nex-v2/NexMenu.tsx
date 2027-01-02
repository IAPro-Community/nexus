import React, { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { BellOff, Check, Minus, PanelTopOpen, Settings, Volume2, VolumeX } from 'lucide-react';
import './nexCompanionMessages';
import styles from './NexQuickCard.module.scss';

export interface NexMenuProps {
  hushed: boolean;
  doNotDisturb: boolean;
  onOpenPanel: () => void;
  onHush: () => void;
  onToggleDoNotDisturb: () => void;
  onOpenSettings: () => void;
  onHide: () => void;
}

/** Right click, the menu key or Shift+F10 on Nex. Plain buttons: Tab walks them. */
export const NexMenu: React.FC<NexMenuProps> = ({
  hushed,
  doNotDisturb,
  onOpenPanel,
  onHush,
  onToggleDoNotDisturb,
  onOpenSettings,
  onHide,
}) => {
  const { t } = useTranslation('nexCompanion');
  const first = useRef<HTMLButtonElement>(null);
  useEffect(() => first.current?.focus(), []);
  return (
    <section className={styles.card} aria-label={t('menu')} data-nex-menu>
      <ul className={styles.menu}>
        <li>
          <button ref={first} type="button" className={styles.item} onClick={onOpenPanel}>
            <PanelTopOpen size={14} aria-hidden="true" />
            <span>{t('openPanel')}</span>
          </button>
        </li>
        <li>
          <button type="button" className={styles.item} data-nex-menu-hush onClick={onHush}>
            {hushed ? (
              <Volume2 size={14} aria-hidden="true" />
            ) : (
              <VolumeX size={14} aria-hidden="true" />
            )}
            <span>{t(hushed ? 'unhush' : 'hush')}</span>
          </button>
        </li>
        <li>
          <button
            type="button"
            className={styles.item}
            aria-pressed={doNotDisturb}
            data-nex-menu-dnd
            onClick={onToggleDoNotDisturb}
          >
            <BellOff size={14} aria-hidden="true" />
            <span>{t('dnd')}</span>
            {doNotDisturb && <Check size={14} className={styles.check} aria-hidden="true" />}
          </button>
        </li>
        <li>
          <button type="button" className={styles.item} onClick={onOpenSettings}>
            <Settings size={14} aria-hidden="true" />
            <span>{t('settings')}</span>
          </button>
        </li>
        <li>
          <button type="button" className={styles.item} data-nex-menu-hide onClick={onHide}>
            <Minus size={14} aria-hidden="true" />
            <span>{t('hide')}</span>
          </button>
        </li>
      </ul>
    </section>
  );
};
