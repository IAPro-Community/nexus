import React from 'react';
import { Maximize2, Minimize2, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { IconButton, type ContextMenuItem } from '../../design-system';
import type { TerminalPanelInfo } from './terminalPanelModel';
import { TerminalState } from './TerminalState';
import { TerminalWindowMenu } from './TerminalWindowMenu';
import styles from './TerminalPanelHeader.module.scss';
import paletteStyles from './terminalPalette.module.scss';

export const TerminalPanelHeader: React.FC<{
  viewId: string;
  info: TerminalPanelInfo;
  icon: string;
  accented: boolean;
  movable: boolean;
  items: ContextMenuItem[];
  /** What runs in a plain terminal. */
  badge?: React.ReactNode;
  /** Hidden when the terminal already fills the area on its own. */
  expand?: { expanded: boolean; label: string; onToggle: () => void };
  onClose?: () => void;
  onPointerDown: (event: React.PointerEvent) => void;
  onContextMenu: (event: React.MouseEvent) => void;
}> = ({
  viewId,
  info,
  icon,
  accented,
  movable,
  items,
  badge,
  expand,
  onClose,
  onPointerDown,
  onContextMenu,
}) => {
  const { t } = useTranslation();
  return (
    <header
      className={`${styles.header} ${paletteStyles.palette}`}
      data-terminal-header=""
      data-accented={accented ? 'true' : undefined}
      data-movable={movable ? 'true' : undefined}
      onPointerDown={onPointerDown}
      onContextMenu={onContextMenu}
    >
      <div className={styles.title} title={[info.heading, info.detail].filter(Boolean).join(' · ')}>
        {icon ? (
          <span className={styles.icon} aria-hidden="true">
            {icon}
          </span>
        ) : null}
        <strong>{info.heading}</strong>
        {info.detail ? <span className={styles.detail}>{info.detail}</span> : null}
      </div>
      {badge}
      <TerminalState state={info.state} unread={info.unread} />
      <div className={styles.actions} onPointerDown={(event) => event.stopPropagation()}>
        <TerminalWindowMenu viewId={viewId} name={info.identity} items={items} />
        {expand ? (
          <IconButton label={expand.label} onClick={expand.onToggle}>
            {expand.expanded ? <Minimize2 size={15} /> : <Maximize2 size={15} />}
          </IconButton>
        ) : null}
        {onClose ? (
          <IconButton label={t('workspace.closeAgent', { agent: info.identity })} onClick={onClose}>
            <X size={15} />
          </IconButton>
        ) : null}
      </div>
    </header>
  );
};
